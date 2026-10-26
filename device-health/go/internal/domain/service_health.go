package domain

// ServiceHealth includes the health and current attributes of the service.
type ServiceHealth struct {
	status            ServiceStatus
	stationIdentifier StationName
	now               Timestamp
	uptimeSeconds     int
	databaseStatus    ServiceStatus
	responsesAnswered uint64
}

// NewServiceHealth creates a ServiceHealth instance from all the arguments
func NewServiceHealth(
	status ServiceStatus,
	stationIdentifier StationName,
	now Timestamp,
	uptimeSeconds int,
	databaseStatus ServiceStatus,
	responsesAnswered uint64,
) ServiceHealth {
	return ServiceHealth{
		status:            status,
		stationIdentifier: stationIdentifier,
		now:               now,
		uptimeSeconds:     uptimeSeconds,
		databaseStatus:    databaseStatus,
		responsesAnswered: responsesAnswered,
	}
}

// Status returns the responsiveness status of the entire service
func (s *ServiceHealth) Status() ServiceStatus { return s.status }

// StationIdentifier is the name of the service instance.
func (s *ServiceHealth) StationIdentifier() StationName { return s.stationIdentifier }

// Now is the time of answering the request according to the service.
func (s *ServiceHealth) Now() Timestamp { return s.now }

// UptimeSeconds is the number of seconds since the service was started
func (s *ServiceHealth) UptimeSeconds() int { return s.uptimeSeconds }

// DatabaseStatus returns the responsiveness status of the database
func (s *ServiceHealth) DatabaseStatus() ServiceStatus { return s.databaseStatus }

// ResponsesAnswered is the number of service requests that have been answered, including this one.
func (s *ServiceHealth) ResponsesAnswered() uint64 { return s.responsesAnswered }
