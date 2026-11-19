package lib

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/pelletier/go-toml/v2"
)

type OdooConfig struct {
	Path string `toml:"path"`
}

type Config struct {
	Odoo         OdooConfig        `toml:"odoo"`
	Repositories map[string]string `toml:"repositories"`
}

func getDefaultConfig() Config {
	return Config{
		Odoo: OdooConfig{
			Path: ".",
		},
		Repositories: map[string]string{
			".workspace": ".workspace",
			"odoo":       "odoo",
			"enterprise": "enterprise",
			"upgrade":    "upgrade",
		},
	}
}

var (
	userConfig     *Config
	userConfigOnce sync.Once
)

func GetConfig() *Config {
	userConfigOnce.Do(func() {
		cfg := getDefaultConfig()

		userHome, err := os.UserHomeDir()
		if err != nil {
			panic("Failed to get user home directory: " + err.Error())
		}
		configPath := filepath.Join(userHome, ".odvrc")
		data, err := os.ReadFile(configPath)
		if err == nil {
			toml.Unmarshal(data, &cfg)
		}

		cfg.Odoo.Path = os.ExpandEnv(cfg.Odoo.Path)

		userConfig = &cfg
	})
	return userConfig
}
