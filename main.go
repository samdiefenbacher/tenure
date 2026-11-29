package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/samdiefenbacher/sams-lms/internal/auth"
	"github.com/samdiefenbacher/sams-lms/internal/server"
	"github.com/samdiefenbacher/sams-lms/internal/store"
	"github.com/samdiefenbacher/sams-lms/web"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	log.SetOutput(os.Stdout) // only real errors go to stderr (see server/errlog.go)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://lms:lms@localhost:5432/lms?sslmode=disable"
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer st.Close()
	st.ResetStuckGenerations(ctx)

	password := os.Getenv("APP_PASSWORD")
	if password == "" {
		log.Println("WARNING: APP_PASSWORD is not set — the app is open to anyone who can reach it")
	}
	a := auth.New(password, os.Getenv("SESSION_SECRET"), os.Getenv("RAILWAY_ENVIRONMENT") != "")

	dist, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		log.Fatal(err)
	}
	srv := server.New(st, a, server.Config{
		AnthropicKey: os.Getenv("ANTHROPIC_API_KEY"),
		OpenAIKey:    os.Getenv("OPENAI_API_KEY"),
		ClaudeModel:  env("CLAUDE_MODEL", "claude-opus-5-5"),
		OpenAIModel:  env("OPENAI_MODEL", "gpt-5"),
	}, dist)
	if err := srv.SeedIfEmpty(ctx); err != nil {
		log.Printf("seed: %v", err)
	}

	addr := ":" + env("PORT", "8080")
	hs := &http.Server{Addr: addr, Handler: srv.Routes(), ReadHeaderTimeout: 15 * time.Second}
	go func() {
		log.Printf("Sam's LMS listening on %s", addr)
		if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	hs.Shutdown(shutdown)
}
