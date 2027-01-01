// Package s3upload streams one local file into a single S3 PutObject request.
package s3upload

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// PutObjectAPI is the subset of the S3 client used by Upload.
type PutObjectAPI interface {
	PutObject(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

// Upload sends filePath as the body of one PutObject request and returns its byte size.
func Upload(ctx context.Context, client PutObjectAPI, filePath, bucket, key string) (int64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, fmt.Errorf("open file %q: %w", filePath, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("inspect file %q: %w", filePath, err)
	}
	if !info.Mode().IsRegular() {
		return 0, fmt.Errorf("file %q is not a regular file", filePath)
	}
	length := info.Size()
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        &bucket,
		Key:           &key,
		Body:          file,
		ContentLength: &length,
	})
	if err != nil {
		return 0, fmt.Errorf("put s3://%s/%s: %w", bucket, key, err)
	}
	return length, nil
}
