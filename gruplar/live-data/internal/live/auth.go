package live

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

var errUnauthorized = errors.New("unauthorized")

func verifyHS512JWT(token string, secret []byte) error {
	if len(secret) == 0 {
		return errUnauthorized
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errUnauthorized
	}

	rawHeader, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return errUnauthorized
	}
	var hdr struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(rawHeader, &hdr); err != nil || hdr.Alg != "HS512" {
		return errUnauthorized
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return errUnauthorized
	}
	mac := hmac.New(sha512.New, secret)
	if _, err := mac.Write([]byte(parts[0] + "." + parts[1])); err != nil {
		return errUnauthorized
	}
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return errUnauthorized
	}

	rawPayload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errUnauthorized
	}
	var claims struct {
		Exp int64 `json:"exp"`
		Nbf int64 `json:"nbf"`
	}
	if err := json.Unmarshal(rawPayload, &claims); err != nil {
		return errUnauthorized
	}

	now := time.Now().Unix()
	if claims.Exp == 0 || now >= claims.Exp {
		return errUnauthorized
	}
	if claims.Nbf > 0 && now < claims.Nbf {
		return errUnauthorized
	}
	return nil
}

func requireJWT(secret []byte, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "UNAUTHORIZED", "message": "Gecersiz veya eksik JWT token.",
			})
			return
		}
		if err := verifyHS512JWT(strings.TrimPrefix(auth, "Bearer "), secret); err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "UNAUTHORIZED", "message": "Gecersiz veya eksik JWT token.",
			})
			return
		}
		next(w, r)
	}
}

func parseAllowedOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{"http://localhost:3000", "http://127.0.0.1:3000"}
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if cleaned := strings.TrimRight(strings.TrimSpace(part), "/"); cleaned != "" {
			out = append(out, cleaned)
		}
	}
	return out
}

func originAllowed(r *http.Request, allowed []string) bool {
	origin := strings.TrimRight(strings.TrimSpace(r.Header.Get("Origin")), "/")
	// Tarayici disi istemciler (test, CLI) Origin basligi gondermez; CSWSH yalnizca tarayici kaynaklidir.
	if origin == "" {
		return true
	}
	for _, a := range allowed {
		if strings.EqualFold(origin, a) {
			return true
		}
	}
	return false
}
