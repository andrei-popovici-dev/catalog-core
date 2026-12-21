# Go Hello on Unikraft

Build and run a minimal native Go application on Unikraft using the native Go runtime (`libgo`).
It uses [`github.com/google/uuid`](https://github.com/google/uuid) as an external Go module dependency, resolved via `go.mod` / `go.sum` during the build.
Follow the instructions below to set up, configure, build and run the application.
Make sure you installed the [requirements](../README.md#requirements).

## Prerequisites

In addition to the [top-level requirements](../README.md#requirements), building native Go applications with `libgo` requires:

* `gcc >= 12` and `gccgo >= 12` (to compile Go packages to native objects; for `AArch64` cross-compilation from `x86_64`, also install `gcc-aarch64-linux-gnu` and `gccgo-aarch64-linux-gnu`)
* `go` (used by `libgo`'s `scripts/gen-makefile.py` via `go list` to resolve module dependencies in `go.mod`)

On Ubuntu/Debian or other `apt`-based distributions:

```console
sudo apt install -y gccgo-12 golang-go
```

For `AArch64` cross-compilation on Ubuntu/Debian:

```console
sudo apt install -y gccgo-12-aarch64-linux-gnu
```

On Fedora:

```console
sudo dnf install -y gcc-go golang
```

## Quick Setup (aka TLDR)

For a quick setup, run the commands below.
Note that you still need to install the [requirements](../README.md#requirements) and the Go prerequisites above.
Before everything, make sure you run the [top-level `setup.sh` script](../setup.sh).

To build and run the application for `x86_64` on QEMU, use the commands below:

```console
./setup.sh
make distclean
UK_DEFCONFIG=$(pwd)/.scripts/defconfig/qemu.x86_64 make defconfig
make prepare
make -j $(nproc)
qemu-system-x86_64 -nographic -m 256 -cpu max -kernel workdir/build/go-hello_qemu-x86_64
```

To do the same for `AArch64`:

```console
./setup.sh
make distclean
UK_DEFCONFIG=$(pwd)/.scripts/defconfig/qemu.arm64 make defconfig
make prepare
make -j $(nproc)
qemu-system-aarch64 -nographic -machine virt -m 256 -cpu max -kernel workdir/build/go-hello_qemu-arm64
```

This will print:

```text
Hello, Unikraft! UUID: <uuid>
```

To close the virtual machine, press `Ctrl+a x`.

## Set Up

Set up the required repositories.
For this, you have two options:

1. Use the `setup.sh` script:

   ```console
   ./setup.sh
   ```

   It will create symbolic links to the required repositories in `../repos/`.
   Be sure to run the [top-level `setup.sh` script](../setup.sh).

2. Have your custom setup of repositories in the `workdir/` directory (`unikraft`, `libs/compiler-rt`, `libs/libunwind`, `libs/libgo`, `libs/musl`, `libs/lwip`).

## Clean

While not strictly required, it is safest to clean previous build artifacts:

```console
make distclean
```

## Configure

To configure the kernel, use:

```console
make menuconfig
```

Or load a pre-defined configuration from `.scripts/defconfig/`:

```console
UK_DEFCONFIG=$(pwd)/.scripts/defconfig/qemu.x86_64 make defconfig
```

For `AArch64`:

```console
UK_DEFCONFIG=$(pwd)/.scripts/defconfig/qemu.arm64 make defconfig
```

## Build

Prepare external library sources and build the application for the current configuration:

```console
make prepare
make -j $(nproc)
```

During the build, `libgo` invokes `go list --json -a --compiler=gccgo --deps` to resolve `github.com/google/uuid` from `go.mod` and `go.sum` and compiles it alongside `main.go` using `gccgo`.
The resulting unikernel binary is located at `workdir/build/go-hello_<plat>-<arch>` (e.g. `workdir/build/go-hello_qemu-x86_64` or `workdir/build/go-hello_qemu-arm64`).

### Use a Different Compiler

To specify a different compiler version:

```console
make CC=gcc-12 GOC=gccgo-12 -j $(nproc)
```

## Run

### Run on QEMU/x86_64

```console
./.scripts/run/qemu.x86_64
```

### Run on QEMU/AArch64

```console
./.scripts/run/qemu.arm64
```

### Run on Firecracker/x86_64

```console
./.scripts/run/fc.x86_64
```

### Run on Firecracker/AArch64

```console
./.scripts/run/fc.arm64
```

### Run on Xen/x86_64

```console
./.scripts/run/xen.x86_64
```

### Run on Xen/AArch64

```console
./.scripts/run/xen.arm64
```
