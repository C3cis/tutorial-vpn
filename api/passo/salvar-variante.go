package passo

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

const (
	tamanhoRotulo    = 64
	tamanhoRequisito = 160
	tamanhoTitulo    = 200
	tamanhoTexto     = 2000
)

func MontarVariante(d DadosVariante) (DadosVariante, error) {
	m := DadosVariante{
		Requisito:  strings.TrimSpace(d.Requisito),
		Introducao: strings.TrimSpace(d.Introducao),
		Rotulo:     strings.TrimSpace(d.Rotulo),
		Titulo:     strings.TrimSpace(d.Titulo),
		Texto:      strings.TrimSpace(d.Texto),
		Aviso:      strings.TrimSpace(d.Aviso),
	}

	switch {
	case m.Requisito == "":
		return DadosVariante{}, ErrRequisitoVazio
	case utf8.RuneCountInString(m.Requisito) > tamanhoRequisito:
		return DadosVariante{}, ErrRequisitoLongo
	case utf8.RuneCountInString(m.Introducao) > tamanhoTexto:
		return DadosVariante{}, ErrTextoLongo
	case utf8.RuneCountInString(m.Rotulo) > tamanhoRotulo:
		return DadosVariante{}, ErrRotuloLongo
	case utf8.RuneCountInString(m.Titulo) > tamanhoTitulo:
		return DadosVariante{}, ErrTituloLongo
	case utf8.RuneCountInString(m.Texto) > tamanhoTexto, utf8.RuneCountInString(m.Aviso) > tamanhoTexto:
		return DadosVariante{}, ErrTextoLongo
	}

	campos := []string{m.Requisito, m.Introducao, m.Rotulo, m.Titulo, m.Texto, m.Aviso}
	if slices.ContainsFunc(campos, tagHtml.MatchString) {
		return DadosVariante{}, ErrHtml
	}

	return m, nil
}

// SalvarVariante grava os textos do sistema e da seção no rascunho; mexer no sistema já o marca
// como alterado.
func SalvarVariante(ctx context.Context, sistema, variante string, d DadosVariante, usuarioId string) error {
	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		sistemaId, varianteId, err := localizarVariante(ctx, tx, sistema, variante)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			UPDATE variante SET rotulo = $2, titulo = $3, texto = $4, aviso = $5
			WHERE id = $1::uuid`,
			varianteId, d.Rotulo, d.Titulo, d.Texto, d.Aviso)
		if err != nil {
			return fmt.Errorf("erro ao salvar a seção: %w", err)
		}

		_, err = tx.Exec(ctx, `
			UPDATE sistema SET requisito = $2, introducao = $3, atualizado_por = $4
			WHERE id = $1::uuid`,
			sistemaId, d.Requisito, d.Introducao, usuarioId)
		if err != nil {
			return fmt.Errorf("erro ao salvar os textos do sistema: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("erro ao salvar a seção %s/%s: %w", sistema, variante, err)
	}

	return nil
}
