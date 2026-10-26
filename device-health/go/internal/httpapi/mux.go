package httpapi

import (
	"net/http"
)

func newMuxHandler(handler DeviceHealthHttpHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /devices/{deviceName}/readings", handler.RecordReading)
	mux.HandleFunc("GET /devices/{deviceName}/reading", handler.FindCurrentReading)
	mux.HandleFunc("GET /devices/{deviceName}/readings", handler.GetReadingRange)
	mux.HandleFunc("GET /devices/{deviceName}/health", handler.GetDeviceHealth)
	mux.HandleFunc("GET /health", handler.GetServiceHealth)
	mux.HandleFunc("/", handler.Unrouted)
	return mux
}
