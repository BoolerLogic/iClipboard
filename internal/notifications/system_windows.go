package notifications

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"

	"fyne.io/fyne/v2"
	"golang.org/x/sys/windows/registry"
)

const appID = "app.iclipboard.desktop"

type systemSender struct {
	dir   string
	icon  []byte
	ready bool
}

func NewSystemSender(_ fyne.App, dir string, icon []byte) Sender {
	return &systemSender{dir: dir, icon: icon}
}

func (s *systemSender) register() error {
	if s.ready {
		return nil
	}
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	icon := filepath.Join(s.dir, "notification-icon.png")
	if err := os.WriteFile(icon, s.icon, 0600); err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+appID, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err = key.SetStringValue("DisplayName", "iClipboard"); err != nil {
		return err
	}
	if err = key.SetStringValue("IconUri", icon); err != nil {
		return err
	}
	s.ready = true
	return nil
}

func (s *systemSender) Send(ctx context.Context, title, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.register(); err != nil {
		return err
	}
	iconURL := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(filepath.Join(s.dir, "notification-icon.png"))}).String()
	var escaped bytes.Buffer
	_ = xml.EscapeText(&escaped, []byte(title))
	titleXML := escaped.String()
	escaped.Reset()
	_ = xml.EscapeText(&escaped, []byte(body))
	bodyXML := escaped.String()
	escaped.Reset()
	_ = xml.EscapeText(&escaped, []byte(iconURL))
	toast := `<toast duration="short"><visual><binding template="ToastGeneric"><text>` + titleXML + `</text><text>` + bodyXML + `</text><image placement="appLogoOverride" src="` + escaped.String() + `"/></binding></visual></toast>`
	payload := base64.StdEncoding.EncodeToString([]byte(toast))
	script := `$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
try {
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType=WindowsRuntime] > $null
[Windows.UI.Notifications.ToastNotifier, Windows.UI.Notifications, ContentType=WindowsRuntime] > $null
[Windows.UI.Notifications.NotificationSetting, Windows.UI.Notifications, ContentType=WindowsRuntime] > $null
[Windows.UI.Notifications.ToastNotification, Windows.UI.Notifications, ContentType=WindowsRuntime] > $null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType=WindowsRuntime] > $null
$xml=New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml([Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('` + payload + `')))
$notifier=[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('` + appID + `')
if($null -ne $notifier.Setting -and $notifier.Setting.ToString() -ne 'Enabled'){throw 'Notifications are disabled in Windows settings'}
$toast=[Windows.UI.Notifications.ToastNotification]::new($xml)
$notifier.Show($toast)
} catch { [Console]::Error.WriteLine($_.Exception.Message); exit 1 }
`
	// EncodedCommand is UTF-16LE. Only base64 data is inserted into the script.
	var encoded bytes.Buffer
	for _, unit := range utf16.Encode([]rune(script)) {
		_ = binary.Write(&encoded, binary.LittleEndian, unit)
	}
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded.Bytes()))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("no se pudo enviar la notificación al sistema: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
