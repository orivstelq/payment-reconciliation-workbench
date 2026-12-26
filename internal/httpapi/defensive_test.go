package httpapi

import (
	"encoding/csv"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginAddressAndRetry(t *testing.T) {
	for _, key := range []string{"127.0.0.1", "user:operator", "invalid"} {
		s := Server{cfg: Config{Origin: "http://localhost"}, limiter: limit{attempts: map[string]bucket{}}}
		for range 12 {
			s.limiter.take(key)
		}
		r := httptest.NewRequest("POST", "/api/v1/login", strings.NewReader(`{"Username":"Operator"}`))
		r.Header.Set("Origin", s.cfg.Origin)
		r.Header.Set("Content-Type", "application/json")
		r.RemoteAddr = "127.0.0.1:9999"
		if key == "invalid" {
			r.RemoteAddr = "missing-port"
		}
		w := httptest.NewRecorder()
		s.login(w, r)
		if key == "invalid" {
			if w.Code != 400 {
				t.Fatal(w.Code)
			}
			continue
		}
		if w.Code != 429 || w.Header().Get("Retry-After") != "120" {
			t.Fatal(key, w.Code)
		}
	}
}

func TestJournalWriteAndFlushLimits(t *testing.T) {
	for _, n := range []int{3, 4, 9000} {
		b := journalBuffer{limit: 4}
		w := csv.NewWriter(&b)
		err := w.Write([]string{strings.Repeat("a", n)})
		if n > 4096 && !errors.Is(err, errExportLimit) {
			t.Fatal("write limit", err)
		}
		w.Flush()
		if n == 3 {
			if w.Error() != nil || b.data.String() != "aaa\n" {
				t.Fatal("exact boundary")
			}
		} else if !errors.Is(w.Error(), errExportLimit) || b.data.Len() > 4 {
			t.Fatal(n, w.Error())
		}
	}
}
