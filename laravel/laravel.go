// Package monitoriolaravel reports errors from Laravel Go (go.laravel.com)
// apps to Monitor.io.
package monitoriolaravel

import (
	"context"
	"errors"
	"sync/atomic"

	"go.laravel.com/web"

	monitorio "github.com/monitor-io/monitorio-go/v2"
)

// warned is set once Report has logged that a request did not pass through
// Middleware.
var warned atomic.Bool

// boundKey marks the context of a request that passed through Middleware.
type boundKey struct{}

// Report is a web.Errors.Report hook that sends server errors to Monitor.io.
// Use it together with Middleware:
//
//	laravel.New(laravel.Options{
//		Middleware: func(m *laravel.Middleware, _ *config.Config) {
//			m.Web.Append(monitoriolaravel.Middleware{})
//			m.API.Append(monitoriolaravel.Middleware{})
//		},
//		Errors: web.Errors{Report: monitoriolaravel.Report},
//	})
//
// A recovered panic, in a handler or in background work, is sent as an
// unhandled fatal event whose stack starts where it panicked; an error a
// handler returned with web.Fail is sent as a handled error. During a
// request the event carries the request and the route ("POST /orders/{id}")
// as the transaction.
//
// Report alone does not keep requests apart. Laravel Go runs the handler of
// a route on a goroutine of its own, and without Middleware that goroutine
// is in no request: monitorio.SetUser, SetTag, SetContext and AddBreadcrumb
// in a handler then change the global scope, and the user of one request is
// sent with the events of every other one. The first time Report gets an
// error of a routed request that did not pass through Middleware it logs a
// warning to monitorio.Logger.
func Report(ctx context.Context, err error) {
	opts := []monitorio.CaptureOption{monitorio.WithContext(ctx)}
	if r, ok := ctx.(*web.Request); ok {
		scope := monitorio.ScopeFromContext(r)
		if scope == nil {
			scope = monitorio.NewScope()
			scope.SetHTTPRequest(r.Request)
			opts = append(opts, monitorio.WithContext(monitorio.ContextWithScope(ctx, scope)))
		}
		route := r.Route().URI
		if route != "" {
			scope.SetTransaction(r.Method + " " + route)
		}
		if bound, _ := r.Context().Value(boundKey{}).(bool); !bound && route != "" {
			warnUnbound(r.Method + " " + route)
		}
	}
	var panicked *web.PanicError
	if errors.As(err, &panicked) {
		monitorio.CapturePanic(panicked.Value, append(opts, monitorio.WithStackTrace(panicked.Stack))...)
		return
	}
	monitorio.CaptureException(err, opts...)
}

// warnUnbound logs, once per process, that the request of the given route
// did not pass through Middleware.
func warnUnbound(route string) {
	logger := monitorio.Logger
	if logger == nil || !warned.CompareAndSwap(false, true) {
		return
	}
	logger.Printf("monitoriolaravel.Report: the request %s did not pass through monitoriolaravel.Middleware{}. "+
		"Without it, what a handler sets with monitorio.SetUser, SetTag, SetContext and AddBreadcrumb goes to the global scope "+
		"and is sent with the events of other requests. Add monitoriolaravel.Middleware{} to the web and API middleware stacks. "+
		"This is logged once.", route)
}

// Middleware gives the handlers of a route their request's Monitor.io scope
// with the route ("POST /orders/{id}") as the transaction, so that the
// events a handler sends itself have the route as well. Add it to the web
// and API stacks, where the route is known:
//
//	laravel.New(laravel.Options{
//		Middleware: func(m *laravel.Middleware, _ *config.Config) {
//			m.Web.Append(monitoriolaravel.Middleware{})
//			m.API.Append(monitoriolaravel.Middleware{})
//		},
//		Errors: web.Errors{Report: monitoriolaravel.Report},
//	})
//
// Laravel Go runs the handler of a route with a time limit on a goroutine of
// its own. Middleware makes the scope the current one there, so SetUser,
// SetTag and AddBreadcrumb in a handler stay with its request. It uses the
// scope of monitorio.Middleware when the app is wrapped in it, and makes one
// for the request otherwise.
type Middleware struct{}

// Handle implements web.Middleware.
func (Middleware) Handle(r *web.Request, next web.Next) (res *web.Response) {
	scope := monitorio.ScopeFromContext(r)
	ctx := context.WithValue(r.Context(), boundKey{}, true)
	if scope == nil {
		scope = monitorio.NewScope()
		scope.SetHTTPRequest(r.Request)
		ctx = monitorio.ContextWithScope(ctx, scope)
	}
	r = r.WithContext(ctx)
	if route := r.Route().URI; route != "" {
		scope.SetTransaction(r.Method + " " + route)
	}
	monitorio.RunWithScope(scope, func() { res = next(r) })
	return res
}
