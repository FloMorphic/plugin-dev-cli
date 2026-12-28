package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterAndFetchEnv(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/extension", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer tok" {
			t.Fatalf("auth header %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": ExtensionRecord{
				ID:       "ext-1",
				Kind:     "extension",
				Type:     "plugin",
				Name:     "demo",
				PluginID: "demo-uuid",
			},
			"error": nil,
		})
	})
	mux.HandleFunc("/extension/id/ext-1/env", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": EnvResponse{
				Env:      "PLUGIN_ID=demo-uuid\nINFRA_URL=localhost:4222\nINFRA_CRED=abc\n",
				EnvFile:  ".env.inflow",
				PluginID: "demo-uuid",
			},
			"error": nil,
		})
	})
	mux.HandleFunc("/extension/id/ext-1/sync", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": SyncResult{PluginID: "demo-uuid", Added: 1},
			"error": nil,
		})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := New(srv.URL, "tok")
	rec, err := c.RegisterPlugin("demo", "desc", "cli")
	if err != nil {
		t.Fatal(err)
	}
	if rec.PluginID != "demo-uuid" || rec.ID != "ext-1" {
		t.Fatalf("record %+v", rec)
	}

	env, err := c.FetchEnv(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if env.PluginID != "demo-uuid" || env.Env == "" {
		t.Fatalf("env %+v", env)
	}

	sync, err := c.Sync(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sync.Added != 1 {
		t.Fatalf("sync %+v", sync)
	}
}

func TestAPIErrorEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":  nil,
			"error": map[string]any{"message": "name is required", "code": 400},
		})
	}))
	defer srv.Close()

	c := New(srv.URL, "")
	_, err := c.RegisterPlugin("demo", "", "go")
	if err == nil {
		t.Fatal("expected error")
	}
}
