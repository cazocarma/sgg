package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// authRemoteURL inyecta token como credencial x-access-token en repoURL cuando
// este es https y token no está vacío. En cualquier otro caso devuelve repoURL
// sin modificar (nunca hay que loguear el resultado: contiene el token).
func authRemoteURL(repoURL, token string) string {
	if token == "" || !strings.HasPrefix(repoURL, "https://") {
		return repoURL
	}
	rest := strings.TrimPrefix(repoURL, "https://")
	return "https://x-access-token:" + token + "@" + rest
}

// isGitRepo indica si dir ya es un working tree de git.
func isGitRepo(ctx context.Context, dir string) bool {
	if fi, err := os.Stat(dir + "/.git"); err == nil && fi.IsDir() {
		return true
	}
	_, err := run(ctx, dir, "git", "rev-parse", "--is-inside-work-tree")
	return err == nil
}

// ensureClone clona repoURL (con token inyectado) en dir si dir todavía no es
// un repo git. Si ya es un repo, no hace nada: se asume que el operador ya lo
// dejó configurado.
func ensureClone(ctx context.Context, dir, repoURL, token, branch string) error {
	if isGitRepo(ctx, dir) {
		return nil
	}
	log.Printf("clonando %s (branch=%s) en %s", repoURL, branch, dir)
	authURL := authRemoteURL(repoURL, token)
	out, err := run(ctx, ".", "git", "clone", "--branch", branch, authURL, dir)
	if err != nil {
		return fmt.Errorf("clone: %w\n%s", err, out)
	}
	return nil
}

func parseInterval(s string) time.Duration {
	if s == "" {
		return 300 * time.Second
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 60 {
		if err != nil {
			return 300 * time.Second
		}
		return 60 * time.Second
	}
	return time.Duration(n) * time.Second
}

func run(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func poll(ctx context.Context, dir, branch string) {
	if _, err := run(ctx, dir, "git", "fetch", "origin", branch); err != nil {
		log.Printf("fetch: %v", err)
		return
	}
	local, _ := run(ctx, dir, "git", "rev-parse", "HEAD")
	remote, _ := run(ctx, dir, "git", "rev-parse", "origin/"+branch)
	if local == remote {
		return
	}
	log.Printf("nuevo commit en %s: %s -> %s", branch, local, remote)
	if out, err := run(ctx, dir, "git", "pull", "--ff-only", "origin", branch); err != nil {
		log.Printf("pull: %v\n%s", err, out)
		return
	}
	out, err := run(ctx, dir, "docker", "compose",
		"-f", "docker-compose.yml", "-f", "docker-compose.prd.yml",
		"up", "-d", "--build")
	if err != nil {
		log.Printf("compose up: %v\n%s", err, out)
		return
	}
	log.Printf("deploy OK")
}

func main() {
	dir := os.Getenv("DEPLOYER_WORKDIR")
	branch := os.Getenv("DEPLOYER_BRANCH")
	if branch == "" {
		branch = "main"
	}
	repoURL := os.Getenv("DEPLOYER_REPO_URL")
	token := os.Getenv("DEPLOYER_GITHUB_TOKEN")
	interval := parseInterval(os.Getenv("DEPLOYER_INTERVAL_SECONDS"))
	log.Printf("deployer: dir=%s repo=%s branch=%s cada %s", dir, repoURL, branch, interval)

	ctx := context.Background()
	if err := ensureClone(ctx, dir, repoURL, token, branch); err != nil {
		log.Fatalf("clonar repo: %v", err)
	}

	t := time.NewTicker(interval)
	defer t.Stop()
	poll(ctx, dir, branch)
	for range t.C {
		poll(ctx, dir, branch)
	}
}
