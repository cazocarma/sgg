package config

import "testing"

func setEnv(t *testing.T) {
	t.Setenv("SGG_ENV", "dev")
	t.Setenv("SGG_API_TOKEN", "tok")
	t.Setenv("SGG_BACKEND_PORT", "8080")
	t.Setenv("SGG_DB_HOST", "db")
	t.Setenv("SGG_DB_PORT", "5432")
	t.Setenv("SGG_DB_NAME", "sgg")
	t.Setenv("SGG_DB_USER", "sgg_app")
	t.Setenv("SGG_DB_PASSWORD", "p")
}

func TestLoadOK(t *testing.T) {
	setEnv(t)
	c, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.APIToken != "tok" || c.DB.Host != "db" || c.BackendPort != "8080" {
		t.Fatalf("unexpected config: %+v", c)
	}
	want := "postgres://sgg_app:p@db:5432/sgg?sslmode=disable"
	if c.DSN() != want {
		t.Fatalf("DSN got %q want %q", c.DSN(), want)
	}
}

func TestLoadMissingToken(t *testing.T) {
	setEnv(t)
	t.Setenv("SGG_API_TOKEN", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when SGG_API_TOKEN is empty")
	}
}
