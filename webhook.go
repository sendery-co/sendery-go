package sendery

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// VerifyWebhook authenticates the original request bytes and a timestamp within five minutes.
func VerifyWebhook(secret string, body []byte, headers http.Header) bool {
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if !strings.HasPrefix(secret, "whsec_") || err != nil || len(key) != 32 {
		return false
	}
	id, stamp := headers.Get("Webhook-Id"), headers.Get("Webhook-Timestamp")
	ts, err := strconv.ParseInt(stamp, 10, 64)
	now := time.Now().Unix()
	if id == "" || err != nil || len(stamp) != 10 || ts < now-300 || ts > now+300 {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + stamp + "."))
	mac.Write(body)
	expected := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	for _, signature := range strings.Fields(headers.Get("Webhook-Signature")) {
		if hmac.Equal([]byte(expected), []byte(signature)) {
			return true
		}
	}
	return false
}
