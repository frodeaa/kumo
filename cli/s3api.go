package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3Types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/spf13/cobra"
)

func newS3APICmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "s3api",
		Short: "S3 API commands",
	}

	cmd.AddCommand(
		newS3APIPutObjectCmd(),
		newS3APIPutObjectTaggingCmd(),
		newS3APIPutBucketNotificationConfigurationCmd(),
		newS3APIPutBucketCorsCmd(),
	)

	return cmd
}

func newS3APIPutObjectCmd() *cobra.Command {
	var bucket, key string

	cmd := &cobra.Command{
		Use:   "put-object",
		Short: "Put an object into S3",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := newAWSConfig(cmd.Context())
			if err != nil {
				return err
			}

			client := s3.NewFromConfig(cfg, func(o *s3.Options) {
				o.BaseEndpoint = aws.String(endpointURL)
				o.UsePathStyle = true
			})

			_, err = client.PutObject(cmd.Context(), &s3.PutObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(key),
				Body:   strings.NewReader(""),
			})
			if err != nil {
				return fmt.Errorf("put-object failed: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&bucket, "bucket", "", "Bucket name")
	cmd.Flags().StringVar(&key, "key", "", "Object key")
	cmd.Flags().Int64("content-length", 0, "Content length (ignored)")

	return cmd
}

func newS3APIPutObjectTaggingCmd() *cobra.Command {
	var bucket, key, tagging string

	cmd := &cobra.Command{
		Use:   "put-object-tagging",
		Short: "Set the tags of an S3 object",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := newAWSConfig(cmd.Context())
			if err != nil {
				return err
			}

			client := s3.NewFromConfig(cfg, func(o *s3.Options) {
				o.BaseEndpoint = aws.String(endpointURL)
				o.UsePathStyle = true
			})

			input := &s3.PutObjectTaggingInput{
				Bucket:  aws.String(bucket),
				Key:     aws.String(key),
				Tagging: &s3Types.Tagging{},
			}

			if err := json.Unmarshal([]byte(tagging), input.Tagging); err != nil {
				return fmt.Errorf("put-object-tagging: parse --tagging: %w", err)
			}

			_, err = client.PutObjectTagging(cmd.Context(), input)
			if err != nil {
				return fmt.Errorf("put-object-tagging failed: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&bucket, "bucket", "", "Bucket name")
	cmd.Flags().StringVar(&key, "key", "", "Object key")
	cmd.Flags().StringVar(&tagging, "tagging", "", "Tag set (JSON)")

	return cmd
}

func newS3APIPutBucketNotificationConfigurationCmd() *cobra.Command {
	var bucket, notifConfig string

	cmd := &cobra.Command{
		Use:   "put-bucket-notification-configuration",
		Short: "Set bucket notification configuration",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := newAWSConfig(cmd.Context())
			if err != nil {
				return err
			}

			client := s3.NewFromConfig(cfg, func(o *s3.Options) {
				o.BaseEndpoint = aws.String(endpointURL)
				o.UsePathStyle = true
			})

			input := &s3.PutBucketNotificationConfigurationInput{
				Bucket:                    aws.String(bucket),
				NotificationConfiguration: &s3Types.NotificationConfiguration{},
			}

			if err := json.Unmarshal([]byte(notifConfig), input.NotificationConfiguration); err != nil {
				return fmt.Errorf("put-bucket-notification-configuration: parse --notification-configuration: %w", err)
			}

			_, err = client.PutBucketNotificationConfiguration(cmd.Context(), input)
			if err != nil {
				return fmt.Errorf("put-bucket-notification-configuration failed: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&bucket, "bucket", "", "Bucket name")
	cmd.Flags().StringVar(&notifConfig, "notification-configuration", "", "Notification configuration (JSON)")

	return cmd
}

func newS3APIPutBucketCorsCmd() *cobra.Command {
	var bucket, corsConfig string

	cmd := &cobra.Command{
		Use:   "put-bucket-cors",
		Short: "Set bucket CORS configuration",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := newAWSConfig(cmd.Context())
			if err != nil {
				return err
			}

			client := s3.NewFromConfig(cfg, func(o *s3.Options) {
				o.BaseEndpoint = aws.String(endpointURL)
				o.UsePathStyle = true
			})

			input := &s3.PutBucketCorsInput{
				Bucket:            aws.String(bucket),
				CORSConfiguration: &s3Types.CORSConfiguration{},
			}

			if err := json.Unmarshal([]byte(corsConfig), input.CORSConfiguration); err != nil {
				return fmt.Errorf("put-bucket-cors: parse --cors-configuration: %w", err)
			}

			_, err = client.PutBucketCors(cmd.Context(), input)
			if err != nil {
				return fmt.Errorf("put-bucket-cors failed: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&bucket, "bucket", "", "Bucket name")
	cmd.Flags().StringVar(&corsConfig, "cors-configuration", "", "CORS configuration (JSON)")

	return cmd
}
