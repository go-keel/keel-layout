//go:build integration || e2e

// Shared file: carried verbatim; never localized outside its source repository.
// Checked by scripts/check-cross-repo-sync.sh; see docs/upgrading-protocol.md.

// Package mysql connects internal/testdb to a MySQL test server. It is listed in internal/testdb/dialects.go; a
// repository not on MySQL deletes this directory and that line.
package mysql

import (
	"fmt"
	"time"

	gosql "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Env names the variable that points at the MySQL test server.
const Env = "TEST_MYSQL_DSN"

// Open takes the value of Env and a database name, and returns the dialector for the server with no database selected,
// the dialector for that database (multi-statement, so a schema script runs in one Exec), and the DSN a service
// connects to it with (with the UTC parameters configs/config.yaml requires).
func Open(dsn, name string) (server, fresh gorm.Dialector, serviceDSN string, err error) {
	cfg, err := gosql.ParseDSN(dsn)
	if err != nil {
		return nil, nil, "", fmt.Errorf("%s: %w", Env, err)
	}
	cfg.ParseTime = true
	cfg.DBName = name
	svc := cfg.Clone()
	svc.Loc = time.UTC
	svc.Params = map[string]string{"charset": "utf8mb4", "time_zone": "'+00:00'"}
	cfg.MultiStatements = true
	fresh = gormmysql.Open(cfg.FormatDSN())
	cfg.DBName = ""
	return gormmysql.Open(cfg.FormatDSN()), fresh, svc.FormatDSN(), nil
}
