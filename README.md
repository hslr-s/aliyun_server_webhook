# 阿里云服务器Webhook重启工具

一个基于Go语言和Gin框架的Webhook服务，用于通过HTTP请求重启阿里云ECS服务器。支持多实例配置，并预留了轻量云服务器的扩展接口。

## 功能特性

- 通过Webhook HTTP POST请求重启阿里云ECS实例
- 支持多实例配置，每个实例有独立的名称标识
- 支持ECS和轻量云两种实例类型（轻量云为预留接口）
- 支持密码验证，每个实例可配置独立密码
- 自动生成默认配置文件，简化初始设置
- 简单的JSON请求格式，易于集成到各种监控和自动化系统

## 快速开始

### 1. 获取项目

```bash
git clone <repository-url>
cd aliyun_server_webhook
```

### 2. 配置

项目启动时会自动生成默认配置文件 `conf/config.yaml`。你也可以手动创建：

```yaml
server:
  port: 8080  # Web服务端口号

aliyun:
  access_key_id: "your_access_key_id"       # 阿里云AccessKey ID
  access_key_secret: "your_access_key_secret" # 阿里云AccessKey Secret
  instances:
    - name: "my-ecs-server"                 # 实例名称（用于webhook请求）
      instance_id: "i-xxxxxxxxxxxxxxxx"     # 实例ID
      region_id: "cn-hangzhou"              # 实例所在地域
      type: "ecs"                           # 实例类型：ecs 或 lightweight
      password: "your_password"             # webhook验证密码，留空则不验证
      force_reboot: false                   # true为强制重启，false为普通重启
```

### 3. 运行

```bash
# 使用Makefile
make run

# 或直接运行
go run main.go
```

服务将在配置的端口（默认8080）上启动。

### 4. 使用Webhook重启服务器

发送POST请求到 `/webhook/restart` 端点：

```bash
curl -X POST http://localhost:8080/webhook/restart \
  -H "Content-Type: application/json" \
  -d '{"instance_name": "my-ecs-server"}'
```

## API接口说明

### 1. 重启实例接口

**端点**: `POST /webhook/restart`

**请求格式**:
```json
{
  "instance_name": "string",  // 必填，配置文件中定义的实例名称
  "password": "string"        // 如果实例配置了密码则必填，否则可省略
}
```

**响应格式**:

成功响应 (200 OK):
```json
{
  "message": "Instance restart initiated",
  "instance": "my-ecs-server",
  "type": "ecs"
}
```

错误响应 (4xx/5xx):
```json
{
  "error": "错误描述"
}
```

**错误码**:
- `400 Bad Request`: 请求参数错误或实例类型不支持
- `401 Unauthorized`: 密码验证失败
- `404 Not Found`: 找不到指定的实例
- `500 Internal Server Error`: 阿里云API调用失败

## 配置说明

配置文件采用YAML格式，包含以下部分：

### 服务器配置 (server)
- `port`: Web服务监听端口，默认8080

### 阿里云配置 (aliyun)
- `access_key_id`: 阿里云AccessKey ID
- `access_key_secret`: 阿里云AccessKey Secret
- `instances`: 实例列表
  - `name`: 实例名称，用于webhook请求中的标识
  - `instance_id`: 阿里云实例ID
  - `region_id`: 实例所在地域，如 `cn-hangzhou`、`cn-beijing`、`cn-shanghai` 等
  - `type`: 实例类型，目前支持 `ecs`（ECS服务器）和 `lightweight`（轻量云服务器，预留）
  - `password`: webhook验证密码，留空则不验证
  - `force_reboot`: 是否强制重启，默认 `false`。`true` 为强制重启（类似断电重启），`false` 为普通重启（等待系统正常关机）

## Docker部署

### 使用Docker

```bash
# 构建镜像
docker build -t aliyun-webhook .

# 运行容器
docker run -d -p 8080:8080 -v $(pwd)/conf:/app/conf aliyun-webhook
```

### 使用Docker Compose

```bash
# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 项目结构

```
aliyun_server_webhook/
├── main.go                 # 程序入口
├── go.mod                  # Go模块文件
├── Dockerfile              # Docker构建文件
├── docker-compose.yml      # Docker Compose配置
├── .gitignore              # Git忽略文件
├── conf/                   # 配置文件目录
│   └── config.yaml         # 配置文件
├── config/                 # 配置加载模块
│   └── config.go           # 配置结构定义和加载函数
├── handlers/               # HTTP处理器
│   ├── webhook.go          # Webhook处理逻辑
│   └── webhook_test.go     # 单元测试
├── utils/                  # 工具函数
│   └── aliyun.go           # 阿里云API调用封装
└── README.md               # 本文档
```

## 安全注意事项

1. **AccessKey安全**: 请妥善保管阿里云AccessKey，不要泄露给他人
2. **网络访问**: 建议在内网环境使用，或通过防火墙限制访问IP
3. **密码验证**: 建议为每个实例配置独立的密码，防止未授权访问
4. **密码安全**: 配置文件中的密码应妥善保管，避免泄露

## 扩展说明

### 添加新的实例类型

1. 在 `utils/aliyun.go` 中实现新的重启函数
2. 在 `handlers/webhook.go` 的 `HandleRestart` 方法中添加对应的case
3. 在配置文件中添加新的实例类型

### 添加其他阿里云操作

项目结构已预留扩展空间，可以在 `utils/aliyun.go` 中添加更多阿里云API调用函数。

## 测试

运行单元测试：

```bash
# 使用Makefile
make test

# 或直接运行
go test ./...
```

## 常见问题

### Q: 如何获取阿里云AccessKey？
A: 登录阿里云控制台，进入"AccessKey管理"页面创建AccessKey。

### Q: 如何获取实例ID？
A: 在阿里云ECS控制台，实例列表中可以看到实例ID。

### Q: 重启实例需要什么权限？
A: 需要 `ecs:RebootInstance` 权限。建议创建最小权限的RAM用户。

## 依赖说明

- [Gin](https://github.com/gin-gonic/gin): HTTP Web框架
- [阿里云SDK](https://github.com/aliyun/alibaba-cloud-sdk-go): 阿里云API调用
- [yaml.v3](https://gopkg.in/yaml.v3): YAML配置文件解析

## 许可证

MIT License