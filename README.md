# Go Body Recorder

A tiny HTTP service that accepts `GET` and `POST` requests on any path, logs request details to stdout, and returns:

```json
{"data":[]}
```

## Run Locally

```sh
go run .
```

The service listens on port `8080` by default. Set `PORT` to override it.

```sh
PORT=3000 go run .
```

## Example

```sh
curl "http://localhost:8080/anything?foo=bar"
curl -X POST "http://localhost:8080/webhook" -H "Content-Type: application/json" -d '{"hello":"world"}'
```

Set the response status code in memory:

```sh
curl -X POST "http://localhost:8080/status/set" -H "Content-Type: application/json" -d '{"status":400}'
curl "http://localhost:8080/anything"
```

## Docker

```sh
docker build --platform linux/amd64 -t go-body-recorder .
docker run --rm -p 8080:8080 go-body-recorder
```

The GitHub Actions workflow builds an amd64 image on pull requests, and pushes `latest` plus the commit SHA tag to GitHub Container Registry on pushes to `main` or version tags.
