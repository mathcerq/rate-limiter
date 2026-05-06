package ratelimit

import "time"

// Request representa uma requisição entrante a ser avaliada.
type Request struct {
	Key       string    // IP ou API Key do cliente
	Timestamp time.Time // Momento exato da requisição
}

// Policy define as regras de limitação.
type Policy struct {
	MaxRequests int           // Máximo de requisições permitidas
	Window      time.Duration // Janela de tempo (ex: 1 minuto)
}

// Result é o resultado da verificação.
type Result struct {
	Allowed    bool          // true = permitido, false = bloqueado
	Remaining  int           // Quantas requisições ainda restam
	RetryAfter time.Duration // Quanto tempo esperar se bloqueado
}
