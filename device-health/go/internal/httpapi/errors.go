package httpapi

import "errors"

var ErrInvalidJsonBody = errors.New("invalid JSON body")
var ErrInvalidRequest = errors.New("invalid request")
var ErrPathMissingDeviceName = errors.New("device name missing")
var ErrRequestMissingTemperature = errors.New("temperature missing")
var ErrMissingFromTimestamp = errors.New("from timestamp missing")
var ErrMissingToTimestamp = errors.New("to timestamp missing")
var ErrInvalidFromTimestamp = errors.New("invalid from timestamp")
var ErrInvalidToTimestamp = errors.New("invalid to timestamp")
