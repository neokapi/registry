package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Registering a version adds that version and changes nothing else in the
// index: each release rewrites the whole file, so a field the tool does not
// know would be gone after the next one.
func TestRegisteringAVersionKeepsTheRestOfTheIndex(t *testing.T) {
	index, err := os.ReadFile("../../manifest-plugins.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "manifest-plugins.json")
	if err := os.WriteFile(path, index, 0o644); err != nil {
		t.Fatal(err)
	}
	plats := map[string]platformEntry{"linux/amd64": {URL: "https://example.com/a.tar.gz", SHA256: "00"}}
	if err := mergePluginVersion(path, "bowrain", "0.0.0-test", "beta", "2026-12-25", "", plats); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var before, after map[string]any
	if err := json.Unmarshal(index, &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(written, &after); err != nil {
		t.Fatal(err)
	}
	versions := after["plugins"].(map[string]any)["bowrain"].(map[string]any)["versions"].(map[string]any)
	if _, ok := versions["0.0.0-test"]; !ok {
		t.Fatal("the version is not registered")
	}
	delete(versions, "0.0.0-test")
	if !reflect.DeepEqual(before, after) {
		t.Fatal("registering a version changed another part of the index")
	}
}
