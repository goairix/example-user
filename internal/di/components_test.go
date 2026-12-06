package di

import (
	"testing"

	"github.com/goairix/example-user/internal/infrastructure/config"
)

func TestStandaloneComponentSwitches(t *testing.T) {
	cfg := &config.Config{}
	cfg.MessageQueue.Enabled = true
	req, err := resolveComponents(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !req.queue {
		t.Fatal("message queue disabled for standalone worker")
	}
}
