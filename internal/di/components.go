package di

import (
	"errors"
	"fmt"

	"github.com/goairix/example-user/internal/infrastructure/config"
)

// requirements captures the resources selected by the startup configuration.
type requirements struct {
	queue bool
}

func resolveComponents(cfg *config.Config) (requirements, error) {
	var req requirements
	var conflicts []error
	req.queue = cfg.MessageQueue.Enabled
	if driver := cfg.Server.Event.Driver; cfg.Server.Event.Enabled && driver != "" && driver != "mq" {
		conflicts = append(conflicts, fmt.Errorf("unsupported server.event.driver %q", driver))
	}
	if cfg.Server.Event.Enabled && !req.queue {
		conflicts = append(conflicts, errors.New("event.hello requires message_queue.enabled"))
	}
	if req.queue && cfg.MessageQueue.Driver == "redis" {
		conflicts = append(conflicts, errors.New("message_queue.driver=redis requires the redis component"))
	}
	return req, errors.Join(conflicts...)
}

// requiredComponents validates before Wire opens resources.
func requiredComponents(cfg *config.Config) requirements {
	req, err := resolveComponents(cfg)
	if err != nil {
		panic(err)
	}
	return req
}
