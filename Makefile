# The module is checked with Go: the native package's tests, and the test
# project, which runs on reasonrd with the package linked.
GO ?= go

.PHONY: check

check:
	test -z "$$(gofmt -l native)"
	$(GO) vet ./...
	$(GO) test ./...
	! grep -rniwE 'replicated|dragonboat|taxipro|blp|lmax' --include='*.go' --include='*.rr' --include='*.md' --include='*.yaml' .
