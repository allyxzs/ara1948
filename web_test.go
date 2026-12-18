package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoPage(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1948" {
		t.Fatalf("health = %v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "pamonha") {
		t.Fatalf("demo = %s", body)
	}
	resp, _ = http.Get(srv.URL + "/")
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), `data-lang="pt"`) {
		t.Fatal("page missing PT selector")
	}
}

func TestPostAndErrors(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/bundle", "application/json",
		strings.NewReader(`{"dish":"polenta","servings":6,"sugar_level":2}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("post = %v %v", resp, err)
	}
	resp.Body.Close()
	resp, _ = http.Post(srv.URL+"/api/bundle", "application/json",
		strings.NewReader(`{"dish":"pizza","servings":6,"sugar_level":2}`))
	if resp.StatusCode != 400 {
		t.Fatalf("bad post status = %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Get(srv.URL + "/nope")
	if resp.StatusCode != 404 {
		t.Fatalf("missing status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestI18nParityAndReadmes(t *testing.T) {
	raw := strings.Split(paginaHTML, "var I18N=")[1]
	raw = strings.Split(raw, ";\nvar FIELDS")[0]
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(raw), &i18n); err != nil {
		t.Fatal(err)
	}
	if len(i18n) != 3 {
		t.Fatalf("langs = %v", i18n)
	}
	keys := len(i18n["en"])
	if keys < 20 || len(i18n["pt"]) != keys || len(i18n["es"]) != keys {
		t.Fatalf("key counts en/pt/es = %d/%d/%d", keys, len(i18n["pt"]), len(i18n["es"]))
	}
	for k := range i18n["en"] {
		if _, ok := i18n["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := i18n["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	if !strings.Contains(paginaHTML, "localStorage") {
		t.Fatal("page missing localStorage")
	}
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing %s", name, other)
			}
		}
	}
}
