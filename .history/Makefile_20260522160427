.PHONY: build run test clean docker-build docker-run

# 编译项目
build:
	go build -o webhook_server .

# 运行项目
run:
	go run main.go

# 运行测试
test:
	go test ./...

# 清理编译产物
clean:
	rm -f webhook_server

# 构建Docker镜像
docker-build:
	docker build -t aliyun-webhook .

# 使用Docker运行
docker-run:
	docker run -d -p 8080:8080 -v $(PWD)/conf:/app/conf aliyun-webhook

# 使用Docker Compose启动
docker-up:
	docker-compose up -d

# 使用Docker Compose停止
docker-down:
	docker-compose down

# 查看Docker Compose日志
docker-logs:
	docker-compose logs -f