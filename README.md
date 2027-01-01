# topsi-journal

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the journal: it records what happened.

It provides `os.journal#Journal` and calls `os.process#Process`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says where its contracts come from (`host`, `kernel`; `host` is the system), which it calls and serves, what it needs, and its limits.
- `contracts/` holds the contracts it owns: `journal.smithy`. A tag publishes every version of them, so other modules can call them.
- `src/` is the Go code. `src/bindings/` is generated from the contracts by `go generate`, kept in Git so a clone builds with Go alone.
- `modules/` is what oscli makes, not in Git.

```sh
oscli sync
(cd src && go generate)
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o modules/module.wasm ./src
oscli pack modules/module.wasm
```

`oscli pack` writes `modules/artifact.wasm`. A tag `v<version>` publishes it as a release, and publishes the contracts it owns.

To work against local copies of the contracts, give oscli your own address for a remote of the same name, for example `oscli remote add -g kernel ../topsi-kernel/site`.
