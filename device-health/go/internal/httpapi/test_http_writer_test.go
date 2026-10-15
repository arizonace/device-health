package httpapi

import (
	"net/http"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

type TestHttpWriter struct {
	Logger      *testutil.CaptureLogger
	HeaderItems *http.Header
	Code        int
}

func NewTestHttpWriter(logger *testutil.CaptureLogger) *TestHttpWriter {
	headerItems := make(http.Header)
	return &TestHttpWriter{Logger: logger, HeaderItems: &headerItems, Code: -1}
}

func (t *TestHttpWriter) Header() http.Header {
	t.Logger.Printf("Header called")
	return http.Header{}
}

func (t *TestHttpWriter) Write(bytes []byte) (int, error) {
	t.Logger.Printf("Write called with %s", string(bytes))
	return len(bytes), nil
}

func (t *TestHttpWriter) WriteHeader(v int) {
	t.Code = v
	t.Logger.Printf("WriteHeader called with %d", v)
}
