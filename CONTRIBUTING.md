# Contributing

errx is small on purpose. Before you write code for a new feature or an API
change, please open an issue to discuss it. Bug fixes, tests and
documentation fixes are welcome without discussion.

## Development

You need Go 1.24 or newer and [golangci-lint](https://golangci-lint.run)
v2.15 or newer.

```sh
go test -race ./...
golangci-lint run
```

## Pull requests

- Keep each pull request to one change, and include tests.
- Every exported name needs a doc comment. Add an example to
  `example_test.go` when it helps.
- errx has no dependencies. Please keep it that way.
- errx follows [semantic versioning](https://semver.org), so changes must
  not break existing users.

## Releasing

Maintainers release by pushing an annotated tag. Its message becomes the
release notes on GitHub:

```sh
git tag -a v1.2.0 --cleanup=verbatim -F notes.md
git push origin v1.2.0
```
