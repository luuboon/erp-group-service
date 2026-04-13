package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luuboon/erp-group-service/internal/application"
	httpinfra "github.com/luuboon/erp-group-service/internal/infrastructure/http"
	"github.com/luuboon/erp-group-service/internal/infrastructure/postgres"
)

func main() {
	port        := getEnv("PORT", "3002")
	databaseURL := requireEnv("DATABASE_URL")

	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Fatalf("❌ Configuración de BD inválida: %v", err)
	}
	poolConfig.MaxConns = 10
	poolConfig.HealthCheckPeriod = 30 * time.Second

	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("❌ No se pudo conectar a la BD: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("❌ BD no responde: %v", err)
	}
	log.Println("✅ Conectado a PostgreSQL (Neon)")

	groupRepo    := postgres.NewGroupRepository(pool)
	groupService := application.NewGroupService(groupRepo)
	router       := httpinfra.NewRouter(groupService)

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("🚀 Group Service escuchando en http://%s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("❌ Error arrancando servidor: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("❌ Variable de entorno requerida no encontrada: %s", key)
	}
	return v
}
