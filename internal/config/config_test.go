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

func TestListenHostDefaultsAndSavedSettings(t *testing.T) {
	for _, tc := range []struct{ name, json, want string }{
		{"first launch", "", "0.0.0.0"},
		{"unspecified address", `{}`, "0.0.0.0"},
		{"saved loopback", `{"listen_host":"127.0.0.1"}`, "127.0.0.1"},
		{"saved interface", `{"listen_host":"192.168.1.20"}`, "192.168.1.20"},
		{"saved IPv6", `{"listen_host":"::1"}`, "::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if tc.json != "" {
				if err := os.WriteFile(path, []byte(tc.json), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ListenHost != tc.want {
				t.Fatalf("listen_host = %q, want %q", cfg.ListenHost, tc.want)
			}
		})
	}
}

func TestDefaultMDNSName(t *testing.T) {
	cfg := Default()
	if !cfg.MDNS || cfg.MDNSName != "iclipboard" {
		t.Fatal("default must advertise iclipboard.local")
	}
}

func TestTransferLimitsAndMigration(t *testing.T) {
	for _, tc := range []struct {
		name, json            string
		wantBytes, wantPixels int64
	}{
		{"first launch", "", 64 << 20, 50_000_000},
		{"missing fields", `{}`, 64 << 20, 50_000_000},
		{"old defaults", `{"max_bytes":20971520,"max_pixels":25000000}`, 64 << 20, 50_000_000},
		{"new defaults", `{"max_bytes":67108864,"max_pixels":50000000}`, 64 << 20, 50_000_000},
		{"custom policy", `{"max_bytes":8388608,"max_pixels":12000000}`, 8 << 20, 12_000_000},
		{"custom bytes", `{"max_bytes":33554432,"max_pixels":25000000}`, 32 << 20, 25_000_000},
		{"custom pixels", `{"max_bytes":20971520,"max_pixels":48000000}`, 20 << 20, 48_000_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if tc.json != "" {
				if err := os.WriteFile(path, []byte(tc.json), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.MaxBytes != tc.wantBytes || cfg.MaxPixels != tc.wantPixels {
				t.Fatalf("limits = %d bytes, %d pixels; want %d, %d", cfg.MaxBytes, cfg.MaxPixels, tc.wantBytes, tc.wantPixels)
			}
			if err := Save(path, cfg); err != nil {
				t.Fatal(err)
			}
			again, err := Load(path)
			if err != nil || again != cfg {
				t.Fatal("limits changed after save and reload", err)
			}
		})
	}
}
