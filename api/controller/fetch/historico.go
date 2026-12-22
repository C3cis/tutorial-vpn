package fetch

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/historico"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Historico(c *gin.Context) {
	ctx := c.Request.Context()

	limite, _ := strconv.Atoi(c.DefaultQuery("limite", strconv.Itoa(historico.LimitePadrao)))

	itens, err := historico.FindRecentes(ctx, limite)
	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar o histórico"})

		return
	}

	c.JSON(200, itens)
}
