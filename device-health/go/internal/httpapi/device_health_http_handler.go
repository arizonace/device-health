package httpapi

import "net/http"

type DeviceHealthHttpHandler interface {
	recordReading(http.ResponseWriter, *http.Request)
	findCurrentReading(http.ResponseWriter, *http.Request)
	getReadingRange(http.ResponseWriter, *http.Request)
	getDeviceHealth(http.ResponseWriter, *http.Request)
	getServiceHealth(http.ResponseWriter, *http.Request)
}
