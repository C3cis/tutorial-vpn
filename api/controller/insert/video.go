package insert

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/sistema"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Video(c *gin.Context) {
	ctx := c.Request.Context()

	arquivo, err := c.FormFile("arquivo")
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"message": "Selecione o vídeo"})

		return
	}

	url, err := sistema.SalvarVideo(ctx, arquivo)
	if errors.Is(err, sistema.ErrVideoFormato) || errors.Is(err, sistema.ErrVideoGrande) {
		c.AbortWithStatusJSON(400, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao enviar o vídeo"})

		return
	}

	c.JSON(200, gin.H{"message": "Vídeo enviado", "url": url})
}
