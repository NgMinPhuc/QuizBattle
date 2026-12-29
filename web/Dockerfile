# syntax=docker/dockerfile:1
# Build từ thư mục gốc: docker build -f web/Dockerfile .
FROM node:26.15.1-alpine3.25 AS build
WORKDIR /src
# Thư viện nằm lớp riêng, sửa code thì không phải tải lại
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY web/ ./
RUN npm run build

# Bản nginx này không chạy bằng root, nghe cổng 8080
FROM nginxinc/nginx-unprivileged:1.30.6-alpine3.24-slim
COPY web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
