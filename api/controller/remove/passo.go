package remove

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Passo(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	antes, sistema, err := passo.FindById(ctx, id)
	if errors.Is(err, passo.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar o passo"})

		return
	}

	err = passo.Delete(ctx, id, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao excluir o passo"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "excluir_passo",
		Alvo:      "passo:" + id,
		Descricao: "Excluiu o passo \"" + antes.Titulo + "\" de " + sistema,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Passo excluído do rascunho"})
}
