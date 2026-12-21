package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestWriteMarkdown(t *testing.T) {
	cfg := &OrganizationConfig{Teams: []TeamConfig{{
		Name:        "Fixture Team",
		Slug:        "fixture-team",
		Description: "Includes a ````yaml example",
		Members:     []string{"fixture-user"},
	}}}
	var stdout bytes.Buffer
	if err := cfg.WriteMarkdown(&stdout); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.md")
	if err := cfg.WriteMarkdownFile(path); err != nil {
		t.Fatal(err)
	}
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file, stdout.Bytes()) {
		t.Fatalf("file %q differs from stream %q", file, stdout.Bytes())
	}

	const fence = "`````"
	body, ok := strings.CutPrefix(stdout.String(), fence+"yaml\n")
	if !ok {
		t.Fatalf("expected a YAML fence longer than the content's backticks, got %q", stdout.String())
	}
	body, ok = strings.CutSuffix(body, fence+"\n")
	if !ok {
		t.Fatalf("missing closing fence: %q", stdout.String())
	}
	var got OrganizationConfig
	if err := yaml.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&got, cfg) {
		t.Errorf("decoded configuration = %#v, want %#v", got, *cfg)
	}
}
