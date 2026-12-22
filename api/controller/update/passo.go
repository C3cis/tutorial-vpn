package update

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/passo"
	"github.com/C3cis/tutorial-vpn/api/postgres"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Passo(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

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

	err = passo.Update(ctx, id, dados, c.GetString("usuarioId"))
	if errors.Is(err, passo.ErrNaoEncontrado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil && errors.Unwrap(err) == nil {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao salvar o passo"})

		return
	}

	diferenca, total, err := passo.Mudancas(antes.Dados, dados)
	if err != nil {
		util.Sentry(c, err)
	}

	go postgres.InsertLog(postgres.Log{
		Usuario:   c.GetString("usuarioId"),
		Acao:      "editar_passo",
		Alvo:      "passo:" + id,
		Descricao: fmt.Sprintf("Editou o passo \"%s\" em %s (%d alterações)", dados.Titulo, sistema, total),
		Diferenca: diferenca,
		Ip:        c.ClientIP(),
	})

	c.JSON(200, gin.H{"message": "Passo salvo no rascunho"})
}
