package ratelimit

import "context"

// UseCase define o contrato da lógica de negócio.
type UseCase interface {
	// Check decide se a requisição é permitida ou bloqueada.
	Check(ctx context.Context, req Request, policy Policy) (Result, error)
}
