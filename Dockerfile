FROM golang:1.23-alpine AS build
WORKDIR /src
COPY backend/ ./
RUN go test ./... && go vet ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cyber .
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S cyber && adduser -S -G cyber cyber
COPY --from=build /cyber /usr/local/bin/cyber
USER cyber
ENV CYBER_LISTEN=0.0.0.0:8081
EXPOSE 8081
HEALTHCHECK --interval=30s --timeout=4s --start-period=5s CMD wget -q -O /dev/null http://127.0.0.1:8081/health || exit 1
ENTRYPOINT ["/usr/local/bin/cyber"]
