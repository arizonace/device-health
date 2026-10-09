package domain

// ServiceStatus represents the state of a service with regard to responding to requests
type ServiceStatus string

const (
	// Down means that the service does not respond to requests
	Down ServiceStatus = "DOWN"

	// Up means that the service is running and responsive
	Up ServiceStatus = "UP"
)

func (s ServiceStatus) String() string { return string(s) }
