package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"google-profile-open/internal/config"
	"google-profile-open/internal/database"
	"google-profile-open/internal/handler"
	"google-profile-open/internal/middleware"
	"google-profile-open/internal/repository"
	"google-profile-open/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	db, sqlDB, err := database.NewGorm(cfg)
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	repo := repository.NewGoogleProfileRepository(db)
	svc := service.NewGoogleProfileService(repo, cfg)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLogger())
	r.Use(middleware.ErrorHandler())

	h := handler.NewGoogleProfileHandler(svc)
	h.RegisterRoutes(r)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
