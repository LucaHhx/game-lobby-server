.PHONY: run build clean tidy

# 开发运行
run:
	go run main.go -config config/config.yaml

# 编译
build:
	go build -o bin/game-lobby-server main.go

# 清理
clean:
	rm -rf bin/ data/

# 整理依赖
tidy:
	go mod tidy
