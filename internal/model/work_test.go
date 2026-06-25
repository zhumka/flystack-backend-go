package model

import "testing"

func TestLocalizedTextGet(t *testing.T) {
	full := LocalizedText{LocaleRU: "Привет", LocaleEN: "Hello"}

	tests := []struct {
		name   string
		text   LocalizedText
		locale string
		want   string
	}{
		{"en есть", full, LocaleEN, "Hello"},
		{"ru есть", full, LocaleRU, "Привет"},
		{"неизвестная локаль → ru", full, "de", "Привет"},
		{"en пустой → откат на ru", LocalizedText{LocaleRU: "Привет", LocaleEN: ""}, LocaleEN, "Привет"},
		{"только en → берём что есть", LocalizedText{LocaleEN: "Hello"}, LocaleRU, "Hello"},
		{"пусто → пустая строка", LocalizedText{}, LocaleEN, ""},
		{"nil → пустая строка", nil, LocaleRU, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.text.Get(tt.locale); got != tt.want {
				t.Errorf("Get(%q) = %q, want %q", tt.locale, got, tt.want)
			}
		})
	}
}

func TestNormalizeLocale(t *testing.T) {
	cases := map[string]string{"en": LocaleEN, "ru": LocaleRU, "": LocaleRU, "fr": LocaleRU}
	for in, want := range cases {
		if got := NormalizeLocale(in); got != want {
			t.Errorf("NormalizeLocale(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWorkLocalize(t *testing.T) {
	w := Work{
		Slug:     "demo",
		Title:    LocalizedText{LocaleRU: "Заголовок", LocaleEN: "Title"},
		Subtitle: LocalizedText{LocaleRU: "Подзаголовок"},
		Category: "web",
	}

	en := w.Localize(LocaleEN)
	if en.Title != "Title" {
		t.Errorf("en title = %q, want Title", en.Title)
	}
	if en.Subtitle != "Подзаголовок" { // en нет → откат на ru
		t.Errorf("en subtitle = %q, want откат на ru", en.Subtitle)
	}
	if en.Category != "web" || en.Slug != "demo" {
		t.Errorf("нелокализованные поля не сохранились: %+v", en)
	}
}
