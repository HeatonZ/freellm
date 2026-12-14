.PHONY: build run test archcheck vet fmt clean binaries

ifeq ($(OS),Windows_NT)
BIN_EXT := .exe
else
BIN_EXT :=
endif

build:
	go build -trimpath -ldflags "-s -w" -o bin/freellm$(BIN_EXT) ./cmd/freellm

# 交叉编译 6 个 npm 平台包里的 freellm 二进制（CGO_ENABLED=0）。
# 同一个二进制默认跑服务端，`-magpie-sidecar` 跑 magpie 插件控制端。
binaries:
	node scripts/build-binaries.mjs

run: build
	./bin/freellm$(BIN_EXT) -config config.toml

test:
	go test ./...

# 模块依赖边界守卫（internal/archcheck 的测试包，单独跑更快）。
archcheck:
	go test ./internal/archcheck

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

clean:
	rm -rf bin
