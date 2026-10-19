package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

const deviceName = "red-device"

var temperature = 32.0

func (dto ReadingRequestDTO) equals(other ReadingRequestDTO) bool {
	if dto.Temperature == nil || other.Temperature == nil {
		return dto.Temperature == other.Temperature
	}
	return *dto.Temperature == *other.Temperature
}

func (dto ReadingRangeDTO) equals(other ReadingRangeDTO) bool {
	if dto.Device != other.Device {
		return false
	}
	if len(dto.Readings) != len(other.Readings) {
		return false
	}
	for i, d := range dto.Readings {
		if d != other.Readings[i] {
			return false
		}
	}
	return true
}

func (dto DeviceHealthDTO) equals(other DeviceHealthDTO) bool {
	if dto.Device != other.Device {
		return false
	}
	if dto.Status != other.Status {
		return false
	}
	if dto.LastReadingIfKnown == nil && other.LastReadingIfKnown == nil {
		return true
	}
	if dto.LastReadingIfKnown == nil || other.LastReadingIfKnown == nil {
		return false
	}
	return *dto.LastReadingIfKnown == *other.LastReadingIfKnown
}

func (dto ServiceHealthDTO) equals(other ServiceHealthDTO) bool {
	if dto.StationIdentifier == nil || other.StationIdentifier == nil {
		if dto.StationIdentifier != other.StationIdentifier {
			return false
		}
	} else {
		if *dto.StationIdentifier != *other.StationIdentifier {
			return false
		}
	}
	return dto.ServiceStatus == other.ServiceStatus &&
		dto.Now == other.Now &&
		dto.UptimeSeconds == other.UptimeSeconds &&
		dto.DatabaseStatus == other.DatabaseStatus &&
		dto.ResponsesAnswered == other.ResponsesAnswered
}

func TestReadingRequestDTO(t *testing.T) {
	dto := ReadingRequestDTO{&temperature}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ReadingRequestDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestReadingRequestDTO_Empty(t *testing.T) {
	dto := ReadingRequestDTO{nil}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ReadingRequestDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestReadingValueDTO(t *testing.T) {
	dto := ReadingValueDTO{temperature, testutil.BaseTimestamp.String()}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ReadingValueDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if decoded != dto {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestReadingDTO(t *testing.T) {
	dto := ReadingDTO{deviceName, ReadingValueDTO{temperature, testutil.BaseTimestamp.String()}}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ReadingDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if decoded != dto {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestReadingRangeDTO(t *testing.T) {
	dto := ReadingRangeDTO{
		deviceName, []ReadingValueDTO{
			ReadingValueDTO{temperature, string(testutil.BaseTimestamp.String())},
			ReadingValueDTO{temperature + 1, string(testutil.Advance(testutil.BaseTimestamp, time.Second).String())}},
	}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ReadingRangeDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestReadingRangeDTO_Empty(t *testing.T) {
	dto := ReadingRangeDTO{deviceName, []ReadingValueDTO{}}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ReadingRangeDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestDeviceHealthDTO_Known(t *testing.T) {
	dto := DeviceHealthDTO{deviceName, domain.HEALTHY.String(), &ReadingValueDTO{temperature, testutil.BaseTimestamp.String()}}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := DeviceHealthDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestDeviceHealthDTO_Unknown(t *testing.T) {
	dto := DeviceHealthDTO{deviceName, domain.UNKNOWN.String(), nil}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := DeviceHealthDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestServiceHealthDTO(t *testing.T) {
	stationID := "base-station"
	dto := ServiceHealthDTO{
		ServiceStatus:     domain.Up.String(),
		StationIdentifier: &stationID,
		Now:               testutil.BaseTimestamp.String(),
		UptimeSeconds:     1,
		DatabaseStatus:    domain.Down.String(),
		ResponsesAnswered: 2,
	}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ServiceHealthDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if !decoded.equals(dto) {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestErrorDTO(t *testing.T) {
	dto := ErrorDTO{"code", "message"}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ErrorDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if decoded != dto {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestErrorDTO_EmptyMessage(t *testing.T) {
	dto := ErrorDTO{"code", ""}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ErrorDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if decoded != dto {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestErrorResponseDTO(t *testing.T) {
	dto := ErrorResponseDTO{ErrorDTO{"code", "message"}}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ErrorResponseDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if decoded != dto {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}

func TestErrorResponseDTO_EmptyMessage(t *testing.T) {
	dto := ErrorResponseDTO{ErrorDTO{"code", ""}}
	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("Error [%v] marshaling", err)
	}
	t.Log(string(body))

	decoded := ErrorResponseDTO{}
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatalf("Error [%v] unmarshaling", err)
	}

	if decoded != dto {
		t.Errorf("Unequal unmarshaled %v from marshaled %v", decoded, dto)
	}
}
