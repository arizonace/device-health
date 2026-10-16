package httpapi

import "errors"

var ErrInvalidJsonBody = errors.New("invalid JSON body")
var ErrPathMissingDeviceName = errors.New("device name missing")
var ErrRequestMissingTemperature = errors.New("temperature missing")
