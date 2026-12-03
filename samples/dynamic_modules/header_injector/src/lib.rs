// Copyright Istio Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

use envoy_proxy_dynamic_modules_rust_sdk::{
    abi::{
        envoy_dynamic_module_type_on_http_filter_request_headers_status as RequestHeadersStatus,
        envoy_dynamic_module_type_on_http_filter_response_headers_status as ResponseHeadersStatus,
    },
    EnvoyHttpFilter, HttpFilter, HttpFilterConfig,
};

#[cfg(not(test))]
use envoy_proxy_dynamic_modules_rust_sdk::EnvoyHttpFilterConfig;

#[cfg(not(test))]
envoy_proxy_dynamic_modules_rust_sdk::declare_init_functions!(init, new_http_filter_config);

const VERSION: &[u8] = env!("INJECTION_VERSION").as_bytes();

#[cfg(not(test))]
fn init() -> bool {
    true
}

#[cfg(not(test))]
fn new_http_filter_config<EC: EnvoyHttpFilterConfig, EHF: EnvoyHttpFilter>(
    _envoy: &mut EC,
    name: &str,
    config: &[u8],
) -> Option<Box<dyn HttpFilterConfig<EHF>>> {
    Some(Box::new(HeaderInjector::new(name, config)?))
}

struct HeaderInjector;

impl HeaderInjector {
    fn new(name: &str, config: &[u8]) -> Option<Self> {
        // Requiring the original plugin config also exercises agent envelope removal.
        let config: serde_json::Value = serde_json::from_slice(config).ok()?;
        if name != "header-injector" || config.get("marker")?.as_str()? != "integration" {
            return None;
        }
        Some(Self)
    }
}

impl<EHF: EnvoyHttpFilter> HttpFilterConfig<EHF> for HeaderInjector {
    fn new_http_filter(&self, _envoy: &mut EHF) -> Box<dyn HttpFilter<EHF>> {
        Box::new(HeaderInjector)
    }
}

impl<EHF: EnvoyHttpFilter> HttpFilter<EHF> for HeaderInjector {
    fn on_request_headers(&self, envoy: &mut EHF, _end_of_stream: bool) -> RequestHeadersStatus {
        envoy.set_request_header("x-req-dynamic-injection", VERSION);
        RequestHeadersStatus::Continue
    }

    fn on_response_headers(&self, envoy: &mut EHF, _end_of_stream: bool) -> ResponseHeadersStatus {
        envoy.set_response_header("x-resp-dynamic-injection", VERSION);
        ResponseHeadersStatus::Continue
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use envoy_proxy_dynamic_modules_rust_sdk::MockEnvoyHttpFilter;

    #[test]
    fn injects_version_headers() {
        let config =
            HeaderInjector::new("header-injector", br#"{"marker":"integration"}"#).unwrap();
        let mut envoy = MockEnvoyHttpFilter::default();
        envoy
            .expect_set_request_header()
            .withf(|name, value| name == "x-req-dynamic-injection" && value == VERSION)
            .once()
            .return_const(true);
        envoy
            .expect_set_response_header()
            .withf(|name, value| name == "x-resp-dynamic-injection" && value == VERSION)
            .once()
            .return_const(true);
        let filter = config.new_http_filter(&mut envoy);
        assert_eq!(
            filter.on_request_headers(&mut envoy, true),
            RequestHeadersStatus::Continue
        );
        assert_eq!(
            filter.on_response_headers(&mut envoy, true),
            ResponseHeadersStatus::Continue
        );
    }

    #[test]
    fn rejects_invalid_config() {
        for (name, config) in [
            ("other-filter", br#"{"marker":"integration"}"#.as_slice()),
            ("header-injector", b"invalid-json".as_slice()),
            ("header-injector", br#"{}"#.as_slice()),
            ("header-injector", br#"{"marker":"other"}"#.as_slice()),
            // An agent envelope must not reach the module as its plugin config.
            ("header-injector", br#"{"filterConfig":{}}"#.as_slice()),
        ] {
            assert!(HeaderInjector::new(name, config).is_none());
        }
    }
}
