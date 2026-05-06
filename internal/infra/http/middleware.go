package http

import (
	"fmt"
	"net/http"
	"time"

	domainRL "github.com/mathcerq/rate-limiter/internal/domain/ratelimit"
)

type Middleware struct {
	useCase domainRL.UseCase
	policy  domainRL.Policy
}

func NewMiddleware(useCase domainRL.UseCase, policy domainRL.Policy) *Middleware {
	return &Middleware{
		useCase: useCase,
		policy:  policy,
	}
}

func (m *Middleware) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pega o IP do cliente como chave
		key := r.RemoteAddr

		req := domainRL.Request{
			Key:       key,
			Timestamp: time.Now(),
		}

		result, err := m.useCase.Check(r.Context(), req, m.policy)

		// Adiciona headers informativos em toda resposta
		w.Header().Set("X-RateLimit-Limit", formatInt(m.policy.MaxRequests))
		w.Header().Set("X-RateLimit-Remaining", formatInt(result.Remaining))

		if err != nil {
			w.Header().Set("X-RateLimit-Retry-After", result.RetryAfter.String())
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func formatInt(n int) string {
	return fmt.Sprintf("%d", n)
}
