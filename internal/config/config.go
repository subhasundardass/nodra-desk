package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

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
		Driver                 string        `mapstructure:"driver"`
		DSN                    string        `mapstructure:"dsn"`
		MaxOpenConnections     int           `mapstructure:"max_open_connections"`
		MaxIdleConnections     int           `mapstructure:"max_idle_connections"`
		MaxConnectionLifetime time.Duration `mapstructure:"max_connection_lifetime"`
		MaxConnectionIdleTime time.Duration `mapstructure:"max_connection_idle_time"`
		AutoMigrate            bool          `mapstructure:"auto_migrate"`
	}
	Storage struct {
		Driver      string `mapstructure:"driver"`
		Path        string `mapstructure:"path"`
		FilesPath   string `mapstructure:"files_path"`
		S3Endpoint  string `mapstructure:"s3_endpoint"`
		S3Bucket    string `mapstructure:"s3_bucket"`
		S3Region    string `mapstructure:"s3_region"`
		S3AccessKey string `mapstructure:"s3_access_key"`
		S3SecretKey string `mapstructure:"s3_secret_key"`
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
	v.SetDefault("database.auto_migrate", true)
	v.SetDefault("storage.driver", "local")
	v.SetDefault("storage.path", "./data/artifacts")
	v.SetDefault("storage.files_path", "./data/files")
	v.SetEnvPrefix("NODRA_DESK")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	for _, key := range []string{"storage.s3_endpoint", "storage.s3_bucket", "storage.s3_region", "storage.s3_access_key", "storage.s3_secret_key"} {
		if err := v.BindEnv(key); err != nil {
			return Config{}, fmt.Errorf("bind %s: %w", key, err)
		}
	}
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !os.IsNotExist(err) {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}

	// Keep SQLite conservative. PostgreSQL can serve concurrent requests and jobs,
	// so it gets a larger pool unless the operator explicitly configures one.
	switch strings.ToLower(strings.TrimSpace(v.GetString("database.driver"))) {
	case "postgres":
		v.SetDefault("database.max_open_connections", 15)
		v.SetDefault("database.max_idle_connections", 5)
		v.SetDefault("database.max_connection_lifetime", "30m")
		v.SetDefault("database.max_connection_idle_time", "5m")
	default:
		v.SetDefault("database.max_open_connections", 1)
		v.SetDefault("database.max_idle_connections", 1)
		v.SetDefault("database.max_connection_lifetime", "0s")
		v.SetDefault("database.max_connection_idle_time", "0s")
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	cfg.Database.MaxConnectionLifetime = v.GetDuration("database.max_connection_lifetime")
	cfg.Database.MaxConnectionIdleTime = v.GetDuration("database.max_connection_idle_time")
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	if cfg.Database.Driver == "sqlite" && cfg.Database.DSN != ":memory:" && !filepath.IsAbs(cfg.Database.DSN) && !strings.HasPrefix(cfg.Database.DSN, "file:") {
		if err := os.MkdirAll(filepath.Dir(cfg.Database.DSN), 0o700); err != nil {
			return Config{}, fmt.Errorf("create database directory: %w", err)
		}
	}
	if cfg.Storage.Driver == "local" {
		if err := os.MkdirAll(cfg.Storage.Path, 0o700); err != nil {
			return Config{}, fmt.Errorf("create storage directory: %w", err)
		}
		if err := os.MkdirAll(cfg.Storage.FilesPath, 0o700); err != nil {
			return Config{}, fmt.Errorf("create uploaded-file storage directory: %w", err)
		}
		if strings.EqualFold(strings.TrimSpace(cfg.App.Environment), "production") {
			if err := secureDirectory(cfg.Storage.Path, "artifact storage"); err != nil {
				return Config{}, err
			}
			if err := secureDirectory(cfg.Storage.FilesPath, "uploaded-file storage"); err != nil {
				return Config{}, err
			}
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
	if c.Database.MaxConnectionLifetime < 0 || c.Database.MaxConnectionIdleTime < 0 {
		return errors.New("database connection lifetime settings cannot be negative")
	}
	if c.Storage.Driver != "local" && c.Storage.Driver != "s3" {
		return fmt.Errorf("unsupported storage driver %q", c.Storage.Driver)
	}
	if strings.EqualFold(strings.TrimSpace(c.App.Environment), "production") {
		if c.Database.AutoMigrate {
			return errors.New("database.auto_migrate must be false in production; apply reviewed migrations separately")
		}
		if c.Database.Driver == "sqlite" && (c.Database.DSN == ":memory:" || strings.Contains(strings.ToLower(c.Database.DSN), "mode=memory")) {
			return errors.New("production SQLite must use a persistent database file")
		}
		if c.Database.Driver == "postgres" {
			mode, network := postgresSSLMode(c.Database.DSN)
			if network && mode != "verify-full" {
				return errors.New("production PostgreSQL TCP connections must set sslmode=verify-full")
			}
		}
	}
	return nil
}

func secureDirectory(path, description string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("inspect %s directory: %w", description, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s path must be a real directory, not a symlink or file", description)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%s directory %q must not grant group or other permissions (run chmod 700)", description, path)
	}
	return nil
}

func postgresSSLMode(dsn string) (mode string, network bool) {
	if strings.Contains(dsn, "://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return "", true
		}
		return u.Query().Get("sslmode"), u.Hostname() != "" && !strings.HasPrefix(u.Hostname(), "/")
	}
	values := make(map[string]string)
	for _, part := range strings.Fields(dsn) {
		key, value, ok := strings.Cut(part, "=")
		if ok {
			values[strings.ToLower(key)] = strings.Trim(value, "'\"")
		}
	}
	host := values["host"]
	return values["sslmode"], host != "" && !strings.HasPrefix(host, "/")
}
