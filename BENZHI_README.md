基于 Go 实现的 IceArena 项目，一款大型冰场制冷、融霜与冰面作业联控平台，协调多冰面设备状态与开放证据。

## Run

The service requires Go 1.26.2 and uses vendored dependencies.

```text
go run -mod=vendor ./cmd/icearena -address 127.0.0.1:21231 -data var/icearena -web web
```

Open `http://127.0.0.1:21231/operations`. Persistent events and atomic runtime snapshots are stored below the selected data directory.

## Build

```text
go build -mod=vendor ./...
```

The container definition keeps the Go toolchain in the final image and performs an offline vendor build.
