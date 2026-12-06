package di

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	application "github.com/goairix/example-user/internal/application/hello/service"
	"github.com/goairix/example-user/internal/di/provider"
	shared "github.com/goairix/example-user/internal/domain/shared/port"
	"github.com/goairix/example-user/internal/infrastructure/config"
	"github.com/goairix/example-user/internal/infrastructure/event"
	"github.com/goairix/example-user/internal/infrastructure/pkg/mq"
	"github.com/goairix/example-user/internal/infrastructure/pkg/telemetry"
	"github.com/goairix/example-user/internal/infrastructure/server"
	eventServer "github.com/goairix/example-user/internal/infrastructure/server/event"
	"github.com/goairix/example-user/internal/infrastructure/server/grpc"
	"github.com/goairix/example-user/internal/infrastructure/server/health"
)

// App owns the startup snapshot, selected resource handles and enabled listeners.
type App struct {
	Config         *config.Config
	Logger         *zap.Logger
	Hello          application.HelloApplicationService
	Monitor        *telemetry.Monitor
	MessageQueue   *mq.Client
	EventPublisher shared.EventPublisher
	EventServer    *eventServer.Server
	EventConsumer  *event.ConsumerService
	GRPCServer     *grpc.Server
	HealthServer   *health.Server

	*lifetime
}

// lifetime owns resources from the first acquisition, including during a failed Wire build.
type lifetime struct {
	monitor      *telemetry.Monitor
	limit        atomic.Int64
	configResult *config.LoadResult // 持有配置源，启动回滚或应用关闭时释放。
	closers      []func(context.Context) error
	closeOnce    sync.Once
	closeErr     error
}

// InitApp 加载启动配置，由 Wire 装配业务模块并创建已启用的服务。
func InitApp(ctx context.Context, path ...string) (*App, error) {
	owner := &lifetime{}
	return owner.build(ctx, func() (*App, error) {
		var err error
		owner.configResult, err = provider.ProvideConfig(path...)
		if err != nil {
			return nil, err
		}
		cfg := owner.configResult.Config
		return initApp(ctx, cfg, owner)
	})
}

// build transfers acquired resources to App on success and unwinds partial startup on error or panic.
func (owner *lifetime) build(ctx context.Context, build func() (*App, error)) (result *App, err error) {
	// A constructor may panic. Roll back immediately while preserving that panic for the caller.
	defer func() {
		if result != nil {
			return
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		closeErr := owner.closeOwned(cleanup)
		if owner.monitor != nil {
			closeErr = errors.Join(closeErr, owner.monitor.Shutdown(cleanup))
		}
		closeErr = errors.Join(closeErr, owner.closeConfig())
		if closeErr != nil {
			slog.Error("application startup cleanup", "error", closeErr)
			err = errors.Join(err, closeErr)
		}
	}()
	return build()
}

// NewApp owns the shared resources and enabled listeners constructed by Wire.
func NewApp(
	ctx context.Context,
	cfg *config.Config,
	owner *lifetime,
	log *zap.Logger,
	hello application.HelloApplicationService,
	queue *mq.Client,
	publisher shared.EventPublisher,
	consumer *event.ConsumerService,
	events *eventServer.Server,
	grpcServer *grpc.Server,
	healthServer *health.Server,
) (*App, error) {
	return &App{
		Config:         cfg,
		Logger:         log,
		lifetime:       owner,
		Hello:          hello,
		Monitor:        owner.monitor,
		MessageQueue:   queue,
		EventPublisher: publisher,
		EventConsumer:  consumer,
		EventServer:    events,
		GRPCServer:     grpcServer,
		HealthServer:   healthServer,
	}, nil
}

func (app *App) Servers() []server.Server {
	var result []server.Server
	if app.EventServer != nil {
		result = append(result, app.EventServer)
	}
	if app.GRPCServer != nil {
		result = append(result, app.GRPCServer)
	}
	if app.HealthServer != nil {
		result = append(result, app.HealthServer)
	}

	return result
}

func (app *App) StartConfigWatcher(ctx context.Context) error {
	if app.lifetime != nil && app.configResult != nil {
		return app.configResult.Watch(ctx, app.update)
	}
	return nil
}

func (app *App) update(next *config.Config) {
	config.Publish(next)
	app.limit.Store(int64(next.Hello.MaxNameRunes))
	var keys []string
	changedKeys(reflect.ValueOf(*app.Config), reflect.ValueOf(*next), "", &keys)
	if len(keys) > 0 {
		app.Logger.Info("configuration changes require restart", zap.Strings("fields", keys))
	}
}

func changedKeys(old, next reflect.Value, prefix string, keys *[]string) {
	for i := 0; i < old.NumField(); i++ {
		field := old.Type().Field(i)
		key := field.Tag.Get("mapstructure")
		if key == "" {
			key = strings.ToLower(field.Name)
		}
		path := prefix + key
		if path == "hello" || reflect.DeepEqual(old.Field(i).Interface(), next.Field(i).Interface()) {
			continue
		}
		if field.Type.Kind() == reflect.Struct {
			changedKeys(old.Field(i), next.Field(i), path+".", keys)
		} else {
			*keys = append(*keys, path)
		}
	}
}

func (owner *lifetime) own(closeResource func() error) {
	owner.closers = append(owner.closers, func(context.Context) error { return closeResource() })
}

// CloseResources stops configuration updates and releases each acquired resource once, in reverse order.
func (app *App) CloseResources(ctx context.Context) error {
	return errors.Join(app.closeConfig(), app.closeOwned(ctx))
}

func (owner *lifetime) closeConfig() error {
	if owner == nil || owner.configResult == nil {
		return nil
	}
	return owner.configResult.Close()
}

func (owner *lifetime) closeOwned(ctx context.Context) error {
	if owner == nil {
		return nil
	}
	owner.closeOnce.Do(func() {
		for _, closeResource := range slices.Backward(owner.closers) {
			owner.closeErr = errors.Join(owner.closeErr, closeResource(ctx))
		}
	})
	return owner.closeErr
}

func (app *App) ShutdownMonitor(ctx context.Context) error {
	if app.Monitor != nil {
		return app.Monitor.Shutdown(ctx)
	}
	return nil
}
