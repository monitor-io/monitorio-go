module github.com/monitor-io/monitorio-go/logrus

go 1.21

require (
	github.com/monitor-io/monitorio-go/v2 v2.2.0
	github.com/sirupsen/logrus v1.9.3
)

require (
	golang.org/x/sys v0.0.0-20220715151400-c0bba94af5f8 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/monitor-io/monitorio-go/v2 => ../
