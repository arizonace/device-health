package main

import (
	"context"
	"net/http"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/config"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/httpapi"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/postgres"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

func main() {
	clock := util.NowUTC
	logger := util.NewStdErrLogger()
	settingsProvider := config.NewConfFileManager(logger)
	store, err := postgres.NewReadingStore(context.Background(), nil, logger)
	if err != nil {
		logger.Fatal(err)
	}
	service, err := app.NewService(store, settingsProvider, clock)
	if err != nil {
		logger.Fatal(err)
	}
	handler := httpapi.NewServiceHandler(service, logger)
	mux := httpapi.NewMux(handler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	err = server.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
