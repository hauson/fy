package fy

import "testing"

func TestLocalTranslate(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"hello,world", "你好，世界", true},
		{"hello, world", "你好，世界", true},
		{"  hello, world  ", "你好，世界", true},
		{"你好，世界", "hello, world", true},
		{"你好,世界", "hello, world", true},
		{"unknown", "", false},
	}
	for _, tc := range tests {
		got, ok := localTranslate(tc.in)
		if ok != tc.ok {
			t.Fatalf("localTranslate(%q) ok=%v want %v", tc.in, ok, tc.ok)
		}
		if got != tc.want {
			t.Fatalf("localTranslate(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

