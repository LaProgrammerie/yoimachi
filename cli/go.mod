module github.com/yoimachi/cli

go 1.24.1

require (
	github.com/yoimachi/engine v0.0.0
	pgregory.net/rapid v1.2.0
)

require gopkg.in/yaml.v3 v3.0.1 // indirect

replace github.com/yoimachi/engine => ../engine
