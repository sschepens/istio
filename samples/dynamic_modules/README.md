# DynamicModule integration-test fixture

`header_injector` is the native counterpart to `samples/wasm_modules/header_injector`.
It adds `x-req-dynamic-injection` and `x-resp-dynamic-injection`, containing the
compiled version (`0.0.1` or `0.0.2`). It also verifies that the plugin config
contains the `integration` marker, exercising agent envelope removal.

The module uses Envoy's Rust dynamic modules SDK. The Docker build fetches
the SDK from the Envoy revision selected by the proxy revision in `istio.deps`,
runs its unit tests with the SDK's mocks, and cross-compiles a Rust `cdylib`.
Image tags include that proxy revision, so dependency updates cannot silently
reuse a fixture built against another SDK. OCI images contain `/plugin.so` in
their final layer and include explicit Linux architecture metadata.

To build amd64/arm64 OCI archives without publishing:

```sh
make -C samples/dynamic_modules/header_injector build
```

To publish fixtures to a test registry:

```sh
make -C samples/dynamic_modules/header_injector push HUB=localhost:5000/testing
```

This publishes multi-platform versioned images plus an empty `missing-architecture`
image advertising only linux/386. It proves that amd64/arm64 agents reject
images without a matching platform before looking for a module. Run the telemetry
API integration suite against a cluster using the matching proxy build:

```sh
KUBECONFIG=/path/to/test-kubeconfig go test -tags=integ ./tests/integration/telemetry/api \
  -run '^TestTrafficExtension_DynamicModule' -args -istio.test.env=kube
```

For Kind, the suite's registry redirector reads from `kind-registry:5000`;
for other environments it reads from `registry.istio.io`. Fixtures must be
available in the corresponding registry under `testing/dynamic-modules/header-injector`.
`prow/integ-suite-kind.sh` builds and pushes them to its local registry for
telemetry and ambient suites.
Ambient coverage lives in `tests/integration/ambient/trafficextension_dynamicmodule_test.go`
and exercises gateway, waypoint, and Service targets. No test fixture is published automatically to a public registry.
