package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Lab-only fault injection. The route is registered only when
// FAULT_INJECTION_ENABLED=true (see cmd/root.go).
//
// The crash runs in a goroutine, outside gin.Recovery, so the process exits and
// Kubernetes restarts the container. Tests replace crashApp/crashDelay to avoid
// taking down the test process.
var (
	crashDelay = 200 * time.Millisecond
	crashApp   = func() {
		var cache map[string]int
		cache["fault"] = 1 // nil map write: unrecovered panic outside the HTTP handler
	}
)

// CrashHdl acknowledges the request, then crashes the process shortly after so
// the caller can observe the response and the platform restart.
func (api *api) CrashHdl() func(*gin.Context) {
	return func(c *gin.Context) {
		go func() {
			time.Sleep(crashDelay)
			crashApp()
		}()

		c.JSON(http.StatusAccepted, gin.H{"data": "crash scheduled"})
	}
}
