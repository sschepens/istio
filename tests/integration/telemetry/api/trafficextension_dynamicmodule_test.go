//go:build integ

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

package api

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"k8s.io/apiserver/pkg/storage/names"

	"istio.io/istio/pkg/test/env"
	"istio.io/istio/pkg/test/framework"
	"istio.io/istio/pkg/test/framework/components/echo"
	"istio.io/istio/pkg/test/framework/components/echo/check"
	"istio.io/istio/pkg/test/util/retry"
)

const (
	dynamicModuleImageName      = "testing/dynamic-modules/header-injector"
	dynamicModuleInjectedHeader = "x-resp-dynamic-injection"
	dynamicModuleConfigFile     = "testdata/trafficextension-dynamicmodule.yaml"
)

func dynamicModuleFixtureTag(t framework.TestContext, version string) string {
	t.Helper()
	sha, err := env.ReadDepsSHA("PROXY_REPO_SHA")
	if err != nil {
		t.Fatal(err)
	}
	return sha + "-" + version
}

func mapDynamicModuleTag(t framework.TestContext, tag, version string) string {
	t.Helper()
	if err := registry.SetupTagMap(map[string]string{
		dynamicModuleImageName + ":" + tag: dynamicModuleFixtureTag(t, version),
	}); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("oci://%s/%s:%s", registry.Address(), dynamicModuleImageName, tag)
}

func installDynamicModuleTrafficExtension(t framework.TestContext, name, moduleURL, policy string) {
	t.Helper()
	t.ConfigIstio().EvalFile(apps.Namespace.Name(), map[string]any{
		"TrafficExtensionName": name,
		"FilterVersion":        names.SimpleNameGenerator.GenerateName("revision-"),
		"TargetAppName":        GetTarget().(echo.Instances).ServiceName(),
		"ModuleURL":            moduleURL,
		"ImagePullPolicy":      policy,
	}, dynamicModuleConfigFile).ApplyOrFail(t)
}

func resetDynamicModuleTrafficExtension(t framework.TestContext, name string) {
	t.Helper()
	t.ConfigIstio().YAML(apps.Namespace.Name(), fmt.Sprintf(`apiVersion: extensions.istio.io/v1alpha1
kind: TrafficExtension
metadata:
  name: %s
`, name)).DeleteOrFail(t)
	sendTraffic(t, check.ResponseHeader(dynamicModuleInjectedHeader, ""), retry.Converge(2))
}

// Exercise authenticated multi-platform OCI pulls and version changes through real traffic.
// The fixture verifies that Envoy receives the plugin config after the agent removes its envelope.
func TestTrafficExtension_DynamicModuleImagePullPolicy(t *testing.T) {
	framework.NewFullTest(t).Run(func(t framework.TestContext) {
		tag := names.SimpleNameGenerator.GenerateName("dynamic-policy-")
		name := names.SimpleNameGenerator.GenerateName("dynamic-policy-")
		for _, tc := range []struct{ name, upstream, policy, expected string }{
			{"initial", "0.0.1", "", "0.0.1"},
			{"IfNotPresent", "0.0.2", "IfNotPresent", "0.0.1"},
			{"default", "0.0.2", "", "0.0.1"},
			{"Always", "0.0.2", "Always", "0.0.2"},
		} {
			t.NewSubTest(tc.name).Run(func(t framework.TestContext) {
				moduleURL := mapDynamicModuleTag(t, tag, tc.upstream)
				installDynamicModuleTrafficExtension(t, name, moduleURL, tc.policy)
				sendTraffic(t, check.ResponseHeader(dynamicModuleInjectedHeader, tc.expected))
			})
		}
		resetDynamicModuleTrafficExtension(t, name)
	})
}

// A rejected update must keep the previously working filter; it must not silently skip it
// or substitute a library for another architecture.
func TestTrafficExtension_DynamicModuleMissingArchitecture(t *testing.T) {
	framework.NewFullTest(t).Run(func(t framework.TestContext) {
		name := names.SimpleNameGenerator.GenerateName("dynamic-architecture-")
		goodTag := names.SimpleNameGenerator.GenerateName("dynamic-good-")
		installDynamicModuleTrafficExtension(t, name, mapDynamicModuleTag(t, goodTag, "0.0.1"), "Always")
		sendTraffic(t, check.ResponseHeader(dynamicModuleInjectedHeader, "0.0.1"))

		badTag := names.SimpleNameGenerator.GenerateName("dynamic-missing-")
		moduleURL := mapDynamicModuleTag(t, badTag, "missing-architecture")
		installDynamicModuleTrafficExtension(t, name, moduleURL, "Always")
		for _, workload := range GetTarget().Instances().WorkloadsOrFail(t) {
			retry.UntilSuccessOrFail(t, func() error {
				sidecar := workload.Sidecar()
				if sidecar == nil {
					return fmt.Errorf("%s has no sidecar", workload.PodName())
				}
				logs, err := sidecar.Logs()
				if err != nil {
					return err
				}
				for _, line := range strings.Split(logs, "\n") {
					if strings.Contains(line, moduleURL) &&
						(strings.Contains(line, "no dynamic module image for linux/") || strings.Contains(line, "does not match linux/")) {
						return nil
					}
				}
				return fmt.Errorf("%s has not rejected the missing-architecture image", workload.PodName())
			}, retry.Delay(time.Second), retry.Timeout(80*time.Second))
		}
		sendTraffic(t, check.ResponseHeader(dynamicModuleInjectedHeader, "0.0.1"), retry.Converge(3))
		resetDynamicModuleTrafficExtension(t, name)
	})
}
