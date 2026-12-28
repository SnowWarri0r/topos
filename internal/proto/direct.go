package proto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

// SignDirectFile computes an HMAC-SHA256 token authorizing a direct-mesh GET/HEAD
// for a single file path until expUnix (Unix seconds).
func SignDirectFile(secret, filePath string, expUnix int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(filePath))
	mac.Write([]byte{'\n'})
	mac.Write([]byte(strconv.FormatInt(expUnix, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyDirectFile validates the HMAC signature and expiration timestamp.
func VerifyDirectFile(secret, filePath string, expUnix int64, sig string, now time.Time) bool {
	if secret == "" || filePath == "" || sig == "" {
		return false
	}
	if expUnix <= now.Unix() {
		return false
	}
	want := SignDirectFile(secret, filePath, expUnix)
	return hmac.Equal([]byte(want), []byte(sig))
}
