package service

import (
	"encoding/json"
	"testing"

	"flystack-backend-go/internal/model"
)

func TestNormalizeWorkDefaults(t *testing.T) {
	w := model.Work{} // ничего не задано
	normalizeWork(&w)

	if string(w.Metrics) != "[]" {
		t.Errorf("metrics = %q, want []", string(w.Metrics))
	}
	if w.Services == nil || len(w.Services) != 0 {
		t.Errorf("services = %v, want empty non-nil slice", w.Services)
	}
	if w.Gallery == nil || len(w.Gallery) != 0 {
		t.Errorf("gallery = %v, want empty non-nil slice", w.Gallery)
	}
}

func TestNormalizeWorkPreservesValues(t *testing.T) {
	w := model.Work{
		Metrics:  json.RawMessage(`[{"k":"v"}]`),
		Services: []string{"dev"},
		Gallery:  []string{"img.png"},
	}
	normalizeWork(&w)

	if string(w.Metrics) != `[{"k":"v"}]` {
		t.Errorf("metrics overwritten: %s", w.Metrics)
	}
	if len(w.Services) != 1 || len(w.Gallery) != 1 {
		t.Error("existing slices must be preserved")
	}
}

func TestValidLocale(t *testing.T) {
	for _, ok := range []string{model.LocaleRU, model.LocaleEN} {
		if !validLocale(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"de", "", "RU"} {
		if validLocale(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestValidStatuses(t *testing.T) {
	if !validLeadStatus[model.LeadStatusNew] || validLeadStatus["bogus"] {
		t.Error("lead status validation wrong")
	}
	if !validModerationStatus[model.ReviewStatusApproved] || validModerationStatus["bogus"] {
		t.Error("review status validation wrong")
	}
}
