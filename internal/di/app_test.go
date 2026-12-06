package di

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/goairix/example-user/internal/application/hello/dto/command"
	"github.com/goairix/example-user/internal/infrastructure/config"
)

func TestHelloWithoutBusinessListeners(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := &config.Config{}
	cfg.App.Name = "disabled"
	disabled := false
	cfg.Monitor.Enabled = &disabled
	cfg.Server.Health.Enabled = true
	cfg.Hello.MaxNameRunes = 20
	owner := &lifetime{}
	app, err := owner.build(t.Context(), func() (*App, error) {
		return initApp(t.Context(), cfg, owner)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := app.CloseResources(context.Background()); closeErr != nil {
			t.Error(closeErr)
		}
	})
	greeting, err := app.Hello.SayHello(t.Context(), &command.SayHelloCommand{Name: "Ada"})
	if err != nil || greeting.Greeting != "Hello, Ada!" {
		t.Fatalf("standalone greeting %v, %v", greeting, err)
	}
	wantListeners := 0
	wantListeners = 1
	if app.HealthServer == nil {
		t.Fatal("health listener is missing")
	}
	if got := len(app.Servers()); got != wantListeners {
		t.Fatalf("registered %d listeners, want %d", got, wantListeners)
	}
}

func TestStartupRollbackPreservesCauseAndReleasesInReverse(t *testing.T) {
	startErr := errors.New("startup failure")
	closeErr := errors.New("close failure")
	var order []int
	owner := &lifetime{}
	_, err := owner.build(t.Context(), func() (*App, error) {
		owner.own(func() error { order = append(order, 1); return nil })
		owner.own(func() error { order = append(order, 2); return closeErr })
		return nil, startErr
	})
	if !errors.Is(err, startErr) || !errors.Is(err, closeErr) {
		t.Fatalf("startup returned %v, want both mount and close failure", err)
	}
	if !slices.Equal(order, []int{2, 1}) {
		t.Fatalf("cleanup order %v, want [2 1]", order)
	}
}

// The Redis MQ driver needs its own broker connection. Reject unavailable Redis
// during assembly validation, before opening other configured resources.
func TestRedisBrokerRequiresRedis(t *testing.T) {
	cfg := &config.Config{}
	cfg.MessageQueue.Enabled, cfg.MessageQueue.Driver = true, "redis"
	_, err := resolveComponents(cfg)
	if err == nil || !strings.Contains(err.Error(), "message_queue.driver=redis") {
		t.Fatalf("expected an entry dependency error for the Redis broker, got %v", err)
	}
}
