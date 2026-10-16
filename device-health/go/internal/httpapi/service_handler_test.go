package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

func logRecording(t *testing.T, w *httptest.ResponseRecorder, logger *testutil.CaptureLogger, body string) {
	t.Helper()
	t.Logf("Code: %v", w.Code)
	t.Logf("Header: %v", w.Header())
	t.Logf("Body: %v", body)
	t.Logf("Messages: %v", strings.Join(logger.Messages(), "; "))

	eDto := ErrorDTO{}
	err := json.NewDecoder(strings.NewReader(body)).Decode(&eDto)
	if err == nil && (eDto != ErrorDTO{}) {
		t.Logf("Response: %+v", eDto)
	}
	rDto := ReadingDTO{}
	err = json.NewDecoder(strings.NewReader(body)).Decode(&rDto)
	if err == nil && (rDto != ReadingDTO{}) {
		t.Logf("Response: %+v", rDto)
	}
}

func compareRecordReadingResults(t *testing.T, c *recordReadingCase, w *httptest.ResponseRecorder) string {
	t.Helper()
	body := w.Body.String()
	if w.Code == c.wantCode {
		if w.Code == http.StatusOK {
			dto := ReadingDTO{}
			decoder := json.NewDecoder(strings.NewReader(body))
			decoder.DisallowUnknownFields()
			err := decoder.Decode(&dto)
			if err != nil {
				t.Fatalf("Error [%v] decoding result body.", err)
			}
			if dto.Reading.Temperature != c.wantTemperature {
				t.Errorf("Reading temperature got %v, want %v from [%+v]", dto.Reading.Temperature, c.wantTemperature, dto)
			}
		}
	} else {
		if w.Code == 307 && c.device == "" {
			// special case, not a failure.
			// "//" in url path for empty deviceName got normalized down to "/" and triggered a different route by ServeHTTP.
		} else {
			t.Errorf("got %d, want %d", w.Code, c.wantCode)
		}
	}
	return body
}

type recordReadingCase struct {
	name            string
	device          string
	body            string
	wantCode        int
	wantTemperature float64
}

var recordReadingCases = []recordReadingCase{
	{"Nice-Device-1.0", "nice-device", "{\"temperature\":1.0}", http.StatusOK, 1.0},
	{"Negative-1.0", "nice-device", "{\"temperature\":-1.0}", http.StatusOK, -1.0},
	{"-bad-name", "-bad-device-name", "{\"temperature\":1.0}", ValidationErrorCode, 0},
	{"has space", "has space", "{\"temperature\":1.0}", ValidationErrorCode, 0},
	{"Empty Device Name", "", "{\"temperature\":1.0}", ValidationErrorCode, 1.0},
	{"Spaced Device Name", " nice-device ", "{\"temperature\":1.0}", ValidationErrorCode, 1.0},
	{"Space Device Name", " ", "{\"temperature\":1.0}", ValidationErrorCode, 1.0},
	{"minus space", "nice-device", "{\"temperature\":- 1.0}", ValidationErrorCode, 0},
	{"misspelled temperatur", "nice-device", "{\"temperatur\":1.0}", ValidationErrorCode, 0},
	{"NaN", "nice-device", "{\"temperature\":NaN}", ValidationErrorCode, 0},
	{"Inf", "nice-device", "{\"temperature\":Inf}", ValidationErrorCode, 0},
}

func prepRecordReadingRequest(t *testing.T, device string, body string, directCall bool) *http.Request {
	t.Helper()
	path := fmt.Sprintf("/devices/%s/readings", device)
	req, err := http.NewRequest("POST", path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/json") // Tests work without doing this, but it is proper.

	// The following prep is done by the mux and is required for the direct call
	if directCall {
		req.Pattern = "POST /devices/{deviceName}/readings"
		req.SetPathValue("deviceName", device)
	}
	return req
}

func TestRecordReadingDirect(t *testing.T) {
	for _, c := range recordReadingCases {
		t.Run(c.name, func(t *testing.T) {
			req := prepRecordReadingRequest(t, c.device, c.body, true)
			logger := testutil.NewCaptureLogger()
			service := testutil.NewAppTestService()
			handler := NewServiceHandler(service, logger)
			w := httptest.NewRecorder()
			handler.recordReading(w, req) // direct call to the handler.

			body := compareRecordReadingResults(t, &c, w)
			logRecording(t, w, logger, body)
		})
	}
}

func TestRecordReadingMux(t *testing.T) {
	for _, c := range recordReadingCases {
		t.Run(c.name, func(t *testing.T) {
			req := prepRecordReadingRequest(t, c.device, c.body, false)
			logger := testutil.NewCaptureLogger()
			service := testutil.NewAppTestService()
			handler := NewServiceHandler(service, logger)
			mux := NewMux(handler)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			body := compareRecordReadingResults(t, &c, w)
			logRecording(t, w, logger, body)
		})
	}
}
