package ratelimit

import (
	"context"

	"github.com/mathcerq/rate-limiter/internal/domain"
	domainRL "github.com/mathcerq/rate-limiter/internal/domain/ratelimit"
)

type checkUseCase struct {
	repo domainRL.Repository
}

// New retorna uma implementação de domainRL.UseCase.
func New(repo domainRL.Repository) domainRL.UseCase {
	return &checkUseCase{repo: repo}
}

func (uc *checkUseCase) Check(ctx context.Context, req domainRL.Request, policy domainRL.Policy) (domainRL.Result, error) {
	if req.Key == "" {
		return domainRL.Result{}, domain.ErrInvalidKey
	}

	now := req.Timestamp
	windowStart := now.Add(-policy.Window)

	if err := uc.repo.Cleanup(ctx, req.Key, windowStart); err != nil {
		return domainRL.Result{}, err
	}

	count, err := uc.repo.CountRequests(ctx, req.Key, windowStart)
	if err != nil {
		return domainRL.Result{}, err
	}

	if count >= policy.MaxRequests {
		return domainRL.Result{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: policy.Window,
		}, domain.ErrRateLimitExceeded
	}

	if err := uc.repo.LogRequest(ctx, req.Key, now); err != nil {
		return domainRL.Result{}, err
	}

	return domainRL.Result{
		Allowed:   true,
		Remaining: policy.MaxRequests - count - 1,
	}, nil
}
