//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/sivchari/golden"
)

func TestCLI_CloudWatch_PutMetricAlarm(t *testing.T) {
	const (
		name     = "test-cli-put-metric-alarm"
		disabled = "test-cli-put-metric-alarm-disabled"
	)

	t.Cleanup(func() {
		_, _ = newCloudWatchClient(t).DeleteAlarms(context.Background(), &cloudwatch.DeleteAlarmsInput{
			AlarmNames: []string{name, disabled},
		})
	})

	put := func(name string, extra ...string) {
		t.Helper()

		runCLI(t, append([]string{
			"cloudwatch", "put-metric-alarm",
			"--alarm-name", name,
			"--namespace", "AWS/SQS",
			"--metric-name", "ApproximateNumberOfMessagesVisible",
			"--dimensions", "Name=QueueName,Value=test-queue",
			"--statistic", "Sum",
			"--period", "60",
			"--evaluation-periods", "1",
			"--threshold", "0",
			"--comparison-operator", "GreaterThanThreshold",
		}, extra...)...)
	}

	put(name, "--alarm-actions", "arn:aws:sns:us-east-1:000000000000:test-topic",
		"--ok-actions", "arn:aws:sns:us-east-1:000000000000:test-ok-topic")
	put(disabled, "--actions-enabled=false")

	out := runCLI(t, "cloudwatch", "describe-alarms", "--alarm-names", name, "--alarm-names", disabled)
	golden.New(t, golden.WithIgnoreFields(
		"AlarmArn", "AlarmConfigurationUpdatedTimestamp", "StateTransitionedTimestamp", "StateUpdatedTimestamp", "ResultMetadata",
	)).Assert(t.Name(), out)
}
