package update

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/sistema"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Sistema(c *gin.Context) {
	ctx := c.Request.Context()
	chave := c.Param("chave")

	var body sistema.Dados

	err := c.ShouldBindJSON(&body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Dados inválidos"})

		return
	}

	dados, err := sistema.Montar(body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	err = sistema.ConferirVideo(ctx, dados)
	if errors.Is(err, sistema.ErrVideoNaoEncontrado) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao conferir o vídeo"})

		return
	}

	antes, err := sistema.FindByChave(ctx, chave)
	if errors.Is(err, sistema.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar o sistema"})

		return
	}

	err = sistema.SalvarRascunho(ctx, chave, dados, c.GetString("usuarioId"))
	if errors.Is(err, sistema.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil && errors.Unwrap(err) == nil {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao salvar o rascunho"})

		return
	}

	diferenca, total, err := sistema.Mudancas(antes, dados)
	if err != nil {
		util.Sentry(c, err)
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "salvar_rascunho",
		Alvo:      "sistema:" + chave,
		Descricao: fmt.Sprintf("Salvou o rascunho de links e vídeo do %s (%d alterações)", antes.Nome, total),
		Diferenca: diferenca,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Rascunho salvo"})
}
