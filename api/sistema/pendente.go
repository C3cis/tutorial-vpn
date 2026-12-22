package sistema

import "time"

// pendente diz se o rascunho mudou depois da última publicação.
func pendente(atualizadoEm time.Time, publicadoEm *time.Time) bool {
	return publicadoEm == nil || atualizadoEm.After(*publicadoEm)
}
