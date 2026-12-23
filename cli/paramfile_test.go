package cli

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// runWithFileFlags runs a command with one flag of each kind through
// loadFlagFiles and returns the values its RunE would see.
func runWithFileFlags(args ...string) (text, binary string, list []string, err error) {
	cmd := &cobra.Command{
		Use:               "test",
		PersistentPreRunE: loadFlagFiles,
		RunE:              func(*cobra.Command, []string) error { return nil },
	}
	cmd.Flags().StringVar(&text, "text", "", "")
	cmd.Flags().StringArrayVar(&list, "list", nil, "")
	base64Var(cmd.Flags(), &binary, "binary", "")
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)

	err = cmd.Execute()

	//nolint:wrapcheck // The tests assert on the error as the user sees it.
	return text, binary, list, err
}

func writeParamFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "param")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestLoadFlagFiles(t *testing.T) {
	textFile := writeParamFile(t, "a, \"b\"\n")
	binaryFile := writeParamFile(t, "\xff\x00")
	encodedFile := writeParamFile(t, "/wA=\n")

	text, binary, list, err := runWithFileFlags(
		"--text", "file://"+textFile, "--binary", "fileb://"+binaryFile,
		"--list", "x,y", "--list", "file://"+textFile,
	)
	if err != nil {
		t.Fatal(err)
	}

	if want := "a, \"b\"\n"; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}

	if want := "/wA="; binary != want {
		t.Errorf("binary = %q, want %q", binary, want)
	}

	if want := []string{"x,y", "a, \"b\"\n"}; !slices.Equal(list, want) {
		t.Errorf("list = %q, want %q", list, want)
	}

	// Content read as text into a binary flag is already base64-encoded.
	_, binary, _, err = runWithFileFlags("--binary", "file://"+encodedFile)
	if err != nil || binary != "/wA=\n" {
		t.Errorf("binary from file:// = %q, %v, want the file content", binary, err)
	}
}

//nolint:goconst // Literal arguments read better in the table.
func TestLoadFlagFilesErrors(t *testing.T) {
	binaryFile := writeParamFile(t, "\xff\x00")

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing file", []string{"--text", "file://" + binaryFile + "-missing"}, "load --text: failed to read file"},
		{"missing file in a list", []string{"--list", "file://" + binaryFile + "-missing"}, "load --list: failed to read file"},
		{"binary content as text", []string{"--text", "file://" + binaryFile}, "not valid UTF-8"},
		{"fileb on a text flag", []string{"--text", "fileb://" + binaryFile}, "only supported for binary values"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := runWithFileFlags(tt.args...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
