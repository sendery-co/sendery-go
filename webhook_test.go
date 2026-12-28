package sendery

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestVerifyWebhook(t *testing.T) {
	key := make([]byte, 32)
	secret := "whsec_" + base64.StdEncoding.EncodeToString(key)
	body := []byte("日本語")
	for _, delta := range []int64{0, -310, 310} {
		stamp := strconv.FormatInt(time.Now().Unix()+delta, 10)
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte("evt." + stamp + ".日本語"))
		headers := http.Header{}
		headers.Set("webhook-id", "evt")
		headers.Set("webhook-timestamp", stamp)
		headers.Set("webhook-signature", "v1,old v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		if VerifyWebhook(secret, body, headers) != (delta == 0) || VerifyWebhook(secret, []byte("changed"), headers) || VerifyWebhook("whsec_", body, headers) {
			t.Fatalf("incorrect verification for timestamp offset %d", delta)
		}
	}
}
