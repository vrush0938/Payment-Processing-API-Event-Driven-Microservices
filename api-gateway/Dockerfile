# Build from the repo root: docker build -f api-gateway/Dockerfile -t api-gateway:dev .
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY shared ./shared
COPY api-gateway ./api-gateway
RUN CGO_ENABLED=0 go build -o /out/app ./api-gateway

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
