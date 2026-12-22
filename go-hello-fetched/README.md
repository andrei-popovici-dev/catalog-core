# Go Hello (Fetched) on Unikraft

Build and run a fetched native Go application on Unikraft using the native Go runtime (`libgo`).
Instead of storing Go sources locally, [Makefile.uk](Makefile.uk) fetches the official [`golang/example`](https://github.com/golang/example) repository at build time and builds `hello/hello.go` (along with its `golang.org/x/example/hello/reverse` dependency) via `libgo`'s dynamic Makefile generation.

Follow the instructions below to set up, configure, build, and run the application.
Make sure you installed the [requirements](../README.md#requirements) and the Go prerequisites (`gcc >= 12`, `gccgo >= 12`, `go`).

## Quick Setup (aka TLDR)

Before everything, make sure you run the [top-level `setup.sh` script](../setup.sh).

To build and run the application for `x86_64` on QEMU:

```console
./setup.sh
make distclean
UK_DEFCONFIG=$(pwd)/.scripts/defconfig/qemu.x86_64 make defconfig
make prepare
make -j $(nproc)
qemu-system-x86_64 -nographic -m 256 -cpu max -kernel workdir/build/go-hello-fetched_qemu-x86_64
```

To do the same for `AArch64`:

```console
./setup.sh
make distclean
UK_DEFCONFIG=$(pwd)/.scripts/defconfig/qemu.arm64 make defconfig
make prepare
make -j $(nproc)
qemu-system-aarch64 -nographic -machine virt -m 256 -cpu cortex-a57 -kernel workdir/build/go-hello-fetched_qemu-arm64
```

To close the virtual machine, press `Ctrl+a x`.

## How Fetching Works

1. `Makefile.uk` registers the app with `addgoapp` and fetches `golang/example` with `fetch`.
2. `libgo/Makefile.build` defines a Make rule for the generated Go dependency Makefile (`build/go/appgohellofetched/Makefile`) that depends on `$(UK_FETCH) $(UK_FETCH-y)` and includes it with `-include`.
3. During `make`, GNU Make automatically runs `fetch` first, then runs `libgo/scripts/gen-makefile.py` (`go list --json -a --compiler=gccgo --deps`) on the fetched sources, and restarts Make to compile and link the resolved packages with `gccgo`.
