package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanRejectsDuplicateModelIDs(t *testing.T) {
	dir := t.TempDir()
	for name, id := range map[string]string{
		"qwen4-35b-a3b.yaml": "qwen/qwen4-35b-a3b",
		"Qwen4-35B-A3B.yaml": "qwen/qwen4-35b-a3b",
	} {
		data := []byte("schema_version: 2\nid: " + id + "\nname: Test\nprovider: Qwen\n")
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, err := Scan(dir)
	if err == nil || !strings.Contains(err.Error(), "duplicate model ID") {
		t.Fatalf("expected duplicate ID error, got %v", err)
	}
}

func TestScanAcceptsDistinctModelIDs(t *testing.T) {
	dir := t.TempDir()
	for name, id := range map[string]string{
		"a.yaml": "qwen/model-a",
		"b.yaml": "qwen/model-b",
	} {
		data := []byte("schema_version: 2\nid: " + id + "\nname: Test\nprovider: Qwen\n")
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	models, err := Scan(dir)
	if err != nil || len(models) != 2 {
		t.Fatalf("expected two models, got %d, err %v", len(models), err)
	}
}
