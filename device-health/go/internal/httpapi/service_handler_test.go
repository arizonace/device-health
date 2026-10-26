package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

func compareRecordReadingResults(t *testing.T, c *recordReadingCase, w *httptest.ResponseRecorder) string {
	t.Helper()
	body := w.Body.String()
	if w.Code == c.wantCode {
		if w.Code == http.StatusCreated {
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
	{"Nice-Device-1.0", "nice-device", "{\"temperature\":1.0}", http.StatusCreated, 1.0},
	{"Negative-1.0", "nice-device", "{\"temperature\":-1.0}", http.StatusCreated, -1.0},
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
			handler.RecordReading(w, req) // direct call to the handler.

			body := compareRecordReadingResults(t, &c, w)
			logRecordingWithBody(t, w, logger, body)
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
			mux := newMuxHandler(handler)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			body := compareRecordReadingResults(t, &c, w)
			logRecordingWithBody(t, w, logger, body)
		})
	}
}

const findReadingPattern = "/devices/{deviceName}/reading"

type requestCase struct {
	deviceName string
	method     string
	pattern    string
	serviceErr error
}

type findReadingCase struct {
	name            string
	rc              requestCase
	wantCode        int
	wantTemperature float64
}

var findReadingCases = []findReadingCase{
	{"NiceReading", requestCase{"nice-device", "GET", findReadingPattern, nil}, http.StatusOK, 40},
	{"Missing reading from service", requestCase{"nice-device", "GET", findReadingPattern, app.ErrReadingNotFound}, ReadingNotFoundCode, 0},
	{"MissingReading", requestCase{"missing-device", "GET", findReadingPattern, nil}, ReadingNotFoundCode, 0},
	{"BadDeviceName", requestCase{"-bad-device", "GET", findReadingPattern, nil}, ValidationErrorCode, 0},
	{"BadConfig", requestCase{"nice-device", "GET", findReadingPattern, app.ErrConfigurationUnavailable}, ConfigurationUnavailableCode, 0},
	{"BadDatabase", requestCase{"nice-device", "GET", findReadingPattern, app.ErrDatabaseUnavailable}, DatabaseUnavailableCode, 0},
}

func prepDeviceNameRequest(t *testing.T, directCall bool, rc requestCase, service *testutil.AppTestService) *http.Request {
	t.Helper()
	path := strings.Replace(rc.pattern, "{deviceName}", rc.deviceName, -1)
	req, err := http.NewRequest("GET", path, strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}

	// The following prep is done by the mux and is required for direct calls
	if directCall {
		req.Pattern = rc.method + " " + rc.pattern
		if strings.Contains(rc.pattern, "{deviceName}") {
			req.SetPathValue("deviceName", rc.deviceName)
		}
	}

	if rc.serviceErr != nil {
		service.ServiceErr = rc.serviceErr
	}
	testutil.SetAppErrors(app.ErrConfigurationUnavailable, app.ErrReadingNotFound, app.ErrReadingTimestampConflict, app.ErrDatabaseUnavailable, app.ErrUnclassifiedDatabaseError, app.ErrServiceInternalError)
	testutil.SimpleReadingRangeTester.PrepStore(service.Store)
	return req
}

func getBodyReadingTemperature(t *testing.T, body string) float64 {
	t.Helper()
	rDto := ReadingDTO{}
	err := json.NewDecoder(strings.NewReader(body)).Decode(&rDto)
	if err != nil {
		t.Logf("Error [%v] parsing ReadingDTO from body: %v", err, body)
	}
	return rDto.Reading.Temperature
}

func TestFindReading(t *testing.T) {
	for _, c := range findReadingCases {
		t.Run(c.name, func(t *testing.T) {
			logger := testutil.NewCaptureLogger()
			service := testutil.NewAppTestService()
			req := prepDeviceNameRequest(t, true, c.rc, service)
			w := httptest.NewRecorder()
			handler := NewServiceHandler(service, logger)
			handler.FindCurrentReading(w, req)

			body := w.Body.String()
			if c.wantCode == w.Code {
				if c.wantCode == http.StatusOK {
					bodyTemperature := getBodyReadingTemperature(t, body)
					if c.wantTemperature != bodyTemperature {
						t.Errorf("FindReading got %v, want %v", bodyTemperature, c.wantTemperature)
					}
				}
			} else {
				t.Errorf("want code %d, got %d", c.wantCode, w.Code)
			}
			logRecordingWithBody(t, w, logger, body)
		})
	}
}

func TestFindReadingMux(t *testing.T) {
	for _, c := range findReadingCases {
		t.Run(c.name, func(t *testing.T) {
			logger := testutil.NewCaptureLogger()
			service := testutil.NewAppTestService()
			req := prepDeviceNameRequest(t, false, c.rc, service)
			w := httptest.NewRecorder()
			handler := NewServiceHandler(service, logger)
			mux := newMuxHandler(handler)
			mux.ServeHTTP(w, req)

			body := w.Body.String()
			if c.wantCode == w.Code {
				if c.wantCode == http.StatusOK {
					bodyTemperature := getBodyReadingTemperature(t, body)
					if c.wantTemperature != bodyTemperature {
						t.Errorf("FindReading got %v, want %v", bodyTemperature, c.wantTemperature)
					}
				}
			} else {
				t.Errorf("want code %d, got %d", c.wantCode, w.Code)
			}
			logRecordingWithBody(t, w, logger, body)
		})
	}
}
