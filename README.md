# adventofcode

## Linting:

`golangci-lint run` (see [github.com/golangci/golangci-lint](https://github.com/golangci/golangci-lint))

## Test:

### within day
`go test`

### Benchmark:
`go test -bench . --benchmem`

### all of them (in project root)
`go test ./...`

## Run:

### within day
`go run .`

## Get input:

_this requires the session to be in `cli/session.txt`_  
_run from within the cli folder_

`go run . <year> <day>`

