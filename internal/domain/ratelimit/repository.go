package ratelimit

import (
	"context"
	"time"
)

// Repository define o contrato de persistência.
// O domínio não sabe que existe Redis — só conhece essa interface.
type Repository interface {
	// LogRequest registra o timestamp de uma requisição.
	LogRequest(ctx context.Context, key string, timestamp time.Time) error

	// CountRequests conta requisições dentro da janela de tempo.
	CountRequests(ctx context.Context, key string, windowStart time.Time) (int, error)

	// Cleanup remove registros antigos fora da janela.
	Cleanup(ctx context.Context, key string, windowStart time.Time) error
}
