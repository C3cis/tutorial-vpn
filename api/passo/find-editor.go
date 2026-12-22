package passo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// FindEditor monta tudo o que a tela de edição precisa para uma variante. Sem variante,
// usa a primeira do sistema.
func FindEditor(ctx context.Context, sistema, variante string) (Editor, error) {
	var (
		e            Editor
		sistemaId    string
		atualizadoEm time.Time
	)

	err := postgres.Vpn.QueryRow(ctx, `
		SELECT s.id::text, s.chave, s.nome, s.requisito, s.introducao, s.atualizado_em, p.publicado_em
		FROM sistema s
		LEFT JOIN LATERAL (
			SELECT publicado_em FROM publicacao
			WHERE escopo = 'sistema:' || s.chave
			ORDER BY publicado_em DESC LIMIT 1
		) p ON true
		WHERE s.chave = $1`, sistema,
	).Scan(&sistemaId, &e.Sistema, &e.Nome, &e.Requisito, &e.Introducao, &atualizadoEm, &e.PublicadoEm)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return Editor{}, ErrVarianteNaoExiste
	}

	if err != nil {
		return Editor{}, fmt.Errorf("erro ao buscar o sistema: %w", err)
	}

	e.Pendente = e.PublicadoEm == nil || atualizadoEm.After(*e.PublicadoEm)

	err = lerListasDoEditor(ctx, sistemaId, &e)
	if err != nil {
		return Editor{}, err
	}

	e.Variante = variante
	if e.Variante == "" && len(e.Variantes) > 0 {
		e.Variante = e.Variantes[0].Chave
	}

	e.Passos, err = lerPassosDaVariante(ctx, sistemaId, e.Variante)
	if err != nil {
		return Editor{}, err
	}

	return e, nil
}

func lerListasDoEditor(ctx context.Context, sistemaId string, e *Editor) error {
	linhas, err := postgres.Vpn.Query(ctx, `
		SELECT chave, rotulo, titulo, texto, aviso FROM variante WHERE sistema_id = $1::uuid ORDER BY ordem`, sistemaId)
	if err != nil {
		return fmt.Errorf("erro ao buscar as variantes: %w", err)
	}

	e.Variantes, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Variante])
	if err != nil {
		return fmt.Errorf("erro ao ler as variantes: %w", err)
	}

	linhas, err = postgres.Vpn.Query(ctx, `
		SELECT nome FROM etapa WHERE sistema_id = $1::uuid ORDER BY ordem`, sistemaId)
	if err != nil {
		return fmt.Errorf("erro ao buscar as etapas: %w", err)
	}

	e.Etapas, err = pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("erro ao ler as etapas: %w", err)
	}

	if e.Variantes == nil {
		e.Variantes = []Variante{}
	}

	if e.Etapas == nil {
		e.Etapas = []string{}
	}

	return nil
}

func lerPassosDaVariante(ctx context.Context, sistemaId, variante string) ([]Passo, error) {
	linhas, err := postgres.Vpn.Query(ctx, `
		SELECT p.id::text, e.nome, p.tipo, p.titulo, p.texto, COALESCE(p.imagem_url, ''),
			COALESCE(p.imagem_alt, ''), COALESCE(p.imagem_extra_url, ''), COALESCE(p.imagem_extra_alt, ''),
			p.legenda_imagem, COALESCE(p.comando_prompt, ''),
			COALESCE(p.comando_etiqueta, ''), COALESCE(p.comando_texto, '')
		FROM passo p
		JOIN variante v ON v.id = p.variante_id
		JOIN etapa e ON e.id = p.etapa_id
		WHERE p.sistema_id = $1::uuid AND v.chave = $2
		ORDER BY p.ordem`, sistemaId, variante)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar os passos: %w", err)
	}

	porId := map[string]*Comando{}

	passos, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Passo, error) {
		var (
			p                         Passo
			prompt, etiqueta, comando string
		)

		err := l.Scan(&p.Id, &p.Etapa, &p.Tipo, &p.Titulo, &p.Texto, &p.Imagem, &p.ImagemAlt,
			&p.ImagemExtra, &p.ImagemExtraAlt, &p.LegendaImagem, &prompt,
			&etiqueta, &comando)
		if p.Tipo == "comando" {
			p.Comando = &Comando{Prompt: prompt, Etiqueta: etiqueta, Texto: comando, Partes: []Parte{}}
		}

		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler os passos: %w", err)
	}

	for i := range passos {
		if passos[i].Comando != nil {
			porId[passos[i].Id] = passos[i].Comando
		}
	}

	linhas, err = postgres.Vpn.Query(ctx, `
		SELECT pc.passo_id::text, pc.trecho, pc.significado
		FROM parte_comando pc
		JOIN passo p ON p.id = pc.passo_id
		JOIN variante v ON v.id = p.variante_id
		WHERE p.sistema_id = $1::uuid AND v.chave = $2
		ORDER BY pc.passo_id, pc.ordem`, sistemaId, variante)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar as partes dos comandos: %w", err)
	}

	_, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (struct{}, error) {
		var passoId string

		var parte Parte

		err := l.Scan(&passoId, &parte.Trecho, &parte.Significado)
		if c, ok := porId[passoId]; ok {
			c.Partes = append(c.Partes, parte)
		}

		return struct{}{}, err
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler as partes dos comandos: %w", err)
	}

	if passos == nil {
		passos = []Passo{}
	}

	return passos, nil
}
