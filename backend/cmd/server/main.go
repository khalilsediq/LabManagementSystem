// Command server is the Lab Management System backend. It runs the HTTP API and
// also bundles database bootstrap and migration subcommands so a single binary
// can set up and serve the system on an offline machine.
//
// Usage:
//
//	server                 run the HTTP API (auto-migrates if LMS_AUTO_MIGRATE=true)
//	server serve           same as above
//	server ensure-db       create the application database if it does not exist
//	server migrate up      apply all pending migrations
//	server migrate down    roll back the most recent migration
//	server migrate status  show migration status
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"labms/internal/config"
	"labms/internal/migrate"
	"labms/internal/repository/postgres"
	"labms/internal/service"
	transport "labms/internal/transport/http"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[lms] ")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}

	switch cmd {
	case "serve", "server":
		err = serve(cfg)
	case "ensure-db":
		err = ensureDB(cfg)
	case "migrate":
		err = runMigrate(cfg, args[1:])
	default:
		log.Fatalf("unknown command %q (want: serve | ensure-db | migrate up|down|status)", cmd)
	}
	if err != nil {
		log.Fatalf("%s: %v", cmd, err)
	}
}

// ensureDB creates the application database (via the maintenance DB) if missing.
func ensureDB(cfg config.Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := postgres.Open(ctx, cfg.MaintenanceDSN())
	if err != nil {
		return err
	}
	defer db.Close()

	var exists bool
	if err := db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, cfg.DBName).Scan(&exists); err != nil {
		return err
	}
	if exists {
		log.Printf("database %q already exists", cfg.DBName)
		return nil
	}
	if !validIdent(cfg.DBName) {
		return fmt.Errorf("refusing to create database with unsafe name %q", cfg.DBName)
	}
	// CREATE DATABASE cannot be parameterized; the name is validated above.
	if _, err := db.ExecContext(ctx, `CREATE DATABASE "`+cfg.DBName+`"`); err != nil {
		return err
	}
	log.Printf("created database %q", cfg.DBName)
	return nil
}

func runMigrate(cfg config.Config, sub []string) error {
	action := "up"
	if len(sub) > 0 {
		action = sub[0]
	}
	ctx := context.Background()
	db, err := postgres.Open(ctx, cfg.DSN())
	if err != nil {
		return err
	}
	defer db.Close()

	var out string
	switch action {
	case "up":
		out, err = migrate.Up(ctx, db)
	case "down":
		out, err = migrate.DownOne(ctx, db)
	case "reset":
		out, err = migrate.Reset(ctx, db)
	case "status":
		out, err = migrate.Status(ctx, db)
	default:
		return fmt.Errorf("unknown migrate action %q (want up|down|reset|status)", action)
	}
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func serve(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DSN())
	if err != nil {
		return err
	}
	defer db.Close()

	if cfg.AutoMigrate {
		out, err := migrate.Up(ctx, db)
		if err != nil {
			return fmt.Errorf("auto-migrate: %w", err)
		}
		log.Printf("migrations: %s", strings.TrimSpace(out))
	}

	deps := buildDeps(cfg, db)
	srv := transport.NewServer(deps)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second, // bound slow-read (Slowloris) on the body
		WriteTimeout:      30 * time.Second, // bound slow-read of the response
		IdleTimeout:       60 * time.Second, // reap idle keep-alive connections
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutCtx)
	}()

	log.Printf("listening on http://%s", cfg.HTTPAddr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Printf("server stopped")
	return nil
}

// buildDeps wires the repositories and services into the transport dependency
// set. This is the composition root where the three layers are connected.
func buildDeps(cfg config.Config, db *sql.DB) transport.Deps {
	patientRepo := postgres.NewPatientRepo(db)
	testRepo := postgres.NewTestRepo(db)
	panelRepo := postgres.NewPanelRepo(db)
	orderRepo := postgres.NewOrderRepo(db)
	resultRepo := postgres.NewResultRepo(db)

	return transport.Deps{
		CORSOrigin: cfg.CORSOrigin,
		Health:     func(ctx context.Context) error { return db.PingContext(ctx) },
		Patients:   service.NewPatientService(patientRepo),
		Tests:      service.NewTestService(testRepo),
		Panels:     service.NewPanelService(panelRepo),
		Orders:     service.NewOrderService(orderRepo, panelRepo, patientRepo),
		Results:    service.NewResultService(orderRepo, resultRepo),
		Reports:    service.NewReportService(orderRepo),
	}
}

func validIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		letter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if i == 0 {
			// PostgreSQL identifiers must start with a letter or underscore.
			if !(letter || r == '_') {
				return false
			}
			continue
		}
		if !(letter || r == '_' || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}
