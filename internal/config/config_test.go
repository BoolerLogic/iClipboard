package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOldCredentialFieldsAreDiscardedWhenSaving(t *testing.T) {
	c := Default()
	c.Port = 9837
	wire, _ := json.Marshal(c)
	var legacy map[string]any
	_ = json.Unmarshal(wire, &legacy)
	legacy["password"] = "old-credential"
	legacy["password_hash"] = "old-hash"
	legacy["tokens"] = []string{"old-device"}
	wire, _ = json.Marshal(legacy)
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, wire, 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || loaded.Port != c.Port {
		t.Fatal("existing settings lost", err)
	}
	if err = Save(path, loaded); err != nil {
		t.Fatal(err)
	}
	wire, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"password", "password_hash", "tokens", "old-credential", "old-device"} {
		if strings.Contains(string(wire), old) {
			t.Fatal("obsolete credential persisted")
		}
	}
}

func TestValidation(t *testing.T) {
	for _, change := range []func(*Config){func(c *Config) { c.ListenHost = "invalid" }, func(c *Config) { c.Port = 0 }, func(c *Config) { c.MDNSName = "bad.local" }, func(c *Config) { c.MaxBytes = 0 }} {
		c := Default()
		change(&c)
		if c.Validate() == nil {
			t.Fatal("accepted invalid config")
		}
	}
}
