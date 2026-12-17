<p>
  <a href="https://monitor.io">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://cdn.cronitor.io/static/img/monitorio-logo-dark.svg">
      <source media="(prefers-color-scheme: light)" srcset="https://cdn.cronitor.io/static/img/monitorio-logo-light.svg">
      <img alt="Monitor.io" src="https://cdn.cronitor.io/static/img/monitorio-logo-light.svg" width="222" height="28">
    </picture>
  </a>
</p>

# Monitor.io Go SDK
![Test](https://github.com/monitor-io/monitorio-go/workflows/Test/badge.svg)

> Moved from [`cronitorio/cronitor-go`](https://github.com/cronitorio/cronitor-go).

[Monitor.io](https://monitor.io/) is production monitoring for developers and their agents — error tracking, cron and background job monitoring, uptime checks, heartbeats, web analytics, and status pages in one tool. Use the Go SDK to capture errors, monitor background jobs and scheduled tasks, send custom telemetry, and configure monitors via the API. See the [Monitor.io docs](https://monitor.io/docs) for full reference guides.

In this guide:

- [Installation](#installation)
- [Monitoring Background Jobs](#monitoring-background-jobs)
- [Sending Telemetry Events](#sending-telemetry-events)
- [Error Tracking](#error-tracking)
- [Configuring Monitors](#configuring-monitors)
- [Package Configuration & Env Vars](#package-configuration)
- [Migrating from cronitor-go](#migrating-from-cronitor-go)
- [Roadmap](#roadmap)
- [Contributing](#contributing)

## Installation

```
go get github.com/monitor-io/monitorio-go/v2
```

The package requires Go 1.21 or later and depends only on `gopkg.in/yaml.v3`.

## Monitoring Background Jobs

`monitorio.Job` is a lightweight way to monitor any background task regardless of how it is executed. It sends a telemetry event before calling your function and after it returns. If your function returns an error (or panics) a `fail` event is sent and the error is returned (or the panic re-raised).

```go
package main

import "github.com/monitor-io/monitorio-go/v2"

func main() {
    // your api keys can found here - https://monitor.io/settings/api
    monitorio.APIKey = "apiKey123"

    // Wrap any function to monitor it.
    // If no monitor matches the provided key, one will be created automatically.
    out, err := monitorio.Job("send-invoices", func() (any, error) {
        return sendInvoices()
    })
    _ = out
    _ = err
}
```

`monitorio.RunJob` is the generic form that preserves the return type of your function, and `monitorio.NewJob` wraps a function once so every invocation is monitored:

```go
count, err := monitorio.RunJob("send-invoices", func() (int, error) {
    return sendInvoices()
})

sendInvoicesJob := monitorio.NewJob("send-invoices", sendInvoices)
sendInvoicesJob() // pings run, then complete or fail
```

Options: `monitorio.WithJobEnv("staging")` sends the pings with a specific environment, `monitorio.WithLogOutput(false)` stops the function's return value being sent as the message of the `complete` event, and `monitorio.WithCaptureExceptions(false)` stops a failure being sent as an error event (see [Error Tracking](#errors-inside-monitoriojob)). The `fail` ping carries the text of the panic or the error, and the `complete` ping the return value; in these messages, as in every ping message, credentials (the token after `Bearer` or `Basic`, the userinfo of a URL, `token=...` and other values named like a credential) are replaced with `[Filtered]`.

#### You can provide monitor attributes that will be synced when your app starts

To sync attributes, provide an API key with monitor:write privileges. Attributes are queued by `monitorio.WithAttributes` and sent to Monitor.io with a single call to `monitorio.SyncMonitors()`, so call it once your jobs are registered (there is no background goroutine). `NewJob` queues attributes when the job is wrapped; `Job` and `RunJob` queue them each time they run. The queue holds one entry per monitor key, so the most recent attributes for a key win.

```go
// Copy your SDK Integration key from https://monitor.io/app/settings/api
monitorio.APIKey = "apiKey123"

sendInvoicesJob := monitorio.NewJob("send-invoices", sendInvoices,
    monitorio.WithAttributes(map[string]any{
        "schedule": "0 8 * * *",
        "notify":   []string{"devops-alerts"},
    }))

if err := monitorio.SyncMonitors(); err != nil {
    log.Printf("could not sync monitors: %v", err)
}
```

## Sending Telemetry Events

If you want to send heartbeat events, or want finer control over when/how [telemetry events](https://monitor.io/docs/telemetry-api) are sent for your jobs, you can create a monitor instance and call the `Ping` method.

```go
// your api keys can found here - https://monitor.io/settings/api
monitorio.APIKey = "apiKey123"

// optionally, set an environment
monitorio.Environment = "staging"

monitor := monitorio.NewMonitor("heartbeat-monitor")
monitor.Ping(monitorio.PingOptions{}) // send a heartbeat event

// optional params can be passed in PingOptions.
// for a complete list see https://monitor.io/docs/telemetry-api#parameters
monitor.Ping(monitorio.PingOptions{
    State:   monitorio.StateRun, // run|complete|fail used to measure lifecycle of a job, ok used for manual reset only.
    Message: "",                // message that will be displayed in alerts as well as monitor activity panel on your dashboard.
    Metrics: map[string]float64{
        "duration":      100,  // how long the job ran (complete|fail only). Monitor.io will calculate this when not provided
        "count":         4500, // if your job is processing a number of items you can report a count
        "error_count":   10,   // the number of errors that occurred while this job was running
        "queue_depth":   42,
        "quality_score": 0.98,
    },
})
```

`PingOptions.Metrics` accepts any metric name and value.

`Ping` returns an error if the request could not be delivered. If neither an API key nor an ingest key is configured it logs an error and returns `nil` without sending anything, so a missing key never breaks your job.

Per-monitor overrides are available as options: `monitorio.WithAPIKey`, `monitorio.WithAPIVersion` and `monitorio.WithEnv`.

## Error Tracking

Monitor.io captures errors and messages natively, with no extra dependency. Events are sent from a background goroutine, so your code never waits on the network: each request times out after `monitorio.IngestTimeout` (default 5 seconds), and no error or panic from the SDK reaches your code. A send that fails is logged once; later failures are not logged until a send succeeds.

Set `monitorio.IngestKey` (or the `MONITORIO_INGEST_KEY` environment variable) to the ingest key of an Error App, created in the Monitor.io dashboard or with `monitorio.CreateErrorApp`. `monitorio.IngestURL` is optional and defaults to `https://ingest.monitor.io`. It is the host for both telemetry pings and error events, so setting it once moves both. EU accounts set it to `https://eu.ingest.monitor.io` (`https://eu.monitorio.link` still works and is treated the same):

```go
monitorio.IngestKey = "<ingest_key>"                    // or MONITORIO_INGEST_KEY
// monitorio.IngestURL = "https://eu.ingest.monitor.io" // EU accounts only, or MONITORIO_INGEST_URL
monitorio.Environment = "production"                    // optional, or MONITORIO_ENVIRONMENT
monitorio.Release = "2.4.1"                             // optional, or MONITORIO_RELEASE
```

An ingest key alone sends both errors and job pings: without an API key, `monitorio.Job` and `Ping` send their pings with the ingest key. Syncing monitors (`monitorio.SyncMonitors`, `monitorio.ApplyConfig`) and the REST API need an API key.

#### Capturing errors and messages

```go
if err := importOrders(); err != nil {
    monitorio.CaptureException(err,
        monitorio.WithMonitor("import-orders"),
        monitorio.WithLevel(monitorio.LevelError),
        monitorio.WithTags(map[string]string{"region": "us-east-1"}),
        monitorio.WithExtra(map[string]any{"batch": 42}),
        monitorio.WithFingerprint("import-orders", "timeout"),
    )
}

monitorio.CaptureMessage("Disk 90% full",
    monitorio.WithLevel(monitorio.LevelWarning),
    monitorio.WithTags(map[string]string{"host": "worker-1"}),
    monitorio.WithExtra(map[string]any{"mount": "/var"}),
    monitorio.WithFingerprint("disk-space-warning"),
)

// bound to a monitor and its environment
monitor := monitorio.NewMonitor("import-orders")
monitor.CaptureException(err)
monitor.CaptureMessage("Import finished with warnings", monitorio.WithLevel(monitorio.LevelWarning))
```

`CaptureException` and `CaptureMessage` return the event id, or `""` if nothing was queued (for example when `monitorio.IngestKey` is not set, or the error is `nil`). The default level is `error` for errors and `info` for messages; the levels are `LevelFatal`, `LevelError`, `LevelWarning`, `LevelInfo` and `LevelDebug`. `WithSeries` binds the event to one run of its monitor.

An error event holds the errors it wraps (`errors.Unwrap` and `errors.Join`, at most 10, oldest cause first), the hostname, release, environment and the `os`, `runtime` and `device` contexts. An error that recorded a stack where it was created, through a `StackTrace()` or `Callers()` method returning program counters (as errors from `github.com/pkg/errors` and `github.com/go-errors/errors` do), is sent with that stack. Otherwise the outermost error gets the stack of the goroutine that called `CaptureException`. Frames have five lines of source context where the source file can be read. Local variables are never sent. `WithFingerprint` takes one or more strings for custom grouping; leave it out to use Monitor.io's default grouping. Fields are capped (for example 4000 characters for messages and strings in `WithExtra`, 50 tags), and an event over 200 KB loses its breadcrumbs, then the source lines around each frame, then its extra data and custom contexts, then its request headers and cookies, then all but the last 20 frames of each error, then the source line of each frame; `extra._trimmed` says what was dropped. Monitor.io stores 256 KB of an event.

Up to 1000 events wait in the queue; more are dropped and counted. Go has no hook that runs when a program exits, so call `monitorio.Flush` before `main` returns, or at the end of a serverless handler. It waits up to the timeout you give and reports whether every queued event was sent:

```go
defer monitorio.Flush(2 * time.Second)
```

#### Panics

`monitorio.Recover` captures a panic as an unhandled `fatal` event whose stack starts where the panic happened, and stops it. `monitorio.RecoverAndRepanic` captures it, waits up to `monitorio.PanicFlushTimeout` (2 seconds by default) for the event to be sent, and panics again with the same value. Defer them directly: called from inside another deferred function they recover nothing. A panic that `RecoverAndRepanic` raises again is not sent a second time by an outer `Recover`, `RecoverAndRepanic` or integration, and `CaptureException` keeps the stack of its own call site even while a panic unwinds.

```go
func worker(ctx context.Context) {
    defer monitorio.RecoverWithContext(ctx) // the program keeps running
    process()
}

func main() {
    defer monitorio.Flush(2 * time.Second)
    defer monitorio.RecoverAndRepanic() // the program still crashes, after the event is sent
    run()
}

// a goroutine that shares the request scope and reports its panic before crashing
monitorio.Go(func() { sendReceipt(order) })
```

`monitorio.CapturePanic(value)` sends a value that a framework already recovered for you, with the same stack when it is called while the panic unwinds. When the framework reports it later, pass the stack it kept: `monitorio.CapturePanic(value, monitorio.WithStackTrace(debugStack))`, where `debugStack` is the output of `runtime/debug.Stack()` taken in the recovering function. `http.ErrAbortHandler` is never sent.

#### Users, tags, contexts and breadcrumbs

Every event merges the global scope, the scope of the request being served (see [Web frameworks](#web-frameworks)), the scope passed with `monitorio.WithContext(ctx)`, and then the options of the capture:

```go
monitorio.SetUser(monitorio.User{ID: "u_42", Email: "ada@example.com"})
monitorio.SetTag("tenant", "acme")
monitorio.SetContext("order", map[string]any{"id": 17, "total": 42.5})
monitorio.AddBreadcrumb(monitorio.Breadcrumb{Category: "payment", Message: "card authorised"})

monitorio.CaptureException(err, monitorio.WithUser(monitorio.User{ID: "u_7"}), monitorio.WithContext(ctx))
```

Inside a request these change the request's scope, so one request's user never reaches another's events. Outside a request they change the global scope, which every event of the process carries. Each scope keeps the last 100 breadcrumbs (`monitorio.MaxBreadcrumbs`).

"Inside a request" means on the goroutine that serves it, from the middleware until the handler returns. A goroutine that a handler starts is outside: it has the global scope, never the scope of whatever request its parent goroutine serves next. Keep it in the request's scope in one of two ways:

```go
// start it with monitorio.Go: it keeps the scope of this request, even after the request ended
monitorio.Go(func() { sendReceipt(order) })

// or take the scope from the request's context
go func(ctx context.Context) {
    monitorio.ScopeFromContext(ctx).AddBreadcrumb(monitorio.Breadcrumb{Message: "receipt queued"})
    monitorio.CaptureException(err, monitorio.WithContext(ctx))
}(r.Context())
```

`monitorio.NewScope` with `monitorio.ContextWithScope` makes a scope of your own.

#### Web frameworks

`monitorio.Middleware` gives each request its own scope with the request (URL, method, query string and headers) and the route as the transaction, such as `GET /orders/{id}`, shown as the culprit of the event. A panic is sent as an unhandled `fatal` event and then re-panics, so your recovery middleware still answers. Register the middleware inside it.

```go
mux := http.NewServeMux()
http.ListenAndServe(":8080", monitorio.Middleware(mux))

r := chi.NewRouter()
r.Use(middleware.Recoverer, monitorio.Middleware)
```

The middleware and the framework integrations wait for the event of a panic before they re-panic, up to `monitorio.PanicFlushTimeout`, 2 seconds by default. That wait is there for a panic that ends the process. A web server survives the panic of a request, and while Monitor.io is slow or unreachable every panicking request would be held for the full 2 seconds. In a server, turn the wait off: the event is then sent in the background, like any other.

```go
monitorio.PanicFlushTimeout = 0 // do not hold a panicking request; or a shorter wait, such as 200 * time.Millisecond
```

The setting also applies to `monitorio.RecoverAndRepanic` and `monitorio.Go`, whose panic does end the process, so with the wait off call `monitorio.Flush` where you still want the event of a crash, or keep a wait and make it short.

`http.TimeoutHandler` runs its handler on a goroutine of its own, so wrap the handler you give it: `http.TimeoutHandler(monitorio.Middleware(h), time.Second, "timeout")`. With `monitorio.Middleware` around the server as well, both share one scope and a panic is still sent once. A handler under `http.TimeoutHandler` that is not wrapped this way is outside the request: what it sets goes to the global scope.

The route comes from `Request.Pattern` (Go 1.23 and later, set by `http.ServeMux` and by chi v5.2.3 and later; with an older chi the event has no transaction), on the request `monitorio.Middleware` received. A middleware that passes a copy of the request on, such as chi's `middleware.RequestID`, hides the pattern from it, so register `monitorio.Middleware` after those. Other frameworks have their own module, so the core module depends on none of them:

| Framework | Module | Setup |
|-----------|--------|-------|
| net/http, chi | core | `monitorio.Middleware(handler)` |
| gin | `github.com/monitor-io/monitorio-go/gin` | `r.Use(gin.Recovery(), monitoriogin.New())` |
| Echo v4 | `github.com/monitor-io/monitorio-go/echo` | `e.Use(middleware.Recover(), monitorioecho.New())` |
| Echo v5 | `github.com/monitor-io/monitorio-go/echov5` | `e.Use(middleware.Recover(), monitorioechov5.New())` |
| Fiber v2 | `github.com/monitor-io/monitorio-go/fiber` | `app.Use(recover.New(), monitoriofiber.New())` |
| Fiber v3 | `github.com/monitor-io/monitorio-go/fiberv3` | `app.Use(recover.New(), monitoriofiberv3.New())` |
| Laravel Go | `github.com/monitor-io/monitorio-go/laravel` | `web.Errors{Report: monitoriolaravel.Report}` and `monitoriolaravel.Middleware{}`, see below |

Each integration module is versioned on its own and requires the core release that has the APIs it uses, `v2.2.0` or later; `go get` of the module brings it in.

Echo v5 and Fiber v3 are new major versions with their own import paths. Use the Monitor.io module and the framework packages of the same major version; a `v4` or `v2` import next to `echov5` or `fiberv3` does not compile:

```go
// Echo v5
import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	monitorioechov5 "github.com/monitor-io/monitorio-go/echov5"
)

// Fiber v3
import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	monitoriofiberv3 "github.com/monitor-io/monitorio-go/fiberv3"
)
```

With Fiber v2 the route is set only on panics. Laravel Go recovers handler panics itself and hands every server error to its `Report` hook: `monitoriolaravel.Report` sends a panic as an unhandled `fatal` event with its stack from where the handler panicked, and an error returned with `web.Fail` as a handled error, both with the request and the route. A panic in background work (`r.Background`) is sent with the stack Laravel Go kept from where it panicked.

Laravel Go runs the handler of a route on a goroutine of its own, to hold it to a time limit. Add `monitoriolaravel.Middleware{}` to the web and API stacks: it makes the request's scope the current one in the handler and sets the route as its transaction, so that the user, tags and breadcrumbs a handler sets stay with its request and the events a handler sends itself have the request and the route. Without it they go to the global scope and reach every later event, of this request and of all others. `monitoriolaravel.Report` logs a warning to `monitorio.Logger`, once per process, when it gets an error of a routed request that did not pass through the middleware.

```go
app, err := laravel.New(laravel.Options{
	Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(monitoriolaravel.Middleware{})
		m.API.Append(monitoriolaravel.Middleware{})
	},
	Errors: web.Errors{Report: monitoriolaravel.Report},
})
```

The middleware makes a scope for the request when there is none. Wrap the app in `monitorio.Middleware` as well (`http.ListenAndServe(addr, monitorio.Middleware(app))`) to have the same scope in Laravel Go's global middleware, which runs before a route is matched.

#### Logging

`monitorio.NewSlogHandler` records `log/slog` records as breadcrumbs of the scope on the record's context, or of the current scope, and passes them on to your handler. Sending records as events is opt-in:

```go
logger := slog.New(monitorio.NewSlogHandler(slog.NewJSONHandler(os.Stderr, nil), &monitorio.SlogOptions{
    BreadcrumbLevel: slog.LevelInfo, // the default
    EventLevel:      slog.LevelError, // leave nil to send no events
}))
logger.ErrorContext(ctx, "charge failed", "err", err) // an exception event for err, with the attributes as extra
```

A record with an `error` attribute becomes an exception event; others become message events. The line that becomes an event is a breadcrumb of later events, not of its own. For logrus and zap, use `github.com/monitor-io/monitorio-go/logrus` (`logrus.AddHook(monitoriologrus.NewHook(monitoriologrus.Options{}))`) and `github.com/monitor-io/monitorio-go/zap` (`zap.New(zapcore.NewTee(core, monitoriozap.NewCore(monitoriozap.Options{})))`), which take the same two levels.

The attributes or fields of a record are the data of its breadcrumb and the extra data of its event. A field whose name looks like a credential (`password`, `token`, `api_key`, also inside a group, a map or an object) is sent as `[Filtered]`; see [Personal data](#personal-data).

#### Personal data

By default events carry no personal data that the SDK collects on its own: no cookies, no client address, no header that holds one, and no value of a query parameter. A query is sent as its names, `email=[Filtered]&page=[Filtered]`, in the query string of the request and in every URL a request header holds; a parameter without a value (`?flag`) stays as it is. Those headers are recognised by their name, not from a fixed list: any name with `forwarded` in it other than the ones that describe the proxied request (`X-Forwarded-Proto`, `-Host`, `-Port` and similar), and any name with a part that is `ip`, `ipv4`, `ipv6`, `addr` or `address`, such as `X-Forwarded-For`, `Forwarded`, `X-Real-Ip`, `CF-Connecting-IPv6`, `Fly-Client-IP`, `X-Azure-ClientIP` or `CloudFront-Viewer-Address`. Set `monitorio.SendDefaultPII = true` to send them; the client address then also becomes the user's address when you set none, and query values are sent except those of credentials. Data you set yourself, such as `monitorio.SetUser`, is always sent. Values of headers, cookies and query parameters whose names look like credentials (`Authorization`, `token`, `session`, `api_key`, `PHPSESSID`, `sig`, `otp`, `pin`, `ssn` and similar) are replaced with `[Filtered]` either way, as is a query parameter named `code` (the authorization code of an OAuth redirect), a header value that holds a URL is filtered like the request's own URL (no userinfo, credential parameters replaced), whatever the header is called (`Referer`, `Origin`, `X-Original-Url`, or a path with a query as in `X-Original-Uri`), and request bodies are never sent. The same names are filtered in the data you attach: a key of `WithExtra`, `SetContext` or a breadcrumb's `Data`, at any depth and as the name of a struct field, has its value replaced with `[Filtered]` (`code` is not one of these names there).

The text of an error or a panic, of a message and of a breadcrumb, and every string value in extra data, contexts and breadcrumb data (such as the text of an error in a log field), is sent as written, except for three shapes of credentials, which are replaced with `[Filtered]` before the event leaves the process: the token after `Bearer` or `Basic`, the userinfo of a URL (`postgres://app:hunter2@db/shop`), and the value of `name=value` or `name: value`, bare or in quotes, when the name is that of a credential (`token=abc`, `"password": "hunter2"`, `Authorization: ...`). Other personal data in that text, such as an e-mail address, is not removed, with one exception: text from your log output. Without `SendDefaultPII`, e-mail addresses and IPv4 and IPv6 addresses are replaced with `[Filtered]` in the message of a log breadcrumb (category `log`, as the slog handler and the logrus and zap integrations record them), in the strings of its data, and in the message of an event made from a log record (`WithLogRecord`). Error text, `CaptureMessage` text, extra data, tags and the user are sent as you wrote them.

To change or drop an event before it leaves the process, set `monitorio.BeforeSend`. It gets every error and message event (from `CaptureException`, `CaptureMessage`, panics, jobs and log records, each once; not telemetry pings) as the JSON object Monitor.io receives, after the SDK's own filters, and an `EventHint` whose `Err` is the captured error. Return the event to send it, or `nil` to drop it:

```go
monitorio.BeforeSend = func(event map[string]any, hint monitorio.EventHint) map[string]any {
	if extra, ok := event["extra"].(map[string]any); ok {
		delete(extra, "customer_note")
	}
	return event
}
```

A `BeforeSend` that panics, or returns what cannot be sent as an event, drops the event and logs a warning to `monitorio.Logger`; it never crashes the application.

The SDK's own log lines (`monitorio.Logger`) are never sent as events, even when `monitorio.Logger` writes to a logger with one of the logging integrations.

#### Testing

`monitoriotest.NewServer(t)` points the package at a local endpoint for the length of a test, and `Events(t)` returns the events your code sent.

#### Errors inside `monitorio.Job`

When the function given to `monitorio.Job`, `monitorio.RunJob` or `monitorio.NewJob` returns an error or panics, the `fail` ping is sent first, then one unhandled error event bound to the same monitor and run series. For a returned error the event has the stack where the job was called; for a panic, the stack at the panic, with level `fatal`. The job waits up to 2 seconds for the event to be sent, then returns your error unchanged or panics again with the same value. A panic the job sent is not sent a second time, or waited for again, by a `monitorio.RecoverAndRepanic`, `monitorio.Middleware`, integration or `monitorio.Go` around the job. Without an ingest key nothing changes.

Auto-capture is on by default. Turn it off for every job or for one job:

```go
monitorio.CaptureExceptions = false

monitorio.Job("import-orders", importOrders, monitorio.WithCaptureExceptions(false))
```

An error is sent once: if your code passed it to `CaptureException` while the job ran, or an inner `monitorio.Job` captured it, it is not sent again when the job fails with it. Errors are matched by identity: pointers (such as the errors from `errors.New` and `fmt.Errorf`) by address, and other values only when they can be compared safely. An error of a struct type that holds a slice, map, function or interface is sent each time. Explicit `CaptureException` calls always send.

Errors and messages captured on the goroutine that runs a job are bound to its monitor and run automatically. Goroutines started inside the job are not: read the run with `monitorio.CurrentJob()` before you start them and pass it on:

```go
monitorio.Job("import-orders", func() (any, error) {
    key, series, _ := monitorio.CurrentJob()
    go func() {
        if err := importBatch(); err != nil {
            monitorio.CaptureException(err, monitorio.WithMonitor(key), monitorio.WithSeries(series))
        }
    }()
    return importOrders()
})
```

#### Managing Error Apps and Error Groups

Use `monitorio.ErrorApp` and `monitorio.ErrorGroup` with your REST API key (`monitorio.APIKey`):

```go
monitorio.APIKey = "apiKey123"

// Create and manage Error Apps
app, err := monitorio.CreateErrorApp("Billing API", nil)
data, err := app.Data()
fmt.Println(app.Key, data.GetString("ingest_key"), data.GetString("ingest_url"))

apps, err := monitorio.ListErrorApps(monitorio.ErrorAppListOptions{Page: 1, PageSize: 50})
_, err = app.Update(map[string]any{"name": "Payments API"})
_, err = app.RotateKey() // refreshes the ingest key in app.Data(); the old key stops working at once
err = app.Delete()

// Query and triage Error Groups
groups, err := monitorio.ListErrorGroups(monitorio.ErrorGroupListOptions{App: "app_0123456789abcdef", Status: "open", Env: "production"})
group := monitorio.NewErrorGroup("err_0123456789abcdef")
groupData, err := group.Data()
fmt.Println(groupData.GetString("title"))
_, err = group.Update("resolved", "production")

events, err := group.Events(monitorio.ErrorEventOptions{Env: "production", Limit: 25})
event, err := group.Event(events.GetString("data", "0", "event_id"))
```

`ListErrorApps` and `ListErrorGroups` return one page (default 50 rows). Set `AutoPaginate: true` to fetch every page. The API returns at most 200 rows in a page, so a larger `PageSize` is sent as 200. An unknown key gives an error that matches `monitorio.ErrErrorAppNotFound` or `monitorio.ErrErrorGroupNotFound`.

## Configuring Monitors

### YAML Configuration File

You can configure all of your monitors using a single YAML file. This can be version controlled and synced to Monitor.io as part of a deployment or build process. For details on all of the attributes that can be set, see the [Monitor API](https://monitor.io/docs/monitor-api) documentation.

```go
// your api keys can found here - https://monitor.io/settings/api
monitorio.APIKey = "apiKey123"

config, err := monitorio.ReadConfig("./monitorio.yaml") // parse the yaml file of monitors

err = monitorio.ValidateConfig() // send monitors to Monitor.io for configuration validation

err = monitorio.ApplyConfig() // sync the monitors from the config file to Monitor.io

err = monitorio.GenerateConfig() // generate a new config file from the Monitor.io API
```

The timeout value for `ValidateConfig`, `ApplyConfig` and `GenerateConfig` is 10 seconds by default. The value can be rewritten by setting the environment variable `MONITORIO_TIMEOUT` (in seconds). It can also be rewritten by assigning a value to `monitorio.Timeout`.

```go
monitorio.Timeout = 30 * time.Second
monitorio.ApplyConfig()
```

The `monitorio.yaml` file supports four top level keys: `jobs`, `checks`, `heartbeats` and `errors`. You can configure monitors under each key by defining [monitors](https://monitor.io/docs/monitor-api#attributes). Monitors under `errors` have type `error`; their `error` object and `error.*` assertions are described in the [Errors API](https://monitor.io/docs/errors-api#error-alerting-typeerror-monitors) documentation.

```yaml
jobs:
    nightly-database-backup:
        schedule: 0 0 * * *
        notify:
            - devops-alert-pagerduty
        assertions:
            - metric.duration < 5 minutes

    send-welcome-email:
        schedule: every 10 minutes
        assertions:
            - metric.count > 0
            - metric.duration < 30 seconds

checks:
    monitorio-homepage:
        request:
            url: https://monitor.io
            regions:
                - us-east-1
                - eu-central-1
                - ap-northeast-1
        assertions:
            - response.code = 200
            - response.time < 2s

    monitorio-ping-api:
        request:
            url: https://ingest.monitor.io/ping
        assertions:
            - response.body contains ok
            - response.time < .25s

heartbeats:
    production-deploy:
        notify:
            alerts: ['deploys-slack']
            events: true # send alert when the event occurs

errors:
    billing-errors:
        error: # which error events this monitor watches
            apps:
                - app_0123456789abcdef
            level: [error, fatal]
        assertions: # when it alerts
            - error.new = 0
            - error.group_count < 25 over 5 minutes
        notify:
            - devops-alert-pagerduty

```
#### Async Uploads
If you are working with large YAML files (300+ monitors), you may hit timeouts when trying to sync monitors in a single http request. This workload can be processed asynchronously by adding the key `async: true` to the config file. The request will immediately return a `batch_key`. If a `webhook_url` parameter is included, Monitor.io will POST to that URL with the results of the background processing and will include the `batch_key` matching the one returned in the initial response.

### PutMonitors

You can also create and update monitors by calling `monitorio.PutMonitors`. For details on all of the attributes that can be set see the Monitor API [documentation](https://monitor.io/docs/monitor-api#attributes).

```go
monitors, err := monitorio.PutMonitors([]map[string]any{
    {
        "type":     "job",
        "key":      "send-customer-invoices",
        "schedule": "0 0 * * *",
        "assertions": []string{
            "metric.duration < 5 min",
        },
        "notify": []string{"devops-alerts-slack"},
    },
    {
        "type":     "check",
        "key":      "Monitor.io Homepage",
        "schedule": "every 45 seconds",
        "request": map[string]any{
            "url": "https://monitor.io",
        },
        "assertions": []string{
            "response.code = 200",
            "response.time < 600ms",
        },
    },
}, monitorio.PutOptions{})
```

Pass `monitorio.PutOptions{Rollback: true}` to validate the monitors without saving them. A `400` response is returned as a `*monitorio.APIValidationError`. `monitorio.PutMonitorsYAML` accepts a document in the `monitorio.yaml` shape (`jobs`, `checks`, `heartbeats`, `errors`) and `monitorio.AsYAML` downloads all of your monitors as YAML.

### Listing and Inspecting Monitors

You can fetch multiple monitors using `monitorio.ListMonitors` with optional filtering and pagination:

```go
// Fetch specific monitors by key
monitors, err := monitorio.ListMonitors(monitorio.ListOptions{Keys: []string{"backup-job", "health-check", "send-invoices"}})

// Fetch all monitors (first page, 100 results by default)
monitors, err = monitorio.ListMonitors(monitorio.ListOptions{})

// Fetch monitors with filters
monitors, err = monitorio.ListMonitors(monitorio.ListOptions{Type: "check", State: "failing"})

// Fetch a specific page
monitors, err = monitorio.ListMonitors(monitorio.ListOptions{Type: "job", Page: 2, PageSize: 50})

// Fetch all pages automatically
monitors, err = monitorio.ListMonitors(monitorio.ListOptions{Type: "job", AutoPaginate: true})

// Search monitors
monitors, err = monitorio.ListMonitors(monitorio.ListOptions{Search: "backup"})
```

After fetching a monitor, access its data with `Data()` (cached after the first call; `Fetch()` always hits the API). The result is a `monitorio.MonitorData`, a plain `map[string]any` with typed accessors for common fields and `Get` for nested values:

```go
// Fetch an existing monitor
monitor := monitorio.NewMonitor("send-invoices")
data, err := monitor.Data()
if err != nil {
    // errors.Is(err, monitorio.ErrMonitorNotFound) when the key is unknown
}

// Access monitor attributes
fmt.Println(data.Name())
fmt.Println(data.Type())
fmt.Println(data.Schedule())

// Access nested data
fmt.Println(data.GetString("attributes", "code"))
if stamp, ok := data.Get("latest_event", "stamp"); ok {
    fmt.Println(stamp, data.GetString("latest_event", "event"))
}

// Pretty print the entire monitor as JSON
fmt.Println(data)
```

### Pausing, Resetting, and Deleting

```go
monitor := monitorio.NewMonitor("heartbeat-monitor")

monitor.Pause(24) // pause alerting for 24 hours
monitor.Unpause() // alias for Pause(0)
monitor.OK()      // manually reset to a passing state alias for monitor.Ping(monitorio.PingOptions{State: monitorio.StateOK})
monitor.Delete()  // destroy the monitor
```

### Errors

Every error returned by the package wraps one of the sentinels `monitorio.ErrMonitorNotFound`, `monitorio.ErrErrorAppNotFound`, `monitorio.ErrErrorGroupNotFound`, `monitorio.ErrConfigValidation`, `monitorio.ErrAPIValidation`, `monitorio.ErrAuthentication` and `monitorio.ErrAPI`, so they can be checked with `errors.Is`. The concrete types `*monitorio.MonitorNotFoundError`, `*monitorio.ErrorAppNotFoundError`, `*monitorio.ErrorGroupNotFoundError`, `*monitorio.ConfigValidationError`, `*monitorio.APIValidationError`, `*monitorio.AuthenticationError` and `*monitorio.APIError` carry details (key, HTTP status code, response body) and can be extracted with `errors.As`.

## Package Configuration

The package needs to be configured with your account's `API key` (for pings and the REST API), which is available on the [account settings](https://monitor.io/settings) page. Pings alone also work with the ingest key of an Error App in place of the API key. You can also optionally specify an `APIVersion` and an `Environment`. If not provided, your account default is used. These can also be supplied using the environment variables `MONITORIO_API_KEY`, `MONITORIO_API_VERSION`, `MONITORIO_ENVIRONMENT`.

```go
// your api keys can found here - https://monitor.io/settings
monitorio.APIKey = "apiKey123"
monitorio.APIVersion = "2020-10-01"
monitorio.Environment = "cluster_1_prod"
monitorio.IngestKey = "<ingest_key>"
monitorio.Release = "2.4.1"
```

| Setting                       | Environment variable      | Default                          |
|-------------------------------|---------------------------|----------------------------------|
| `monitorio.APIKey`             | `MONITORIO_API_KEY`        |                                  |
| `monitorio.APIVersion`         | `MONITORIO_API_VERSION`    |                                  |
| `monitorio.Environment`        | `MONITORIO_ENVIRONMENT`    |                                  |
| `monitorio.Timeout`            | `MONITORIO_TIMEOUT`        | `10s` (REST API calls)           |
| `monitorio.ConfigPath`         | `MONITORIO_CONFIG`         |                                  |
| `monitorio.IngestKey`          | `MONITORIO_INGEST_KEY`     |                                  |
| `monitorio.IngestURL`          | `MONITORIO_INGEST_URL`     | `https://ingest.monitor.io`      |
| `monitorio.IngestTimeout`      | `MONITORIO_INGEST_TIMEOUT` | `5s` (every ping and error event) |
| `monitorio.Release`            | `MONITORIO_RELEASE`        |                                  |
| `monitorio.CaptureExceptions`  |                           | `true`                           |
| `monitorio.PanicFlushTimeout`  |                           | `2s`                             |
| `monitorio.SendDefaultPII`     |                           | `false`                          |
| `monitorio.MaxBreadcrumbs`     |                           | `100`                            |
| `monitorio.BeforeSend`         |                           | `nil`                            |
| `monitorio.MonitorAPIURL`      |                           | `https://monitor.io/api/monitors` |
| `monitorio.Logger`             |                           | `log.New(os.Stderr, "monitorio: ", log.LstdFlags)` |

- `monitorio.IngestKey`: the ingest key of an Error App. Errors and messages are captured only when it is set. It is a bare key: a URL or a DSN is not accepted. Pings are sent with it when no API key is set.
- `monitorio.IngestURL`: the one host that telemetry pings and error events are sent to. EU accounts set it to `https://eu.ingest.monitor.io` (`https://eu.monitorio.link` still works and is treated the same). A value without a scheme gets `https://`, and a path in the URL is kept. Pings go to `/p/<key>/<monitor>`, where the key is the API key or, without one, the ingest key, and error events to `/e` under this URL. The REST API (`https://monitor.io/api`) is not affected: its requests go to that one host, with no fallback.
- `monitorio.IngestTimeout`: the time allowed for each request to the ingest host, that is every telemetry ping and every error event. A value that is not a positive number gives 5 seconds.
- `monitorio.Timeout`: the time allowed for calls to the REST API. It does not apply to pings or error events.
- `monitorio.Release`: sent as the release of captured events.
- `monitorio.CaptureExceptions`: whether `monitorio.Job` sends an error event when the job fails.
- `monitorio.PanicFlushTimeout`: how long a panic that is raised again (`RecoverAndRepanic`, `Go`, `Middleware`, the framework integrations) waits for its event. `0` turns the wait off. See [Web frameworks](#web-frameworks).
- `monitorio.SendDefaultPII`: whether events carry cookies, client addresses and the values of query parameters. See [Personal data](#personal-data).
- `monitorio.MaxBreadcrumbs`: how many breadcrumbs each scope keeps.
- `monitorio.BeforeSend`: a function that changes or drops each event before it is sent. See [Personal data](#personal-data).
- `monitorio.MonitorAPIURL`: the Monitor API. Error App and Error Group calls use the same URL without its last path segment (`https://monitor.io/api`).

Environment variables are read when the package is initialised (each `MONITORIO_*` variable falls back to its legacy `CRONITOR_*` equivalent when unset, with `MONITORIO_*` taking precedence when both are set); call `monitorio.LoadEnv()` to re-read them. Requests that fail with a connection error or a `5xx` response are retried up to 3 times with exponential backoff. A ping or an error event that one of Monitor.io's ingest hosts does not answer is the exception: it goes to the next host instead, as follows.

A ping or an error event that gets no HTTP response from Monitor.io's first ingest host (it cannot be reached, or does not answer within `monitorio.IngestTimeout`) is sent at once to the next one: `https://ingest.monitor.io`, then `https://monitorio.link`, then `https://monitor.io`. With an EU `monitorio.IngestURL` the order is `https://eu.ingest.monitor.io`, then `https://eu.monitorio.link`, and nothing is sent to a US host. When a later host answers, requests go to that host first for 5 minutes, and to the others when it does not answer. Each host gets the request once: with every host unreachable, a ping or an error event costs one request to each and fails after at most `monitorio.IngestTimeout` for each. Any HTTP response, whatever its status, ends the search. Any other `monitorio.IngestURL`, such as a proxy, is the only host requests are sent to, and a connection error is retried on it.

## Migrating from cronitor-go

`github.com/monitor-io/monitorio-go/v2` is the Monitor.io successor to `github.com/cronitorio/cronitor-go/v2`:

- **Module and package name:** Run `go get github.com/monitor-io/monitorio-go/v2` and update imports from `github.com/cronitorio/cronitor-go/v2` to `github.com/monitor-io/monitorio-go/v2` (package `monitorio`). Integration submodules move from `github.com/cronitorio/cronitor-go/<mod>` (`cronitor<mod>`) to `github.com/monitor-io/monitorio-go/<mod>` (`monitorio<mod>`), and `cronitortest` moves to `monitoriotest`.
- **Environment variables:** Every `MONITORIO_*` variable automatically falls back to its legacy `CRONITOR_*` counterpart when unset (`MONITORIO_*` wins if both are set).
- **YAML configuration:** `ReadConfig`, `ValidateConfig`, `ApplyConfig`, and `GenerateConfig` default to `./monitorio.yaml` and fall back to `./cronitor.yaml` when reading if `./monitorio.yaml` is not present.
- **Hosts and API version headers:** Requests default to `https://monitor.io/api/monitors` and `https://ingest.monitor.io` (with regional fallback to `cronitor.link`), and `APIVersion` sends both `Monitorio-Version` and `Cronitor-Version`.

## Roadmap

- Integrations with popular cron libraries such as [robfig/cron](https://github.com/robfig/cron), so scheduled functions can be monitored automatically.

## Contributing

Pull requests and features are happily considered! By participating in this project you agree to abide by the [Code of Conduct](http://contributor-covenant.org/version/2/0).

### To contribute

Fork, then clone the repo:

    git clone git@github.com:your-username/monitorio-go.git

Make sure the tests pass:

    go test ./...

**Optional:** Run integration tests against the real Monitor.io API:

    export MONITORIO_TEST_API_KEY=your_api_key_here
    go test -run Integration -v ./...

Make your change. Add tests for your change. Make the tests pass:

    gofmt -l .
    go vet ./...
    go test ./...

Push to your fork and [submit a pull request](https://github.com/monitor-io/monitorio-go/compare/)
