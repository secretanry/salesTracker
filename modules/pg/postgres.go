package pg

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/wb-go/wbf/dbpg"

	"base/modules/config"
	"base/modules/health"
)

var (
	globalPostgres *Postgres
	_ health.HealthChecker = (*Postgres)(nil)
)

type Postgres struct {
	WBF *dbpg.DB
}

func (p *Postgres) Init(_ chan error) error {
	cfg := config.GetConfig()

	masterDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=UTC",
		cfg.DbHost, cfg.DbUser, cfg.DbPass, cfg.DbName, cfg.DbPort, cfg.DbSSLMode)

	slaveDSNs := p.buildSlaveDSNs(cfg)

	opts := &dbpg.Options{
		MaxOpenConns: cfg.DbMaxConns,
		MaxIdleConns: cfg.DbMaxIdleConns,
	}

	wbfDB, err := dbpg.New(masterDSN, slaveDSNs, opts)
	if err != nil {
		return fmt.Errorf("failed to initialize WBF PostgreSQL: %v", err)
	}
	p.WBF = wbfDB

	if err := p.applyMigrations(); err != nil {
		return fmt.Errorf("failed to apply database migrations: %v", err)
	}

	globalPostgres = p

	return nil
}

func (p *Postgres) buildSlaveDSNs(cfg *config.Config) []string {
	if len(cfg.DbSlaveHosts) == 0 {
		masterDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=UTC",
			cfg.DbHost, cfg.DbUser, cfg.DbPass, cfg.DbName, cfg.DbPort, cfg.DbSSLMode)
		return []string{masterDSN}
	}

	slaveDSNs := make([]string, 0, len(cfg.DbSlaveHosts))
	for i, host := range cfg.DbSlaveHosts {
		user := cfg.DbUser
		pass := cfg.DbPass
		name := cfg.DbName
		port := cfg.DbPort
		sslMode := cfg.DbSSLMode

		if i < len(cfg.DbSlaveUsers) && cfg.DbSlaveUsers[i] != "" {
			user = cfg.DbSlaveUsers[i]
		}
		if i < len(cfg.DbSlavePasses) && cfg.DbSlavePasses[i] != "" {
			pass = cfg.DbSlavePasses[i]
		}
		if i < len(cfg.DbSlaveNames) && cfg.DbSlaveNames[i] != "" {
			name = cfg.DbSlaveNames[i]
		}
		if i < len(cfg.DbSlavePorts) && cfg.DbSlavePorts[i] != 0 {
			port = cfg.DbSlavePorts[i]
		}

		slaveDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=UTC",
			host, user, pass, name, port, sslMode)
		slaveDSNs = append(slaveDSNs, slaveDSN)
	}

	return slaveDSNs
}

func (p *Postgres) SuccessfulMessage() string {
	return "Postgres successfully initialized"
}

func (p *Postgres) Shutdown(_ context.Context) error {
	if p.WBF != nil {
		if p.WBF.Master != nil {
			if err := p.WBF.Master.Close(); err != nil {
				return fmt.Errorf("failed to close WBF master connection: %v", err)
			}
		}
		for i, slave := range p.WBF.Slaves {
			if slave != nil {
				if err := slave.Close(); err != nil {
					return fmt.Errorf("failed to close WBF slave connection %d: %v", i, err)
				}
			}
		}
	}

	return nil
}

func (p *Postgres) GetWBF() *dbpg.DB {
	return p.WBF
}

func GetWBF() *dbpg.DB {
	if globalPostgres == nil {
		return nil
	}
	return globalPostgres.WBF
}

func (p *Postgres) HealthCheck(ctx context.Context) error {
	if p.WBF == nil {
		return fmt.Errorf("database not initialized")
	}

	_, err := p.WBF.Master.ExecContext(ctx, "SELECT 1")
	if err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}

func (p *Postgres) applyMigrations() error {
	schemaPaths := []string{
		"database/schema.sql",
		"./database/schema.sql",
		"../database/schema.sql",
		"../../database/schema.sql",
	}

	var schemaPath string
	for _, path := range schemaPaths {
		if _, err := os.Stat(path); err == nil {
			schemaPath = path
			break
		}
	}

	if schemaPath == "" {
		return fmt.Errorf("schema file not found in any of the expected locations: %v", schemaPaths)
	}

	schemaContent, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema file %s: %w", schemaPath, err)
	}

	ctx := context.Background()
	_, err = p.WBF.Master.ExecContext(ctx, string(schemaContent))
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			fmt.Printf("Warning: Some database objects already exist (this is usually safe): %v\n", err)
			return nil
		}
		return fmt.Errorf("failed to apply schema: %w", err)
	}

	return nil
}
