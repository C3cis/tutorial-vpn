package fetch

import (
	"bufio"
	"errors"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/s3"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Arquivo(c *gin.Context) {
	ctx := c.Request.Context()

	chave := c.Param("nome")

	if chave == "" || strings.Contains(chave, "..") {
		c.AbortWithStatusJSON(404, gin.H{"message": "Arquivo não encontrado"})

		return
	}

	objeto, err := s3.Stream(ctx, chave, c.GetHeader("Range"))
	if errors.Is(err, s3.ErrNotFound) {
		c.AbortWithStatusJSON(404, gin.H{"message": "Arquivo não encontrado"})

		return
	}

	if errors.Is(err, s3.ErrFaixaInvalida) {
		c.AbortWithStatusJSON(416, gin.H{"message": "Faixa de bytes inválida"})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao buscar arquivo"})

		return
	}

	defer func() { _ = objeto.Body.Close() }()

	leitor := bufio.NewReader(objeto.Body)
	inicio, _ := leitor.Peek(512)
	disposicao := "inline"

	switch http.DetectContentType(inicio) {
	case "application/pdf", "image/png", "image/jpeg", "image/gif", "image/webp", "video/mp4", "video/webm":
	default:
		disposicao = "attachment"
	}

	cabecalhos := map[string]string{
		"Cache-Control":          "public, max-age=31536000, immutable",
		"X-Content-Type-Options": "nosniff",
		"Content-Disposition":    disposicao + `; filename="` + path.Base(chave) + `"`,
		"Accept-Ranges":          "bytes",
	}

	status := 200

	if objeto.ContentRange != "" {
		status = 206
		cabecalhos["Content-Range"] = objeto.ContentRange
	}

	c.DataFromReader(status, objeto.Tamanho, objeto.ContentType, leitor, cabecalhos)
}
