package main

import (
	"context"
	"log"

	"sgg-backend/internal/config"
	"sgg-backend/internal/db"
	"sgg-backend/internal/httpserver"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DSN())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	r := httpserver.New(cfg, pool)
	addr := ":" + cfg.BackendPort
	log.Printf("SGG backend escuchando en %s (env=%s)", addr, cfg.Env)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
