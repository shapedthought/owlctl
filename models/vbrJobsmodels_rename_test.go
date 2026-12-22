package models

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestStorageRenamedFields(t *testing.T) {
	in := `{"advancedSettings":{"syntheticFulls":{"isEnabled":true,"days":["monday"]},"fullBackupMaintenance":{"removeData":{"isEnabled":true,"afterDays":7}}}}`
	var s Storage
	if err := json.Unmarshal([]byte(in), &s); err != nil {
		t.Fatal(err)
	}
	if !s.AdvancedSettings.SyntheticFulls.IsEnabled || s.AdvancedSettings.SyntheticFulls.Days[0] != "monday" {
		t.Errorf("syntheticFulls not decoded: %+v", s.AdvancedSettings.SyntheticFulls)
	}
	if s.AdvancedSettings.FullBackupMaintenance.RemoveData.AfterDays != 7 {
		t.Errorf("removeData not decoded: %+v", s.AdvancedSettings.FullBackupMaintenance.RemoveData)
	}
	out, _ := json.Marshal(s)
	for _, old := range []string{"synthenticFulls", `"RemoveData"`} {
		if strings.Contains(string(out), old) {
			t.Errorf("output still contains %s: %s", old, out)
		}
	}
	for _, want := range []string{`"syntheticFulls"`, `"removeData"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output missing %s: %s", want, out)
		}
	}
}

func TestStorageLegacyKeysJSON(t *testing.T) {
	in := `{"advancedSettings":{"synthenticFulls":{"isEnabled":true,"days":["friday"]},"fullBackupMaintenance":{"RemoveData":{"isEnabled":true,"afterDays":9}}}}`
	var s Storage
	if err := json.Unmarshal([]byte(in), &s); err != nil {
		t.Fatal(err)
	}
	if !s.AdvancedSettings.SyntheticFulls.IsEnabled || s.AdvancedSettings.SyntheticFulls.Days[0] != "friday" {
		t.Errorf("legacy synthenticFulls dropped: %+v", s.AdvancedSettings.SyntheticFulls)
	}
	if s.AdvancedSettings.FullBackupMaintenance.RemoveData.AfterDays != 9 {
		t.Errorf("legacy RemoveData dropped: %+v", s.AdvancedSettings.FullBackupMaintenance.RemoveData)
	}
	out, _ := json.Marshal(s)
	if strings.Contains(string(out), "synthenticFulls") || strings.Contains(string(out), `"RemoveData"`) {
		t.Errorf("legacy names written: %s", out)
	}
}

func TestStorageLegacyKeysYAML(t *testing.T) {
	in := "advancedSettings:\n  synthenticFulls:\n    isEnabled: true\n    days: [friday]\n  fullBackupMaintenance:\n    RemoveData:\n      isEnabled: true\n      afterDays: 9\n"
	var s Storage
	if err := yaml.Unmarshal([]byte(in), &s); err != nil {
		t.Fatal(err)
	}
	if !s.AdvancedSettings.SyntheticFulls.IsEnabled || s.AdvancedSettings.SyntheticFulls.Days[0] != "friday" {
		t.Errorf("legacy synthenticFulls dropped: %+v", s.AdvancedSettings.SyntheticFulls)
	}
	if s.AdvancedSettings.FullBackupMaintenance.RemoveData.AfterDays != 9 {
		t.Errorf("legacy RemoveData dropped: %+v", s.AdvancedSettings.FullBackupMaintenance.RemoveData)
	}
	out, _ := yaml.Marshal(s)
	if strings.Contains(string(out), "synthenticFulls") || strings.Contains(string(out), "RemoveData") {
		t.Errorf("legacy names written: %s", out)
	}
}

func TestStorageNewKeysWinOverLegacy(t *testing.T) {
	in := `{"advancedSettings":{"syntheticFulls":{"isEnabled":true,"days":["monday"]},"synthenticFulls":{"isEnabled":false,"days":["friday"]}}}`
	var s Storage
	if err := json.Unmarshal([]byte(in), &s); err != nil {
		t.Fatal(err)
	}
	if s.AdvancedSettings.SyntheticFulls.Days[0] != "monday" {
		t.Errorf("new key should win: %+v", s.AdvancedSettings.SyntheticFulls)
	}
}
