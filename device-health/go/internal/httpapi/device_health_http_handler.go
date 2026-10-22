package httpapi

import "net/http"

type DeviceHealthHttpHandler interface {
	RecordReading(http.ResponseWriter, *http.Request)
	FindCurrentReading(http.ResponseWriter, *http.Request)
	GetReadingRange(http.ResponseWriter, *http.Request)
	GetDeviceHealth(http.ResponseWriter, *http.Request)
	GetServiceHealth(http.ResponseWriter, *http.Request)
	Unrouted(http.ResponseWriter, *http.Request)
}
