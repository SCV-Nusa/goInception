# vitess.io/vitess (v0.19.1 go tree)

Vendored from `github.com/vitessio/vitess@v0.19.1` (`go/` only).

Go 1.23+ build fixes (Wiz / tl-autotest):

- `go/hack/`: vitess v0.21.3 `msize.go` path (no `runtime.roundupsize` linkname).
- `go/mysql/fastparse/fastparse.go`: `ParseFloat64` uses `strconv.ParseFloat` instead of `hack.Atof64`.
