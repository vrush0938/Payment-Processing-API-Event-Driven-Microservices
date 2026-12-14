# Build from the repo root: docker build -f payment-service/Dockerfile -t payment-service:dev .
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY shared ./shared
COPY payment-service ./payment-service
RUN CGO_ENABLED=0 go build -o /out/app ./payment-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
EXPOSE 8081
ENTRYPOINT ["/app"]
