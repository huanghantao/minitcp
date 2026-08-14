# minitcp：用 Go 手写一个 TCP/IP 协议栈（CS144 风格教程）
#
# 常用入口：
#   make test-reference   跑参考答案的全部测试（应该全绿）
#   make test-lab         跑你的实现的测试（学习时逐步变绿）
#   make figures          重新生成所有教程配图
#   make exp01 / exp02    Docker 网络实验（抓包 / 注入丢包延迟）
#   make exp03            Docker 实验：跑我们自己实现的完整协议栈
#   make smoke            本地快速冒烟：host—router—host 回声（不用 Docker）
.DEFAULT_GOAL := help

.PHONY: help test test-reference test-lab vet figures smoke exp01 exp02 exp03 exp03-lossy clean

help:
	@grep -E "^# " Makefile | sed 's/^# //'

test: test-reference

test-reference:
	go test ./reference/... ./wire/ ./sim/...

test-lab:
	go test ./lab/...

vet:
	go vet ./...

figures:
	python3 figures/gen_all.py

smoke:
	bash experiments/exp03-minitcp-tun/smoke_local.sh

exp01:
	bash experiments/exp01-first-contact/run.sh

exp02:
	bash experiments/exp02-netem-loss/run.sh

exp03:
	bash experiments/exp03-minitcp-tun/run.sh

exp03-lossy:
	bash experiments/exp03-minitcp-tun/run.sh --lossy

clean:
	cd experiments/exp01-first-contact && docker compose down -v || true
	cd experiments/exp02-netem-loss && docker compose down -v || true
	cd experiments/exp03-minitcp-tun && docker compose down -v || true
