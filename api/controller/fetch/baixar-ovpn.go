package fetch

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/ovpn"
	"github.com/C3cis/tutorial-vpn/api/s3"
	"github.com/C3cis/tutorial-vpn/api/util"
)

// BaixarOvpn tem endereço fixo: o link da página pública sempre entrega a versão mais recente.
func BaixarOvpn(c *gin.Context) {
	ctx := c.Request.Context()

	a, err := ovpn.FindAtual(ctx)
	if errors.Is(err, ovpn.ErrNaoEnviado) {
		c.AbortWithStatusJSON(404, gin.H{"message": err.Error()})

		return
	}

	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao baixar o arquivo .ovpn"})

		return
	}

	if a.Objeto == "" {
		c.Redirect(302, a.Url)

		return
	}

	objeto, err := s3.Stream(ctx, a.Objeto, "")
	if err != nil {
		util.Sentry(c, err)

		c.AbortWithStatusJSON(500, gin.H{"message": "Erro ao baixar o arquivo .ovpn"})

		return
	}

	defer func() { _ = objeto.Body.Close() }()

	c.DataFromReader(200, objeto.Tamanho, "application/x-openvpn-profile", objeto.Body, map[string]string{
		"Cache-Control":          "no-cache",
		"X-Content-Type-Options": "nosniff",
		"Content-Disposition":    `attachment; filename="` + a.Nome + `"`,
	})
}
