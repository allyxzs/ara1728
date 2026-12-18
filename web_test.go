package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1728"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 {
		t.Fatalf("demo status %d", rec.Code)
	}
}

func TestTrilingualPage(t *testing.T) {
	m := regexp.MustCompile(`const I18N = (\{.*\});`).FindStringSubmatch(PaginaHTML)
	if m == nil {
		t.Fatal("I18N dictionary not found")
	}
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &i18n); err != nil {
		t.Fatal(err)
	}
	if len(i18n["en"]) == 0 || len(i18n["en"]) != len(i18n["pt"]) || len(i18n["en"]) != len(i18n["es"]) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(i18n["en"]), len(i18n["pt"]), len(i18n["es"]))
	}
	for k := range i18n["en"] {
		if _, ok := i18n["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := i18n["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	if !strings.Contains(PaginaHTML, "localStorage") || !strings.Contains(PaginaHTML, `data-lang="es"`) {
		t.Fatal("selector/localStorage missing")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), other) {
				t.Fatalf("%s missing link to %s", name, other)
			}
		}
	}
	_ = http.MethodGet
}
