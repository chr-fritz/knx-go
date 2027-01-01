# AGENTS.md

Go library to communicate with KNX networks over KNXnet/IP. Maintained fork of
`vapourismo/knx-go`; [knx-exporter](https://github.com/chr-fritz/knx-exporter) is its main user.

## Layout

- `knx`: tunnel, router and group clients, discovery and description
- `knx/knxnet`: KNXnet/IP services and sockets
- `knx/cemi`: CEMI frames
- `knx/dpt`: datapoint types, one file per main type
- `cmd/knxbridge`: bridge between a gateway and a router or a second gateway

## Checks

Run these before every commit. The CI runs them too, the tests with every Go version listed in
`.github/workflows/check.yaml`.

```sh
gofmt -l .
go vet ./...
golangci-lint run
go test -race ./...
```

## Rules

- Write the failing test first. Tests need no KNX gateway and never write to a real bus.
- Data from the network is untrusted: compare every length field with the received data and return
  an error. Extend `knx/knxnet/malformed_test.go` when a service is added.
- `Unpack` of a datapoint type returns `ErrInvalidLength` for a wrong length and never panics.
- The exported API is used by other modules. A breaking change needs the maintainer's decision and a
  note in the release.
- Files start with a copyright line and the reference to the MIT license. Keep the existing lines.

## Adding a datapoint type

1. Add the type with `Pack`, `Unpack`, `Unit` and `String` to `knx/dpt/types_<main type>.go`.
2. Register it in `knx/dpt/types_registry.go`.
3. Test it in `knx/dpt/types_<main type>_test.go`, including the limits and a wrong length.

Take encoding, scaling and unit from the KNX standard, not from another library.

## Tickets and commits

- Tickets for the library belong into this repository, tickets for metrics and configuration into
  `chr-fritz/knx-exporter`.
- Commit subjects are imperative and at most 72 characters long. The body explains why.
- AI agents MUST attribute their work. Every commit an agent wrote or helped to write ends with a
  trailer that names the agent and its model, `Co-Authored-By: <agent and model> <email>`. Every pull
  request description and every issue an agent wrote or helped to write ends with a line that names the
  agent.
