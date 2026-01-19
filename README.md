# Service Check API

A small Go application that exposes an HTTP API for listing and retrieving service definitions.

## Build and Run

### Prerequisites

- Go 1.25 or later

### Build

```bash
go build -o service-check
```

### Run

```bash
./service-check -config config.json -bind 0.0.0.0 -port 8080
```

Available flags and environment variables:
- `-config`: Path to the JSON configuration file (default: `config.json`). Fallback: `SERVICE_CHECK_CONFIG` environment variable.
- `-bind`: IP address to bind to (default: `0.0.0.0`)
- `-port`: Port to listen on (default: `8080`)

## API Endpoints

### List Services

`GET /services`

Optional query parameters:
- `env`: Filter by environment (e.g., `prod`, `dev`)
- `healthy`: Filter by health status (`true`, `false`)

**Example:**
```bash
curl "http://localhost:8080/services?env=prod&healthy=true"
```

### Get Service by Name

`GET /services/{name}`

**Example:**
```bash
curl "http://localhost:8080/services/weather-prod"
```

Returns `404 Not Found` if the service does not exist.

## Configuration

The application requires a JSON configuration file with the following structure:

```json
{
  "services": [
    {
      "name": "weather-prod",
      "url": "http://10.20.70.111:8080",
      "env": "prod",
      "healthy": true
    }
  ]
}
```

The configuration file can be specified using the `-config` flag or the `SERVICE_CHECK_CONFIG` environment variable.

On startup, the application validates:
- Unique service names
- Valid URLs (must have scheme and host, for now only http:// and https:// are supported)
- Required fields, non-empty (name, url, env)

## Design Reasoning

### Architecture
The application follows a simple, clean structure using only the Go standard library.
- `main.go`: Handles application lifecycle, flag parsing, and HTTP server setup.
- `server.go`: Handles HTTP requests.
- `configuration.go`: Defines the data models and validation logic.

### Choices and Alternatives
- **Standard Library Only**: I used `net/http` and `encoding/json` from the standard library. Frameworks like Gin or Echo could provide more features (like easier routing).
- **Routing**: For `GET /services/{name}`, I used `strings.TrimPrefix` with `http.NewServeMux`. This works for small applications, but it's not very flexible.
- **Error Handling**: I handle various configuration error cases and return a corresponding error message.
- **No Global State**: The configuration is loaded into a `Server` struct instance, which handles the HTTP requests.

