package postgres

import (
	"context"
	"log"
	"time"
)

type Log struct {
	Usuario   string
	Acao      string
	Alvo      string
	Descricao string
	Diferenca []byte
	Ip        string
}

func InsertLog(l Log) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := Vpn.Exec(ctx, `
		INSERT INTO log_auditoria (usuario, acao, alvo, descricao, diferenca, ip)
		VALUES ($1, $2, $3, $4, $5::jsonb, NULLIF($6, '')::inet)`,
		l.Usuario, l.Acao, l.Alvo, l.Descricao, l.Diferenca, l.Ip,
	)
	if err != nil {
		log.Println("Error inserting log:", err.Error())
	}
}
