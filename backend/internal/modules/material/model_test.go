package material

import "testing"

func TestParseYouTube(t *testing.T) {
	cases := map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10":   "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ":                       "dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":         "dQw4w9WgXcQ",
		"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ": "dQw4w9WgXcQ",
		"dQw4w9WgXcQ": "dQw4w9WgXcQ",
	}
	for raw, want := range cases {
		got, ok := parseYouTube(raw)
		if !ok || got == nil || *got != want {
			t.Errorf("%s: got %v %v", raw, got, ok)
		}
	}
	for _, raw := range []string{"https://evil.example/watch?v=dQw4w9WgXcQ", "javascript:alert(1)", "https://youtu.be/short"} {
		if _, ok := parseYouTube(raw); ok {
			t.Errorf("%s must be rejected", raw)
		}
	}
	if got, ok := parseYouTube(""); !ok || got != nil {
		t.Error("empty video must be accepted as none")
	}
}
