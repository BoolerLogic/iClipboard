package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
)

const (
	DefaultPort            = 8787
	DefaultMaxBytes  int64 = 64 << 20
	DefaultMaxPixels int64 = 50_000_000
)

type Config struct {
	Language          string `json:"language"`
	Notifications     string `json:"notifications"`
	Version           int    `json:"version"`
	ListenHost        string `json:"listen_host"`
	Port              int    `json:"port"`
	MDNS              bool   `json:"mdns"`
	MDNSName          string `json:"mdns_name"`
	AutoStart         bool   `json:"autostart"`
	DownloadDir       string `json:"download_dir"`
	MaxBytes          int64  `json:"max_bytes"`
	MaxPixels         int64  `json:"max_pixels"`
	RequestsPerMinute int    `json:"requests_per_minute"`
}

func Default() Config {
	home, _ := os.UserHomeDir()
	return Config{Language: "es", Notifications: "transfers", Version: 1, ListenHost: "0.0.0.0", Port: DefaultPort, MDNS: true,
		MDNSName: "iclipboard", AutoStart: true,
		DownloadDir: filepath.Join(home, "Downloads", "iClipboard"),
		MaxBytes:    DefaultMaxBytes, MaxPixels: DefaultMaxPixels, RequestsPerMinute: 60}
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "iClipboard", "config.json"), nil
}

func Load(path string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	// Common Windows editors and Windows PowerShell may add a UTF-8 BOM.
	b = bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
	if err = json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("configuración inválida: %w", err)
	}
	// Upgrade the former default pair; retain explicitly customized limit policies.
	if c.MaxBytes == 20<<20 && c.MaxPixels == 25_000_000 {
		c.MaxBytes = DefaultMaxBytes
		c.MaxPixels = DefaultMaxPixels
	}
	return c, c.Validate()
}

var hostLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func ValidMDNSName(value string) bool { return hostLabel.MatchString(value) }

func (c Config) Validate() error {
	if c.Language != "es" && c.Language != "en" {
		return errors.New("idioma no compatible")
	}
	if c.Notifications != "off" && c.Notifications != "transfers" && c.Notifications != "requests" {
		return errors.New("opción de notificaciones no válida")
	}
	if c.Version != 1 {
		return errors.New("versión de configuración no compatible")
	}
	if net.ParseIP(c.ListenHost) == nil {
		return errors.New("la dirección de escucha debe ser una IP, por ejemplo 0.0.0.0 o ::")
	}
	if c.Port < 1 || c.Port > 65535 {
		return errors.New("el puerto debe estar entre 1 y 65535")
	}
	if c.MDNS && !hostLabel.MatchString(c.MDNSName) {
		return errors.New("nombre mDNS inválido: utiliza letras minúsculas, números y guiones, sin .local")
	}
	if !filepath.IsAbs(c.DownloadDir) {
		return errors.New("la carpeta de destino debe ser una ruta absoluta")
	}
	if c.MaxBytes < 1024 || c.MaxBytes > 100<<20 {
		return errors.New("el límite debe estar entre 1 KiB y 100 MiB")
	}
	if c.MaxPixels < 1 || c.MaxPixels > 100_000_000 {
		return errors.New("resolución máxima inválida")
	}
	if c.RequestsPerMinute < 1 || c.RequestsPerMinute > 6000 {
		return errors.New("frecuencia máxima inválida")
	}

	return nil
}

// Save writes a private, complete file before atomically replacing the old configuration.
func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
