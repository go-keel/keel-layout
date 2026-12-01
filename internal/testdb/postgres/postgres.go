//go:build integration || e2e

// Shared file: carried verbatim; never localized outside its source repository.
// Checked by scripts/check-cross-repo-sync.sh; see docs/upgrading-protocol.md.

// Package postgres connects internal/testdb to a PostgreSQL test server. It is listed in internal/testdb/dialects.go;
// a repository not on PostgreSQL deletes this directory and that line.
package postgres

import (
	"fmt"
	"net/url"

	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Env names the variable that points at the PostgreSQL test server.
const Env = "TEST_POSTGRES_DSN"

// Open takes the value of Env (a postgres:// URL) and a database name, and returns the dialector for the server's
// default database, the dialector for that database, and the DSN a service connects to it with.
func Open(dsn, name string) (server, fresh gorm.Dialector, serviceDSN string, err error) {
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "postgres" {
		return nil, nil, "", fmt.Errorf("%s must be a postgres:// URL (%v)", Env, err)
	}
	server = gormpg.Open(u.String())
	u.Path = "/" + name
	return server, gormpg.Open(u.String()), u.String(), nil
}
