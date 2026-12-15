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

// Package kividb maps the KiviDB Terraform provider (terraform-plugin-framework)
// into a Pulumi package through the Pulumi Terraform bridge.
package kividb

import (
	"path"

	// Allow embedding bridge-metadata.json in the provider.
	_ "embed"

	pfbridge "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"

	"github.com/kividbio/terraform-provider-kividb/shim"

	"github.com/kividbio/pulumi-kividb/provider/pkg/version"
)

const (
	// mainPkg is the package name in every language registry.
	mainPkg = "kividb"
	// mainMod is the module every resource and data source lands in:
	// kividb_instance -> kividb:index:Instance.
	mainMod = "index"
)

//go:embed cmd/pulumi-resource-kividb/bridge-metadata.json
var metadata []byte

// Provider returns the Pulumi mapping of the KiviDB Terraform provider.
func Provider() tfbridge.ProviderInfo {
	prov := tfbridge.ProviderInfo{
		P: pfbridge.ShimProvider(shim.NewProvider(version.Version)),

		Name:        "kividb",
		Version:     version.Version,
		DisplayName: "KiviDB",
		Publisher:   "KiviDB",
		LogoURL:     "",
		// Where `pulumi plugin install` fetches pulumi-resource-kividb from.
		// The release workflow (not yet written) must upload the plugin
		// archives to this GitHub release.
		PluginDownloadURL: "github://api.github.com/kividbio/pulumi-kividb",
		Description:       "A Pulumi package for creating and managing KiviDB Cloud databases.",
		Keywords:          []string{"kividb", "redis", "database", "category/database"},
		License:           "Apache-2.0",
		Homepage:          "https://kividb.io",
		Repository:        "https://github.com/kividbio/pulumi-kividb",
		// The upstream module is github.com/kividbio/terraform-provider-kividb.
		GitHubOrg: "kividbio",
		// TEMPORARY, with the replace in go.mod: `go mod download` cannot locate
		// a replaced module, so tfgen reads the upstream docs from the same local
		// checkout. Relative to the repository root, where tfgen runs. Delete
		// together with the replace.
		UpstreamRepoPath: "../tfp-shim",
		MetadataInfo:     tfbridge.NewProviderMetadata(metadata),
		Config: map[string]*tfbridge.SchemaInfo{
			// The Terraform provider reads the same variables itself when the
			// configuration is silent, so the fallback works however the
			// provider is configured. Declaring them here also documents them
			// in every SDK.
			"api_key": {
				Secret: tfbridge.True(),
				Default: &tfbridge.DefaultInfo{
					EnvVars: []string{"KIVIDB_API_KEY"},
				},
			},
			"endpoint": {
				Default: &tfbridge.DefaultInfo{
					EnvVars: []string{"KIVIDB_API_ENDPOINT"},
				},
			},
		},
		JavaScript: &tfbridge.JavaScriptInfo{
			PackageName:          "@kividbio/pulumi",
			RespectSchemaVersion: true,
		},
		Python: &tfbridge.PythonInfo{
			PackageName:          "pulumi_kividb",
			RespectSchemaVersion: true,
			PyProject:            struct{ Enabled bool }{true},
		},
		Golang: &tfbridge.GolangInfo{
			ImportBasePath: path.Join(
				"github.com/kividbio/pulumi-kividb/sdk/",
				tfbridge.GetModuleMajorVersion(version.Version),
				"go",
				mainPkg,
			),
			GenerateResourceContainerTypes: true,
			GenerateExtraInputTypes:        true,
			RespectSchemaVersion:           true,
		},
		CSharp: &tfbridge.CSharpInfo{
			// NuGet package KiviDB.Pulumi (the Pulumi.* prefix is reserved).
			RootNamespace:        "KiviDB",
			Namespaces:           map[string]string{mainPkg: "Pulumi"},
			RespectSchemaVersion: true,
			PackageReferences: map[string]string{
				"Pulumi": "3.*",
			},
		},
	}

	// Every kividb_* resource and data source goes into the index module:
	// kividb_instance -> kividb:index:Instance, data kividb_instance ->
	// kividb:index:getInstance.
	prov.MustComputeTokens(tokens.SingleModule("kividb_", mainMod,
		tokens.MakeStandard(mainPkg)))

	prov.MustApplyAutoAliases()

	return prov
}
