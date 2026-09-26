package domain

// ReadingSubmission contains a pre-validated DeviceName and Temperature constituting
// a client submitted temperature reading for a device.
// The object is struct comparable
type ReadingSubmission struct {
	device      DeviceName
	temperature Temperature
}

// NewReadingSubmission constructs a ReadingSubmission from a pre-validated DeviceName and Temperature
// Returns ErrEmptyArgument when DeviceName is empty.
func NewReadingSubmission(device DeviceName, temperature Temperature) (ReadingSubmission, error) {
	if (device == DeviceName{}) {
		return ReadingSubmission{}, ErrEmptyArgument
	}
	return ReadingSubmission{device, temperature}, nil
}

// NewReadingSubmissionFromInput constructs a ReadingSubmission from a string device name
// and a float64 temperature. It constructs DeviceName and Temperature objects to validate
// the input and calls NewReadingSubmission.
// Returns ErrInvalidDeviceName from NewDeviceName when the DeviceName does not match the published format.
// Returns ErrNonFiniteTemperature from NewTemperature when the input is not a valid finite number.
func NewReadingSubmissionFromInput(deviceInput string, temperatureInput float64) (ReadingSubmission, error) {
	device, err := NewDeviceName(deviceInput)
	if err != nil {
		return ReadingSubmission{}, err
	}
	temperature, err := NewTemperature(temperatureInput)
	if err != nil {
		return ReadingSubmission{}, err
	}

	return NewReadingSubmission(device, temperature)
}

// Device returns the ReadingSubmission's validated DeviceName
func (r ReadingSubmission) Device() DeviceName { return r.device }

// Temperature returns the ReadingSubmission's validated Temperature
func (r ReadingSubmission) Temperature() Temperature { return r.temperature }
