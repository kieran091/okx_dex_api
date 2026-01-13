package okx_dex_api

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestAPIError(t *testing.T) {
	fn1 := func() error {
		return &APIError{
			StatusCode: http.StatusBadRequest,
			BizCode:    "80002",
			Method:     http.MethodGet,
			URL:        "https://example.com",
			Body:       []byte(`{"error":"invalid request"}`),
		}
	}

	fn2 := func() error {
		err := fn1()
		if err != nil {
			return fmt.Errorf("failed to excuted fn1: %w", err)
		}

		return nil
	}
	
	fn3 := func() error {
		err := fn2()
		if err != nil {
			return fmt.Errorf("failed to excuted fn2: %w", err)
		}

		return nil
	}

	err := fn3()
	if err != nil {
		t.Logf("failed to execute fn3: %v", err)
	}

	var apiErr *APIError
	if err != nil && errors.As(err, &apiErr) && apiErr != nil {
		t.Logf("APIError: StatusCode=%d, BizCode=%s, Method=%s, URL=%s, Body=%s",
			apiErr.StatusCode, apiErr.BizCode, apiErr.Method, apiErr.URL, string(apiErr.Body))
	}
}
