package insert

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func TutorialExtra(c *gin.Context) {
	sistema := c.Param("sistema")

	err := passo.AdicionarExtra(c.Request.Context(), sistema, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrVarianteNaoExiste) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if errors.Is(err, passo.ErrExtraIndisponivel) || errors.Is(err, passo.ErrExtraExiste) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao adicionar o tutorial extra"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "salvar_rascunho",
		Alvo:      "variante:" + sistema + "/terminal",
		Descricao: "Adicionou o tutorial extra de " + sistema,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Tutorial extra adicionado ao rascunho"})
}
