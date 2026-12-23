package cli

import (
	"strings"
	"testing"
)

func TestS3APIInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"cors", []string{"put-bucket-cors", "--cors-configuration", "{bad"}, "parse --cors-configuration"},
		{"cors missing", []string{"put-bucket-cors"}, "parse --cors-configuration"},
		{
			"notification",
			[]string{"put-bucket-notification-configuration", "--notification-configuration", "{bad"},
			"parse --notification-configuration",
		},
		{"tagging", []string{"put-object-tagging", "--tagging", "[]"}, "parse --tagging"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := executeArgs(append([]string{"s3api"}, tt.args...)...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("s3api %q error = %v, want it to contain %q", tt.args, err, tt.want)
			}
		})
	}
}
