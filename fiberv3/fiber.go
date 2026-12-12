// Package monitoriofiberv3 reports errors from Fiber v3 apps to Monitor.io.
package monitoriofiberv3

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"

	monitorio "github.com/monitor-io/monitorio-go/v2"
)

// New returns middleware that gives every request its own Monitor.io scope,
// with the request and the route ("GET /orders/:id") as the transaction. The
// scope is on c.Context(). A panic is sent as an unhandled fatal event and
// re-panics, so register New after the recover middleware:
//
//	app.Use(recover.New(), monitoriofiberv3.New())
func New() fiber.Handler { return handle }

// handle is a function of this package, not a closure made in New: New is
// inlined into the application, and a closure would be compiled as one of
// the application's own functions and show up in its stack traces.
func handle(c fiber.Ctx) (err error) {
	scope := monitorio.NewScope()
	c.SetContext(monitorio.ContextWithScope(c.Context(), scope))
	scope.SetRequest(request(c))
	if route := endpoint(c); route != "" {
		scope.SetTransaction(strings.Clone(c.Method() + " " + route))
	}
	monitorio.RunWithScope(scope, func() { err = c.Next() })
	return err
}

func endpoint(c fiber.Ctx) string {
	if r := c.Endpoint(); r != nil {
		return r.Path
	}
	return ""
}

// request copies what Fiber exposes of the request; its strings are only
// valid until the handler returns.
func request(c fiber.Ctx) monitorio.Request {
	headers := http.Header{}
	for name, values := range c.GetReqHeaders() {
		for _, v := range values {
			headers.Add(strings.Clone(name), strings.Clone(v))
		}
	}
	return monitorio.Request{
		Method:      strings.Clone(c.Method()),
		URL:         strings.Clone(c.Scheme() + "://" + c.Host() + c.Path()),
		QueryString: string(c.Request().URI().QueryString()),
		Headers:     headers,
		RemoteAddr:  strings.Clone(c.IP()),
	}
}
