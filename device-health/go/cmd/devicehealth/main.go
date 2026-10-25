package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/config"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/httpapi"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/postgres"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

const envAddressVar = "DEVICE_HEALTH_SERVER_ADDRESS"

func main() {
	var logger util.ServiceLogger = util.NewStdErrLogger()
	listenAddress, ok := os.LookupEnv(envAddressVar)
	if !ok || listenAddress == "" {
		logger.Fatal(fmt.Errorf("please set environment variable %s to the server listen address", envAddressVar))
	}

	clock := util.NowUTC
	settingsProvider := config.NewConfFileManager(logger)
	store, err := postgres.NewReadingStore(context.Background(), nil, logger)
	if err != nil {
		logger.Fatal(err)
	}
	defer store.Close()
	service, err := app.NewService(store, settingsProvider, clock)
	if err != nil {
		logger.Fatal(err)
	}
	handler := httpapi.NewServiceHandler(service, logger)
	mux := httpapi.NewMux(handler)

	server := &http.Server{
		Addr:              listenAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal(err)
	}
}
