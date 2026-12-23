{
  "CompositeAlarms": null,
  "LogAlarms": null,
  "MetricAlarms": [
    {
      "ActionsEnabled": true,
      "AlarmActions": [
        "arn:aws:sns:us-east-1:000000000000:test-topic"
      ],
      "AlarmArn": "arn:aws:cloudwatch:us-east-1:000000000000:alarm:test-cli-put-metric-alarm",
      "AlarmConfigurationUpdatedTimestamp": "2026-12-23T19:32:04.531Z",
      "AlarmDescription": null,
      "AlarmName": "test-cli-put-metric-alarm",
      "ComparisonOperator": "GreaterThanThreshold",
      "DatapointsToAlarm": null,
      "Dimensions": [
        {
          "Name": "QueueName",
          "Value": "test-queue"
        }
      ],
      "EvaluateLowSampleCountPercentile": null,
      "EvaluationCriteria": null,
      "EvaluationInterval": null,
      "EvaluationPeriods": 1,
      "EvaluationState": "",
      "EvaluationWindow": null,
      "ExtendedStatistic": null,
      "InsufficientDataActions": null,
      "MetricName": "ApproximateNumberOfMessagesVisible",
      "Metrics": null,
      "Namespace": "AWS/SQS",
      "OKActions": [
        "arn:aws:sns:us-east-1:000000000000:test-ok-topic"
      ],
      "Period": 60,
      "StateReason": "Unchecked: Initial alarm creation",
      "StateReasonData": null,
      "StateTransitionedTimestamp": null,
      "StateUpdatedTimestamp": "2026-12-23T19:32:04.531Z",
      "StateValue": "INSUFFICIENT_DATA",
      "Statistic": "Sum",
      "Threshold": 0,
      "ThresholdMetricId": null,
      "TreatMissingData": null,
      "Unit": ""
    },
    {
      "ActionsEnabled": false,
      "AlarmActions": null,
      "AlarmArn": "arn:aws:cloudwatch:us-east-1:000000000000:alarm:test-cli-put-metric-alarm-disabled",
      "AlarmConfigurationUpdatedTimestamp": "2026-12-23T19:32:04.57Z",
      "AlarmDescription": null,
      "AlarmName": "test-cli-put-metric-alarm-disabled",
      "ComparisonOperator": "GreaterThanThreshold",
      "DatapointsToAlarm": null,
      "Dimensions": [
        {
          "Name": "QueueName",
          "Value": "test-queue"
        }
      ],
      "EvaluateLowSampleCountPercentile": null,
      "EvaluationCriteria": null,
      "EvaluationInterval": null,
      "EvaluationPeriods": 1,
      "EvaluationState": "",
      "EvaluationWindow": null,
      "ExtendedStatistic": null,
      "InsufficientDataActions": null,
      "MetricName": "ApproximateNumberOfMessagesVisible",
      "Metrics": null,
      "Namespace": "AWS/SQS",
      "OKActions": null,
      "Period": 60,
      "StateReason": "Unchecked: Initial alarm creation",
      "StateReasonData": null,
      "StateTransitionedTimestamp": null,
      "StateUpdatedTimestamp": "2026-12-23T19:32:04.57Z",
      "StateValue": "INSUFFICIENT_DATA",
      "Statistic": "Sum",
      "Threshold": 0,
      "ThresholdMetricId": null,
      "TreatMissingData": null,
      "Unit": ""
    }
  ],
  "NextToken": null,
  "ResultMetadata": {}
}