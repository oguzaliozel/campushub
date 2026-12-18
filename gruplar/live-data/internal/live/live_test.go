package live

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

const sample = "timestamp,userId,eventId,action\n" +
	"1569888000,user_541312140,event_44600062,VIEW\n" +
	"bozuk,satir\n" +
	"1569888001,user_7,event_8,REGISTER\n"

func makeTestJWT(secret, alg string, exp int64) string {
	hdr, _ := json.Marshal(map[string]string{"alg": alg, "typ": "JWT"})
	pay, _ := json.Marshal(map[string]any{"userId": 1, "role": "STUDENT", "exp": exp})
	h64 := base64.RawURLEncoding.EncodeToString(hdr)
	p64 := base64.RawURLEncoding.EncodeToString(pay)
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(h64 + "." + p64))
	s64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return h64 + "." + p64 + "." + s64
}

func TestReaderSkipsBadRowsAndLoops(t *testing.T) {
	r := NewReader(strings.NewReader(sample))
	for i, want := range []int64{541312140, 7, 541312140, 7} {
		event, err := r.Next()
		if err != nil {
			t.Fatal(err)
		}
		if event.UserID != want {
			t.Fatalf("%d. olay: userId %d, beklenen %d", i, event.UserID, want)
		}
	}
}

func TestReaderWithoutValidRows(t *testing.T) {
	if _, err := NewReader(strings.NewReader("a,b,c,d\n")).Next(); err == nil {
		t.Fatal("hata bekleniyordu")
	}
}

func TestStreamStartStop(t *testing.T) {
	secret := strings.Repeat("test-jwt-secret-", 4)
	t.Setenv("JWT_SECRET", secret)
	token := makeTestJWT(secret, "HS512", time.Now().Add(time.Hour).Unix())

	hub := NewHub()
	streamer := NewStreamer(NewReader(strings.NewReader(sample)), hub, &Catalog{})
	go streamer.Run()
	server := httptest.NewServer(Routes(hub, streamer))
	defer server.Close()

	post := func(path, body, authHeader string, want int) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s: %d, beklenen %d", path, body, res.StatusCode, want)
		}
	}

	// Yetkisiz, sahte, suresi dolmus ve alg:none tokenlar reddedilmeli
	post("/stream/start", `{"rate":10}`, "", http.StatusUnauthorized)
	post("/stream/stop", "", "", http.StatusUnauthorized)
	post("/stream/start", `{"rate":10}`, "Bearer "+makeTestJWT("yanlis-anahtar", "HS512", time.Now().Add(time.Hour).Unix()), http.StatusUnauthorized)
	post("/stream/start", `{"rate":10}`, "Bearer "+makeTestJWT(secret, "HS512", time.Now().Add(-time.Minute).Unix()), http.StatusUnauthorized)
	post("/stream/start", `{"rate":10}`, "Bearer "+makeTestJWT(secret, "none", time.Now().Add(time.Hour).Unix()), http.StatusUnauthorized)

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	auth := "Bearer " + token
	post("/stream/start", `{"rate":0}`, auth, http.StatusBadRequest)
	post("/stream/start", `{"rate":100}`, auth, http.StatusOK)

	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, message, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(message, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got["userId"] != 141.0 || got["eventId"] != 44600062.0 || got["action"] != "VIEW" {
		t.Fatalf("beklenmeyen mesaj: %s", message)
	}
	if _, err := time.Parse(time.RFC3339, got["timestamp"].(string)); err != nil {
		t.Fatal(err)
	}

	post("/stream/stop", "", auth, http.StatusOK)
	post("/stream/start", "", auth, http.StatusOK)
	if running, rate := streamer.State(); !running || rate != DefaultRate {
		t.Fatalf("running=%v rate=%d", running, rate)
	}
}

func TestWebSocketOriginRestriction(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")

	hub := NewHub()
	streamer := NewStreamer(NewReader(strings.NewReader(sample)), hub, &Catalog{})
	go streamer.Run()
	server := httptest.NewServer(Routes(hub, streamer))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	// Yabanci Origin -> 403 Forbidden
	_, res, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Origin": {"https://evil.example"}})
	if err == nil {
		t.Fatal("yabanci Origin reddedilmeliydi")
	}
	if res == nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("beklenen 403, gelen: %v", res)
	}

	// Izinli Origin -> 101 Switching Protocols
	conn, res, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Origin": {"http://localhost:3000"}})
	if err != nil {
		t.Fatalf("izinli Origin baglanamadi: %v (status=%v)", err, res)
	}
	conn.Close()
}
