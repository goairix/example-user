# example-user

`github.com/goairix/example-user` 是一个独立的 Go 服务，初始业务为 Hello。给定姓名，应用会读取问候模板并返回一句问候。当前项目包含 `config-center`、`grpc-server`、`health`、`mq`、`observability`、`registry` 组件。

## 本地启动

在项目根目录使用 Go 1.26.11。`goairix new` 已生成 Wire 装配代码和 Protobuf 绑定。检出完整项目后，可以直接用 Go 命令运行，也可以使用 Makefile 初始化开发环境。

联调需要本机 etcd（`127.0.0.1:2379`）和 RabbitMQ（`127.0.0.1:5672`）。默认读取 [configs/config.yaml](configs/config.yaml)，向 `/examples/grpc/` 注册 `example-user.HelloService`。在两个终端分别运行一个实例：

```sh
GOWORK=off INSTANCE_ID=user-a SERVER_GRPC_PORT=19091 go run .
# 另一个终端
GOWORK=off INSTANCE_ID=user-b SERVER_GRPC_PORT=19092 go run .
```

两个实例订阅同一 RabbitMQ vhost 下的 `goairix.example.topic` exchange，使用同一订阅名 `example-user`。order 在 gRPC 调用成功后发布 `hello.greeted.v1`。任一在线消费者都可以处理事件，日志中的 `served_by` 标识完成 RPC 的实例。order 的 HTTP 成功和错误响应都包含顶层 `trace_id`。user 的 RPC 和消费日志从各自的传输上下文读取同一个 trace ID，在 `monitor.enabled=false` 时也可据此查询日志。完整网关请求、固定地址调用和自动验收命令见 [example-order](https://github.com/goairix/example-order#本地联调)。

单独调试 gRPC 时，可执行 `GOWORK=off GRPC_ETCD_ENABLED=false MQ_ENABLED=false SERVER_EVENT_ENABLED=false go run .`。

服务会持续运行，按 Ctrl+C 退出。默认读取工作目录下的 `configs/config.yaml`，也可用 `go run . -config /path/to/config.yaml` 指定文件。需要覆盖单项配置时，将 [.env.example](.env.example) 复制为 `.env` 并取消相应行的注释。已有进程环境变量优先于 `.env`，两者均可覆盖对应的 YAML 配置项。

## 验证服务

### gRPC

服务默认监听 19091 端口。安装了 `grpcurl` 时，可在项目根目录使用本地协议描述调用 Hello。

```sh
grpcurl -plaintext -import-path api -proto proto/hello/v1/example_user_21f515c485dba0761a9c3b97_hello.proto \
  -d '{"name":"Goairix"}' 127.0.0.1:19091 \
  github_com.goairix.example_user.hello.v1.HelloService/SayHello
```

响应包含问候语和处理请求的实例名。`INSTANCE_ID` 可区分同一服务的多个实例，缺省取 `app.name`。客户端导入、协议生成、兼容性检查和独立模块发布见 [gRPC 契约说明](api/README.md)。

### 消息消费

`server.event.enabled` 控制 Hello 消费者，`message_queue.enabled` 控制收发所用的队列。默认使用 RabbitMQ，地址和凭据在 `message_queue.amqp` 中。同一进程内联调可使用 `memory` 驱动，跨进程联调使用共享的消息代理和相同的 `message_queue.prefix`。

启动消费者后，向逻辑主题 `hello.greeted.v1` 发布 JSON 消息，例如 `{"served_by":"example-user"}`。消费者记录 `hello event consumed` 和 `served_by`。内存收发与事件处理可单独验证。

```sh
go test ./internal/infrastructure/pkg/mq -run TestEnabledQueueRoundTrip
go test ./internal/infrastructure/event -run TestConsumeHelloJSON
```

### 健康监听

追加组件后，`server.health.enabled` 默认为 `false`。启动服务时设置 `SERVER_HEALTH_ENABLED=true` 即可开启 TCP 健康监听，默认端口为 5000。若在同一台机器上为两个实例都开启监听，给第二个实例设置 `SERVER_HEALTH_PORT=5001`。用 netcat 连接端口会收到 `running`。

```sh
nc 127.0.0.1 5000
```

## 目录与调用流程

| 路径 | 职责 |
| --- | --- |
| `main.go`、`cmd/app/` | 解析配置路径，启动服务，处理退出信号并释放资源 |
| `internal/interfaces/` | `grpc/` 在服务注册表绑定 Protobuf 处理器。 |
| `internal/application/hello/` | `dto/command/` 和 `dto/response/` 定义用例输入输出，`service/` 编排 SayHello |
| `internal/domain/hello/` | `valueobject/` 校验姓名，`service/` 通过仓储接口读取模板，`model/` 生成问候语 |
| `internal/infrastructure/` | `config/` 加载配置，`persistence/repository/hello/` 实现仓储，`server/` 管理监听器 |
| `internal/di/` | `wire.go` 定义注入入口，`modules/hello.go` 声明 Hello 的构造函数，`module.go` 汇总业务模块 |
| `api/` | 独立的 Go 契约模块，维护协议和生成的客户端、服务端绑定 |
| `scripts/hooks/`、`var/` | Git 钩子，以及本地日志、数据和临时文件目录 |

以 `SayHello` 为例，应用服务把原始姓名和当前字符数上限交给领域服务。领域服务去除首尾空白，校验非空、UTF-8 和长度，再通过 `HelloRepository.Greeting` 获取模板，将 `{name}` 替换为通过校验的姓名。默认上限为 64 个 Unicode 字符，可通过 `hello.max_name_runes` 或 `HELLO_MAX_NAME_RUNES` 调整。

`app.domain`（`APP_DOMAIN`）供业务读取服务的对外 URL。监听地址在 `server` 中配置。

扩展业务时，可先用 `goairix module add catalog --dry-run` 预览新模块，再执行 `goairix module add catalog`。实现用例后，将生成的 provider set 加入 `internal/di/module.go`，在对应入口注册处理器，运行 `make wire` 刷新装配代码。追加基础设施组件可用 `goairix add <组件> --dry-run` 预览改动。将记录组件、模板版本和摘要的 `.goairix.yaml` 随项目提交。

## 服务注册与调用

- **gRPC 发布** 随 `server.grpc.enabled` 开启，在 `etcd.grpc.addr` 注册逻辑名 `<app.name>.HelloService`，默认是 `example-user.HelloService`。`GRPC_ETCD_ENABLED=false` 可关闭发布，客户端仍可通过固定地址访问。

## 配置中心

默认 `config_center.type: static` 使用本地文件。要接入 etcd，将 `CONFIG_CENTER_TYPE` 设为 `etcd`，填写 `CONFIG_CENTER_ETCD_ENDPOINTS` 和 `CONFIG_CENTER_ETCD_KEY`（默认 `/example-user/config`）。该键存放 YAML，可只覆盖需要远程管理的字段。进程环境变量和 `.env` 中的绑定值优先。

远程更新通过校验后，`hello.max_name_runes` 对后续问候立即生效。监听端口、连接池等启动配置变更会在日志中列出，需重启应用。

## 日志与可观测性

Zap 将 JSON 日志写入 `var/logs/`，当前日志可通过 `var/logs/<app.name>.log` 读取。日志按日轮转，保留 30 天。`APP_DEBUG=true` 时同时向标准输出写日志并启用 Debug 级别。

`monitor.enabled` 控制 OpenTelemetry 监控的启用。链路上下文始终随请求传递。追踪、指标和日志分别在 `monitor.tracer`、`monitor.metrics` 和 `monitor.log` 下配置，三个 OTLP 导出器默认关闭。要将追踪发送到本机 Collector 的 HTTP 接收器，在 `.env` 中设置以下值并重启。

```dotenv
MONITOR_TRACER_OTLP_ENABLED=true
MONITOR_TRACER_OTLP_PROTOCOL=http/protobuf
MONITOR_TRACER_OTLP_ENDPOINT=http://127.0.0.1:4318
```

使用 Collector 的 gRPC 接收器时，将协议改为 `grpc`，端点改为对应的 URL（本机常用 `http://127.0.0.1:4317`）。`MONITOR_SERVICE_NAME` 和 `MONITOR_SERVICE_VERSION` 标识上报来源。`MONITOR_LOG_OTLP_ENABLED=true` 时业务日志也会上报。

## 开发与验证

首次使用 Make 开发流程时，将 Go 安装工具的目录加入 `PATH`，在项目根目录执行以下命令。

```sh
bindir="$(go env GOBIN)"
gopath="$(go env GOPATH)"
export PATH="${bindir:-${gopath%%:*}/bin}:$PATH"
make init
```

`make init` 安装开发工具、下载依赖、安装 Git 钩子，并在缺少 `.env` 时复制示例配置。Wire 用于依赖注入，Fresh 根据 `dev-run.conf` 监听源文件变更并重新构建服务。修改协议后执行 `make proto-lint proto-gen test`，检查协议、更新 Go 绑定并验证服务。

`goairix new` 已为创建项目的工作副本安装 Git 钩子，其他工作副本可用 `make install-hooks` 单独安装。`pre-commit` 格式化暂存的 Go 文件，并运行 vet、shadow 检查和 lint。`commit-msg` 检查提交信息，例如 `feat(hello): 支持自定义问候模板`。

```sh
make run         # 重新生成 Wire 装配代码并启动 Fresh
make wire        # 修改构造函数或 provider set 后重新生成依赖注入代码
make wire-show   # 查看依赖装配关系
make lint        # 运行 golangci-lint
make test        # 运行服务及 api 模块的测试
GOWORK=off go test -race ./...
(cd api && GOWORK=off go test -race ./...)
```

## 部署

在项目根目录构建二进制，将它与 `configs/config.yaml` 一起部署。从部署目录启动，并给运行用户授予 `var/logs/` 的写权限。

```sh
mkdir -p bin
GOWORK=off go build -o bin/example-user .
APP_ENV=prod APP_DEBUG=false ./bin/example-user -config configs/config.yaml
```

服务收到 SIGTERM 或 SIGINT 时先撤销注册，再关闭监听并释放已打开的资源。进程管理器或容器编排平台可为这一过程预留 45 秒的退出时间。
