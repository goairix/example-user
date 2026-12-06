package di

import (
	"testing"

	"github.com/stretchr/testify/require"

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

func TestEventListenerDriver(t *testing.T) {
	cfg := &config.Config{}
	cfg.MessageQueue.Enabled = true
	for _, tc := range []struct {
		driver  string
		enabled bool
		wantErr bool
	}{
		{"", true, false},
		{"mq", true, false},
		{"other", true, true},
		{"other", false, false},
	} {
		cfg.Server.Event.Driver = tc.driver
		cfg.Server.Event.Enabled = tc.enabled
		_, err := resolveComponents(cfg)
		if tc.wantErr {
			require.ErrorContains(t, err, "unsupported server.event.driver")
		} else {
			require.NoError(t, err)
		}
	}
}
