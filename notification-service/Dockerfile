# Build from the repo root: docker build -f notification-service/Dockerfile -t notification-service:dev .
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY shared ./shared
COPY notification-service ./notification-service
RUN CGO_ENABLED=0 go build -o /out/app ./notification-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
EXPOSE 8082
ENTRYPOINT ["/app"]
