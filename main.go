package main

import (
	"LocationProvider/model/dto/location"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	privateKey           string = ""
	headerPrivateKeyName string = "privateKey"
	url                  string = ""
)

type Job struct {
	Page    int
	limiter *rate.Limiter
	client  *http.Client
}

type Result struct {
	JobID    int
	Location []location.Location
}

func worker(ctx context.Context, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup, cancel context.CancelFunc, pagesMap *location.Pages) {
	defer wg.Done()
	for job := range jobs {
		request(job.limiter, job.Page, job.client, pagesMap, cancel, ctx)
		results <- Result{JobID: job.Page}
	}

}

func main() {
	numWorkers := 6
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	jobs := make(chan Job, numWorkers)
	results := make(chan Result, numWorkers)
	var wg sync.WaitGroup
	pagesMap := &location.Pages{
		Lock:           &sync.RWMutex{},
		PagesLocations: map[int][]location.Location{},
	}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, jobs, results, &wg, cancel, pagesMap)

	}
	go func() {
		for result := range results {
			fmt.Printf("Finalized job: %d\n", result.JobID)
		}
	}()
	rate := rate.NewLimiter(rate.Limit(5), 1)
	for i := 0; i < 366; i += 10 {
		jobs <- Job{Page: i, limiter: rate, client: &http.Client{Timeout: 10 * time.Second}}
	}

	close(jobs)
	wg.Wait()
	close(results)
	fmt.Println("Found", len(pagesMap.PagesLocations), "locations")
}

func request(limiter *rate.Limiter, page int, client *http.Client, pagesMap *location.Pages, cancel context.CancelFunc, ctx context.Context) {
	var locations []location.Location
	defer pagesMap.Lock.RUnlock()
	for i := page; i < page+10; i++ {
		if err := limiter.Wait(context.Background()); err != nil {
			log.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodGet, fmt.Sprintf(url, i), nil)
		if err != nil {
			log.Fatal(err)
		}

		req.Header.Add(headerPrivateKeyName, privateKey)
		resp, err := client.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
		}
		response := location.FinalResponse{}
		err = json.Unmarshal(body, &response)
		defer resp.Body.Close()
		if response.Locations == nil || len(response.Locations) == 0 {
			ctx.Done()
			cancel()
		}
		for _, loc := range response.Locations {
			locations = append(locations, loc)
		}
		pagesMap.Lock.RLock()
		pagesMap.PagesLocations[i] = response.Locations
	}
}
