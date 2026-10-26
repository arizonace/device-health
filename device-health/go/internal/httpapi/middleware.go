package httpapi

import (
	"context"
	"net/http"
	"reflect"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

type correlationIDKey struct{}

type callCountKey struct{}

func withCorrelationIDAndCallCount(ctx context.Context, id string, callCount uint64) context.Context {
	return context.WithValue(context.WithValue(ctx, correlationIDKey{}, id), callCountKey{}, callCount)
}

type MuxWrapper struct {
	mux                 *http.ServeMux
	logger              util.ServiceLogger
	createdTime         time.Time
	wrapperID           string
	counter             atomic.Uint64
	unroutedHandlerFunc http.HandlerFunc
}

func NewMux(handler *ServiceHandler) *MuxWrapper {
	mux := newMuxHandler(handler)
	unroutedHandlerFunc := handler.Unrouted
	createdTime := time.Now().UTC()
	wrapperID := createdTime.Format(time.RFC3339Nano)
	wrapper := MuxWrapper{mux: mux, logger: handler.logger, createdTime: createdTime, wrapperID: wrapperID, unroutedHandlerFunc: unroutedHandlerFunc}
	return &wrapper
}

func (m *MuxWrapper) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	counter := m.counter.Add(1)
	correlationID := m.wrapperID + "-" + strconv.Itoa(int(counter)+1000000)
	r = r.WithContext(withCorrelationIDAndCallCount(r.Context(), correlationID, counter))

	// Check for redirects
	handler, _ := m.mux.Handler(r)
	if reflect.TypeOf(handler).String() == "*http.redirectHandler" {
		m.unroutedHandlerFunc(w, r)
	} else {
		m.mux.ServeHTTP(w, r)
	}
	duration := time.Since(start)
	m.logger.Printf("request_id=%s method=%s route=%s status=%d duration=%v", correlationID, r.Method, r.URL.Path, counter, duration)
}
