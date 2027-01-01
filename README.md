# s3-uploader-go

A tiny command-line tool that uploads a single file to S3-compatible object storage.

## What it does

`s3-uploader-go` takes one local file and copies it to an S3 bucket under a key you specify. That's it.

It was built for a simple need: periodically back up a file to remote storage from a server, without installing the AWS CLI or any other runtime dependencies. The whole tool is a single executable.

## How it works

You run it with a few arguments — the file to upload, the bucket, the object key, and your credentials. If the upload succeeds, it exits quietly. If something goes wrong, it prints an error and exits with a non-zero status code, so it works well from cron or a shell script.

It talks to any S3-compatible provider, not just AWS.

## Example

Run it like this: `s3-uploader-go --file /path/to/file --bucket my-backups --key backups/2025-01-15/file --endpoint https://s3.cloud.ru --region ru-central-1 --access-key YOUR_ACCESS_KEY --secret-key YOUR_SECRET_KEY`

## Building

`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o s3put .`

The result is a single static binary that runs on Linux or Windows with no additional packages.