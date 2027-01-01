<purpose>
This file gives the Go facts that `r-component-upgrade` needs. It adds no step.
</purpose>

<rules>
- The Go toolchain is `GO_IMAGE` in the Makefile. Every recipe runs in it.
- The base image of the build stage is the `ARG GO_IMAGE` default in the Containerfile. The Makefile passes `GO_IMAGE` to it when `IMAGE_BUILD_ARGS` is set.
- A module is in `go.mod`. `go.sum` holds its checksums.
- To change a module or the checksums, run `make go ARGS='...'`.
- `make setup` runs `go mod download`. It does not change `go.mod`.
- A change of the Go version changes `GO_IMAGE`, the Containerfile default, and the `go` line of `go.mod` in the same slice.
- If the final image is `scratch`, it has no operating system pin. If it is a distribution, its `FROM` line is a pin of its own.
- To find the newest versions, run `make go ARGS='list -m -u all'`. The page `go.dev/doc/devel/release` names the supported Go versions. Go has no LTS line.
- That list ignores the Go version of the project, and it names also modules that are not in `go.mod`. Leave these out. `make go ARGS='list -m -f {{.GoVersion}} <module>@<version>'` prints the Go version that a module needs.
</rules>
