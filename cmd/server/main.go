// Command server runs Erastack.
//
//	server              start the server
//	server healthcheck  exit 0 if the running server is healthy
//	server backup       write a backup of the data to standard output
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/dp9v/erastack-game/internal/auth"
	"github.com/dp9v/erastack-game/internal/limits"
	"github.com/dp9v/erastack-game/internal/server"
	"github.com/dp9v/erastack-game/internal/store"
	"github.com/dp9v/erastack-game/web"
)

// These are set when the image is built, see the Dockerfile. The values here are
// those of a build without it.
var (
	version = "dev"
	release = "" // this release, or the one a snapshot comes after
	commit  = "unknown"
	builtAt = "unknown"
)

func main() {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	var err error
	switch command {
	case "serve":
		err = serve()
	case "healthcheck":
		err = healthcheck()
	case "backup":
		err = store.Backup(env("DATA_DIR", "data"), os.Stdout)
	default:
		err = fmt.Errorf("unknown command %q", command)
	}
	if err != nil {
		slog.Error(command, "err", err)
		os.Exit(1)
	}
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func healthcheck() error {
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + env("PORT", "8080") + "/api/health")
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New(res.Status)
	}
	return nil
}

func publicURL() string {
	return strings.TrimRight(env("PUBLIC_URL", "http://localhost:"+env("PORT", "8080")), "/")
}

func createAdmin(st *store.Store) error {
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		return nil
	}
	name := env("ADMIN_USERNAME", "admin")
	u, err := st.UserByName(name)
	if err == nil {
		if !u.Admin {
			slog.Warn("ADMIN_USERNAME belongs to an ordinary user, no administrator was created", "username", name)
		}
		return nil // a password reset must survive restarts
	}
	if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if !auth.ValidUsername(name) || !auth.ValidPassword(password) {
		return errors.New("ADMIN_USERNAME needs 3 to 30 letters or digits, ADMIN_PASSWORD at least 8 characters")
	}
	_, err = st.CreateUser(name, auth.HashPassword(password), true, time.Now())
	if err == nil {
		slog.Info("administrator created", "username", name)
	}
	return err
}

func serve() error {
	lim, err := limits.FromEnv(os.Getenv)
	if err != nil {
		return err
	}
	dist, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}
	cfg := server.Config{
		DataDir: env("DATA_DIR", "data"), PublicURL: publicURL(), TrustProxy: os.Getenv("TRUST_PROXY") == "true",
		Limits: lim, Web: dist,
		Build: server.Build{Version: version, Release: release, Commit: commit, BuiltAt: builtAt},
	}
	cfg.Providers = auth.Providers(os.Getenv, cfg.PublicURL)
	st, err := store.Open(cfg.DataDir, lim)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := createAdmin(st); err != nil {
		return err
	}
	app, err := server.New(cfg, st)
	if err != nil {
		return err
	}
	every, err := time.ParseDuration(env("SWEEP_INTERVAL", "30s"))
	if err != nil || every <= 0 {
		return errors.New("SWEEP_INTERVAL must be a duration such as 30s")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		tick := time.NewTicker(every)
		defer tick.Stop()
		for {
			app.Sweep(time.Now())
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()

	srv := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: app.Handler(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", srv.Addr, "url", cfg.PublicURL, "social_logins", len(cfg.Providers))
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(end)
	return nil
}
