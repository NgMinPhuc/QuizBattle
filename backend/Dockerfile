# syntax=docker/dockerfile:1
# Một image cho cả game-api và gateway; compose.yaml chọn chạy cái nào bằng `command`.
# Build từ thư mục gốc: docker build -f backend/Dockerfile .
FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /src
# Thư viện nằm lớp riêng, sửa code thì không phải tải lại
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY backend/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    mkdir /out && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

FROM alpine:3.25.1
COPY --from=build /out/ /usr/local/bin/
# Không chạy bằng root
USER 65532:65532
