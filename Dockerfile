FROM golang:1.24.1-alpine3.21 AS build

WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /stats_server ./cmd/stats_server

# Templates and static files are embedded in the binary, so it runs on its own in a minimal, non-root image.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /stats_server /stats_server
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/stats_server"]
