# 阶段 1：前端 UMD 构建
FROM node:22.18.0-bookworm AS frontend-build
ARG PLUGIN_NAME
WORKDIR /app
COPY . .
# 动态检测是否存在前端项目，若存在则使用 pnpm 构建，若无则建立空 dist 以防 deploy 阶段 COPY 报错
# npm 默认走 registry.npmjs.org，构建机不通公网；后面那行 pnpm 的 registry 配置管不到这次全局安装
RUN if [ -d "plugins/${PLUGIN_NAME}/frontend" ]; then \
      cd plugins/${PLUGIN_NAME}/frontend && \
      npm install -g pnpm@10 --registry=https://registry.npmmirror.com/ && \
      pnpm set registry https://registry.npmmirror.com/ && \
      pnpm install && \
      pnpm run build; \
    else \
      mkdir -p plugins/${PLUGIN_NAME}/frontend/dist; \
    fi

# 阶段 2：Go 核心编译
FROM golang:1.27.5-alpine AS build
LABEL org.opencontainers.image.authors="luankz"
RUN apk add --no-cache git ca-certificates
ARG PLUGIN_NAME
ARG VERSION=unknown
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -ldflags="-X main.version=${VERSION} -w -s" -a -o dist/ecmdb-plugin plugins/${PLUGIN_NAME}/cmd/main.go

# 阶段 3：最终发布与运行
FROM alpine:latest AS deploy
ARG PLUGIN_NAME
ENV EGO_DEBUG=true
WORKDIR /app
COPY --from=build /app/dist/ecmdb-plugin .
# 复制前端 UMD 资源
COPY --from=frontend-build /app/plugins/${PLUGIN_NAME}/frontend/dist ./plugins/${PLUGIN_NAME}/frontend/dist
