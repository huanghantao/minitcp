# exp01/exp02 共用的"网络实验台"镜像：一个带齐工具的最小 Debian
# （ping、ip、ss、tc、tcpdump——网络实验四件套）
#
# 默认走 public.ecr.aws（Docker Hub 的镜像站），可覆盖：
#   docker compose build --build-arg BASE_IMAGE=debian:bookworm-slim
ARG BASE_IMAGE=public.ecr.aws/docker/library/debian:bookworm-slim
FROM ${BASE_IMAGE}
RUN apt-get update \
 && apt-get install -y --no-install-recommends iproute2 tcpdump iputils-ping netcat-openbsd \
 && rm -rf /var/lib/apt/lists/*
CMD ["sleep", "infinity"]
