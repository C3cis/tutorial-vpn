package fetch

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Editor(c *gin.Context) {
	ctx := c.Request.Context()

	e, err := passo.FindEditor(ctx, c.Param("sistema"), c.Query("variante"))
	if errors.Is(err, passo.ErrVarianteNaoExiste) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar os passos"})

		return
	}

	c.JSON(200, e)
}
