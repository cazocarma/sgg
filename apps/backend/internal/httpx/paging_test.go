package httpx

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func ctxWithQuery(q string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?"+q, nil)
	return c
}

func TestParsePageDefaults(t *testing.T) {
	p := ParsePage(ctxWithQuery(""))
	if p.Limit != 50 || p.Offset != 0 {
		t.Fatalf("got %+v want {50 0}", p)
	}
}

func TestParsePageClampsAndParses(t *testing.T) {
	if p := ParsePage(ctxWithQuery("limit=999&offset=20")); p.Limit != 200 || p.Offset != 20 {
		t.Fatalf("clamp got %+v want {200 20}", p)
	}
	if p := ParsePage(ctxWithQuery("limit=-5&offset=-9")); p.Limit != 50 || p.Offset != 0 {
		t.Fatalf("neg got %+v want {50 0}", p)
	}
}
