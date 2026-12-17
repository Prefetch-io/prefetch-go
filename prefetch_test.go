package prefetch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "test" {
			t.Error("missing key")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /brand":
			if r.URL.Query().Get("url") != "a&b" || r.URL.Query().Get("css") != "false" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"data":"ok"}`)
		case "POST /scrape":
			var body Params
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["url"] != "a" {
				t.Error("body")
			}
			w.WriteHeader(429)
			fmt.Fprint(w, `{"error":"slow down","retryable":true}`)
		case "GET /batch/scrape/job":
			http.Redirect(w, r, "/brand", 302)
		default:
			t.Error(r.URL)
		}
	}))
	defer server.Close()
	client, err := New("test")
	if err != nil {
		t.Fatal(err)
	}
	client.BaseURL = server.URL
	ctx := context.Background()
	data, err := client.Brand(ctx, Params{"url": "a&b", "css": false})
	if err != nil || data["data"] != "ok" {
		t.Fatal(data, err)
	}
	_, err = client.Scrape(ctx, Params{"url": "a"})
	var api *APIError
	if !errors.As(err, &api) || api.Status != 429 || api.Body["retryable"] != true {
		t.Fatal(err)
	}
	_, err = client.BatchStatus(ctx, "scrape", "job", nil)
	if !errors.As(err, &api) || api.Status != 302 {
		t.Fatal(err)
	}
}
