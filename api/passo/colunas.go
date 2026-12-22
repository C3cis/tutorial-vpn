package passo

// colunas são os campos do passo para gravar, na ordem dos parâmetros $1… usados em
// Insert e Update depois dos ids.
func colunas(d Dados) []any {
	var prompt, etiqueta, comando *string

	if d.Comando != nil {
		prompt, etiqueta, comando = &d.Comando.Prompt, &d.Comando.Etiqueta, &d.Comando.Texto
	}

	return []any{
		d.Tipo, d.Titulo, d.Texto, d.Imagem, d.ImagemAlt, d.ImagemExtra, d.ImagemExtraAlt,
		d.LegendaImagem, prompt, etiqueta, comando,
	}
}
