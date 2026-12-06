# example-user

模块 `github.com/goairix/example-user`。初始业务为 Hello，领域规则、应用用例、协议入口和基础设施分别在 `internal/` 对应的层中。

```sh
make install-hooks
make test
make run
```

客户端导入、本地联调及 `api/vX.Y.Z` 标签发布方式见 [gRPC 契约说明](api/README.md)。

组件选择与模板摘要保存在 `.goairix.yaml`。在项目根目录执行 `goairix add <组件> --dry-run` 查看追加内容。运行配置在 `configs/config.yaml`，启用外部服务前请配置相应地址与凭据。
