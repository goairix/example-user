package config

import "github.com/spf13/viper"

// Server 服务配置
type Server struct {
	GRPC   GRPCConfig   `mapstructure:"grpc"`
	Event  EventConfig  `mapstructure:"event"`
	Health HealthConfig `mapstructure:"health"`
}

// Listener is the shared bind address of a generated network entry.
type Listener struct {
	Enabled bool   `mapstructure:"enabled"`
	Host    string `mapstructure:"host"`
	Port    int    `mapstructure:"port"`
}

type GRPCConfig = Listener

// EventConfig 事件消费者服务配置
type EventConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Driver  string `mapstructure:"driver"`
}

type HealthConfig struct {
	Enabled bool `mapstructure:"enabled"`
	Port    int  `mapstructure:"port"`
}

func serverBindEnv(v *viper.Viper) {
	_ = v.BindEnv("grpc.enabled", "SERVER_GRPC_ENABLED")
	_ = v.BindEnv("event.enabled", "SERVER_EVENT_ENABLED")
	_ = v.BindEnv("health.enabled", "SERVER_HEALTH_ENABLED")
	_ = v.BindEnv("grpc.port", "SERVER_GRPC_PORT")
	_ = v.BindEnv("health.port", "SERVER_HEALTH_PORT")
}
