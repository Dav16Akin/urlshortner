# URL Shortener

A simple URL shortening service built with Go that converts long URLs into short, shareable links using base62 encoding.

## Features

- Generate short URLs from long URLs
- Retrieve original URLs from short codes
- Base62 encoding for compact URL representations
- PostgreSQL database for persistence
- RESTful API endpoints

## Prerequisites

- Go 1.25.3 or higher
- PostgreSQL database
- gorilla/mux router
- lib/pq PostgreSQL driver

## Installation

1. Clone the repository:
```bash
git clone https://github.com/Dav16Akin/urlshortner.git
cd urlshortner
```

2. Install dependencies:
```bash
go mod download
```

3. Set up PostgreSQL:
   - Ensure PostgreSQL is running on localhost
   - Default connection uses `postgres` user with password `0909`
   - The application will automatically create the database `my_new_app_db` and the `web_url` table

4. Run the application:
```bash
go run main.go
```

The server will start on `http://127.0.0.1:8000`

## API Endpoints

### Create Short URL

**POST** `/v1/short`

Request body:
```json
{
  "url": "https://www.example.com/very/long/url"
}
```

Response:
```json
{
  "encoded_string": "aB3Cd"
}
```

### Get Original URL

**GET** `/v1/short/{encoded_string}`

Response:
```json
{
  "url": "https://www.example.com/very/long/url"
}
```

## Usage Example

1. Create a short URL:
```bash
curl -X POST http://127.0.0.1:8000/v1/short \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com"}'
```

2. Retrieve the original URL:
```bash
curl http://127.0.0.1:8000/v1/short/aB3Cd
```

## Project Structure

```
.
├── main.go           # Main application entry point
├── models/           # Database models and initialization
│   └── models.go
├── utils/            # Utility functions (base62 encoding/decoding)
│   └── encodeutils.go
├── go.mod            # Go module dependencies
└── go.sum            # Dependency checksums
```

## How It Works

1. When a URL is submitted, it's stored in the PostgreSQL database
2. The database auto-generates a unique ID for each URL
3. The ID is encoded to base62 format to create a short string
4. When accessing a short URL, the string is decoded back to the ID
5. The original URL is retrieved from the database using the ID

## License

This project is open source and available for use.
