FROM golang:1.23 AS build
WORKDIR /app
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w -X main.version=${VERSION}" -o /pinex-gateway ./cmd/gateway

FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /
COPY --from=build /pinex-gateway /pinex-gateway
COPY configs/config.example.yaml /config.yaml
EXPOSE 8080
ENV CONFIG_FILE=/config.yaml
ENTRYPOINT ["/pinex-gateway"]
