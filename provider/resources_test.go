// Copyright 2026, KiviDB.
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

package kividb

import (
	"testing"

	shim "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfshim"

	"github.com/kividbio/pulumi-kividb/provider/pkg/version"
)

// Every upstream resource and data source must have a Pulumi token. New
// kividb_* items are picked up by MustComputeTokens; this catches one that
// is not, and pins the counts so a change in them is noticed in review.
func TestEveryUpstreamItemIsMapped(t *testing.T) {
	if version.Version == "" {
		version.Version = "0.0.1"
	}
	prov := Provider()

	resources, dataSources := 0, 0
	prov.P.ResourcesMap().Range(func(name string, _ shim.Resource) bool {
		resources++
		if info, ok := prov.Resources[name]; !ok || info.Tok == "" {
			t.Errorf("resource %s has no Pulumi token", name)
		}
		return true
	})
	prov.P.DataSourcesMap().Range(func(name string, _ shim.Resource) bool {
		dataSources++
		if info, ok := prov.DataSources[name]; !ok || info.Tok == "" {
			t.Errorf("data source %s has no Pulumi token", name)
		}
		return true
	})
	if resources != 20 || dataSources != 9 {
		t.Errorf("upstream has %d resources and %d data sources; expected 20 and 9 "+
			"(update this test when the Terraform provider adds some)", resources, dataSources)
	}
}

func TestAPIKeyIsSecretWithEnvFallback(t *testing.T) {
	if version.Version == "" {
		version.Version = "0.0.1"
	}
	prov := Provider()

	key := prov.Config["api_key"]
	if key == nil || key.Secret == nil || !*key.Secret {
		t.Fatal("api_key must be marked secret")
	}
	if key.Default == nil || len(key.Default.EnvVars) != 1 || key.Default.EnvVars[0] != "KIVIDB_API_KEY" {
		t.Fatal("api_key must fall back to KIVIDB_API_KEY")
	}
	ep := prov.Config["endpoint"]
	if ep == nil || ep.Default == nil || len(ep.Default.EnvVars) != 1 || ep.Default.EnvVars[0] != "KIVIDB_API_ENDPOINT" {
		t.Fatal("endpoint must fall back to KIVIDB_API_ENDPOINT")
	}
}
