const aberto = ref(false)
const titulo = ref('')
const mensagem = ref('')
const tipo = ref<'success' | 'error'>('success')

const timerRef = ref<ReturnType<typeof setTimeout>>()

function fecharToast(): void {
  aberto.value = false

  if (timerRef.value) {
    clearTimeout(timerRef.value)
  }
}

function toast(opts: { titulo: string; mensagem?: string; tipo?: 'success' | 'error' }): void {
  aberto.value = false

  if (timerRef.value) {
    clearTimeout(timerRef.value)
  }

  timerRef.value = setTimeout(() => {
    aberto.value = true
    titulo.value = opts.titulo
    mensagem.value = opts.mensagem ?? ''
    tipo.value = opts.tipo ?? 'success'
  }, 100)
}

export const useToast = {
  aberto,
  titulo,
  mensagem,
  tipo,
  toast,
  fecharToast,
}
