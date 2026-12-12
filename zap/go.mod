module github.com/monitor-io/monitorio-go/zap

go 1.21

require (
	github.com/monitor-io/monitorio-go/v2 v2.2.0
	go.uber.org/zap v1.27.0
)

require (
	go.uber.org/multierr v1.10.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/monitor-io/monitorio-go/v2 => ../
