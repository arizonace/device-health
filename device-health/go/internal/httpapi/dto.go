package httpapi

type ReadingRequestDTO struct {
	Temperature *float64 `json:"temperature"`
}

type ReadingValueDTO struct {
	Temperature float64 `json:"temperature"`
	Timestamp   string  `json:"timestamp"`
}

type ReadingDTO struct {
	Device  string          `json:"device"`
	Reading ReadingValueDTO `json:"reading"`
}

type ReadingRangeDTO struct {
	Device   string            `json:"device"`
	Readings []ReadingValueDTO `json:"readings"`
}

type DeviceHealthDTO struct {
	Device             string           `json:"device"`
	Status             string           `json:"status"`
	LastReadingIfKnown *ReadingValueDTO `json:"lastReadingIfKnown,omitempty"`
}

type ServiceHealthDTO struct {
	ServiceStatus     string `json:"status"`
	StationIdentifier string `json:"station_identifier"`
	Now               string `json:"now"`
	UptimeSeconds     int    `json:"uptime_seconds"`
	DatabaseStatus    string `json:"database"`
	ResponsesAnswered int    `json:"responses_answered"`
}

type ErrorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
