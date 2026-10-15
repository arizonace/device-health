package httpapi

import (
	"net/http"
)

func NewMux(handler DeviceHealthHttpHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /devices/{deviceName}/readings", handler.recordReading)
	mux.HandleFunc("GET /devices/{deviceName}/reading", handler.findCurrentReading)
	mux.HandleFunc("GET /devices/{deviceName}/readings", handler.getReadingRange)
	mux.HandleFunc("GET /devices/{deviceName}/health", handler.getDeviceHealth)
	mux.HandleFunc("GET /health", handler.getServiceHealth)
	return mux
}
