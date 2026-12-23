//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)

func TestCLI_SNS_Subscribe(t *testing.T) {
	const queueARN = "arn:aws:sqs:us-east-1:000000000000:test-cli-sns-subscribe"

	client := newSNSClient(t)

	topicARN, _ := decodeCLIJSON(t, runCLI(t, "sns", "create-topic", "--name", "test-cli-sns-subscribe"))["TopicArn"].(string)
	t.Cleanup(func() {
		_, _ = client.DeleteTopic(context.Background(), &sns.DeleteTopicInput{TopicArn: aws.String(topicARN)})
	})

	runCLI(t, "sns", "subscribe", "--topic-arn", topicARN, "--protocol", "sqs",
		"--notification-endpoint", queueARN, "--attributes", `{"RawMessageDelivery":"true"}`)

	out, err := client.ListSubscriptionsByTopic(t.Context(), &sns.ListSubscriptionsByTopicInput{TopicArn: aws.String(topicARN)})
	if err != nil {
		t.Fatalf("list subscriptions: %v", err)
	}

	if len(out.Subscriptions) != 1 || aws.ToString(out.Subscriptions[0].Endpoint) != queueARN {
		t.Fatalf("subscriptions = %+v, want one for %s", out.Subscriptions, queueARN)
	}

	attributes, err := client.GetSubscriptionAttributes(t.Context(), &sns.GetSubscriptionAttributesInput{
		SubscriptionArn: out.Subscriptions[0].SubscriptionArn,
	})
	if err != nil {
		t.Fatalf("get subscription attributes: %v", err)
	}

	if got := attributes.Attributes["RawMessageDelivery"]; got != "true" {
		t.Errorf("RawMessageDelivery = %q, want true", got)
	}
}
