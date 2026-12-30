[![main](https://github.com/flowerinthenight/clockbound-ffi-go/actions/workflows/main.yml/badge.svg)](https://github.com/flowerinthenight/clockbound-ffi-go/actions/workflows/main.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/flowerinthenight/clockbound-ffi-go.svg)](https://pkg.go.dev/github.com/flowerinthenight/clockbound-ffi-go)

> [!IMPORTANT]
> The `v3` branch (default) targets ClockBound v3 (`3.0.0`+) of [aws/clock-bound](https://github.com/aws/clock-bound), which uses SHM protocol v3 (`/var/run/clockbound/shm1`) and `/dev/vmclock0`. For the legacy ClockBound 2.0 client, see the `main` branch.

## clockbound-ffi-go

A Go client for [aws/clock-bound](https://github.com/aws/clock-bound) using the official C [FFI](https://github.com/aws/clock-bound/tree/main/clock-bound-ffi) (requires [CGO](https://pkg.go.dev/cmd/cgo)).

Each `*Client` owns an independent `clockbound_ctx*` protected by a `sync.Mutex` and is safe for concurrent calls from multiple goroutines with zero background goroutines.

The [ClockBound 3.0 daemon](https://github.com/aws/clock-bound) must be running, and `clockbound.h` + `libclockbound` must be installed:

```sh
# Rust toolchain required to build libclockbound from source:
$ git clone --branch 3.0.0 https://github.com/aws/clock-bound
$ cd clock-bound/clock-bound-ffi/
$ cargo build --release
$ cd ../
$ sudo cp clock-bound-ffi/include/clockbound.h /usr/include/
$ sudo cp target/release/libclockbound.a /usr/lib/
$ sudo cp target/release/libclockbound.so /usr/lib/
$ sudo ldconfig
```

Usage:

```go
package main

import (
    "log"

    clockbound "github.com/flowerinthenight/clockbound-ffi-go"
)

func main() {
    client, err := clockbound.New() // or clockbound.OpenWith(cbShmPath, vmclockPath)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    now, err := client.Now()
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("earliest=%v latest=%v status=%v", now.Earliest, now.Latest, now.Status)
}
```

Check out [example/main.go](./example/main.go) for a complete runnable example, and [startup-aws-asg.sh](./startup-aws-asg.sh) for an Amazon Linux 2023 cloud-init script that builds and starts the ClockBound 3.0 daemon and installs `libclockbound`.

## License

This library is licensed under the [MIT License](./LICENSE).
