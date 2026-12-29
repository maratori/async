# async <br> [![go minimal version][go-img]][go-url] [![go tested version][go-latest-img]][go-latest-url] [![CI][ci-img]][ci-url] [![Codecov][codecov-img]][codecov-url] [![Go Report Card][goreportcard-img]][goreportcard-url] [![License][license-img]][license-url] [![Go Reference][godoc-img]][godoc-url]

Use `async` to turn a Go method call into a named job with a JSON payload.
Your application supplies the queue and calls the handler when the job runs.

## Usage

1. Create an executor with `async.NewExecutor()`.
2. Call `Register` with a unique job name, a receiver and a method expression
   such as `(*inbox).Deliver`. Save the returned handler under that job name.
3. Call `Prepare` with the same method expression and its arguments. Leave out
   the receiver and any leading `context.Context`. Queue the returned name and payload.
4. In the worker, call the handler with a context and the queued payload.
   The handler decodes the arguments and returns any error from the method.

See the [runnable examples](example_test.go) for a complete call and a
cancelled job. Run them with `go test -run '^Example' -v`.

## Contribution

See [CONTRIBUTING.md](/.github/CONTRIBUTING.md)


[go-img]: https://img.shields.io/github/go-mod/go-version/maratori/async
[go-url]: /go.mod
[go-latest-img]: https://img.shields.io/github/go-mod/go-version/maratori/async?filename=.github%2Flatest-deps%2Fgo.mod&label=tested
[go-latest-url]: /.github/latest-deps/go.mod
[ci-img]: https://github.com/maratori/async/actions/workflows/ci.yml/badge.svg
[ci-url]: https://github.com/maratori/async/actions/workflows/ci.yml
[codecov-img]: https://codecov.io/gh/maratori/async/branch/main/graph/badge.svg?token=6pME6PSgpX
[codecov-url]: https://codecov.io/gh/maratori/async
[goreportcard-img]: https://goreportcard.com/badge/github.com/maratori/async
[goreportcard-url]: https://goreportcard.com/report/github.com/maratori/async
[license-img]: https://img.shields.io/github/license/maratori/async.svg
[license-url]: /LICENSE
[godoc-img]: https://pkg.go.dev/badge/github.com/maratori/async.svg
[godoc-url]: https://pkg.go.dev/github.com/maratori/async
