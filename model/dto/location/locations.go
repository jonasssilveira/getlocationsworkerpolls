package location

import "sync"

type FinalResponse struct {
	Status   string `json:"status"`
	Response `json:"response"`
}

type Response struct {
	Offset    int16
	Max       int16
	Count     int16
	Locations []Location `json:"locations"`
}
type Pages struct {
	PagesLocations map[int][]Location
	Lock           *sync.RWMutex
}
type Location struct {
	Name         string   `json:"name" xml:"name"`
	City         string   `json:"city" xml:"city"`
	Zip          string   `json:"zip" xml:"zip"`
	StreetAndNo  string   `json:"street" xml:"street"`
	OpeningHours string   `json:"opening_hours" xml:"opening_hours"`
	Keywords     []string `json:"keywords" xml:"keywords"`
	Lat          float64  `json:"lat" xml:"lat"`
	Lng          float64  `json:"lng" xml:"lng"`
}

type OpeningHours struct {
	dayOfWeek int
	from1     string
	to1       string
}
