# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM rust:1.91-bookworm AS build
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
RUN apt-get update && apt-get install -y --no-install-recommends \
      gcc-aarch64-linux-gnu gcc-x86-64-linux-gnu \
      libc6-dev-arm64-cross libc6-dev-amd64-cross \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /work
ARG PROXY_SHA
# Keep the Rust SDK aligned with the proxy selected in istio.deps.
RUN test -n "$PROXY_SHA" \
    && curl -fLsS "https://raw.githubusercontent.com/istio/proxy/${PROXY_SHA}/MODULE.bazel" -o /tmp/proxy.bazel \
    && ENVOY_SHA=$(sed -n 's/^ENVOY_SHA = "\([a-f0-9]*\)"/\1/p' /tmp/proxy.bazel) \
    && test -n "$ENVOY_SHA" \
    && mkdir envoy \
    && curl -fLsS "https://codeload.github.com/envoyproxy/envoy/tar.gz/${ENVOY_SHA}" \
      | tar -xz -C envoy --strip-components=1 \
        "envoy-${ENVOY_SHA}/source/extensions/dynamic_modules"
RUN rustup target add x86_64-unknown-linux-gnu aarch64-unknown-linux-gnu
COPY Cargo.toml Cargo.lock ./
COPY src ./src
ARG INJECTION_VERSION=0.0.1
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/work/target,sharing=locked \
    --mount=type=secret,id=cargo-config,target=/usr/local/cargo/config.toml \
    INJECTION_VERSION="$INJECTION_VERSION" cargo test --locked --lib
ARG TARGETARCH
ENV CARGO_TARGET_X86_64_UNKNOWN_LINUX_GNU_LINKER=x86_64-linux-gnu-gcc \
    CARGO_TARGET_AARCH64_UNKNOWN_LINUX_GNU_LINKER=aarch64-linux-gnu-gcc
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/work/target,sharing=locked \
    --mount=type=secret,id=cargo-config,target=/usr/local/cargo/config.toml \
    case "$TARGETARCH" in \
      amd64) target=x86_64-unknown-linux-gnu ;; \
      arm64) target=aarch64-unknown-linux-gnu ;; \
      *) exit 1 ;; \
    esac \
    && INJECTION_VERSION="$INJECTION_VERSION" cargo build --locked --release --target "$target" \
    && cp "target/$target/release/libheader_injector.so" /plugin.so
FROM scratch
COPY --from=build /plugin.so /plugin.so
