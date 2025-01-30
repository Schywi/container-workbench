package enums

import (
	"github.com/a-h/templ"
)
type HandlerStatus struct {
	Message string                   `validate:"required,min=1"`
	Data    templ.Component          `validate:"required"`
	Code    int                      `validate:"required,gt=0"`
}

type HTTPStatusCode int

const (
	// Success codes (200 range)
	HTTPStatusOK                  HTTPStatusCode = 200
	HTTPStatusCreated             HTTPStatusCode = 201
	HTTPStatusAccepted            HTTPStatusCode = 202
	HTTPStatusNoContent           HTTPStatusCode = 204
	HTTPStatusStopHtmxPolling    = 286

	// Client error codes (400 range)
	HTTPStatusBadRequest          HTTPStatusCode = 400
	HTTPStatusUnauthorized        HTTPStatusCode = 401
	HTTPStatusForbidden           HTTPStatusCode = 403
	HTTPStatusNotFound            HTTPStatusCode = 404
	HTTPStatusConflict            HTTPStatusCode = 409

	// Server error codes (500 range)
	HTTPStatusInternalServerError HTTPStatusCode = 500
	HTTPStatusNotImplemented      HTTPStatusCode = 501
	HTTPStatusBadGateway          HTTPStatusCode = 502
	HTTPStatusServiceUnavailable  HTTPStatusCode = 503
)

