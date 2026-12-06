package provider

import (
	"context"
	"log/slog"

	"go.uber.org/zap"

	"github.com/goairix/example-user/internal/infrastructure/config"
	"github.com/goairix/example-user/internal/infrastructure/pkg/logger"
)

// ProvideConfig loads the project's configuration and records its source.
func ProvideConfig(path ...string) (*config.LoadResult, error) {
	p := "configs/config.yaml"
	if len(path) > 0 {
		p = path[0]
	}
	result, err := config.Load(p)
	if err != nil {
		return nil, err
	}
	if result.Source != "local" {
		slog.Info("配置已从配置中心加载", "source", result.Source, "path", result.SourcePath)
	}
	return result, nil
}

func ProvideLogger(ctx context.Context, cfg *config.Config) (*zap.Logger, func() error, error) {
	closeLog, err := logger.InitLogger(cfg)
	if err != nil {
		return nil, nil, err
	}
	logger.Info(ctx, "应用初始化中...")
	return logger.ZapLogger(), closeLog, nil
}
