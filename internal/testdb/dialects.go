//go:build integration || e2e

package testdb

import (
	"github.com/go-keel/keel-layout/internal/testdb/mysql"
	"github.com/go-keel/keel-layout/internal/testdb/postgres"
)

// dialects lists the database dialects this repository's tests can connect to, by the name of their
// migrations/<database>/<dialect>/ directory. This file is the repository's own (not a shared file): a repository on
// one database deletes the other line and its directory under internal/testdb/, so its go.mod no longer needs that
// driver.
var dialects = map[string]dialect{
	"mysql":    {env: mysql.Env, open: mysql.Open},
	"postgres": {env: postgres.Env, open: postgres.Open},
}
