# qtdata provider：多阶段构建（纯标准库，无外部 Go module）。
# 内容数据经 go:embed 进仓；监听端口与存储路径由环境变量注入
# （QTDATA_ADDR / QTDATA_STORE_PATH，见 manifests/terraform/fc.tf）。
# 容器内文件系统只有 /tmp 可写，store 落 /tmp（临时盘，重启即失，持久化待 S3 驱动）。

FROM golang:1.26-alpine AS build

WORKDIR /src

ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/qtdata-server ./cmd/server

FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/qtdata-server /usr/local/bin/qtdata-server

USER app
EXPOSE 8000

CMD ["/usr/local/bin/qtdata-server"]
