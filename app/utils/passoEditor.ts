const imagemEnviada = /^\/go\/arquivo\/[\w-]+\.(?:png|jpe?g|webp)$/u

export function enderecoDeImagem(endereco: string): boolean {
  if (endereco.startsWith('/go/arquivo/')) return imagemEnviada.test(endereco)

  return urlHttps(endereco)
}

export function passoParaForm(p: PassoEditor | undefined, etapa: string): PassoSchema {
  return {
    etapa: p?.etapa ?? etapa,
    tipo: p?.tipo ?? 'imagem',
    titulo: p?.titulo ?? '',
    texto: p?.texto ?? '',
    imagem: p?.imagem ?? '',
    imagemAlt: p?.imagemAlt ?? '',
    imagemExtra: p?.imagemExtra ?? '',
    imagemExtraAlt: p?.imagemExtraAlt ?? '',
    legendaImagem: p?.legendaImagem ?? '',
    comando: {
      prompt: p?.comando?.prompt ?? '$',
      etiqueta: p?.comando?.etiqueta ?? 'LEITURA',
      texto: p?.comando?.texto ?? '',
      partes: (p?.comando?.partes ?? []).map((parte) => ({
        trecho: parte.trecho,
        significado: parte.significado,
      })),
    },
  }
}

// O formulário guarda imagem e comando ao mesmo tempo, para a troca de tipo não apagar nada;
// só o do tipo escolhido vai para a API.
export function formParaDados(f: PassoSchema): DadosPasso {
  const comando = f.tipo === 'comando'

  return {
    etapa: f.etapa,
    tipo: f.tipo,
    titulo: f.titulo.trim(),
    texto: f.texto.trim(),
    imagem: comando ? '' : f.imagem.trim(),
    imagemAlt: comando ? '' : f.imagemAlt.trim(),
    imagemExtra: comando ? '' : f.imagemExtra.trim(),
    imagemExtraAlt: comando ? '' : f.imagemExtraAlt.trim(),
    legendaImagem: comando ? '' : f.legendaImagem.trim(),
    comando: comando
      ? {
          prompt: f.comando.prompt,
          etiqueta: f.comando.etiqueta,
          texto: f.comando.texto.trim(),
          partes: f.comando.partes.filter((p) => p.trecho.trim() || p.significado.trim()),
        }
      : null,
  }
}

export function formParaPrevia(f: PassoSchema, id: string): Passo {
  const d = formParaDados(f)

  return {
    id,
    etapa: d.etapa,
    tipo: d.tipo,
    titulo: d.titulo || 'Título do passo',
    texto: d.texto,
    imagem: d.imagem && enderecoDeImagem(d.imagem) ? d.imagem : '',
    imagemAlt: d.imagemAlt,
    imagemExtra: d.imagemExtra && enderecoDeImagem(d.imagemExtra) ? d.imagemExtra : '',
    legendaImagem: d.legendaImagem,
    comando: d.comando?.texto ? d.comando : null,
  }
}
