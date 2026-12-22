package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shapedthought/owlctl/models"
	"github.com/shapedthought/owlctl/remediation"
	"github.com/shapedthought/owlctl/resources"
	"github.com/shapedthought/owlctl/state"
	"github.com/shapedthought/owlctl/vhttp"
)

func TestApplyResourceSpec_PendingApprovalNotRecorded(t *testing.T) {
	orig := putResource
	putResource = func(string, interface{}, models.Profile) ([]byte, error) {
		return nil, vhttp.ErrPendingApproval
	}
	t.Cleanup(func() { putResource = orig })
	t.Setenv("OWLCTL_SETTINGS_PATH", t.TempDir())

	cfg := repoApplyConfig
	cfg.PreparePayload = nil
	cfg.FetchCurrent = func(string, models.Profile) (json.RawMessage, string, error) {
		return json.RawMessage(`{"id":"repo-1","name":"owlctl-test-repo","description":"old"}`), "repo-1", nil
	}
	spec := resources.ResourceSpec{
		APIVersion: "owlctl.veeam.com/v1",
		Kind:       "VBRRepository",
		Metadata:   resources.Metadata{Name: "owlctl-test-repo"},
		Spec:       map[string]interface{}{"name": "owlctl-test-repo", "description": "new"},
	}

	var result ApplyResult
	out := captureStdout(t, func() {
		result = applyResourceSpec(spec, cfg, models.Profile{}, false, &remediation.Config{})
	})

	if result.Error != nil {
		t.Errorf("pending approval is not an error: %v", result.Error)
	}
	if !result.Pending || result.Action != "pending-approval" {
		t.Errorf("want Pending/pending-approval, got %+v", result)
	}
	if !strings.Contains(out, "Pending approval") {
		t.Errorf("expected pending message:\n%s", out)
	}
	if _, err := state.NewManager().GetResource("owlctl-test-repo"); err == nil {
		t.Error("pending change must not be recorded in state")
	}
}
