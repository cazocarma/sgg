package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestFailEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	Fail(c, http.StatusNotFound, "no_encontrado", "no existe")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status %d", w.Code)
	}
	var body map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["error"]["code"] != "no_encontrado" || body["error"]["mensaje"] != "no existe" {
		t.Fatalf("envelope %v", body)
	}
}
