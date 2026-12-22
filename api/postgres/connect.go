package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/C3cis/tutorial-vpn/api/env"
)

func Connect() {
	if env.C.PostgresUrl == "" {
		panic("POSTGRES_URL não definida")
	}

	config, err := pgxpool.ParseConfig(env.C.PostgresUrl)
	if err != nil {
		panic(err)
	}

	config.ConnConfig.RuntimeParams["search_path"] = "vpn"

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		panic(err)
	}

	Vpn = pool
}
