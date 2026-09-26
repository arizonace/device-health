package domain

import (
	"errors"
	"math"
	"testing"
)

func TestNewReadingSubmission_DeviceNameCases(t *testing.T) {
	cases := []struct {
		name       string
		deviceName DeviceName
		wantErr    error
	}{
		{"Good Device Name", goodDeviceName, nil},
		{"Empty Device Name", defaultDeviceName, ErrEmptyArgument},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := NewReadingSubmission(c.deviceName, goodTemperature)

			if c.wantErr == nil && err != nil {
				t.Fatalf("NewReadingSubmission returned unexpected error %v", err)
			} else if c.wantErr != nil && err == nil {
				t.Fatalf("NewReadingSubmission did not return expected error %v", c.wantErr)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("Wrong error %v", err)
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
		{"Implicit Zero Temperature", defaultTemperature},
		{"Explicit Zero Temperature", explicitZeroTemperature},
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
				t.Fatalf("NewReadingSubmissionFromInput did not return expected error %v", c.wantErr)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("Wrong error %v", err)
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
		{"Zero Temperature", defaultTemperature.Value(), nil},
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
				t.Fatalf("NewReadingSubmissionFromInput did not return expected error %v", c.wantErr)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("Wrong error %v", err)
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
