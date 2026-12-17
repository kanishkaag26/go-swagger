// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const itemsJSON = `[{"big_count":1000000,"id":123,"name":"a: b","owner":{"user_name":"fred"},"tags":["x","123"]}]`

const itemsYAML = `- big_count: 1000000
  id: 123
  name: 'a: b'
  owner:
    user_name: fred
  tags:
    - x
    - "123"
`

// run executes the cli against a test server and returns what is printed on stdout.
func run(t *testing.T, serverContentType, serverBody string, args ...string) (string, error) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", serverContentType)
		_, _ = w.Write([]byte(serverBody))
	}))
	defer srv.Close()

	root, err := MakeRootCmd()
	if err != nil {
		t.Fatalf("make root command: %v", err)
	}
	root.SetArgs(append([]string{"--hostname", strings.TrimPrefix(srv.URL, "http://"), "--scheme", "http"}, args...))

	stdout := os.Stdout
	rd, wr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = wr
	execErr := root.Execute()
	os.Stdout = stdout
	_ = wr.Close()

	out, err := io.ReadAll(rd)
	if err != nil {
		t.Fatal(err)
	}

	return string(out), execErr
}

func TestOutputFormat(t *testing.T) {
	t.Run("default output is JSON", func(t *testing.T) {
		out, err := run(t, "application/json", itemsJSON, "operations", "listItems")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(out); got != itemsJSON {
			t.Fatalf("unexpected output: %q", out)
		}
	})

	t.Run("--output yaml renders a JSON response as YAML", func(t *testing.T) {
		out, err := run(t, "application/json", itemsJSON, "operations", "listItems", "--output", "yaml")
		if err != nil {
			t.Fatal(err)
		}
		if out != itemsYAML {
			t.Fatalf("unexpected output: %q", out)
		}
	})

	t.Run("-o yaml renders a YAML response as YAML", func(t *testing.T) {
		out, err := run(t, "application/x-yaml", itemsYAML, "operations", "listItems", "-o", "yaml")
		if err != nil {
			t.Fatal(err)
		}
		if out != itemsYAML {
			t.Fatalf("unexpected output: %q", out)
		}
	})

	t.Run("a YAML response is rendered as JSON by default", func(t *testing.T) {
		out, err := run(t, "application/x-yaml", itemsYAML, "operations", "listItems")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(out); got != itemsJSON {
			t.Fatalf("unexpected output: %q", out)
		}
	})

	t.Run("an unsupported output format is rejected", func(t *testing.T) {
		_, err := run(t, "application/json", itemsJSON, "operations", "listItems", "-o", "xml")
		if err == nil || !strings.Contains(err.Error(), "unsupported output format") {
			t.Fatalf("expected an unsupported output format error, got: %v", err)
		}
	})
}
