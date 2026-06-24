package service

import (
	"strings"
	"testing"
)

func TestModerationKeyboard(t *testing.T) {
	id := "11111111-2222-3333-4444-555555555555"
	kb := moderationKeyboard(id)

	if len(kb.InlineKeyboard) != 1 || len(kb.InlineKeyboard[0]) != 2 {
		t.Fatalf("expected one row with two buttons, got %v", kb.InlineKeyboard)
	}

	approve := kb.InlineKeyboard[0][0]
	reject := kb.InlineKeyboard[0][1]

	if approve.CallbackData != "mod:a:"+id {
		t.Errorf("approve callback_data = %q", approve.CallbackData)
	}
	if reject.CallbackData != "mod:r:"+id {
		t.Errorf("reject callback_data = %q", reject.CallbackData)
	}

	// Telegram ограничивает callback_data 64 байтами.
	if len(approve.CallbackData) > 64 || len(reject.CallbackData) > 64 {
		t.Errorf("callback_data exceeds 64 bytes")
	}
}

func TestModerationCallbackRoundTrip(t *testing.T) {
	id := "abc-123"
	data := moderationKeyboard(id).InlineKeyboard[0][1].CallbackData // reject

	parts := strings.SplitN(data, ":", 3)
	if len(parts) != 3 || parts[0] != callbackModerate || parts[1] != actionReject || parts[2] != id {
		t.Errorf("unexpected parse of %q: %v", data, parts)
	}
}
