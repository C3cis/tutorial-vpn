package insert

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/tutorial"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Publicacao(c *gin.Context) {
	ctx := c.Request.Context()
	chave := c.Param("chave")

	antes, err := tutorial.FindUltimaPublicacao(ctx, chave)
	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar a publicação anterior"})

		return
	}

	depois, _, err := tutorial.Publicar(ctx, chave, c.GetString("usuarioId"))
	if errors.Is(err, tutorial.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao publicar"})

		return
	}

	diferenca, total, err := tutorial.Mudancas(antes, depois)
	if err != nil {
		util.Sentry(c, err)
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "publicar",
		Alvo:      "sistema:" + chave,
		Descricao: fmt.Sprintf("Publicou o %s (%d alterações em relação à versão anterior)", depois.Nome, total),
		Diferenca: diferenca,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Publicado. A página pública já mostra esta versão."})
}
