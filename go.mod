module github.com/tmilos/godi

go 1.25.5

require (
	github.com/stretchr/testify v1.11.1
	golang.org/x/mod v0.32.0
)

require (
	github.com/tmilos/godi/examples/basic v0.0.0
	golang.org/x/tools v0.41.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
)

replace github.com/tmilos/godi/examples/basic v0.0.0 => ./examples/basic

replace golang.org/x/tools/go/packages/packagestest => golang.org/x/tools v0.41.0

replace golang.org/x/tools/go/expect => golang.org/x/tools v0.41.0
