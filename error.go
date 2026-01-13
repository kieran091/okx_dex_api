package okx_dex_api

import (
	"encoding/json"
	"fmt"
)

// APIError represents an error returned by the OKX API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// BizCode is the business code returned by the API.
	BizCode string
	// Method is the HTTP method used for the request.
	Method string
	// URL is the URL of the request.
	URL string
	// Body is the response body returned by the API.
	Body []byte

	// JSON is the best-effort JSON decoding of Body when the body is valid JSON.
	// It's nil if Body is not JSON.
	JSON any
}

// Error returns a string representation of the error.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	msg := fmt.Sprintf("api error: %s %s: status=%d, biz_code=%s", e.Method, e.URL, e.StatusCode, e.BizCode)
	if len(e.Body) > 0 {
		// Keep message short but helpful.
		b := e.Body
		if len(b) > 1024 {
			b = b[:1024]
		}
		msg += " body: " + string(b)
	}
	return msg
}

// Unwrap returns the error itself.
// implementation of the Wrapper interface.
func (e *APIError) Unwrap() error {
	return e
}

// Cause returns the error itself.
// implementation of the Causer interface.
func (e *APIError) Cause() error {
	return e
}

// tryDecodeJSON fills e.JSON if body is valid JSON.
func (e *APIError) tryDecodeJSON() {
	if e == nil || len(e.Body) == 0 {
		return
	}
	var v any
	if err := json.Unmarshal(e.Body, &v); err == nil {
		e.JSON = v
	}
}
