package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestCrashHdlAcknowledgesAndSchedulesCrash(t *testing.T) {
	gin.SetMode(gin.TestMode)

	called := make(chan struct{}, 1)
	oldDelay, oldCrash := crashDelay, crashApp
	crashDelay, crashApp = time.Millisecond, func() { called <- struct{}{} }
	defer func() { crashDelay, crashApp = oldDelay, oldCrash }()

	router := gin.New()
	router.POST("/debug/crash", (&api{}).CrashHdl())

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/debug/crash", nil))

	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusAccepted)
	}
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("crash was not scheduled")
	}
}
