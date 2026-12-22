package models

import (
	"encoding/json"
	"strings"
	"testing"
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
