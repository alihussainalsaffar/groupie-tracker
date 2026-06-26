# groupie-tracker

A **Go** web application that consumes the [Groupie Trackers API](https://groupietrackers.herokuapp.com/api) and presents bands and artists through a clean, server-rendered interface — including artist details, concert locations and dates, and a live **search bar**.

## Features

- **Artist gallery** — a grid of artist cards (image + name) on the home page
- **Artist detail pages** — members, creation date, first album, and concert locations/dates (from the API's `relations` endpoint)
- **Search bar** — filter artists by name, members, location, first-album date, and creation date
- **Custom error pages** — friendly `404`, `405`, and `500` handling
- **Server-side rendering** with Go's `html/template`

## Tech stack

- **Go 1.24** — `net/http`, `html/template`, `encoding/json` (standard library only)
- **HTML / CSS** front-end (no JS framework)
- **Data:** Groupie Trackers REST API (artists, locations, dates, relations)

## Project structure

```
.
├── backend/
│   ├── cmd/main.go              # server entry point & routes
│   ├── funcs/
│   │   ├── apiHandler.go        # home page handler
│   │   ├── ArtistDetailsHandler.go
│   │   ├── readUrl.go           # API fetch + JSON decode
│   │   ├── structs.go           # API data models
│   │   ├── tmplHandler.go       # template rendering
│   │   └── handleErrorPage.go   # error responses
│   └── go.mod
└── frontend/
    ├── index.html               # gallery + search bar
    ├── artist.html              # artist detail page
    ├── 404.html / 405.html / 500.html
    └── static/styles.css
```

## Getting started

### Prerequisites
- [Go](https://go.dev/dl/) 1.24 or newer (and an internet connection for the API)

### Run
```bash
cd backend/cmd
go run main.go
```
Then open <http://localhost:8080> in your browser.

## Authors

Team project built at **Reboot01 / 01 Edu**.

- **Ali Alsaffar** — [@alihussainalsaffar](https://github.com/alihussainalsaffar) *(primary contributor: search-bar feature, API/data handling, template rendering, error pages)*
- Ali Abdulla — `aliabdulla5`
