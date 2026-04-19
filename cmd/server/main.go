package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ustithegod/warehouse-control/internal/config"
	"github.com/ustithegod/warehouse-control/internal/lib/sl"
	historyrepo "github.com/ustithegod/warehouse-control/internal/repository/history"
	itemrepo "github.com/ustithegod/warehouse-control/internal/repository/item"
	authservice "github.com/ustithegod/warehouse-control/internal/service/auth"
	historyservice "github.com/ustithegod/warehouse-control/internal/service/history"
	itemservice "github.com/ustithegod/warehouse-control/internal/service/item"
	transporthttp "github.com/ustithegod/warehouse-control/internal/transport/http"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/logger"
)

func main() {
	cfg := config.MustLoad()

	log, err := logger.InitLogger(
		logger.SlogEngine,
		cfg.App.Name,
		cfg.Logger.Env,
		logger.WithLevel(logger.InfoLevel),
		logger.WithRotation(cfg.Logger.Filename, cfg.Logger.MaxSize, cfg.Logger.MaxBackups, cfg.Logger.MaxAge),
	)
	if err != nil {
		panic("failed to init logger: " + err.Error())
	}

	db, err := dbpg.New(cfg.DB.DSN, nil, &dbpg.Options{
		MaxOpenConns:    cfg.DB.MaxOpenConns,
		MaxIdleConns:    cfg.DB.MaxIdleConns,
		ConnMaxLifetime: cfg.DB.ConnMaxLifetime,
	})
	if err != nil {
		log.Error("failed to initialize db connection", sl.Err(err))
		panic("failed to initialize db connection: " + err.Error())
	}
	defer closeDB(log, db)

	itemRepository := itemrepo.NewRepository(db)
	historyRepository := historyrepo.NewRepository(db)
	actorSetter := historyrepo.TxSetter{}

	auth := authservice.NewService(cfg.JWT.Secret, cfg.JWT.TTL)
	items := itemservice.NewService(db, itemRepository, actorSetter)
	history := historyservice.NewService(historyRepository)

	router := transporthttp.NewRouter(auth, items, items, items, items, items, history, log, cfg.App.Env)
	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Info("http server starting", logger.String("address", cfg.HTTP.Address))

	errCh := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Error("http server stopped with error", sl.Err(err))
	case sig := <-sigCh:
		log.Info("shutdown signal received", logger.String("signal", sig.String()))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("failed to shutdown http server", sl.Err(err))
	}
}

func closeDB(log logger.Logger, db *dbpg.DB) {
	if db == nil {
		return
	}

	if err := db.Master.Close(); err != nil {
		log.Error("failed to close db", sl.Err(err))
	}
}
