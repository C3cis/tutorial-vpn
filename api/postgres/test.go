package postgres

import "context"

func Test(ctx context.Context) error {
	return Vpn.Ping(ctx)
}
