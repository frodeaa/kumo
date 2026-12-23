//go:build integration

package integration

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

func TestCLI_FlagValuesFromFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, content []byte) string {
		t.Helper()

		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}

		return path
	}

	secrets := newSecretsManagerClient(t)
	getSecret := func(name string) *secretsmanager.GetSecretValueOutput {
		t.Helper()

		t.Cleanup(func() {
			_, _ = secrets.DeleteSecret(context.Background(), &secretsmanager.DeleteSecretInput{
				SecretId: aws.String(name), ForceDeleteWithoutRecovery: aws.Bool(true),
			})
		})

		out, err := secrets.GetSecretValue(t.Context(), &secretsmanager.GetSecretValueInput{SecretId: aws.String(name)})
		if err != nil {
			t.Fatalf("get secret %s: %v", name, err)
		}

		return out
	}

	text := "line 1\nline 2\n"
	runCLI(t, "secretsmanager", "create-secret", "--name", "test-cli-file-text",
		"--secret-string", "file://"+write("text", []byte(text)))

	if got := aws.ToString(getSecret("test-cli-file-text").SecretString); got != text {
		t.Errorf("secret string = %q, want %q", got, text)
	}

	binary := []byte{0xff, 0x00, 0x01}
	runCLI(t, "secretsmanager", "create-secret", "--name", "test-cli-file-binary",
		"--secret-binary", "fileb://"+write("binary", binary))

	if got := getSecret("test-cli-file-binary").SecretBinary; !bytes.Equal(got, binary) {
		t.Errorf("secret binary = %v, want %v", got, binary)
	}

	queue := decodeCLIJSON(t, runCLI(t, "sqs", "create-queue", "--queue-name", "test-cli-file-queue",
		"--attributes", "file://"+write("attributes.json", []byte(`{"VisibilityTimeout":"45"}`))))
	queueURL, _ := queue["QueueUrl"].(string)

	client := newSQSClient(t)
	t.Cleanup(func() {
		_, _ = client.DeleteQueue(context.Background(), &sqs.DeleteQueueInput{QueueUrl: aws.String(queueURL)})
	})

	out, err := client.GetQueueAttributes(t.Context(), &sqs.GetQueueAttributesInput{
		QueueUrl:       aws.String(queueURL),
		AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameVisibilityTimeout},
	})
	if err != nil {
		t.Fatalf("get queue attributes: %v", err)
	}

	if got := out.Attributes["VisibilityTimeout"]; got != "45" {
		t.Errorf("visibility timeout = %q, want 45", got)
	}
}
