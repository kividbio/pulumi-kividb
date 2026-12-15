# Changelog

## 0.1.0

First release, built from terraform-provider-kividb v0.7.3 with the Pulumi Terraform bridge.

- Every Terraform `kividb_*` resource and data source, for TypeScript/JavaScript, Python, Go and .NET.
- Provider plugin binaries for Linux, macOS and Windows (amd64 and arm64) attached to this release;
  Pulumi downloads the right one automatically.
- Go SDK: `go get github.com/kividbio/pulumi-kividb/sdk@v0.1.0`.
- Node.js SDK on npm: `npm install @kividbio/pulumi`.
- The PyPI and NuGet packages are not published yet; build them from this repository (see the
  README).
- The provider refuses a plain-http API endpoint unless it is localhost, so an API key is never sent
  unencrypted.
