package docs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMountServesSpecAndDocs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Mount(r, r.Group("/api"))

	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}

	if w := get("/api/docs"); w.Code != http.StatusOK {
		t.Fatalf("/api/docs = %d", w.Code)
	}

	w := get("/api/openapi.json")
	if w.Code != http.StatusOK {
		t.Fatalf("/api/openapi.json = %d", w.Code)
	}
	var spec struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}

	ops := 0
	for _, item := range spec.Paths {
		ops += len(item)
	}
	if ops != len(endpoints) {
		t.Fatalf("spec has %d operations, table has %d", ops, len(endpoints))
	}
}
