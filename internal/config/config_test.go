package config

import "testing"

func testConfig() Config {
	var cfg Config
	cfg.App.Environment = "production"
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = "/var/lib/nodra/nodra.db"
	cfg.Database.MaxOpenConnections = 1
	cfg.Database.MaxIdleConnections = 1
	cfg.Storage.Driver = "local"
	cfg.Storage.Path = "/var/lib/nodra/artifacts"
	return cfg
}

func TestValidateProductionDatabaseSafety(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{
			name: "reject automatic schema migration",
			mutate: func(c *Config) { c.Database.AutoMigrate = true },
			wantErr: true,
		},
		{
			name: "allow persistent SQLite without auto migration",
			mutate: func(c *Config) {},
		},
		{
			name: "reject in-memory SQLite",
			mutate: func(c *Config) { c.Database.DSN = ":memory:" },
			wantErr: true,
		},
		{
			name: "reject PostgreSQL without verified TLS",
			mutate: func(c *Config) {
				c.Database.Driver = "postgres"
				c.Database.DSN = "postgres://nodra:secret@db.example.com/nodra?sslmode=require"
			},
			wantErr: true,
		},
		{
			name: "allow PostgreSQL with hostname verification",
			mutate: func(c *Config) {
				c.Database.Driver = "postgres"
				c.Database.DSN = "postgres://nodra:secret@db.example.com/nodra?sslmode=verify-full"
			},
		},
		{
			name: "allow PostgreSQL Unix socket",
			mutate: func(c *Config) {
				c.Database.Driver = "postgres"
				c.Database.DSN = "host=/var/run/postgresql dbname=nodra user=nodra"
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			tt.mutate(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateDevelopmentKeepsAutoMigrationAvailable(t *testing.T) {
	cfg := testConfig()
	cfg.App.Environment = "development"
	cfg.Database.AutoMigrate = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("development configuration should allow auto migration: %v", err)
	}
}
