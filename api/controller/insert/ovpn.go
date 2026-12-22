package insert

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/ovpn"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Ovpn(c *gin.Context) {
	ctx := c.Request.Context()

	arquivo, err := c.FormFile("arquivo")
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Selecione o arquivo .ovpn"})

		return
	}

	a, err := ovpn.Salvar(ctx, arquivo, c.GetString("usuarioId"))
	if errors.Is(err, ovpn.ErrFormato) || errors.Is(err, ovpn.ErrGrande) || errors.Is(err, ovpn.ErrNome) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao enviar o arquivo .ovpn"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "enviar_ovpn",
		Alvo:      "ovpn:" + a.Nome,
		Descricao: "Enviou o arquivo de configuração \"" + a.Nome + "\"",
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Arquivo .ovpn atualizado", "arquivo": a})
}
