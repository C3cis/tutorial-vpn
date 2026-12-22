package fetch

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/ovpn"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Ovpn(c *gin.Context) {
	a, err := ovpn.FindAtual(c.Request.Context())
	if errors.Is(err, ovpn.ErrNaoEnviado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar o arquivo .ovpn"})

		return
	}

	c.Header("Cache-Control", "no-cache")

	c.JSON(200, a)
}
