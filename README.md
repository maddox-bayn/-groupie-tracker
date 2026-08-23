# Groupie Tracker 🎸🗺️

A high-performance, full-stack web application built in Go that aggregates, filters, and visualizes relational music data. The application consumes four distinct RESTful APIs, processes the data concurrently, and serves a dynamic, interactive UI.

Built as an advanced software engineering project at **learn2earn Academy** (powered by 01 Edu).

## 🚀 Key Features

* **Multi-Criteria Filter Engine:** A robust backend filtering system allowing users to sort artists by creation date ranges, first album release years, member counts, and specific concert locations. Form state is seamlessly retained via context-aware Go template rendering.
* **Geolocalization & Mapping:** Converts raw textual concert locations into geographic coordinates using the OpenStreetMap Nominatim API, visualizing them on interactive maps using **Leaflet.js**.
* **Background Cache Warming (Concurrency):** Utilizes Go `goroutines` and `sync.RWMutex` to preload and cache API coordinate data in the background upon server boot. This ensures 0-second map load times for users while strictly adhering to third-party API rate limits.
* **Real-Time Debounced Search:** A custom-built, case-insensitive search engine that scans artists, members, locations, and dates. It uses vanilla JavaScript debouncing to optimize network requests and backend O(N) pre-computed indexing for lightning-fast JSON responses.
* **Concurrent API Consumption:** Fetches and aggregates relational data across four separate endpoints simultaneously using Go's `sync.WaitGroup`.
* **Centralized Error Management:** A custom struct-driven error handler that safely catches internal server panics and invalid routes, displaying a stylized UI instead of raw crash logs.

## 🛠️ Tech Stack

* **Backend:** Go (100% Standard Library: `net/http`, `html/template`, `sync`, `encoding/json`)
* **Frontend:** HTML5, CSS3 (Modular Flexbox/Grid), Vanilla JavaScript
* **Mapping:** Leaflet.js
* **Geocoding:** OpenStreetMap (Nominatim API)

## 📂 System Architecture (MVC)

The codebase enforces strict separation of concerns for maintainability and scale:
* `/model`: Defines the unified Go structs and data schemas.
* `/controllers`: Manages HTTP routing, template rendering, and centralized error handling.
* `/control_utils`: Houses the core algorithms (search indexing, background geocoding, API aggregation, filter pipelines).
* `/static`: Contains modular CSS stylesheets and client-side JavaScript (`search.js`).
* `/templates`: HTML templates leveraging Go's native templating engine and context-aware scoping.

## ⚙️ Installation & Usage

1. Clone the repository to your local machine:
   ```bash
   git clone https://github.com/maddox-bayn/groupie-tracker
   cd groupie-tracker
