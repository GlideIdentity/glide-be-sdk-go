package magicalauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// RequestOptions contains per-request options.
type RequestOptions struct {
	// CorrelationID is an optional ID forwarded as X-Correlation-ID header.
	// The server echoes it back in the response.
	CorrelationID string
}

const (
	headerCorrelationID = "X-Correlation-ID"
)

// doRequestOpts performs an HTTP request with optional per-request options.
func (c *Client) doRequestOpts(ctx context.Context, method, path string, body any, result any, opts *RequestOptions) error {
	token, err := c.tokenManager.GetToken(ctx)
	if err != nil {
		return err
	}

	return c.doRequestWithAuth(ctx, method, path, "Bearer "+token, body, result, opts)
}

// doRequestNoAuthOpts performs an HTTP request without authentication but with per-request options.
func (c *Client) doRequestNoAuthOpts(ctx context.Context, method, path string, body any, result any, opts *RequestOptions) error {
	return c.doRequestWithAuth(ctx, method, path, "", body, result, opts)
}

// doRequestWithAuth performs an HTTP request with optional auth header.
func (c *Client) doRequestWithAuth(ctx context.Context, method, path, authHeader string, body any, result any, opts *RequestOptions) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "magic-auth-go/"+Version)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	if opts != nil && opts.CorrelationID != "" {
		req.Header.Set(headerCorrelationID, opts.CorrelationID)
	}

	c.logger.Debug("request", "method", method, "path", path)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &transportError{op: "execute request", err: err}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &transportError{op: "read response", err: err}
	}

	c.logger.Debug("response", "status", resp.StatusCode, "path", path)

	if resp.StatusCode >= 400 {
		return c.parseErrorResponse(respBody, resp.StatusCode, resp.Header)
	}

	// HTTP 202: an async verify still pending is a normal result; anything else is a desktop wait
	if resp.StatusCode == http.StatusAccepted {
		var probe struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(respBody, &probe); err != nil {
			return fmt.Errorf("decode 202 response: %w", err)
		}
		if pending, ok := result.(*VerifyPhoneNumberResponse); ok && pending != nil && probe.Status == verificationStatusPending {
			if err := json.Unmarshal(respBody, pending); err != nil {
				return fmt.Errorf("decode 202 response: %w", err)
			}
			pending.RetryAfterMs = pendingRetryAfterMs(pending.RetryAfterMs, resp.Header)
			return nil
		}
		var waitResp DesktopWaitResponse
		if err := json.Unmarshal(respBody, &waitResp); err != nil {
			return fmt.Errorf("decode 202 response: %w", err)
		}
		return &DesktopWaitError{Response: &waitResp}
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
		if r, ok := result.(interface{ receiveHeaders(http.Header) }); ok {
			r.receiveHeaders(resp.Header)
		}
	}

	return nil
}

// transportError is a failure to send a request or read its response
// (network error, timeout); GetVerification retries it.
type transportError struct {
	op  string
	err error
}

func (e *transportError) Error() string { return e.op + ": " + e.err.Error() }

func (e *transportError) Unwrap() error { return e.err }

// parseErrorResponse parses an error response from the API.
func (c *Client) parseErrorResponse(body []byte, status int, headers http.Header) error {
	// Try to parse as API error response
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		// Couldn't parse - return generic error based on status
		return c.genericError(status, string(body))
	}

	return newAPIError(&errResp, status, retryAfterSecondsFromHeader(headers))
}

// genericError creates a generic error based on HTTP status code.
func (c *Client) genericError(status int, body string) *APIError {
	var sentinel error
	var code ErrorCode
	var message string

	switch status {
	case http.StatusBadRequest:
		sentinel = ErrBadRequest
		code = CodeBadRequest
		message = "bad request"
	case http.StatusUnauthorized:
		sentinel = ErrUnauthorized
		code = CodeUnauthorized
		message = "unauthorized"
	case http.StatusForbidden:
		sentinel = ErrForbidden
		code = CodeForbidden
		message = "forbidden"
	case http.StatusNotFound:
		sentinel = ErrSessionNotFound
		code = CodeSessionNotFound
		message = "not found"
	case http.StatusConflict:
		sentinel = ErrSessionNotEligible
		code = CodeSessionNotEligible
		message = "session not eligible"
	case http.StatusTooManyRequests:
		sentinel = ErrRateLimit
		code = CodeRateLimitExceeded
		message = "rate limit exceeded"
	case http.StatusUnprocessableEntity:
		sentinel = ErrValidation
		code = CodeValidationError
		message = "validation error"
	default:
		sentinel = ErrInternalServer
		code = CodeInternalServerError
		message = "internal server error"
	}

	if body != "" && len(body) < 200 {
		message = body
	}

	return &APIError{
		Err:     sentinel,
		Code:    code,
		Message: message,
		Status:  status,
	}
}

func retryAfterSecondsFromHeader(headers http.Header) int {
	ra := headers.Get("Retry-After")
	if ra == "" {
		return 0
	}
	v, err := strconv.Atoi(ra)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

// pendingRetryAfterMs is retryAfterMs when positive, else the Retry-After
// header in milliseconds, else one second.
func pendingRetryAfterMs(retryAfterMs int, headers http.Header) int {
	if retryAfterMs > 0 {
		return retryAfterMs
	}
	if v := retryAfterSecondsFromHeader(headers); v > 0 {
		return v * 1000
	}
	return 1000
}
