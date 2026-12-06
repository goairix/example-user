package config

import (
	"fmt"
	"strconv"
	"strings"

	configclient "github.com/goairix/config"
	etcdsource "github.com/goairix/config/source/etcd"
	"github.com/spf13/viper"
)

type LoadResult = configclient.Result[Config]

// Load publishes the initial snapshot and returns the handle used for hot updates.
func Load(path string) (*LoadResult, error) {
	result, err := configclient.Load(path, decodeConfig)
	if err != nil {
		return nil, err
	}
	Publish(result.Config)
	return result, nil
}

// decodeConfig 在合并本地和配置中心后应用环境变量。
func decodeConfig(v *viper.Viper) (*Config, error) {
	var appConfig AppConfig
	app := section(v, "app")
	appBindEnv(app)
	if err := app.Unmarshal(&appConfig); err != nil {
		return nil, err
	}

	var serverConfig Server
	server := section(v, "server")
	serverBindEnv(server)
	if err := server.Unmarshal(&serverConfig); err != nil {
		return nil, err
	}

	var messageQueueConfig MessageQueue
	messageQueue := section(v, "message_queue")
	messageQueueBindEnv(messageQueue)
	if err := messageQueue.Unmarshal(&messageQueueConfig); err != nil {
		return nil, err
	}

	var etcdConfig Etcd
	etcd := section(v, "etcd")
	etcdBindEnv(etcd)
	if err := etcd.Unmarshal(&etcdConfig); err != nil {
		return nil, err
	}

	var monitorConfig Monitor
	monitor := section(v, "monitor")
	monitorBindEnv(monitor)
	if err := monitor.Unmarshal(&monitorConfig); err != nil {
		return nil, err
	}

	configCenter, err := decodeConfigCenter(v)
	if err != nil {
		return nil, err
	}
	hello := section(v, "hello")
	hello.SetDefault("max_name_runes", 64)
	limit, err := strconv.Atoi(fmt.Sprint(hello.Get("max_name_runes")))
	if err != nil || limit < 1 {
		return nil, fmt.Errorf("hello.max_name_runes must be a positive integer")
	}
	cfg := &Config{
		Hello:        HelloConfig{MaxNameRunes: limit},
		ConfigCenter: configCenter,
		App:          appConfig,
		Server:       serverConfig,

		MessageQueue: messageQueueConfig,
		Etcd:         etcdConfig,

		Monitor: monitorConfig,
	}

	return cfg, nil
}

func section(v *viper.Viper, name string) *viper.Viper {
	sub := v.Sub(name)
	if sub == nil {
		sub = viper.New()
	}
	sub.SetEnvPrefix(name)
	sub.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	sub.AutomaticEnv()
	sub.AllowEmptyEnv(true)
	return sub
}

func decodeConfigCenter(v *viper.Viper) (*ConfigCenterConfig, error) {
	center, err := configclient.DecodeCenter(v)
	if err != nil {
		return nil, err
	}
	settings, err := etcdsource.Decode(v.Sub("config_center.etcd"))
	if err != nil {
		return nil, err
	}
	if center == nil && settings == nil {
		return nil, nil
	}
	cfg := &ConfigCenterConfig{Etcd: settings}
	if center != nil {
		cfg.Type = center.Type
	}
	return cfg, nil
}
