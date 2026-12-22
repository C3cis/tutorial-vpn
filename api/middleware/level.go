package middleware

func groups() []string {
	return []string{"administrador"}
}

func level(member map[string]bool) string {
	level := "Comum"
	if member["administrador"] {
		level = "Administrador"
	}

	return level
}
