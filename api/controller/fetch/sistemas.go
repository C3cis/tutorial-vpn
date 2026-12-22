package fetch

import (
	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/sistema"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Sistemas(c *gin.Context) {
	ctx := c.Request.Context()

	resumos, err := sistema.FindAll(ctx)
	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar os sistemas"})

		return
	}

	c.JSON(200, resumos)
}
