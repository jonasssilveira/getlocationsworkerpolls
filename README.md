# Backend Developer Challenge

Welcome to the uberall backend challenge. Your task for the day will be to help us design an API for retrieving all locations associated with a certain api token, so they can be pushed to connected directories.

## The Rules

This is not a quiz! As much as we are interested in knowing what a great software developer you are in a technical sense, we also want to know your ideas for building backend applications that are highly integrated with external APIs.

The Uberall backend and frontend developers work in a team based manner. This means that you should feel free to ask us questions if you need clarification or if you are stuck with a specific task. The task should take roughly 2 hours, but feel free to take more time to get the code in a shape you are happy to submit.

## The Challenge

Uberall provides real-time management of store data across many search platforms and mapping systems.
To be able to do that, our customers provide data for the stores they are in charge of.

Two of our partners JsonMaps and CsvMaps are interested in a subset of the data we store (our API returns too many fields for them) and would like to have a way to pull them regularly from us to keep their systems updated.

We would like you to help them implement a unique endpoint to meet their needs!

The endpoint should make possible to retrieve the subset of fields described in the following table for all the locations we store in two different formats: [JSON, CSV]

| Field        | Description                                  | Example of Uberall field value                               |
|--------------|----------------------------------------------|--------------------------------------------------------------|
| name         | Name of the store location                   | Uberall                                                      |
| city         | City of the store location                   | Berlin                                                       |
| zip          | Postal code of the store location            | 13355                                                        |
| streetAndNo  | Street and street number                     | Martin-Luther-Street 32-33                                   |
| openingHours | Opening Hours of the store location          | JSON [{"dayOfWeek": 1, "from1":"08:00", "to1":"20:00"}, ...] |
| keywords     | Keywords that describe the store location    | Geomarketing, Kundenkommunikation, Local SEO                 |
| lat          | Latitude for the geo point of the location   | 52.54156003                                                  |
| lng          | Longitude for the geo point of the location  | 13.38296365                                                  |

To be able to work with some store location data you should retrieve them from our sandbox environment in the first place ;-)

This is a curl request to get you started:

```
curl --location 'https://sandbox.uberall.com/api/locations?max=100' \
--header 'privateKey: 96f45706d1951c09ba50ce2d9841a35fb57062f96acb5cf79abd2473d240fd23d93e9930419148b858b2b6675a55e9d6c84172be1779a2c98dc2a01d82e86e7d'
```


### Boilerplate

The starter-kit provides a **Kotlin** Spring Webflux application. It comes with JUnit tests to validate the applications against the requirements of this challenge.

If you need help to work with **Spring Webflux**, check the [official documentation](https://docs.spring.io/spring-framework/reference/web/webflux.html)

You should have Java 21+ already installed. If not you can do it quickly by using SDKMAN `sdk install java` and/or running `java -version` in your terminal to verify that you have the minimal version to work with this project.

After that, you don't need to install anything else, not even Kotlin or Gradle, just use the included wrapper on the project by executing `./gradlew bootRun` in the working directory to start the application, then `./gradlew ktlintCheck` to check the lint issues, and `./gradlew test` to run the specifications.

As stated previously, you don't **have** to use the boilerplate, and can use other tools and frameworks of your choice that you are more comfortable with, but keep in mind that the task was designed with minimal-to-no setup time.

You can use any kind of framework or library. Just be prepared to tell us why :)

### Handover

Please bear with us and follow these instructions:

- You already gave us your GitHub account, we created your personal repo `uberall-challenge-kotlin-<your_alias>`
- You should commit and push your changes to your repo
- GitHub Actions are going to be executed on the main branch
- Verifying (lint & tests) that your code is meeting the expectations
- In addition, an artifact containing the test report will be generated

Once your CI is green, please ping us, so we can start reviewing your code

### Notes

- Working code is cool but “working code + clean code” is pretty neat, isn’t it?
- Hundreds of objects are relatively easy to handle, what about thousands?
- We know per experience that store data don’t change so often
- We had a first call with XmlMaps, maybe they are interested as well in getting data from us, it would be nice if our code would be easy to extend if we sign them!
- Please provide test coverage as you deem appropriate and necessary – as you would do in your daily work
