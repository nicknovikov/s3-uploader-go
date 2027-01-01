# Specification: Single-File S3 Uploader in Go

## Overview

A small, self-contained command-line application written in Go that uploads a single arbitrary file from the local filesystem to an S3-compatible object storage bucket. The application must compile to a single standalone executable with no runtime dependencies (no AWS CLI, no SDK installation, no interpreter). It is a general-purpose "copy one file to S3" tool; it has no knowledge of or special handling for any particular file type or application.

## Goals

- Upload one local file to a given S3 bucket/key.
- Accept all configuration via command-line arguments (no config files, no environment variables required).
- Produce a single static binary (statically linked, no cgo, no external runtime).
- Fail loudly and clearly on error; exit with a non-zero status code on failure.
- Be idempotent: re-running with the same arguments overwrites the destination object.

## Non-Goals

- Listing, deleting, downloading, or syncing multiple files.
- Multipart upload tuning, resumable uploads, or transfer acceleration.
- Any scheduling, retention, or database-aware behavior. Scheduling is handled externally by a bash script / cron.
- Supporting non-S3 storage protocols.

## Distribution & Build Requirements

- Written in Go (use the standard `aws-sdk-go-v2` with the S3 client, or an equivalent minimal S3 client library).
- Builds with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o s3-uploader-go ./cmd/s3-uploader-go`.
- The resulting binary must run on a stock Ubuntu Server (x86_64 Linux) with no other packages installed. Allow compiling and launching on Windows for development phase testing.
- Cross-compilation should work (e.g., `GOOS=linux GOARCH=amd64`).
- No shelling out to any external program (no `aws`, `curl`, etc.).

## Command-Line Interface

s3-uploader-go
--file <path-to-local-file>
--bucket <bucket-name>
--key <object-key>
--endpoint <s3-endpoint-url>
--region <region>
--access-key <access-key-id>
--secret-key <secret-access-key>
--path-style

### Arguments

| Flag | Required | Description |
|------|----------|-------------|
| `--file` | yes | Path to the local file to upload. Must exist and be a regular file. |
| `--bucket` | yes | Destination bucket name. |
| `--key` | yes | Destination object key (the full key, including any desired prefix). |
| `--endpoint` | yes | S3-compatible endpoint URL (e.g., `https://s3.cloud.ru` or a third-party provider's endpoint). |
| `--region` | yes | Region string. Used both for signing and endpoint resolution. |
| `--access-key` | yes | Access key ID. |
| `--secret-key` | yes | Secret access key. |
| `--path-style` | no | Use path-style S3 addressing instead of virtual-hosted-style addressing. |
| `--help` | no | Print usage and exit 0. |
| `--version` | no | Print version string and exit 0. |

Launching without arguments equals to launching with `--help`.

### Behavior

1. Parse and validate arguments. Missing required flags, empty values, or an unreadable `--file` must produce a clear error message on stderr and exit code `2`.
2. Open the file and stream it to S3 using a single `PutObject` request. Do not read the whole file into memory; use the file's `io.Reader` with the SDK's uploader or `PutObject` streaming input so large files do not exhaust RAM.
3. On success, print a single line to stdout confirming the upload, including the bucket, key, and byte count, then exit `0`.
4. On any failure (auth, network, missing file, bucket not found, etc.), print a descriptive error message to stderr and exit with a non-zero code (`1` for upload/runtime errors, `2` for argument errors).
5. Progress output is not required. Keep output minimal and script-friendly (no spinners, no color by default).

### Example

s3-uploader-go
--file /var/lib/app/data.db
--bucket my-backups
--key "app/2025-01-15/data.db"
--endpoint https://s3.cloud.ru
--region ru-central-1
--access-key ...
--secret-key ...

## Implementation Notes

- Use `aws-sdk-go-v2` or an equivalent minimal S3 client. Construct credentials from only the `--access-key` and `--secret-key` flags. Do not use a session token or load the default credential chain, config files, or environment variables. Set region and endpoint explicitly from flags.
- For custom endpoints, set `BaseEndpoint` on the S3 client options and configure `UsePathStyle` when `--path-style` is set.
- Set a sensible default HTTP timeout (e.g., 5 minutes) and allow the SDK's retry behavior to handle transient failures.
- Do not load `~/.aws/*` config or environment variables; the flags are the single source of truth so behavior is predictable in cron.
- Log format: plain text, one message per line.

A single `main.go` is preferable, but separating the upload logic makes it testable.

## Testing Requirements

- Unit tests for argument parsing/validation (missing flags, bad file path).
- Unit test for the upload function using a stub/fake S3 client (or `httptest` server mimicking S3) to verify:
  - Correct bucket, key, and body are sent.
  - Path-style vs. virtual-hosted-style addressing based on the flag.
  - Error propagation on non-2xx responses.
- No live network calls in the default test run.

## Acceptance Criteria

- `CGO_ENABLED=0 go build` produces a single executable that runs on a clean Ubuntu Server with no additional packages.
- `s3-uploader-go` or `s3-uploader-go --help` prints usage and exits 0.
- Uploading an existing file to a real (or fake S3) endpoint with valid credentials exits 0 and the object appears in the bucket with the expected key and identical content.
- Missing `--file` or a nonexistent file exits non-zero with a clear message on stderr.
- Invalid credentials exit non-zero with a clear message on stderr.
- `--path-style` produces path-style requests; without it, virtual-hosted-style is used (when applicable).
- No dependency on `aws-cli`, shell utilities, or environment variables at runtime.
