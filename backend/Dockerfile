# syntax=docker/dockerfile:1
# Single image for game-api and gateway; compose.yaml picks one via `command`.
# Build from repo root: docker build -f backend/Dockerfile .
FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /src
# Keep deps in a separate layer so code edits skip re-downloading
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY backend/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    mkdir /out && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./realtime/cmd/... ./game/cmd/...

FROM alpine:3.25.1
RUN apk upgrade --no-cache
COPY --from=build /out/ /usr/local/bin/
# Run as non-root
USER 65532:65532
