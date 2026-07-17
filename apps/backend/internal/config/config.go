package config

import (
	"fmt"
	"os"
)

type DB struct {
	Host, Port, Name, User, Password string
}

type Config struct {
	Env         string
	APIToken    string
	BackendPort string
	DB          DB
}

func (c Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DB.User, c.DB.Password, c.DB.Host, c.DB.Port, c.DB.Name)
}

func req(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("falta variable de entorno %s", key)
	}
	return v, nil
}

func Load() (Config, error) {
	var c Config
	var err error
	c.Env = os.Getenv("SGG_ENV")
	if c.Env == "" {
		c.Env = "dev"
	}
	if c.APIToken, err = req("SGG_API_TOKEN"); err != nil {
		return c, err
	}
	c.BackendPort = os.Getenv("SGG_BACKEND_PORT")
	if c.BackendPort == "" {
		c.BackendPort = "8080"
	}
	for _, f := range []struct {
		key string
		dst *string
	}{
		{"SGG_DB_HOST", &c.DB.Host},
		{"SGG_DB_PORT", &c.DB.Port},
		{"SGG_DB_NAME", &c.DB.Name},
		{"SGG_DB_USER", &c.DB.User},
		{"SGG_DB_PASSWORD", &c.DB.Password},
	} {
		if *f.dst, err = req(f.key); err != nil {
			return c, err
		}
	}
	return c, nil
}
