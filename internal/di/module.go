package di

import (
	"github.com/google/wire"

	"github.com/goairix/example-user/internal/di/modules"
)

// ModulesSet 汇总各业务模块的 Wire provider set。
var ModulesSet = wire.NewSet(
	modules.HelloModuleSet,
)
