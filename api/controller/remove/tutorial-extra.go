package remove

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func TutorialExtra(c *gin.Context) {
	sistema := c.Param("sistema")

	err := passo.ExcluirExtra(c.Request.Context(), sistema, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrVarianteNaoExiste) {
		c.AbortWithStatusJSON(404, gin.H{"message": "Este sistema não tem tutorial extra"})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao excluir o tutorial extra"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "salvar_rascunho",
		Alvo:      "variante:" + sistema + "/terminal",
		Descricao: "Excluiu o tutorial extra de " + sistema,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Tutorial extra excluído do rascunho"})
}
