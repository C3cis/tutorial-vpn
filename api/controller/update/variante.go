package update

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Variante(c *gin.Context) {
	ctx := c.Request.Context()
	sistema, variante := c.Param("sistema"), c.Param("variante")

	var body passo.DadosVariante

	err := c.ShouldBindJSON(&body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Dados inválidos"})

		return
	}

	dados, err := passo.MontarVariante(body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	err = passo.SalvarVariante(ctx, sistema, variante, dados, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrVarianteNaoExiste) {
		c.AbortWithStatusJSON(404, gin.H{"message": passo.ErrVarianteNaoExiste.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao salvar a seção"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "salvar_rascunho",
		Alvo:      "variante:" + sistema + "/" + variante,
		Descricao: "Editou os textos e avisos de " + sistema + "/" + variante,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Seção salva no rascunho"})
}
