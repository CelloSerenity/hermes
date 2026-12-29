package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestAuthCommandUsage(t *testing.T) {
	for _, args := range [][]string{{"auth"}, {"auth", "--help"}, {"auth", "login", "--help"}} {
		var output bytes.Buffer
		if err := run(context.Background(), args, &output, &bytes.Buffer{}); err != nil || !strings.Contains(output.String(), "hermes auth login") {
			t.Fatalf("run(%q) = %v, %q", args, err, output.String())
		}
	}
}

func TestAuthCommandRejectsIPA(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"auth", "login", "App.ipa"}, &output, &bytes.Buffer{}); err == nil {
		t.Fatal("auth login accepted an IPA path")
	}
}
