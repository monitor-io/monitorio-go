# Changelog

All notable changes to this project will be documented in this file.

## Unreleased

## 2.3.1

## 2.3.0

- Send `User-Agent: monitorio-go/<version> (go/<go-version>; <os>/<arch>)` with every request, including error envelopes.

## 2.2.1

- Clean up remaining test fixtures and docs.

## 2.2.0

Initial release of the Monitor.io Go SDK (`github.com/monitor-io/monitorio-go/v2`), succeeding `github.com/cronitorio/cronitor-go/v2`.

### Added

- Core package `monitorio` (`github.com/monitor-io/monitorio-go/v2`) for job monitoring (`Job`, `NewJob`, `RunJob`), telemetry pings (`Monitor.Ping`), error tracking (`CaptureException`, `CaptureMessage`, `Recover`, `RecoverAndRepanic`, `CapturePanic`, `Go`, `Flush`), scopes (`SetUser`, `SetTag`, `SetContext`, `AddBreadcrumb`, `Middleware`, `NewSlogHandler`), PII/credential scrubbing (`SendDefaultPII`, `BeforeSend`), Monitor API management (`ListMonitors`, `PutMonitors`, `PutMonitorsYAML`, `AsYAML`, `Monitor.Fetch`, `Monitor.Delete`, `Monitor.Pause`, `Monitor.Unpause`), Error Apps & Error Groups (`CreateErrorApp`, `ListErrorApps`, `ListErrorGroups`), and YAML config syncing (`ReadConfig`, `ValidateConfig`, `ApplyConfig`, `GenerateConfig`).
- `MONITORIO_*` environment variable configuration (`MONITORIO_API_KEY`, `MONITORIO_API_VERSION`, `MONITORIO_ENVIRONMENT`, `MONITORIO_TIMEOUT`, `MONITORIO_CONFIG`, `MONITORIO_INGEST_KEY`, `MONITORIO_INGEST_URL`, `MONITORIO_INGEST_TIMEOUT`, `MONITORIO_RELEASE`) with automatic fallback to legacy `CRONITOR_*` variables (`MONITORIO_*` takes precedence when both are set).
- Default `monitorio.yaml` configuration file path with fallback to `cronitor.yaml` when `ConfigPath` is unset.
- Default REST API host `https://monitor.io/api/monitors` and ingest host `https://ingest.monitor.io` (EU: `https://eu.ingest.monitor.io`) with automatic regional ingest fallback (`https://ingest.monitor.io` -> `https://cronitor.link` -> `https://monitor.io`; EU: `https://eu.ingest.monitor.io` -> `https://eu.cronitor.link`).
- Sends both `Monitorio-Version` and `Cronitor-Version` headers when `APIVersion` is set.
- `monitoriotest.NewServer` test helper for capturing events in tests.
- Eight independent integration modules (`v0.1.0`): `gin`, `echo`, `echov5`, `fiber`, `fiberv3`, `laravel`, `logrus`, and `zap`.
