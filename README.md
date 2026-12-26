# GOLFS

GOLFS is a stateless Git LFS server for GitHub.com repositories backed by private Hetzner Object Storage through its S3-compatible API. It authenticates GitHub App users, authorizes repository access, implements the Git LFS Batch and Verify APIs, and returns direct presigned S3 actions. Object bytes never pass through GOLFS.

GOLFS supports the Git LFS Basic Transfer protocol with SHA-256 objects up to 5,000,000,000 bytes. It deliberately excludes a database, multipart uploads, locking, garbage collection, object deletion, administration commands, and automatic fork provisioning.

## Documentation

Start with [Installation](https://golfs.kodeblox.com/installation), then [Configuration](https://golfs.kodeblox.com/configuration) and [GitHub App and GCM setup](https://golfs.kodeblox.com/github-app-and-gcm) to deploy the server and connect a client.

To understand the system, read [Architecture](https://golfs.kodeblox.com/architecture), [Security](https://golfs.kodeblox.com/security), and [Language and foundations](https://golfs.kodeblox.com/language-and-foundations). For ongoing work, use [Operations](https://golfs.kodeblox.com/operations), [Testing](https://golfs.kodeblox.com/testing), and [Release process](https://golfs.kodeblox.com/release-process). The [security policy](SECURITY.md) covers private reporting and supported versions.

## Request flow

1. A Git LFS client sends Basic credentials to the repository-specific Batch endpoint. The password is a GitHub App user access token.
2. GOLFS proves that the configured App is installed on the repository, that GitHub returned an operator-allowlisted installation ID, that the user token can access that installation, and that the user has the needed repository permission.
3. GOLFS resolves GitHub's canonical numeric repository ID and checks whether the expected S3 object exists with the requested size.
4. GOLFS returns a presigned S3 PUT or GET action. Uploads also receive a GOLFS Verify action.
5. Hetzner enforces the signed SHA-256 payload hash and conditional object creation during upload. GOLFS confirms object existence and size during Verify and every download Batch.

Object keys have the stable form:

```text
github/{numeric-repository-id}/objects/{first-two-oid-characters}/{next-two-oid-characters}/{full-sha256-oid}
```

## API

The public listener serves:

```text
POST /github.com/{owner}/{repository}/info/lfs/objects/batch
POST /github.com/{owner}/{repository}/info/lfs/objects/verify
```

The cluster-internal operations listener serves:

```text
GET /healthz
GET /readyz
GET /metrics
```

There are no object proxy or redirect routes. See [Architecture](docs/architecture.md), [configuration](docs/configuration.md), and [operations](docs/operations.md) for the complete contract.

## Client setup

Create and install the GitHub App, then configure GCM 2.9.0 or later using the exact commands in [GitHub App and GCM setup](docs/github-app-and-gcm.md). Set the repository's LFS URL:

```shell
git config --local lfs.url "https://lfs.example.com/github.com/OWNER/REPOSITORY/info/lfs"
```

No GitHub App client secret is distributed.

## Development

Go 1.27.0 is required:

```shell
go test ./...
go vet ./...
go build ./cmd/golfs
```

These checks run without a `.env` file or service credentials. See [Testing](docs/testing.md) for coverage and manual external-service checks.

### Run the server locally

1. Copy [`.env.example`](.env.example) to `.env` in the project root. Keep both listeners on loopback.
2. Fill in the [required settings](docs/configuration.md#required) for a development GitHub App installed on a test repository and a private test bucket. Use development credentials for the AWS SDK.
3. Run `go run ./cmd/golfs` from the project root or use **go build golfs** in GoLand.

GOLFS reads `.env` from the working directory if present. Existing process variables take precedence. If you already supply the settings through the environment, skip the file. Keep secrets out of the template, shared IDE settings, and logs.

Startup verifies the App and its allowed installations with GitHub and checks S3 bucket access before opening either listener.

### Documentation development

Edit pages and sidebar metadata in `docs/` and keep static assets in `docs/public/`. Keep a checkout of `kode-blox/website` alongside GOLFS and set `DOCS_SITE=golfs` in the website checkout. Use its Node version and npm commands to preview and validate changes. [Website local development](https://github.com/kode-blox/website#local-development)

The landing page starts at Installation. Set sidebar groups and page order in [`docs/meta.json`](docs/meta.json). Keep canonical filenames aligned with page titles, such as `security.md` for `/security` and `release-process.md` for `/release-process`. Verify behavioral claims against the source and workflows. Keep deployment examples consistent with the [chart README](charts/README.md).

Keep the Security page's H2 sequence of **Protected assets**, **Trust boundaries**, **Controls**, **Accepted limitations**, and **Further reading**. Use a list for protected assets and a table with **Boundary** and **Security requirement** columns for trust boundaries. Under **Controls**, keep the H3 headings **Credentials and authorization**, **Isolation and integrity**, and **Workloads and networking** in that order. Link to the security policy for private reporting and supported versions and to Testing for coverage. [Security policy](SECURITY.md) · [Testing](docs/testing.md)

Pushes to `main` that change `docs/` ask the website to build GOLFS at the pushed commit. [Dispatch Documentation](.github/workflows/dispatch-documentation.yaml) · [Website delivery](https://github.com/kode-blox/website#ci-and-delivery)

After changing navigation or content, check internal links, sidebar order, search, and the Markdown outputs in the website export. The Markdown export includes an index at `llms.txt`, the full corpus at `llms-full.txt`, and individual pages at `llms.mdx/docs/<page>/content.md`.

## Deployment

A non-root container and Helm chart are included. The chart exposes the public and operations listeners through separate Services and routes only the public Service through the optional Gateway API resources. Follow [Installation](docs/installation.mdx) for prerequisites, HTTPS routing, and acceptance checks. Use [the chart README](charts/README.md) for Secret and chart installation details.

## License and provenance

GOLFS is an independent implementation licensed under Apache-2.0. Its protocol and architecture were informed by public Git LFS specifications and an existing Git LFS server, but its source and Git history are independent.
