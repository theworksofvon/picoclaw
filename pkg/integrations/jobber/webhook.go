package jobber

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

const SignatureHeader = "X-Jobber-Hmac-Sha256"

func ComputeWebhookSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func VerifyWebhookSignature(secret string, body []byte, provided string) error {
	if strings.TrimSpace(secret) == "" {
		return fmt.Errorf("jobber webhook secret is required")
	}
	if strings.TrimSpace(provided) == "" {
		return fmt.Errorf("missing jobber webhook signature")
	}

	expected := ComputeWebhookSignature(secret, body)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(strings.TrimSpace(provided))) != 1 {
		return fmt.Errorf("invalid jobber webhook signature")
	}
	return nil
}
