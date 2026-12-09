# Contributing

Thanks for wanting to help. Fork the repo, make your change on a branch, and open a pull request with a clear title and description.

## Setup

You need Go (see `go.mod` for the version) and Chrome or Chromium.

```shell
make local file=examples/example.resume.json   # build a PDF from the example
make test                                       # all tests, including the ones that start Chrome
go test -short ./...                            # skip Chrome, like CI does
make examples                                  # regenerate the sample PDFs after changing a template
make fmt
```

## Adding a template

1. Create `ui/templates/<name>/` with a root file named `_<name>.gohtml`. The leading `_` makes it the file that runs.
2. Split sections into their own `.gohtml` files and pull them in by file name: `{{template "about.gohtml" .Basics}}`.
3. Use `{{.Labels.Education}}` and friends for section titles, and add any new key to every file in `ui/locales/`.
4. Helpers like `formatDate`, `imageSrc` and `displayLocation` live in `internal/render/funcs.go`. Use `imageSrc` for images so `data:` URIs survive escaping.
5. Try it with `resb -f examples/example.resume.json -t <name> -w`.

`TestEveryThemeRendersTheExample` renders every template in English and French, so a broken template fails `go test`.
