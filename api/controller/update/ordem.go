package update

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Ordem(c *gin.Context) {
	ctx := c.Request.Context()
	sistema, variante := c.Param("sistema"), c.Param("variante")

	var body struct {
		Ids []string `binding:"required" json:"ids"`
	}

	err := c.ShouldBindJSON(&body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Dados inválidos"})

		return
	}

	for _, id := range body.Ids {
		if !postgres.IdValido(id) {
			c.AbortWithStatusJSON(400, gin.H{"message": passo.ErrOrdemInvalida.Error()})

			return
		}
	}

	err = passo.Reordenar(ctx, sistema, variante, body.Ids, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrVarianteNaoExiste) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if errors.Is(err, passo.ErrOrdemInvalida) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao reordenar os passos"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "reordenar",
		Alvo:      "variante:" + sistema + "/" + variante,
		Descricao: "Reordenou os passos de " + sistema + "/" + variante,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Ordem salva no rascunho"})
}
