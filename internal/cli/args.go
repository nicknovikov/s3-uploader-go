// Package cli parses and validates the uploader's command-line arguments.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

// Options contains the validated settings needed for one upload.
type Options struct {
	File        string
	Bucket      string
	Key         string
	Endpoint    string
	Region      string
	AccessKey   string
	SecretKey   string
	PathStyle   bool
	ShowHelp    bool
	ShowVersion bool
}

// Parse parses args and validates all settings required to upload a file.
func Parse(args []string) (Options, error) {
	var options Options
	fs := flag.NewFlagSet("s3-uploader-go", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&options.File, "file", "", "local file to upload")
	fs.StringVar(&options.Bucket, "bucket", "", "destination bucket")
	fs.StringVar(&options.Key, "key", "", "destination object key")
	fs.StringVar(&options.Endpoint, "endpoint", "", "S3 endpoint URL")
	fs.StringVar(&options.Region, "region", "", "signing and endpoint region")
	fs.StringVar(&options.AccessKey, "access-key", "", "access key ID")
	fs.StringVar(&options.SecretKey, "secret-key", "", "secret access key")
	fs.BoolVar(&options.PathStyle, "path-style", false, "use path-style S3 addressing")
	fs.BoolVar(&options.ShowHelp, "help", false, "print usage")
	fs.BoolVar(&options.ShowVersion, "version", false, "print version")
	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}
	if fs.NArg() != 0 {
		return Options{}, fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	if options.ShowHelp || options.ShowVersion || len(args) == 0 {
		options.ShowHelp = options.ShowHelp || len(args) == 0
		return options, nil
	}

	required := []struct{ name, value string }{
		{"--file", options.File}, {"--bucket", options.Bucket}, {"--key", options.Key},
		{"--endpoint", options.Endpoint}, {"--region", options.Region},
		{"--access-key", options.AccessKey}, {"--secret-key", options.SecretKey},
	}
	for _, item := range required {
		if strings.TrimSpace(item.value) == "" {
			return Options{}, fmt.Errorf("%s is required and must not be empty", item.name)
		}
	}
	endpoint, err := url.Parse(options.Endpoint)
	if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Host == "" {
		return Options{}, errors.New("--endpoint must be an absolute http or https URL")
	}
	file, err := os.Open(options.File)
	if err != nil {
		return Options{}, fmt.Errorf("cannot read --file %q: %w", options.File, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return Options{}, fmt.Errorf("cannot inspect --file %q: %w", options.File, err)
	}
	if !info.Mode().IsRegular() {
		return Options{}, fmt.Errorf("--file %q must be a regular file", options.File)
	}
	return options, nil
}

// Usage returns the script-friendly command synopsis and flag descriptions.
func Usage() string {
	return `Usage: s3-uploader-go --file PATH --bucket NAME --key KEY --endpoint URL --region REGION --access-key ID --secret-key SECRET [--path-style]

Uploads one local file to an S3-compatible object store. With no arguments, prints this help.

Flags:
  --file PATH       Local regular file to upload
  --bucket NAME     Destination bucket
  --key KEY         Destination object key
  --endpoint URL    S3-compatible endpoint URL
  --region REGION   Signing and endpoint region
  --access-key ID   Access key ID
  --secret-key KEY  Secret access key
  --path-style      Use path-style addressing
  --help            Print this help
  --version         Print version
`
}
