package harness

import "testing"

// TestTerminalText: a frame of the spinner that a later write erased is not
// in the text, also after the last line of the output.
func TestTerminalText(t *testing.T) {
	cases := []struct{ name, out, want string }{
		{"a frame before a line", "\r\x1b[K⠋ Checking ...\r\x1b[Kone\r\n", "one\n"},
		{"two frames after the last line", "one\r\n\r\x1b[K⠙ Checking ...\r\x1b[K⠹ Checking ...\r\x1b[K", "one\n"},
		{"a color", "\x1b[0;32m[OK]\x1b[0m one\r\n", "[OK] one\n"},
		{"a frame that stays", "one\r\n\r\x1b[K⠙ Checking ...", "one\n⠙ Checking ..."},
	}
	for _, tc := range cases {
		if got := TerminalText(tc.out); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
