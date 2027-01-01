// Package main wires command-line options to the S3 upload operation.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"s3-uploader-go/internal/cli"
	"s3-uploader-go/internal/s3upload"
)

var version = "1.0.0"

func main() {
	options, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	if options.ShowHelp {
		fmt.Print(cli.Usage())
		return
	}
	if options.ShowVersion {
		fmt.Println(version)
		return
	}

	cfg := aws.Config{
		Region:      options.Region,
		Credentials: credentials.NewStaticCredentialsProvider(options.AccessKey, options.SecretKey, ""),
		HTTPClient:  &http.Client{Timeout: 5 * time.Minute},
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(options.Endpoint)
		o.UsePathStyle = options.PathStyle
	})

	bytes, err := s3upload.Upload(context.Background(), client, options.File, options.Bucket, options.Key)
	if err != nil {
		fmt.Fprintln(os.Stderr, "upload failed:", err)
		os.Exit(1)
	}
	fmt.Printf("Uploaded s3://%s/%s (%d bytes)\n", options.Bucket, options.Key, bytes)
}
