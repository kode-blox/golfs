---
title: Configuration
description: Environment variables, startup validation, listeners, limits, and runtime configuration.
---

GOLFS reads configuration from environment variables. If the working directory contains a `.env` file, GOLFS uses it to fill unset variables before validation. A missing file is fine. An unreadable or malformed file stops startup.

Start with [Installation](/installation) for the deployment sequence. The chart maps non-secret values through `environmentsVars` and credentials through a runtime Secret; [GitHub App and GCM setup](/github-app-and-gcm) covers App provisioning and client authentication.

## Required

| Variable                                | Meaning                                                  |
| --------------------------------------- | -------------------------------------------------------- |
| `GOLFS_PUBLIC_URL`                      | HTTPS origin clients use to reach GOLFS, without a path  |
| `GOLFS_GITHUB_APP_CLIENT_ID`            | GitHub App client ID, not numeric App ID                 |
| `GOLFS_GITHUB_ALLOWED_INSTALLATION_IDS` | Comma-separated allowlist of GitHub App installation IDs |
| `GOLFS_GITHUB_APP_PRIVATE_KEY_PEM`      | RSA private key PEM for App JWTs                         |
| `GOLFS_S3_ENDPOINT`                     | Absolute Hetzner Object Storage S3 API endpoint          |
| `GOLFS_S3_REGION`                       | Signing region                                           |
| `GOLFS_S3_BUCKET`                       | Existing private bucket                                  |

For static S3 credentials, supply `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` in the runtime Secret. `AWS_SESSION_TOKEN` is supported when credentials are temporary. These variables are not mandatory when another provider in the AWS SDK default credential chain supplies credentials, including workload identity.

## Optional

| Variable                  |      Default | Constraint                                                     |
| ------------------------- | -----------: | -------------------------------------------------------------- |
| `GOLFS_HTTP_ADDR`         |      `:8080` | Must differ from operations address                            |
| `GOLFS_ADMIN_ADDR`        |      `:9090` | Must differ from public address                                |
| `GOLFS_S3_USE_PATH_STYLE` |      `false` | Set only when the Hetzner endpoint requires it                 |
| `GOLFS_PRESIGN_TTL`       |         `1h` | Greater than zero, at most 168 hours                           |
| `GOLFS_MAX_OBJECT_SIZE`   | `5000000000` | Positive and configurable only downward                        |
| `GOLFS_LOG_LEVEL`         |       `info` | `debug`, `info`, `warn`, or `error`                            |
| `GOLFS_DEV_ALLOW_HTTP`    |      `false` | Allows HTTP public and S3 endpoints for local development only |

The public URL cannot contain credentials, a query, fragment, or non-root path. Production public and S3 endpoints must use HTTPS.

## Local development

Copy [`.env.example`](https://github.com/kode-blox/golfs/blob/main/.env.example) to `.env` in the repository root. Use a development App, test repository, and private test bucket. Put the full PEM in double quotes with `\n` between lines. Check that the AWS SDK will use development credentials.

Run `go run ./cmd/golfs` from that directory or use **go build golfs** in GoLand. Both run the usual external startup checks. [Local Go checks](/testing#local-go-checks) need no credentials.

Keep both listeners on `127.0.0.1`. An explicitly empty `GOLFS_HTTP_ADDR` or `GOLFS_ADMIN_ADDR` overrides the file and selects the default address on all interfaces.

The `.env` file is intended for local development. In production, supply settings through the process environment and keep `.env` out of the working directory.

## Startup and readiness

Startup parses and validates the App private key, calls GitHub `GET /app` using a short-lived RS256 JWT, verifies that every allowed installation ID belongs to the configured App, and checks S3 bucket access. Readiness becomes true only after these checks succeed. Installation IDs are identifiers rather than secrets, but GOLFS accepts them only from its runtime configuration and GitHub's authenticated API responses.

After startup, readiness is local. A shared GitHub or S3 outage does not mark every replica unready; affected LFS requests return retryable errors. Readiness becomes false immediately when graceful shutdown begins.
