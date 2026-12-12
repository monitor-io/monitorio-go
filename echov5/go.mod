module github.com/monitor-io/monitorio-go/echov5

go 1.25.0

require github.com/monitor-io/monitorio-go/v2 v2.2.0

require (
	github.com/labstack/echo/v5 v5.4.7
	golang.org/x/time v0.15.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/monitor-io/monitorio-go/v2 => ../
