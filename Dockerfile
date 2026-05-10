# syntax=docker/dockerfile:1

FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
ENV CGO_ENABLED=0
RUN go mod tidy && go build -trimpath -ldflags="-s -w" -o /out/attempt-service ./cmd/attempt-service

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/attempt-service /attempt-service
COPY boot.yaml /boot.yaml
USER nonroot:nonroot
ENTRYPOINT ["/attempt-service"]
