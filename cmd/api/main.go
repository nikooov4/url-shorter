package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"url-shorter/internal/config"
	"url-shorter/internal/pkg/shortkey"
	pgrepo "url-shorter/internal/repository/postgres"
	"url-shorter/internal/service"
	"url-shorter/internal/storage/postgres"
	"url-shorter/internal/transport/httpapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := postgres.New(context.Background(), postgres.Config{
		DSN:             cfg.DatabaseURL,
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: cfg.DBConnMaxLifetime,
		ConnMaxIdleTime: cfg.DBConnMaxIdleTime,
		PingTimeout:     cfg.DBPingTimeout,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	userRepo := pgrepo.NewUserRepo(db)
	usersH := httpapi.NewUsersHandler(userRepo)
	urlRepo := pgrepo.NewURLRepo(db)
	keyGen := shortkey.New()
	urlSvc := service.NewURLService(urlRepo, keyGen)
	urlH := httpapi.NewURLHandler(urlSvc, cfg.BaseURL)

	mux.HandleFunc("/api/v1/users", usersH.CreateUser)
	mux.HandleFunc("/api/v1/shorten", urlH.Shorten)
	mux.HandleFunc("/", urlH.Redirect)

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.HTTPPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(done)

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-done
	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)

}
