package insert

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Imagem(c *gin.Context) {
	ctx := c.Request.Context()

	arquivo, err := c.FormFile("arquivo")
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Selecione a imagem"})

		return
	}

	url, err := passo.SalvarImagem(ctx, arquivo)
	if errors.Is(err, passo.ErrImagemFormato) || errors.Is(err, passo.ErrImagemGrande) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao enviar a imagem"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "enviar_imagem",
		Alvo:      "imagem:" + strings.TrimPrefix(url, "/go/arquivo/"),
		Descricao: "Enviou a imagem \"" + arquivo.Filename + "\"",
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Imagem enviada", "url": url})
}
