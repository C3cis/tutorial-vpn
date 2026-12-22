interface UiOpcao {
  value: string
  label: string
  icon?: string
  marcas?: UiMarca[]
}

interface UiMarca {
  icon: string
  cor: string
}

interface UiAccordionItem {
  value: string
  titulo: string
  texto: string
}

interface UiMenuItem {
  value: string
  label: string
  icon?: string
}
