# User Stream Archiver

A background service that archives user data from the RandomUser API and provides real-time statistics.

## Overview

The service performs two main functions:
1. Polls the RandomUser API every 20 seconds to fetch batches of new users.
2. Archives these users to a local JSON file (`archive.json`).
3. Exposes an API endpoint to view distribution of users by country.

## getting Started

### Prerequisites
- Go 1.22+

### Running the Service

```bash
go run cmd/server/main.go
```

The service will start on port `8080`.

### API

- **GET /stats**: Returns a JSON object with the count of users per country.

```json
{
  "United States": 12,
  "Germany": 5,
  "Brazil": 8
}
```

## TODO / Future Improvements

- [ ] Make poll interval configurable via environment variables
- [ ] Optimize `SaveUsers` function (currently rewrites the whole file)
- [ ] Add mutex for thread-safe access to stats map
- [ ] Add graceful shutdown to ensure data is flushed
- [ ] Add unit tests
