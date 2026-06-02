# go-bitcoin-ipc

A Go port of [bitcoin-chain-ipc](./bitcoin-chain-ipc): connects to a running Bitcoin node over a Unix socket and queries the current chain height via the Cap'n Proto IPC interface.

```bash
go run . ~/.bitcoin/node.sock
```

Start the node (built from [PR #29409](https://github.com/bitcoin/bitcoin/pull/29409)) with `bitcoin -m node -ipcbind=unix`, which creates `~/.bitcoin/node.sock`.

## Regenerating the Cap'n Proto code

The `gen/` package is generated from the schemas in `schemas/` (copied from the C++ project with Go package annotations appended):

```bash
go install capnproto.org/go/capnp/v3/capnpc-go@v3.1.0-alpha.2
STD=$(go env GOMODCACHE)/capnproto.org/go/capnp/v3@v3.1.0-alpha.2/std
mkdir -p gen/ipc/capnp/mp
capnp compile -I "$STD" --src-prefix=schemas/ipc/capnp -ogo:gen/ipc/capnp schemas/ipc/capnp/*.capnp schemas/ipc/capnp/mp/*.capnp
```
