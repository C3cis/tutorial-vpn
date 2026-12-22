package update

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/ovpn"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

type ovpnReq struct {
	Url string `json:"url"`
}

func Ovpn(c *gin.Context) {
	var req ovpnReq

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": ovpn.ErrLink.Error()})

		return
	}

	a, err := ovpn.SalvarLink(c.Request.Context(), req.Url, c.GetString("usuarioId"))
	if errors.Is(err, ovpn.ErrLink) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao salvar o link do .ovpn"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "enviar_ovpn",
		Alvo:      "ovpn:" + a.Nome,
		Descricao: "Trocou o arquivo de configuração pelo link " + a.Url,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Link do .ovpn atualizado", "arquivo": a})
}
