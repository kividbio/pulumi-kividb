# KiviDB Resource Provider

The KiviDB resource provider for Pulumi lets you manage [KiviDB Cloud](https://kividb.io)
databases and their settings from TypeScript/JavaScript, Python, Go and .NET.

It is built from the [KiviDB Terraform provider](https://github.com/kividbio/terraform-provider-kividb)
with the [Pulumi Terraform bridge](https://github.com/pulumi/pulumi-terraform-bridge), so every
resource and data source there exists here with the same arguments, behaviour and limits.

> **Temporary build note.** `provider/go.mod` currently points the bridge at a local checkout of
> the Terraform provider:
>
> ```
> replace github.com/kividbio/terraform-provider-kividb => ../../tfp-shim
> ```
>
> (relative to `provider/`, so the checkout sits next to this repository as `../tfp-shim`). It
> carries the small exported `shim` package the bridge needs, which is not in a Terraform provider
> release yet. Once a release containing `shim/` is tagged, the replace is dropped and the
> `require` is bumped to that release. Until then, building needs that checkout, and CI checks out
> the `feat/bridge-shim` branch of the Terraform provider into the same place.

## Installing

### Node.js (JavaScript/TypeScript)

```bash
npm install @kividbio/pulumi
```

### Python

```bash
pip install pulumi_kividb
```

### Go

```bash
go get github.com/kividbio/pulumi-kividb/sdk/go/kividb
```

### .NET

```bash
dotnet add package KiviDB.Pulumi
```

The provider plugin (`pulumi-resource-kividb`) is downloaded automatically from this repository's
GitHub releases the first time a program uses the package.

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
it), the Pulumi CLI, Node.js, Python 3.9+, the .NET 8 SDK, and the Terraform provider checkout
described above.

The bridge is `github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf` (the Plugin Framework bridge,
now part of the main bridge module).

```bash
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
PULUMI_CONVERT=0 ./bin/pulumi-tfgen-kividb schema --out provider/cmd/pulumi-resource-kividb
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
