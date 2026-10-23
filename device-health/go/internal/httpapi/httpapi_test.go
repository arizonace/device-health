package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

const HttpOkNoError ErrorCode = "200"
const HttpCreatedNoError ErrorCode = "201"
const TempRedirectNoError ErrorCode = "307"

func (e ErrorCode) HttpCode() int {
	switch e {
	case HttpOkNoError:
		return http.StatusOK
	case HttpCreatedNoError:
		return http.StatusCreated
	case TempRedirectNoError:
		return http.StatusTemporaryRedirect
	default:
		return e.Code()
	}
}

const (
	RecordReadingPattern      = "/devices/{deviceName}/readings"
	FindCurrentReadingPattern = "/devices/{deviceName}/reading"
	GetReadingRangePattern    = "/devices/{deviceName}/readings"
	GetDeviceHealthPattern    = "/devices/{deviceName}/health"
	GetServiceHealthPattern   = "/health"

	NiceDeviceString       = "nice-device"
	MissingDeviceString    = "missing-device"
	BadDeviceString        = "-bad-device"
	EmptyDeviceString      = ""
	WsDeviceString         = " "
	WsPrefixDeviceString   = " nice-device"
	WsSuffixDeviceString   = "nice-device "
	WsSurroundDeviceString = " nice-device "
	WsInDeviceString       = "nice device"

	BodyTemperature1p1          = "{\"temperature\":1.1}"
	BodyTemperature1p           = "{\"temperature\":1.}"
	BodyTemperatureP1           = "{\"temperature\":.1}"
	BodyTemperature1            = "{\"temperature\":1}"
	BodyTemperatureNeg1p1       = "{\"temperature\":-1.1}"
	BodyTemperatureNegP1        = "{\"temperature\":-.1}"
	BodyTemperatureNegS1p1      = "{\"temperature\":- 1.1}"
	BodyTemperatureNegSP1       = "{\"temperature\":- .1}"
	BodyTemperature1p1SInside   = "{\"temperature\":1.1 }"
	BodyTemperature1p1SOutside  = "{\"temperature\":1.1} "
	TwoBodyTemperatures1p1      = "{\"temperature\":1.1}{\"temperature\":1.1}"
	BodyTemperature1p1PlusH1    = "{\"temperature\":1.1} <h1>Hello World</h1>"
	BodyTemperature1p1Humidity8 = "{\"temperature\":1.1,\"humidity\":8}"
)

func urlEncodeReverseOrderTimeRange(timeRange domain.TimeRange) string {
	return fmt.Sprintf("?to=%s&from=%s", url.PathEscape(timeRange.ToInclusive().String()), url.PathEscape(timeRange.FromInclusive().String()))
}

func urlEncodeReverseTimeRange(timeRange domain.TimeRange) string {
	return fmt.Sprintf("?from=%s&to=%s", url.PathEscape(timeRange.ToInclusive().String()), url.PathEscape(timeRange.FromInclusive().String()))
}

func urlEncodeReverseOrderReverseTimeRange(timeRange domain.TimeRange) string {
	return fmt.Sprintf("?to=%s&from=%s", url.PathEscape(timeRange.FromInclusive().String()), url.PathEscape(timeRange.ToInclusive().String()))
}

func urlEncodeQueryParam(delimiter string, param string, value string) string {
	return fmt.Sprintf("%s%s=%s", delimiter, url.QueryEscape(param), url.QueryEscape(value))
}

func logRecordingWithBody(t *testing.T, w *httptest.ResponseRecorder, logger *testutil.CaptureLogger, body string) {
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

func callCounts(rr int, fcr int, grr int, gdh int, ping int, gsh int) *testutil.ServiceCallCounter {
	return testutil.NewServiceCallCounter(rr, fcr, grr, gdh, ping, gsh, 0)
}

func callsToUnrouted(u int) *testutil.ServiceCallCounter {
	return testutil.NewServiceCallCounter(0, 0, 0, 0, 0, 0, u)
}

func callArgs(checkDevice bool, deviceString string, checkTemperature bool, temperatureValue float64, checkTimeRange bool, timeRange *domain.TimeRange) *testutil.ServiceCallArgsChecker {
	return testutil.NewServiceCallArgsCheckerFromData(checkDevice, deviceString, checkTemperature, temperatureValue, checkTimeRange, timeRange)
}

func prepSettingsMaxTemp38(t *testing.T, m *MuxServeHttpCase, service *testutil.AppTestService) {
	service.Config.WithSettings(testutil.NormalSettingsValues.WithTemperatures(0, 38).AsSettings())
}

func checkReadingDTO(t *testing.T, decoder *json.Decoder, m *MuxServeHttpCase) {
	t.Helper()
	bodyDto := ReadingDTO{}
	err := decoder.Decode(&bodyDto)
	if err != nil {
		t.Fatalf("error [%v] decoding reading from body", err)
	}

	if m.checkerData != nil {
		mDto := m.checkerData
		if bodyDto != mDto {
			t.Errorf("checking: expected %v, got %v", mDto, bodyDto)
		}
	} else {
		t.Error("Missing checker data")
	}

	err = decoder.Decode(&bodyDto)
	if !errors.Is(err, io.EOF) {
		t.Errorf("Error %v instead of EOF after expected body", err)
	}
}

type countMinMax struct {
	count int
	min   float64
	max   float64
}

func newCountMinMax(count int, min float64, max float64) countMinMax {
	return countMinMax{count: count, min: min, max: max}
}

func readingsCountMinMax(readings []ReadingValueDTO) countMinMax {
	count := len(readings)
	minTemp := math.MaxFloat64
	maxTemp := -math.MaxFloat64
	for _, reading := range readings {
		if reading.Temperature < minTemp {
			minTemp = reading.Temperature
		}
		if reading.Temperature > maxTemp {
			maxTemp = reading.Temperature
		}
	}
	return newCountMinMax(count, minTemp, maxTemp)
}

func checkReadingRangeDTO(t *testing.T, decoder *json.Decoder, m *MuxServeHttpCase) {
	t.Helper()
	bodyDto := ReadingRangeDTO{}
	err := decoder.Decode(&bodyDto)
	if err != nil {
		t.Fatalf("error [%v] decoding reading range from body", err)
	}

	if m.checkerData != nil {
		bodyCountMinMax := readingsCountMinMax(bodyDto.Readings)
		if bodyCountMinMax != m.checkerData {
			t.Errorf("got reading-range-count-min-max %v, want %v", bodyCountMinMax, m.checkerData)
		}
	} else {
		t.Error("Missing checker data")
	}
}

func newDeviceHealthDtoNoReading(device string, status string) DeviceHealthDTO {
	return DeviceHealthDTO{Device: device, Status: status, LastReadingIfKnown: nil}
}

func newDeviceHealthDtoWithReading(device string, status string, temperature float64, timestamp string) DeviceHealthDTO {
	return DeviceHealthDTO{Device: device, Status: status, LastReadingIfKnown: &ReadingValueDTO{Temperature: temperature, Timestamp: timestamp}}
}

func checkDeviceHealthDTO(t *testing.T, decoder *json.Decoder, m *MuxServeHttpCase) {
	t.Helper()
	bodyDto := DeviceHealthDTO{}
	err := decoder.Decode(&bodyDto)
	if err != nil {
		t.Fatalf("error [%v] decoding device health from body", err)
	}

	if m.checkerData != nil {
		mDto := m.checkerData.(DeviceHealthDTO)
		if !bodyDto.equals(mDto) {
			t.Errorf("checking: expected %v, got %v", mDto.String(), bodyDto.String())
		}
	} else {
		t.Error("Missing checker data")
	}
}

func newServiceHealthDto(serviceStatus string, databaseStatus string, hasStationID bool) ServiceHealthDTO {
	var pStationID *string = nil
	if hasStationID {
		stationID := testutil.NormalSettings.StationIdentifier().String()
		pStationID = &stationID
	}

	return ServiceHealthDTO{
		ServiceStatus:     serviceStatus,
		StationIdentifier: pStationID,
		Now:               testutil.BaseTimestamp.String(),
		UptimeSeconds:     0,
		DatabaseStatus:    databaseStatus,
		ResponsesAnswered: 1,
	}
}

func checkServiceHealthDTO(t *testing.T, decoder *json.Decoder, m *MuxServeHttpCase) {
	t.Helper()
	bodyDto := ServiceHealthDTO{}
	err := decoder.Decode(&bodyDto)
	if err != nil {
		t.Fatalf("error [%v] decoding service health from body", err)
	}

	if m.checkerData != nil {
		mDto := m.checkerData.(ServiceHealthDTO)
		if !bodyDto.equals(mDto) {
			t.Errorf("checking: expected %v, got %v", mDto, bodyDto)
		}
	} else {
		t.Error("Missing checker data")
	}
}

func checkErrorCode(t *testing.T, decoder *json.Decoder, m *MuxServeHttpCase) {
	t.Helper()
	bodyDto := ErrorResponseDTO{}
	err := decoder.Decode(&bodyDto)
	if err != nil {
		t.Fatalf("error [%v] decoding error response from body", err)
	}

	if bodyDto.Error.Code != m.wantErrorCode.String() {
		t.Errorf("want error code %s, got %s", m.wantErrorCode, bodyDto.Error.Code)
	}
	if bodyDto.Error.Message == "" {
		t.Error("Error message is required but empty.")
	}

	if m.checkerData != nil {
		mDto := m.checkerData.(ErrorResponseDTO)
		if bodyDto != mDto {
			t.Errorf("checking: expected %v, got %v", mDto, bodyDto)
		}
	}
}

func newValidationErrorResponse(message string) ErrorResponseDTO {
	return NewErrorResponseDTO(ValidationError.String(), message)
}

func newValidationErrorResponseF(messageF string, args ...any) ErrorResponseDTO {
	return NewErrorResponseDTO(ValidationError.String(), fmt.Sprintf(messageF, args...))
}

type MuxServeHttpCase struct {
	name           string
	method         string
	pattern        string
	deviceString   string
	queryString    string
	body           string
	insertRange    bool
	serviceTime    *domain.Timestamp
	serviceError   error
	configError    error
	storeError     error
	prepFunc       func(t *testing.T, m *MuxServeHttpCase, s *testutil.AppTestService)
	prepData       any
	wantCallCounts *testutil.ServiceCallCounter
	wantCallArgs   *testutil.ServiceCallArgsChecker
	wantErrorCode  ErrorCode
	checker        func(t *testing.T, decoder *json.Decoder, m *MuxServeHttpCase)
	checkerData    any
}

var muxServeHttpCases = []MuxServeHttpCase{
	{"RecordReading-1p1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(1, 0, 0, 0, 0, 0),
		callArgs(true, NiceDeviceString, true, 1.1, false, nil),
		HttpCreatedNoError, checkReadingDTO, NewReadingDTO(NiceDeviceString, 1.1, testutil.BaseTimestamp.String())},

	{"RecordReading-1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1, false, nil, nil, nil, nil, nil, nil,
		callCounts(1, 0, 0, 0, 0, 0),
		callArgs(true, NiceDeviceString, true, 1, false, nil),
		HttpCreatedNoError, checkReadingDTO, NewReadingDTO(NiceDeviceString, 1, testutil.BaseTimestamp.String())},

	{"RecordReading-BadDevice", "POST", RecordReadingPattern, BadDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "RecordReading")},

	// Does not match the pattern. Triggers a 307 - redirect
	{"RecordReading-EmptyDevice", "POST", RecordReadingPattern, EmptyDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		TempRedirectNoError, nil, nil},

	{"RecordReading-WsDevice", "POST", RecordReadingPattern, WsDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "RecordReading")},

	{"RecordReading-WsInDevice", "POST", RecordReadingPattern, WsInDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "RecordReading")},

	{"RecordReading-WsPrefixDevice", "POST", RecordReadingPattern, WsPrefixDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "RecordReading")},

	{"RecordReading-WsSuffixDevice", "POST", RecordReadingPattern, WsSuffixDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "RecordReading")},

	{"RecordReading-WsSurroundDevice", "POST", RecordReadingPattern, WsSurroundDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "RecordReading")},

	{"RecordReading-1p", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgDecodingJsonRR)},

	{"RecordReading-P1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperatureP1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgDecodingJsonRR)},

	{"RecordReading-Neg1P1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperatureNeg1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(1, 0, 0, 0, 0, 0),
		callArgs(true, NiceDeviceString, true, -1.1, false, nil),
		HttpCreatedNoError, checkReadingDTO, NewReadingDTO(NiceDeviceString, -1.1, testutil.BaseTimestamp.String())},

	{"RecordReading-NegS1P1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperatureNegS1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, NewErrorResponseDTO(ValidationError.String(), errMsgDecodingJsonRR)},

	{"RecordReading-NegP1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperatureNegP1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, NewErrorResponseDTO(ValidationError.String(), errMsgDecodingJsonRR)},

	{"RecordReading-NegSP1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperatureNegSP1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"RecordReading-1P1SInside", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1SInside, false, nil, nil, nil, nil, nil, nil,
		callCounts(1, 0, 0, 0, 0, 0),
		nil,
		HttpCreatedNoError, checkReadingDTO, NewReadingDTO(NiceDeviceString, 1.1, testutil.BaseTimestamp.String())},

	{"RecordReading-1P1SOutside", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1SOutside, false, nil, nil, nil, nil, nil, nil,
		callCounts(1, 0, 0, 0, 0, 0),
		nil,
		HttpCreatedNoError, checkReadingDTO, NewReadingDTO(NiceDeviceString, 1.1, testutil.BaseTimestamp.String())},

	{"RecordReading-TwoTemperatures", "POST", RecordReadingPattern, NiceDeviceString,
		"", TwoBodyTemperatures1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, NewErrorResponseDTO(ValidationError.String(), errMsgExtraBodyDataRR)},

	{"RecordReading-1p1 Plus h1", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1PlusH1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, NewErrorResponseDTO(ValidationError.String(), errMsgExtraBodyDataRR)},

	{"RecordReading-1p1 Humidity 8", "POST", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1Humidity8, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, NewErrorResponseDTO(ValidationError.String(), errMsgDecodingJsonRR)},

	// GET will trigger GetReadingRange which has the same pattern as RecordReading but with a GET method.
	// The time range will be missing, causing a validation error. No service method will be called.
	{"GET-RecordReading", "GET", RecordReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1, false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponse("GetReadingRange expects 2 query parameters and no body.")},

	// FindCurrentReading
	{"FindCurrentReading", "GET", FindCurrentReadingPattern, NiceDeviceString,
		"", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 1, 0, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), false, nil),
		HttpOkNoError, checkReadingDTO, NewReadingDTO(NiceDeviceString, 40, testutil.SimpleReadingRangeTester.LastTimestampString())},

	{"FindCurrentReading-Missing", "GET", FindCurrentReadingPattern, MissingDeviceString,
		"", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 1, 0, 0, 0, 0),
		callArgs(true, MissingDeviceString, false, math.NaN(), false, nil),
		ReadingNotFound, nil, nil},

	{"FindCurrentReading-Empty", "GET", FindCurrentReadingPattern, EmptyDeviceString,
		"", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		TempRedirectNoError, nil, nil}, // Does not match the pattern. Triggers a 307 - redirect

	{"FindCurrentReading-Bad", "GET", FindCurrentReadingPattern, BadDeviceString,
		"", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"FindCurrentReading-WithBody", "GET", FindCurrentReadingPattern, NiceDeviceString,
		"", BodyTemperature1p1, true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"FindCurrentReading-WithQuery", "GET", FindCurrentReadingPattern, NiceDeviceString,
		"?admin=true", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	// GetReadingRange
	{"GetReadingRange-Encompassing", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.TimeRangeEncompassingQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.TimeRangeEncompassing),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(11, 30, 40)},

	{"GetReadingRange-AllOfTime", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.AllOfTimeQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.AllOfTime),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(11, 30, 40)},

	{"GetReadingRange-SubOnIntervals", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.SubTimeRangeOnIntervalsQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.SubTimeRangeOnIntervals),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(4, 32, 35)},

	{"GetReadingRange-SubOffIntervals", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.SubTimeRangeOffIntervalsQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.SubTimeRangeOffIntervals),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(3, 33, 35)},

	{"GetReadingRange-OverlapStart", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.TimeRangeOverlapStartQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.TimeRangeOverlapStart),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(3, 30, 32)},

	{"GetReadingRange-OverlapEnd", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.TimeRangeOverlapEndQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.TimeRangeOverlapEnd),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(3, 38, 40)},

	{"GetReadingRange-InstantOnInterval", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.InstantOnIntervalQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.InstantOnInterval),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(1, 32, 32)},

	{"GetReadingRange-InstantOffInterval", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.InstantOffIntervalQuery, "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.InstantOffInterval),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(0, math.MaxFloat64, -math.MaxFloat64)},

	{"GetReadingRange-ExtraQuery", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.TimeRangeEncompassingQuery + "&admin=true", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"GetReadingRange-RepeatedFrom", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.TimeRangeEncompassingQuery + urlEncodeQueryParam("&", "from", testutil.SimpleReadingRangeTester.TimeRangeEncompassing.FromInclusive().String()),
		"", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"GetReadingRange-ReverseOrderTimeRange", "GET", GetReadingRangePattern, NiceDeviceString,
		urlEncodeReverseOrderTimeRange(testutil.SimpleReadingRangeTester.TimeRangeEncompassing), "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 1, 0, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), true, &testutil.SimpleReadingRangeTester.TimeRangeEncompassing),
		HttpOkNoError, checkReadingRangeDTO, newCountMinMax(11, 30, 40)},

	{"GetReadingRange-ReverseTimeRange", "GET", GetReadingRangePattern, NiceDeviceString,
		urlEncodeReverseTimeRange(testutil.SimpleReadingRangeTester.TimeRangeEncompassing), "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"GetReadingRange-ReverseOrderReverseTimeRange", "GET", GetReadingRangePattern, NiceDeviceString,
		urlEncodeReverseOrderReverseTimeRange(testutil.SimpleReadingRangeTester.TimeRangeEncompassing), "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, nil},

	{"GetReadingRange-WithBody", "GET", GetReadingRangePattern, NiceDeviceString,
		testutil.SimpleReadingRangeTester.TimeRangeEncompassingQuery, BodyTemperature1p1, true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponse("GetReadingRange expects no body.")},

	// GetDeviceHealth
	{"GetDeviceHealth", "GET", GetDeviceHealthPattern, NiceDeviceString,
		"", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 1, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), false, nil),
		HttpOkNoError, checkDeviceHealthDTO,
		newDeviceHealthDtoWithReading(NiceDeviceString, domain.HEALTHY.String(), 40, testutil.SimpleReadingRangeTester.LastTimestampString())},

	{"GetDeviceHealth-Missing", "GET", GetDeviceHealthPattern, MissingDeviceString,
		"", "", true, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 1, 0, 0),
		callArgs(true, MissingDeviceString, false, math.NaN(), false, nil),
		HttpOkNoError, checkDeviceHealthDTO,
		newDeviceHealthDtoNoReading(MissingDeviceString, domain.UNKNOWN.String())},

	{"GetDeviceHealth-Bad", "GET", GetDeviceHealthPattern, BadDeviceString,
		"", "", false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponseF(errMsgParsingDeviceNameF, "GetDeviceHealth")},

	{"GetDeviceHealth-Empty", "GET", GetDeviceHealthPattern, EmptyDeviceString,
		"", "", false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		TempRedirectNoError, nil, nil}, // Does not match the pattern. Triggers a 307 - redirect

	{"GetDeviceHealth-Offline", "GET", GetDeviceHealthPattern, NiceDeviceString,
		"", "", true, testutil.SimpleReadingRangeTester.OfflineTimestamp(testutil.NormalSettingsValues), nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 1, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), false, nil),
		HttpOkNoError, checkDeviceHealthDTO,
		newDeviceHealthDtoWithReading(NiceDeviceString, domain.OFFLINE.String(), 40, testutil.SimpleReadingRangeTester.LastTimestampString())},

	{"GetDeviceHealth-Unhealthy", "GET", GetDeviceHealthPattern, NiceDeviceString,
		"", "", true, nil, nil, nil, nil, prepSettingsMaxTemp38, nil,
		callCounts(0, 0, 0, 1, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), false, nil),
		HttpOkNoError, checkDeviceHealthDTO,
		newDeviceHealthDtoWithReading(NiceDeviceString, domain.UNHEALTHY.String(), 40, testutil.SimpleReadingRangeTester.LastTimestampString())},

	{"GetDeviceHealth-OfflineAndUnhealthyIsOffline", "GET", GetDeviceHealthPattern, NiceDeviceString,
		"", "", true, testutil.SimpleReadingRangeTester.OfflineTimestamp(testutil.NormalSettingsValues), nil, nil, nil, prepSettingsMaxTemp38, nil,
		callCounts(0, 0, 0, 1, 0, 0),
		callArgs(true, NiceDeviceString, false, math.NaN(), false, nil),
		HttpOkNoError, checkDeviceHealthDTO,
		newDeviceHealthDtoWithReading(NiceDeviceString, domain.OFFLINE.String(), 40, testutil.SimpleReadingRangeTester.LastTimestampString())},

	// GetServiceHealth
	{"GetServiceHealth", "GET", GetServiceHealthPattern, "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 1),
		nil,
		HttpOkNoError, checkServiceHealthDTO, newServiceHealthDto("UP", "UP", true)},

	{"GetServiceHealth-ConfigUnavailable", "GET", GetServiceHealthPattern, "",
		"", "", false, nil, nil, app.ErrConfigurationUnavailable, nil, nil, nil,
		callCounts(0, 0, 0, 0, 0, 1),
		nil,
		ConfigurationUnavailable, checkServiceHealthDTO, newServiceHealthDto("DOWN", "UP", false)},

	{"GetServiceHealth-DatabaseUnavailable", "GET", GetServiceHealthPattern, "",
		"", "", false, nil, nil, nil, app.ErrDatabaseUnavailable, nil, nil,
		callCounts(0, 0, 0, 0, 0, 1),
		nil,
		DatabaseUnavailable, checkServiceHealthDTO, newServiceHealthDto("DOWN", "DOWN", true)},

	{"GetServiceHealth-WithQuery", "GET", GetServiceHealthPattern, "",
		"?admin=true", "", false, nil, nil, nil, app.ErrDatabaseUnavailable, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponse("GetServiceHealth expects 0 query parameters.")},

	{"GetServiceHealth-WithBody", "GET", GetServiceHealthPattern, "",
		"", BodyTemperature1p1, false, nil, nil, nil, app.ErrDatabaseUnavailable, nil, nil,
		callCounts(0, 0, 0, 0, 0, 0),
		nil,
		ValidationError, nil, newValidationErrorResponse("GetServiceHealth expects no body.")},

	// Unrouted
	{"Unrouted-GET /", "GET", "/", "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Unrouted-POST /", "POST", "/", "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Unrouted-GET / with query", "GET", "/", "",
		"?admin=true", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Unrouted-POST / with query", "POST", "/", "",
		"?admin=true", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Unrouted-GET /devices", "GET", "/devices", "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Unrouted-POST /devices", "POST", "/devices", "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Unrouted-POST /health", "POST", "/health", "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},

	{"Redirected-GET /health//", "GET", "/health//", "",
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		TempRedirectNoError, nil, nil},

	{"Unrouted-GET /readings/device/", "GET", "/readings/device/{deviceName}", NiceDeviceString,
		"", "", false, nil, nil, nil, nil, nil, nil,
		callsToUnrouted(0),
		nil,
		ValidationError, nil, newValidationErrorResponse(errMsgNoSuchRoute)},
}

func (m MuxServeHttpCase) PrepRequest(t *testing.T, service *testutil.AppTestService) *http.Request {
	t.Helper()
	testutil.SetAppErrors(app.ErrConfigurationUnavailable, app.ErrReadingNotFound, app.ErrReadingTimestampConflict, app.ErrDatabaseUnavailable, app.ErrUnclassifiedDatabaseError, app.ErrServiceInternalError)
	path := strings.Replace(m.pattern, "{deviceName}", m.deviceString, -1) + m.queryString
	req, err := http.NewRequest(m.method, path, strings.NewReader(m.body))
	if err != nil {
		t.Fatal(err)
	}
	if m.body != "" {
		req.Header.Add("Content-Type", "application/json") // Tests work without doing this, but it is proper.
	}

	if m.insertRange {
		testutil.SimpleReadingRangeTester.PrepStore(service.Store)
	}
	return req
}

func TestMuxServeHttp(t *testing.T) {
	for _, c := range muxServeHttpCases {
		t.Run(c.name, func(t *testing.T) {
			logger := testutil.NewCaptureLogger()
			service := testutil.NewAppTestService()
			if c.serviceTime != nil {
				clock := testutil.NewSettableClock()
				clock.SetNow(c.serviceTime.Value())
				service.ServiceClock = clock.Now
			}
			if c.serviceError != nil {
				service.ServiceErr = c.serviceError
			}
			if c.configError != nil {
				service.Config.Err = c.configError
			}
			if c.storeError != nil {
				service.Store.TestErr = c.storeError
			}
			if c.prepFunc != nil {
				c.prepFunc(t, &c, service)
			}
			req := c.PrepRequest(t, service)
			w := httptest.NewRecorder()
			handler := NewServiceHandler(service, logger)
			mux := NewMux(handler)
			mux.ServeHTTP(w, req)

			t.Logf("URL: %s", req.URL)
			body := w.Body.String()
			logRecordingWithBody(t, w, logger, body)
			bodyReader := strings.NewReader(body)
			decoder := json.NewDecoder(bodyReader)
			decoder.DisallowUnknownFields()

			if c.wantCallCounts != nil && !c.wantCallCounts.CheckCallCounts(service) {
				t.Errorf("Unexpected call counts: %v instead of %v", service.GetCallCounts(), c.wantCallCounts)
			}
			if c.wantCallArgs != nil && !c.wantCallArgs.CheckCallArgs(service) {
				t.Errorf("Unexpected call args: %v instead of %v", service.GetCallArgs(), c.wantCallArgs)
			}

			if c.wantErrorCode.HttpCode() == w.Code {
				if c.checker != nil {
					c.checker(t, decoder, &c)
				} else if c.wantErrorCode.HttpCode() > 399 {
					checkErrorCode(t, decoder, &c)
				} else if c.wantErrorCode == TempRedirectNoError {
					// no check for redirect
					return
				} else {
					// Success with no checker. Bad test case.
					t.Error("Success with no check")
				}
			} else {
				t.Errorf("Unexpected Code %v instead of %v", w.Code, c.wantErrorCode)
			}

			bodyDto := ErrorResponseDTO{}
			err := decoder.Decode(&bodyDto)
			if !errors.Is(err, io.EOF) {
				t.Errorf("Error %v instead of EOF after expected body", err)
			}
		})
	}
}
