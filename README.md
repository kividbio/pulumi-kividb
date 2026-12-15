# KiviDB Resource Provider

The KiviDB resource provider for Pulumi lets you manage [KiviDB Cloud](https://kividb.io)
databases and their settings from TypeScript/JavaScript, Python, Go and .NET.

It is built from the [KiviDB Terraform provider](https://github.com/kividbio/terraform-provider-kividb)
with the [Pulumi Terraform bridge](https://github.com/pulumi/pulumi-terraform-bridge), so every
resource and data source there exists here with the same arguments, behaviour and limits.

## Installing

### Go

```bash
go get github.com/kividbio/pulumi-kividb/sdk@v0.1.0
```

```go
import "github.com/kividbio/pulumi-kividb/sdk/go/kividb"
```

### TypeScript/JavaScript

```bash
npm install @kividbio/pulumi
```

### Python and .NET

The PyPI (`pulumi_kividb`) and NuGet (`KiviDB.Pulumi`) packages are not published yet. Until
they are, build the SDK from this repository at the release tag, with the version set so it asks for the matching plugin (see [Building](#building) for requirements):

```bash
git clone --branch v0.1.0 https://github.com/kividbio/pulumi-kividb && cd pulumi-kividb
make PROVIDER_VERSION=0.1.0 build_python   # then: pip install sdk/python/bin/dist/*.whl
make PROVIDER_VERSION=0.1.0 build_dotnet   # then reference sdk/dotnet from your project
```

### The provider plugin

The plugin (`pulumi-resource-kividb`) is downloaded automatically from this repository's
[GitHub releases](https://github.com/kividbio/pulumi-kividb/releases) the first time a program uses
the package. To install it ahead of time:

```bash
pulumi plugin install resource kividb v0.1.0 --server github://api.github.com/kividbio/pulumi-kividb
```

## Configuration

| Pulumi config     | Environment variable  | Description |
|-------------------|-----------------------|-------------|
| `kividb:apiKey`   | `KIVIDB_API_KEY`      | An API key from the KiviDB console (Dashboard → API keys). Stored as a secret. |
| `kividb:endpoint` | `KIVIDB_API_ENDPOINT` | API base URL. Defaults to `https://api.kividb.io`. |

Configuration wins where it is set; the environment variable is used only when it is not. The
simplest setup keeps the key out of the stack entirely:

```bash
export KIVIDB_API_KEY=kvdb_...
```

or, to keep it with the stack (encrypted):

```bash
pulumi config set --secret kividb:apiKey kvdb_...
```

## Example: create a database

TypeScript:

```typescript
import * as kividb from "@kividbio/pulumi";

const cache = new kividb.Instance("cache", {
    name: "orders-cache",
    tier: "essentials",
    cloud: "aws",
    region: "us-east-1",
    dataSizeGb: 8,
});

export const endpoint = cache.endpoint;
```

Python:

```python
import pulumi
import pulumi_kividb as kividb

cache = kividb.Instance(
    "cache",
    name="orders-cache",
    tier="essentials",
    cloud="aws",
    region="us-east-1",
    data_size_gb=8,
)

pulumi.export("endpoint", cache.endpoint)
```

Complete programs are in [`examples/`](examples). Growing a database (`dataSizeGb`) is an in-place
update; changing its cloud or region replaces it, and replacing a database destroys its data —
read the preview.

## Resources and data sources

Every Terraform `kividb_*` resource maps to `kividb:index:<Name>` (for example `kividb_instance`
→ `kividb.Instance`), and every data source to a `get<Name>` function (for example `data
"kividb_instance"` → `kividb.getInstance`). Arguments are camelCase in TypeScript, .NET and Go and
snake_case in Python.

For what each argument does, see the Terraform provider documentation:
<https://registry.terraform.io/providers/kividbio/kividb/latest/docs>.

## Building

Requirements: Go (the version in `provider/go.mod`; with `GOTOOLCHAIN=auto` an older Go fetches
it), the Pulumi CLI, Node.js, Python 3.9+, and the .NET 8 SDK.

The bridge is `github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf` (the Plugin Framework bridge,
now part of the main bridge module).

```bash
make converter_plugins # pinned aws/local/terraform plugins the doc-example converter maps through
make schema            # bin/pulumi-tfgen-kividb -> provider/cmd/pulumi-resource-kividb/schema.json
make provider          # bin/pulumi-resource-kividb
make generate_sdks     # sdk/{nodejs,python,go,dotnet}
make build_sdks        # compile each SDK
make test_provider     # go test of the mapping
```

The Makefile only wraps plain commands; on Windows without `make`, run the same lines by hand, for
example:

```bash
LDFLAGS="-X github.com/kividbio/pulumi-kividb/provider/pkg/version.Version=0.1.0-alpha.0+dev"
(cd provider && go build -ldflags "$LDFLAGS" -o ../bin/pulumi-tfgen-kividb ./cmd/pulumi-tfgen-kividb)
PULUMI_CONVERT=0 PULUMI_DISABLE_AUTOMATIC_PLUGIN_ACQUISITION=true ./bin/pulumi-tfgen-kividb schema --out provider/cmd/pulumi-resource-kividb
(cd provider && go build -ldflags "$LDFLAGS" -o ../bin/pulumi-resource-kividb ./cmd/pulumi-resource-kividb)
pulumi package gen-sdk provider/cmd/pulumi-resource-kividb/schema.json -o sdk --language nodejs
```

The version must be set at link time: the provider refuses to start without one. SDKs are generated
with `pulumi package gen-sdk` from the committed schema rather than `pulumi-tfgen-kividb <lang>`,
whose file emitter fails on Windows when writing into subdirectories.

The schema and generated SDKs are committed (the bridge convention); regenerate them after
changing `provider/resources.go` or the Terraform provider version, and CI fails if they are stale.

To try a local build, put `bin/` on `PATH` so Pulumi uses `bin/pulumi-resource-kividb` instead of
downloading a release.

## License

Apache-2.0. See [LICENSE](LICENSE).
