# minitcp Week 8 实验镜像：构建跑我们自己协议栈的主机和路由器
#
# 基础镜像默认走 public.ecr.aws（Docker Hub 的镜像站）；
# 如果你的网络能直连 Docker Hub，可以这样覆盖：
#   docker compose build --build-arg GO_IMAGE=golang:1.24-bookworm --build-arg BASE_IMAGE=debian:bookworm-slim
ARG GO_IMAGE=public.ecr.aws/docker/library/golang:1.25
ARG BASE_IMAGE=public.ecr.aws/docker/library/debian:bookworm-slim

FROM ${GO_IMAGE} AS build
WORKDIR /src
COPY go.mod ./
COPY wire ./wire
COPY reference ./reference
COPY sim ./sim
COPY tunnel ./tunnel
COPY cmd ./cmd
RUN go build -o /out/minitcp-host ./cmd/minitcp-host \
 && go build -o /out/minitcp-router ./cmd/minitcp-router

# 运行时：带上网络实验工具（tc netem 注错、tcpdump 抓包、ping）
FROM ${BASE_IMAGE}
RUN apt-get update \
 && apt-get install -y --no-install-recommends iproute2 tcpdump iputils-ping \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/minitcp-host /out/minitcp-router /usr/local/bin/
