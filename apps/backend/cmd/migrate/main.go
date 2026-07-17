package main

import (
	"context"
	"log"
	"os"

	"sgg-backend/internal/config"
	"sgg-backend/internal/db"
	"sgg-backend/internal/migrate"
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

	dir := os.Getenv("SGG_MIGRATIONS_DIR")
	if dir == "" {
		dir = "/migrations"
	}
	all, err := migrate.LoadDir(os.DirFS(dir))
	if err != nil {
		log.Fatalf("cargar migraciones: %v", err)
	}
	done, err := migrate.Apply(ctx, pool, all)
	log.Printf("migraciones aplicadas: %d", len(done))
	for _, n := range done {
		log.Printf("  + %s", n)
	}
	if err != nil {
		log.Fatalf("aplicar migraciones: %v", err)
	}
}
