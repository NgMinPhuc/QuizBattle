# syntax=docker/dockerfile:1
# Build from repo root: docker build -f web/Dockerfile .
FROM node:26.15.1-alpine3.25 AS build
WORKDIR /src
# Keep deps in a separate layer so code edits skip re-downloading
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY web/ ./
RUN npm run build

# Non-root nginx image listening on port 8080
FROM nginxinc/nginx-unprivileged:1.30.6-alpine3.24-slim
COPY web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
