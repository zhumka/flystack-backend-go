package service

import (
	"strings"
	"testing"

	"flystack-backend-go/internal/model"
)

func TestOrDash(t *testing.T) {
	if orDash("") != "—" || orDash("   ") != "—" {
		t.Error("empty/blank must become dash")
	}
	if orDash("x") != "x" {
		t.Error("non-empty must be returned as is")
	}
}

func TestFormatLead(t *testing.T) {
	out := formatLead(model.Lead{Contact: "@ivan", Service: "Лендинг"})
	if !strings.Contains(out, "Контакт: @ivan") {
		t.Errorf("missing contact in: %s", out)
	}
	if !strings.Contains(out, "Имя: —") { // имя пустое → прочерк
		t.Errorf("empty name should be dash in: %s", out)
	}
}

func TestFormatReview(t *testing.T) {
	out := formatReview(model.ReviewListItem{
		AuthorName: "Anna",
		Rating:     5,
		Text:       "great",
		Work:       model.WorkRef{Title: "Severus"},
	})
	if !strings.Contains(out, "Оценка: 5/5") {
		t.Errorf("missing rating in: %s", out)
	}
	if !strings.Contains(out, "Работа: Severus") {
		t.Errorf("missing work title in: %s", out)
	}
}
