package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name        string
		Environment string
		DataDir     string
	}
	HTTP     struct{ Address string }
	Database struct {
		Driver             string `mapstructure:"driver"`
		DSN                string `mapstructure:"dsn"`
		MaxOpenConnections int    `mapstructure:"max_open_connections"`
		MaxIdleConnections int    `mapstructure:"max_idle_connections"`
		AutoMigrate        bool   `mapstructure:"auto_migrate"`
	}
	Storage struct {
		Driver string
		Path   string
	}
}

func Load(path string) (Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	v.SetDefault("app.name", "nodra-desk")
	v.SetDefault("app.environment", "development")
	v.SetDefault("app.data_dir", "./data")
	v.SetDefault("http.address", "127.0.0.1:8080")
	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "./data/nodra-desk.db")
	v.SetDefault("database.max_open_connections", 1)
	v.SetDefault("database.max_idle_connections", 1)
	v.SetDefault("database.auto_migrate", true)
	v.SetDefault("storage.driver", "local")
	v.SetDefault("storage.path", "./data/artifacts")
	v.SetEnvPrefix("NODRA_DESK")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !os.IsNotExist(err) {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	if cfg.Database.Driver == "sqlite" {
		if cfg.Database.DSN != ":memory:" && !filepath.IsAbs(cfg.Database.DSN) {
			if err := os.MkdirAll(filepath.Dir(cfg.Database.DSN), 0o700); err != nil {
				return Config{}, fmt.Errorf("create database directory: %w", err)
			}
		}
	}
	if cfg.Storage.Driver == "local" {
		if err := os.MkdirAll(cfg.Storage.Path, 0o700); err != nil {
			return Config{}, fmt.Errorf("create storage directory: %w", err)
		}
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Database.Driver != "sqlite" && c.Database.Driver != "postgres" {
		return fmt.Errorf("unsupported database driver %q", c.Database.Driver)
	}
	if c.Database.DSN == "" {
		return errors.New("database.dsn is required")
	}
	if c.Database.MaxOpenConnections < 1 || c.Database.MaxIdleConnections < 0 || c.Database.MaxIdleConnections > c.Database.MaxOpenConnections {
		return errors.New("invalid database connection pool limits")
	}
	if c.Storage.Driver != "local" {
		return fmt.Errorf("unsupported storage driver %q", c.Storage.Driver)
	}
	return nil
}
