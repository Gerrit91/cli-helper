package kubernetes

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"sigs.k8s.io/yaml"
)

func DecodeSecret(ctx context.Context, context, namespace, name, key string, entireSecret bool) error {
	var raw []byte

	if name != "" {
		var (
			err  error
			args = []string{"get", "secret", name, "-o", "yaml"}
		)

		if context != "" {
			args = append(args, "--context", context)
		}
		if namespace != "" {
			args = append(args, "-n", namespace)
		}

		cmd := exec.CommandContext(ctx, "kubectl", args...)
		cmd.Env = os.Environ()

		raw, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("error retrieving secret (%w): %s", err, string(raw))
		}

	} else {
		var err error

		raw, err = io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}

		if len(raw) == 0 {
			return fmt.Errorf("stdin was empty")
		}
	}

	type secret map[string]any
	s := secret{}

	err := yaml.Unmarshal(raw, &s)
	if err != nil {
		return err
	}

	data, ok := s["data"]
	if !ok {
		return fmt.Errorf("secret does not contain data field")
	}

	rawData, err := yaml.Marshal(data)
	if err != nil {
		return err
	}

	d := map[string]string{}

	err = yaml.Unmarshal(rawData, &d)
	if err != nil {
		return err
	}

	for k, v := range d {
		value, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return err
		}

		d[k] = string(value)
	}

	s["data"] = d

	var output []byte

	if entireSecret {
		output, err = yaml.Marshal(s)
		if err != nil {
			return err
		}
	} else {
		if key != "" {
			value, ok := d[key]
			if !ok {
				return fmt.Errorf("secret does not contain key %q", key)
			}

			fmt.Printf("%s\n", strings.TrimSpace(value))

			return nil
		} else {
			output, err = yaml.Marshal(d)
			if err != nil {
				return err
			}
		}
	}

	fmt.Println(string(output))

	return nil
}

func AnnotateResource(ctx context.Context, context, resource, namespace, name string, annotations ...string) error {
	var (
		err  error
		args = []string{"annotate", resource, name}
	)

	if context != "" {
		args = append(args, "--context", context)
	}
	if namespace != "" {
		args = append(args, "-n", namespace)
	}

	args = append(args, annotations...)

	cmd := exec.CommandContext(ctx, "kubectl", args...)
	cmd.Env = os.Environ()

	raw, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("error annotating resource (%w): %s", err, string(raw))
	}

	fmt.Println(strings.TrimSpace(string(raw)))

	return nil
}
