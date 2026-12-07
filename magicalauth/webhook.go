package magicalauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const webhookToleranceSeconds = 300

// VerifyWebhook checks the Standard Webhooks signature of a verification.completed
// webhook and returns the parsed event. secret is the endpoint's signing secret
// (with or without the "whsec_" prefix), payload the raw request body and headers
// the request headers. Every signature or payload failure wraps
// ErrWebhookVerification. When the event carries a verification record it is
// checked with VerifyVerificationRecord (an expired record is accepted while
// younger than the webhook tolerance) and its claims are returned in
// Data.Record; a record that fails the check is returned as a
// *VerificationRecordError.
func (c *Client) VerifyWebhook(ctx context.Context, secret string, payload []byte, headers http.Header) (*VerificationCompletedEvent, error) {
	event, err := verifyWebhookAt(secret, payload, headers, time.Now())
	if err != nil {
		return nil, err
	}
	if event.Data.VerificationRecord != "" {
		record, err := c.VerifyVerificationRecord(ctx, event.Data.VerificationRecord, &VerificationRecordOptions{
			AllowExpired: true,
			MaxAuditAge:  webhookToleranceSeconds * time.Second,
		})
		if err != nil {
			return nil, err
		}
		event.Data.Record = record
	}
	return event, nil
}

func verifyWebhookAt(secret string, payload []byte, headers http.Header, now time.Time) (*VerificationCompletedEvent, error) {
	id := headers.Get("webhook-id")
	timestamp := headers.Get("webhook-timestamp")
	signatures := headers.Get("webhook-signature")
	if id == "" || timestamp == "" || signatures == "" {
		return nil, fmt.Errorf("%w: missing webhook-id, webhook-timestamp or webhook-signature header", ErrWebhookVerification)
	}
	sent, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid webhook-timestamp", ErrWebhookVerification)
	}
	if age := now.Unix() - sent; age > webhookToleranceSeconds || age < -webhookToleranceSeconds {
		return nil, fmt.Errorf("%w: webhook-timestamp outside tolerance", ErrWebhookVerification)
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil || len(key) == 0 {
		return nil, fmt.Errorf("%w: invalid secret", ErrWebhookVerification)
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(payload)
	expected := []byte(base64.StdEncoding.EncodeToString(mac.Sum(nil)))

	for _, entry := range strings.Fields(signatures) {
		version, signature, ok := strings.Cut(entry, ",")
		if !ok || version != "v1" || !hmac.Equal([]byte(signature), expected) {
			continue
		}
		var event VerificationCompletedEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			return nil, fmt.Errorf("%w: decode payload: %v", ErrWebhookVerification, err)
		}
		return &event, nil
	}
	return nil, fmt.Errorf("%w: no matching signature", ErrWebhookVerification)
}
