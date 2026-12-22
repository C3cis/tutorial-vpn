package insert

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Passo(c *gin.Context) {
	ctx := c.Request.Context()
	sistema, variante := c.Param("sistema"), c.Param("variante")

	var body passo.Dados

	err := c.ShouldBindJSON(&body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Dados inválidos"})

		return
	}

	dados, err := passo.Montar(body)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	err = passo.ConferirArquivos(ctx, dados)
	if errors.Is(err, passo.ErrImagemNaoEncontrada) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao conferir a imagem"})

		return
	}

	id, err := passo.Insert(ctx, sistema, variante, dados, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrVarianteNaoExiste) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil && errors.Unwrap(err) == nil {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao criar o passo"})

		return
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "criar_passo",
		Alvo:      "passo:" + id,
		Descricao: "Criou o passo \"" + dados.Titulo + "\" em " + sistema + "/" + variante,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Passo criado", "id": id})
}
