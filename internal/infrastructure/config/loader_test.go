package config

import (
	"testing"

	"github.com/spf13/viper"
)

func TestServiceEnvironmentAndNameLimit(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("HELLO_MAX_NAME_RUNES", "4")
	v := viper.New()
	cfg, err := decodeConfig(v)
	if err != nil || cfg.App.Environment != "staging" || cfg.Hello.MaxNameRunes != 4 {
		t.Fatalf("incorrect config: %+v, %v", cfg, err)
	}
	t.Setenv("HELLO_MAX_NAME_RUNES", "0")
	if _, err = decodeConfig(v); err == nil {
		t.Fatal("accepted an invalid hot-update limit")
	}
}
