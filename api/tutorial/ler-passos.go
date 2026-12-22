package tutorial

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// lerPassos devolve os passos do sistema agrupados pelo id da variante, já na ordem.
func lerPassos(ctx context.Context, q postgres.Consulta, sistemaId string) (map[string][]Passo, error) {
	linhas, err := q.Query(ctx, `
		SELECT p.id::text, p.variante_id::text, e.nome, p.tipo, p.titulo, p.texto,
			COALESCE(p.imagem_url, ''), COALESCE(p.imagem_alt, ''), COALESCE(p.imagem_extra_url, ''),
			p.legenda_imagem, COALESCE(p.comando_prompt, ''),
			COALESCE(p.comando_etiqueta, ''), COALESCE(p.comando_texto, '')
		FROM passo p
		JOIN etapa e ON e.id = p.etapa_id
		WHERE p.sistema_id = $1::uuid
		ORDER BY p.variante_id, p.ordem`, sistemaId)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar os passos: %w", err)
	}

	defer linhas.Close()

	porVariante := map[string][]Passo{}

	for linhas.Next() {
		var (
			p                         Passo
			varianteId                string
			prompt, etiqueta, comando string
		)

		err = linhas.Scan(&p.Id, &varianteId, &p.Etapa, &p.Tipo, &p.Titulo, &p.Texto, &p.Imagem,
			&p.ImagemAlt, &p.ImagemExtra, &p.LegendaImagem, &prompt,
			&etiqueta, &comando)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler os passos: %w", err)
		}

		if p.Tipo == "comando" {
			p.Comando = &Comando{Prompt: prompt, Etiqueta: etiqueta, Texto: comando, Partes: []Parte{}}
		}

		porVariante[varianteId] = append(porVariante[varianteId], p)
	}

	if linhas.Err() != nil {
		return nil, fmt.Errorf("erro ao ler os passos: %w", linhas.Err())
	}

	err = preencherPartes(ctx, q, sistemaId, porVariante)
	if err != nil {
		return nil, err
	}

	return porVariante, nil
}

func preencherPartes(
	ctx context.Context, q postgres.Consulta, sistemaId string, porVariante map[string][]Passo,
) error {
	linhas, err := q.Query(ctx, `
		SELECT pc.passo_id::text, pc.trecho, pc.significado
		FROM parte_comando pc
		JOIN passo p ON p.id = pc.passo_id
		WHERE p.sistema_id = $1::uuid
		ORDER BY pc.passo_id, pc.ordem`, sistemaId)
	if err != nil {
		return fmt.Errorf("erro ao buscar as partes dos comandos: %w", err)
	}

	partes, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) ([3]string, error) {
		var r [3]string

		return r, l.Scan(&r[0], &r[1], &r[2])
	})
	if err != nil {
		return fmt.Errorf("erro ao ler as partes dos comandos: %w", err)
	}

	comandos := map[string]*Comando{}

	for _, passos := range porVariante {
		for i := range passos {
			if passos[i].Comando != nil {
				comandos[passos[i].Id] = passos[i].Comando
			}
		}
	}

	for _, r := range partes {
		if c, ok := comandos[r[0]]; ok {
			c.Partes = append(c.Partes, Parte{Trecho: r[1], Significado: r[2]})
		}
	}

	return nil
}
