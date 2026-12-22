package fetch

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/s3"
	"github.com/C3cis/tutorial-vpn/api/util"
)

const healthcheckTimeout = 4 * time.Second

type healthcheckTeste struct {
	nome  string
	teste func(ctx context.Context) error
}

func HealthCheck(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	ctx, cancel := context.WithTimeout(c.Request.Context(), healthcheckTimeout)
	defer cancel()

	testes := []healthcheckTeste{
		{nome: "postgres", teste: postgres.Test},
		{nome: "s3", teste: s3.Test},
	}

	erros := make([]error, len(testes))

	var wg sync.WaitGroup

	for i, t := range testes {
		wg.Go(func() {
			erros[i] = comTimeout(ctx, t.teste)
		})
	}

	wg.Wait()

	var falhas []string

	for i, err := range erros {
		if err != nil {
			util.Sentry(c, fmt.Errorf("erro no healthcheck do %s: %w", testes[i].nome, err))
			falhas = append(falhas, testes[i].nome)
		}
	}

	if len(falhas) > 0 {
		c.AbortWithStatusJSON(500, gin.H{"message": "erro ao conectar com o " + strings.Join(falhas, ", ")})

		return
	}

	c.JSON(200, gin.H{"message": "ok!"})
}

func comTimeout(ctx context.Context, teste func(ctx context.Context) error) error {
	done := make(chan error, 1)

	go func() {
		done <- teste(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("timeout: %w", ctx.Err())
	}
}
