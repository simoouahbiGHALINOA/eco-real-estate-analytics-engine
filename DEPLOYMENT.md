# Deployment

## Build

```powershell
go build ./...
go test ./...
```

## Run

```powershell
go run ./cmd/demo
```

## Container

```powershell
docker build -t eco-real-estate-analytics-engine:local .
docker run --rm -p 8080:8080 --env-file .env.example eco-real-estate-analytics-engine:local
```

Use a secret manager for `ECO_API_KEY`. Configure persistent storage at
`ECO_DATA_DIR` for repositories that persist state.
