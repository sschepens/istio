# Copyright Istio Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

PROXY_SHA ?= $(shell sed -n '/"name": "PROXY_REPO_SHA"/,/}/{s/.*"lastStableSHA": "\([a-f0-9]*\)".*/\1/p;}' ../../../istio.deps)
HUB ?= registry.istio.io/testing
IMAGE := $(HUB)/dynamic-modules/header-injector
PLATFORMS ?= linux/amd64,linux/arm64
VERSIONS := 0.0.1 0.0.2

.PHONY: build push

# Export OCI archives without publishing images.
build:
	@for version in $(VERSIONS); do \
	  docker buildx build --platform=$(PLATFORMS) --provenance=false \
	    --build-arg PROXY_SHA=$(PROXY_SHA) --build-arg INJECTION_VERSION=$$version \
	    -t $(IMAGE):$(PROXY_SHA)-$$version \
	    --output type=oci,dest=header-injector-$$version.tar . || exit 1; \
	done

# Publish both versions and an image deliberately missing amd64 and arm64.
push:
	@for version in $(VERSIONS); do \
	  docker buildx build --platform=$(PLATFORMS) --provenance=false \
	    --build-arg PROXY_SHA=$(PROXY_SHA) --build-arg INJECTION_VERSION=$$version \
	    -t $(IMAGE):$(PROXY_SHA)-$$version --push . || exit 1; \
	done
	docker buildx build --platform=linux/386 --provenance=false \
	  -f Dockerfile.missing-architecture \
	  -t $(IMAGE):$(PROXY_SHA)-missing-architecture --push .
