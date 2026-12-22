package passo_test

import (
	"errors"
	"testing"

	"github.com/C3cis/tutorial-vpn/api/passo"
)

func imagem() passo.Dados {
	return passo.Dados{
		Etapa: "Instalar", Tipo: "imagem", Titulo: " Baixe o instalador ", Texto: "Clique em **Download**.",
		Imagem: "/go/arquivo/capturas-pag-002-000.png", ImagemAlt: "Captura da página de download",
	}
}

func comando() passo.Dados {
	return passo.Dados{
		Etapa: "Terminal", Tipo: "comando", Titulo: "Abra o terminal",
		Comando: &passo.Comando{
			Prompt: "$", Etiqueta: "LEITURA", Texto: "sudo -i",
			Partes: []passo.Parte{{Trecho: "sudo", Significado: "executa como administrador"}, {}},
		},
	}
}

func TestMontarImagemValida(t *testing.T) {
	t.Parallel()

	d, err := passo.Montar(imagem())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if d.Titulo != "Baixe o instalador" || d.Comando != nil {
		t.Errorf("passo = %#v", d)
	}
}

func TestMontarRecusaHtmlNoTexto(t *testing.T) {
	t.Parallel()

	d := imagem()
	d.Texto = `Clique <a href="https://x">aqui</a>`

	_, err := passo.Montar(d)
	if !errors.Is(err, passo.ErrHtml) {
		t.Fatalf("err = %v, queria ErrHtml", err)
	}
}

func TestMontarAceitaMenorQueNoTexto(t *testing.T) {
	t.Parallel()

	d := imagem()
	d.Texto = "Use a versão 3 < 4 do app."

	_, err := passo.Montar(d)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
}

func TestMontarRecusaImagemSemAlt(t *testing.T) {
	t.Parallel()

	d := imagem()
	d.ImagemAlt = " "

	_, err := passo.Montar(d)
	if !errors.Is(err, passo.ErrImagemSemAlt) {
		t.Fatalf("err = %v, queria ErrImagemSemAlt", err)
	}
}

func TestMontarRecusaEnderecoDeImagemInvalido(t *testing.T) {
	t.Parallel()

	for _, url := range []string{
		"/capturas/pag-002-000.png", "/go/arquivo/../.env", "/go/arquivo/foto.gif", "/go/arquivo/pasta/a.png",
		"javascript:alert(1)", "http://x.com/a.png", "/etc/passwd",
	} {
		d := imagem()
		d.Imagem = url

		_, err := passo.Montar(d)
		if !errors.Is(err, passo.ErrImagemInvalida) {
			t.Errorf("Montar(%q) err = %v, queria ErrImagemInvalida", url, err)
		}
	}
}

func TestMontarComandoDescartaParteVazia(t *testing.T) {
	t.Parallel()

	d, err := passo.Montar(comando())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(d.Comando.Partes) != 1 || d.Imagem != "" {
		t.Errorf("comando = %#v", d.Comando)
	}
}

func TestMontarRecusaParteIncompleta(t *testing.T) {
	t.Parallel()

	d := comando()
	d.Comando.Partes = []passo.Parte{{Trecho: "sudo"}}

	_, err := passo.Montar(d)
	if !errors.Is(err, passo.ErrParteIncompleta) {
		t.Fatalf("err = %v, queria ErrParteIncompleta", err)
	}
}

func TestMontarRecusaPromptInvalido(t *testing.T) {
	t.Parallel()

	d := comando()
	d.Comando.Prompt = "%"

	_, err := passo.Montar(d)
	if !errors.Is(err, passo.ErrPromptInvalido) {
		t.Fatalf("err = %v, queria ErrPromptInvalido", err)
	}
}

func TestMontarRecusaComandoVazio(t *testing.T) {
	t.Parallel()

	d := comando()
	d.Comando.Texto = "  "

	_, err := passo.Montar(d)
	if !errors.Is(err, passo.ErrComandoVazio) {
		t.Fatalf("err = %v, queria ErrComandoVazio", err)
	}
}

func TestMontarRecusaTituloVazio(t *testing.T) {
	t.Parallel()

	d := imagem()
	d.Titulo = ""

	_, err := passo.Montar(d)
	if !errors.Is(err, passo.ErrTituloVazio) {
		t.Fatalf("err = %v, queria ErrTituloVazio", err)
	}
}
