//nolint:gochecknoglobals
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Consulta interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Banco interface {
	Consulta
	Begin(ctx context.Context) (pgx.Tx, error)
	Ping(ctx context.Context) error
}

var Vpn Banco
