package landiscover

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// lastDeviceFile names the small record of which unit the installer last acted
// on. It lives in the user's config directory, not next to the exe, so an
// extracted ZIP and an installed copy share one answer.
const lastDeviceFile = "last-device.json"

type rememberedDevice struct {
	MAC string `json:"mac"`
	IP  string `json:"ip,omitempty"`
}

func lastDevicePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "", err
	}
	return filepath.Join(dir, "ClovaXiaozhi", lastDeviceFile), nil
}

// RememberDevice records the unit the installer just acted on, so a later LAN
// scan does not silently switch to a different Clova on the same network.
//
// Without it, discovery picked the first host with SSH open — with two units on
// one LAN that is the lower address, which is often the wrong Clova. A failure
// to write the record is not fatal: the worst case is the old, MAC-less
// behaviour.
func RememberDevice(mac, ip string) error {
	mac = normalizeMAC(mac)
	if mac == "" {
		return nil
	}
	p, err := lastDevicePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(rememberedDevice{MAC: mac, IP: strings.TrimSpace(ip)})
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0600)
}

// LastDeviceMAC returns the remembered unit's MAC, or "" when nothing is stored.
func LastDeviceMAC() string {
	p, err := lastDevicePath()
	if err != nil {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	var d rememberedDevice
	if json.Unmarshal(b, &d) != nil {
		return ""
	}
	return normalizeMAC(d.MAC)
}

// macPattern is the only shape accepted as a device MAC, so a device_id that
// turns out to be a serial number can never be stored as if it were one.
var macPattern = regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`)

func normalizeMAC(mac string) string {
	m := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(mac), "-", ":"))
	if !macPattern.MatchString(m) {
		return ""
	}
	return m
}
