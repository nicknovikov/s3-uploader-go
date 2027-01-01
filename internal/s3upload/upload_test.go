// These tests verify streaming request inputs and upload error handling.
package s3upload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type fakeClient struct {
	input *s3.PutObjectInput
	body  []byte
	err   error
}

func (f *fakeClient) PutObject(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	f.input = input
	if input.Body != nil {
		var err error
		f.body, err = io.ReadAll(input.Body)
		if err != nil {
			return nil, err
		}
	}
	return &s3.PutObjectOutput{}, f.err
}

func TestUploadStreamsExpectedObject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	want := []byte("object contents")
	if err := os.WriteFile(path, want, 0600); err != nil {
		t.Fatal(err)
	}
	client := &fakeClient{}
	n, err := Upload(context.Background(), client, path, "bucket", "folder/key")
	if err != nil {
		t.Fatal(err)
	}
	if n != int64(len(want)) || client.input == nil || *client.input.Bucket != "bucket" || *client.input.Key != "folder/key" {
		t.Fatalf("unexpected upload input or byte count: n=%d input=%#v", n, client.input)
	}
	if !bytes.Equal(client.body, want) {
		t.Fatalf("body = %q, want %q", client.body, want)
	}
}

func TestUploadPropagatesClientError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	wantErr := errors.New("service unavailable")
	_, err := Upload(context.Background(), &fakeClient{err: wantErr}, path, "bucket", "key")
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want wrapped %v", err, wantErr)
	}
}
