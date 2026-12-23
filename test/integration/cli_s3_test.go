//go:build integration

package integration

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestCLI_S3_CpUploadsFile(t *testing.T) {
	const (
		bucket  = "test-cli-s3-cp"
		key     = "page.html"
		content = "<h1>Hello, CLI S3!</h1>"
	)

	client := newS3Client(t)

	runCLI(t, "s3", "mb", "s3://"+bucket)
	t.Cleanup(func() {
		_, _ = client.DeleteObject(context.Background(), &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		_, _ = client.DeleteBucket(context.Background(), &s3.DeleteBucketInput{Bucket: aws.String(bucket)})
	})

	file := filepath.Join(t.TempDir(), key)
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	runCLI(t, "s3", "cp", file, "s3://"+bucket)

	out, err := client.GetObject(t.Context(), &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil {
		t.Fatalf("get uploaded object: %v", err)
	}
	defer func() { _ = out.Body.Close() }()

	body, err := io.ReadAll(out.Body)
	if err != nil {
		t.Fatalf("read uploaded object: %v", err)
	}

	if string(body) != content {
		t.Errorf("body = %q, want %q", body, content)
	}

	if got := aws.ToString(out.ContentType); got != "text/html" {
		t.Errorf("content type = %q, want text/html", got)
	}
}

func TestCLI_S3API_BucketConfiguration(t *testing.T) {
	const (
		bucket   = "test-cli-s3api-config"
		queueARN = "arn:aws:sqs:us-east-1:000000000000:test-cli-s3api-config"
	)

	client := newS3Client(t)

	runCLI(t, "s3", "mb", "s3://"+bucket)
	t.Cleanup(func() {
		_, _ = client.DeleteBucket(context.Background(), &s3.DeleteBucketInput{Bucket: aws.String(bucket)})
	})

	runCLI(t, "s3api", "put-bucket-notification-configuration", "--bucket", bucket, "--notification-configuration",
		`{"EventBridgeConfiguration":{},"QueueConfigurations":[{"QueueArn":"`+queueARN+`","Events":["s3:ObjectCreated:*"]}]}`)

	notification, err := client.GetBucketNotificationConfiguration(t.Context(), &s3.GetBucketNotificationConfigurationInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		t.Fatalf("get notification configuration: %v", err)
	}

	if notification.EventBridgeConfiguration == nil {
		t.Error("EventBridge configuration was not stored")
	}

	if q := notification.QueueConfigurations; len(q) != 1 || aws.ToString(q[0].QueueArn) != queueARN {
		t.Errorf("queue configurations = %+v, want one for %s", q, queueARN)
	}

	runCLI(t, "s3api", "put-bucket-cors", "--bucket", bucket, "--cors-configuration",
		`{"CORSRules":[{"AllowedMethods":["GET"],"AllowedOrigins":["*"],"ExposeHeaders":["ETag"],"MaxAgeSeconds":60}]}`)

	cors, err := client.GetBucketCors(t.Context(), &s3.GetBucketCorsInput{Bucket: aws.String(bucket)})
	if err != nil {
		t.Fatalf("get CORS configuration: %v", err)
	}

	if len(cors.CORSRules) != 1 {
		t.Fatalf("CORS rules = %+v, want one", cors.CORSRules)
	}

	rule := cors.CORSRules[0]
	if len(rule.ExposeHeaders) != 1 || rule.ExposeHeaders[0] != "ETag" || aws.ToInt32(rule.MaxAgeSeconds) != 60 {
		t.Errorf("CORS rule = %+v, want the expose headers and max age to be stored", rule)
	}
}

func TestCLI_S3API_PutObjectTagging(t *testing.T) {
	const (
		bucket = "test-cli-s3api-tagging"
		key    = "tagged"
	)

	client := newS3Client(t)

	runCLI(t, "s3", "mb", "s3://"+bucket)
	t.Cleanup(func() {
		_, _ = client.DeleteObject(context.Background(), &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		_, _ = client.DeleteBucket(context.Background(), &s3.DeleteBucketInput{Bucket: aws.String(bucket)})
	})

	tagging := []string{
		"s3api", "put-object-tagging", "--bucket", bucket, "--key", key,
		"--tagging", `{"TagSet":[{"Key":"env","Value":"test"}]}`,
	}

	if _, stderr, err := runCLIExpectError(t, tagging...); err == nil {
		t.Errorf("tagging a missing object succeeded, stderr: %s", stderr)
	}

	runCLI(t, "s3api", "put-object", "--bucket", bucket, "--key", key)
	runCLI(t, tagging...)

	out, err := client.GetObjectTagging(t.Context(), &s3.GetObjectTaggingInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil {
		t.Fatalf("get object tagging: %v", err)
	}

	if len(out.TagSet) != 1 || aws.ToString(out.TagSet[0].Key) != "env" || aws.ToString(out.TagSet[0].Value) != "test" {
		t.Errorf("tag set = %+v, want env=test", out.TagSet)
	}
}
