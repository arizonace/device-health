package domain

import (
	"math"
	"testing"
)

var goodDeviceName, _ = NewDeviceName("test-device")
var emptyDeviceName = DeviceName{}
var goodTemperature, _ = NewTemperature(42.5)
var emptyTemperature = Temperature{}
var zeroTemperature, _ = NewTemperature(0)

func TestNewReadingSubmission_DeviceNameCases(t *testing.T) {
	cases := []struct {
		name       string
		deviceName DeviceName
		wantErr    error
	}{
		{"Good Device Name", goodDeviceName, nil},
		{"Empty Device Name", emptyDeviceName, ErrEmptyArgument},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := NewReadingSubmission(c.deviceName, goodTemperature)

			if c.wantErr == nil && err != nil {
				t.Fatalf("NewReadingSubmission returned unexpected error %v", err)
			} else if c.wantErr != nil && err == nil {
				t.Errorf("NewReadingSubmission did not return expected error %v", c.wantErr)
			}
			if c.wantErr == nil {
				deviceName := r.Device()
				if c.deviceName != deviceName {
					t.Errorf("NewReadingSubmission did not preserve the device name %v", deviceName)
				}
				if goodTemperature != r.Temperature() {
					t.Errorf("NewReadingSubmission returned unexpected temperature %v", r.Temperature())
				}
			}
		})
	}
}

func TestNewReadingSubmission_TemperatureCases(t *testing.T) {
	cases := []struct {
		name        string
		temperature Temperature
	}{
		{"Good Temperature", goodTemperature},
		{"Empty Temperature", emptyTemperature},
		{"Zero Temperature", zeroTemperature},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := NewReadingSubmission(goodDeviceName, c.temperature)
			if err != nil {
				t.Fatalf("NewReadingSubmission with temperature %v returned unexpected error %v", c.temperature, err)
			}
			temperature := r.Temperature()
			if c.temperature != temperature {
				t.Errorf("NewReadingSubmission changed temperature %v to %v", c.temperature, temperature)
			}
			if goodDeviceName != r.Device() {
				t.Error("NewReadingSubmission returned unexpected DeviceName")
			}
		})
	}
}

func TestNewReadingSubmissionFromInput_DeviceNameCases(t *testing.T) {
	cases := []struct {
		name       string
		deviceName string
		wantErr    error
	}{
		{"Good Device Name", goodDeviceName.String(), nil},
		{"Empty Device Name", "", ErrInvalidDeviceName},
		{"Invalid Device Name", "^invalid$", ErrInvalidDeviceName},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := NewReadingSubmissionFromInput(c.deviceName, goodTemperature.Value())

			if c.wantErr == nil && err != nil {
				t.Fatalf("NewReadingSubmissionFromInput returned unexpected error %v", err)
			} else if c.wantErr != nil && err == nil {
				t.Errorf("NewReadingSubmissionFromInput did not return expected error %v", c.wantErr)
			}
			if c.wantErr == nil {
				deviceName := r.Device().String()
				if c.deviceName != deviceName {
					t.Errorf("NewReadingSubmissionFromInput did not preserve the device name %v", deviceName)
				}
				if goodTemperature != r.Temperature() {
					t.Errorf("NewReadingSubmissionFromInput returned unexpected temperature %v", r.Temperature())
				}
			}
		})
	}
}

func TestNewReadingSubmissionFromInput_TemperatureCases(t *testing.T) {
	cases := []struct {
		name        string
		temperature float64
		wantErr     error
	}{
		{"Good Temperature", goodTemperature.Value(), nil},
		{"Empty Temperature", emptyTemperature.Value(), nil},
		{"Zero Temperature", zeroTemperature.Value(), nil},
		{"NaN Temperature", math.NaN(), ErrNonFiniteTemperature},
		{"Negative Infinity Temperature", math.Inf(-1), ErrNonFiniteTemperature},
		{"Positive Infinity Temperature", math.Inf(1), ErrNonFiniteTemperature},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := NewReadingSubmissionFromInput(goodDeviceName.String(), c.temperature)

			if c.wantErr == nil && err != nil {
				t.Fatalf("NewReadingSubmissionFromInput returned unexpected error %v", err)
			} else if c.wantErr != nil && err == nil {
				t.Errorf("NewReadingSubmissionFromInput did not return expected error %v", c.wantErr)
			}
			if c.wantErr == nil {
				temperature := r.Temperature().Value()
				if c.temperature != temperature {
					t.Errorf("NewReadingSubmissionFromInput changed temperature from  %v to %v", c.temperature, temperature)
				}
				if goodDeviceName != r.Device() {
					t.Error("NewReadingSubmissionFromInput returned unexpected DeviceName")
				}
			}
		})
	}
}
