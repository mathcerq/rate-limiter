package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mathcerq/rate-limiter/internal/config"
	domainRL "github.com/mathcerq/rate-limiter/internal/domain/ratelimit"
	infraHTTP "github.com/mathcerq/rate-limiter/internal/infra/http"
	infraRedis "github.com/mathcerq/rate-limiter/internal/infra/redis"
	ucRateLimit "github.com/mathcerq/rate-limiter/internal/usecase/ratelimit"
)

func main() {
	// 1. Carrega configurações
	cfg := config.Load()

	// 2. Conecta ao Redis
	redisClient, err := infraRedis.NewClient(infraRedis.Config{
		Host:     cfg.RedisHost,
		Port:     cfg.RedisPort,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	if err != nil {
		log.Fatalf("erro ao conectar no Redis: %v", err)
	}
	defer redisClient.Close()

	// 3. Monta as dependências
	repo := infraRedis.NewRateLimitRepository(redisClient)
	useCase := ucRateLimit.New(repo)

	// 4. Cria o middleware com a policy
	policy := domainRL.Policy{
		MaxRequests: cfg.RateLimitMax,
		Window:      cfg.RateLimitWindow,
	}
	middleware := infraHTTP.NewMiddleware(useCase, policy)

	// 5. Configura o router
	r := chi.NewRouter()
	r.Use(middleware.Limit)
	r.Get("/ping", infraHTTP.HelloHandler)

	// 6. Sobe o servidor
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	fmt.Printf("✅ Servidor rodando em http://localhost%s\n", addr)
	fmt.Printf("📦 Redis: %s:%s\n", cfg.RedisHost, cfg.RedisPort)
	fmt.Printf("⚙️  Limite: %d req / %s\n", cfg.RateLimitMax, cfg.RateLimitWindow)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
