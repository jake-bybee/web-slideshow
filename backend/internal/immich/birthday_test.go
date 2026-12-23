package immich

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsBirthday(t *testing.T) {
	today := time.Date(2026, time.December, 23, 15, 0, 0, 0, time.Local)
	if !IsBirthday("1990-12-23", today) {
		t.Fatal("expected a birthday")
	}
	if IsBirthday("1990-12-24", today) || IsBirthday("", today) || IsBirthday("nope", today) {
		t.Fatal("expected no birthday")
	}
	leapDay := time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC)
	if !IsBirthday("2000-02-29T00:00:00.000Z", leapDay) {
		t.Fatal("expected leap-day birthday")
	}
	if IsBirthday("2000-02-29", time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("feb 29 does not match march 1")
	}
}

func TestSlideshowUsesBirthdayPeople(t *testing.T) {
	const (
		birthdayID = "22222222-2222-4222-8222-222222222222"
		otherID    = "33333333-3333-4333-8333-333333333333"
		assetID    = "11111111-1111-4111-8111-111111111111"
	)
	today := time.Date(2026, time.December, 23, 8, 0, 0, 0, time.Local)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/people":
			if r.URL.Query().Get("page") == "2" {
				_, _ = w.Write([]byte(`{"people":[{"id":"` + birthdayID + `","name":"Ada","birthDate":"1984-12-23","isHidden":false}],"hasNextPage":false}`))
				return
			}
			_, _ = w.Write([]byte(`{"people":[{"id":"` + otherID + `","name":"Bea","birthDate":"1980-01-02","isHidden":false},{"id":"` + birthdayID + `","name":"Hidden","birthDate":"1984-12-23","isHidden":true}],"hasNextPage":true}`))
		case "/api/search/random":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			people := body["filter"].(map[string]any)["personIds"].(map[string]any)["any"].([]any)
			if len(people) != 1 || people[0] != birthdayID {
				t.Fatalf("person filter: %#v", people)
			}
			_, _ = w.Write([]byte(`[{"id":"` + assetID + `"}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	urls, err := New(server.URL+"/api", "secret").SlideshowURLs(context.Background(), 4, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 {
		t.Fatalf("urls: %#v", urls)
	}
}

func TestSlideshowFallsBackWithoutBirthdays(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/people":
			_, _ = w.Write([]byte(`{"people":[{"id":"33333333-3333-4333-8333-333333333333","name":"Bea","birthDate":"1980-01-02"}],"hasNextPage":false}`))
		case "/api/search/random":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if _, ok := body["filter"].(map[string]any)["personIds"]; ok {
				t.Fatal("random search should not filter people")
			}
			_, _ = w.Write([]byte(`[{"id":"11111111-1111-4111-8111-111111111111"}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	today := time.Date(2026, time.December, 23, 8, 0, 0, 0, time.Local)
	urls, err := New(server.URL+"/api", "secret").SlideshowURLs(context.Background(), 4, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 {
		t.Fatalf("urls: %#v", urls)
	}
}
