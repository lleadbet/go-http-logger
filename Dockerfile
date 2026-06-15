FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/go-body-recorder .

FROM alpine:3.20

RUN adduser -D -H -u 10001 appuser
USER appuser

EXPOSE 8080
ENTRYPOINT ["/go-body-recorder"]

COPY --from=build /out/go-body-recorder /go-body-recorder
