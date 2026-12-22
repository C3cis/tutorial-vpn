package fetch

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/sistema"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Sistema(c *gin.Context) {
	ctx := c.Request.Context()

	r, err := sistema.FindByChave(ctx, c.Param("chave"))
	if errors.Is(err, sistema.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar o sistema"})

		return
	}

	c.JSON(200, r)
}
