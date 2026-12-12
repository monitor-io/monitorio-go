//go:build !go1.23

package monitorio

import "net/http"

func requestPattern(*http.Request) string { return "" }
