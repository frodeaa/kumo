package cli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	textFilePrefix   = "file://"
	binaryFilePrefix = "fileb://"
	// base64FlagAnnotation marks a flag whose value is base64-encoded.
	base64FlagAnnotation = "kumo_base64"
)

// base64Var registers a flag that takes a base64-encoded value, or the raw
// content of a file given as fileb://path.
func base64Var(flags *pflag.FlagSet, value *string, name, usage string) {
	flags.StringVar(value, name, "", usage)
	// SetAnnotation only fails for a flag that is not registered.
	_ = flags.SetAnnotation(name, base64FlagAnnotation, nil)
}

// loadFlagFiles replaces every flag value of the form file://path or
// fileb://path with the content of that file, as the AWS CLI does.
func loadFlagFiles(cmd *cobra.Command, _ []string) error {
	var errs []error

	cmd.Flags().Visit(func(f *pflag.Flag) {
		if err := loadFlagFile(f); err != nil {
			errs = append(errs, fmt.Errorf("load --%s: %w", f.Name, err))
		}
	})

	return errors.Join(errs...)
}

func loadFlagFile(f *pflag.Flag) error {
	_, isBase64 := f.Annotations[base64FlagAnnotation]

	if list, ok := f.Value.(pflag.SliceValue); ok {
		values := list.GetSlice()

		for i, value := range values {
			loaded, err := loadParam(value, isBase64)
			if err != nil {
				return err
			}

			values[i] = loaded
		}

		if err := list.Replace(values); err != nil {
			return fmt.Errorf("set value: %w", err)
		}

		return nil
	}

	value := f.Value.String()

	loaded, err := loadParam(value, isBase64)
	if err != nil {
		return err
	}

	if loaded == value {
		return nil
	}

	if err := f.Value.Set(loaded); err != nil {
		return fmt.Errorf("set value: %w", err)
	}

	return nil
}

// loadParam returns the content of the file value refers to, or value itself
// when it does not refer to a file.
func loadParam(value string, isBase64 bool) (string, error) {
	if path, ok := strings.CutPrefix(value, textFilePrefix); ok {
		data, err := readParamFile(path)
		if err != nil {
			return "", err
		}

		if !utf8.Valid(data) {
			return "", fmt.Errorf("%s is not valid UTF-8 text", path)
		}

		return string(data), nil
	}

	if path, ok := strings.CutPrefix(value, binaryFilePrefix); ok {
		if !isBase64 {
			return "", fmt.Errorf("%s is only supported for binary values, use %s", binaryFilePrefix, textFilePrefix)
		}

		data, err := readParamFile(path)
		if err != nil {
			return "", err
		}

		return base64.StdEncoding.EncodeToString(data), nil
	}

	return value, nil
}

func readParamFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path) //nolint:gosec // Reading the file the user names is the purpose of the prefix.
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return data, nil
}
