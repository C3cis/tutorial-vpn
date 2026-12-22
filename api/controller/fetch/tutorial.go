package fetch

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/tutorial"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Tutorial(c *gin.Context) {
	ctx := c.Request.Context()

	t, err := tutorial.FindPublicado(ctx)
	if errors.Is(err, tutorial.ErrNaoPublicado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar o tutorial"})

		return
	}

	c.Header("Cache-Control", "no-cache")

	c.JSON(200, t)
}
