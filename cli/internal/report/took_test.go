package report

import (
	"testing"
	"time"
)

// TestTook has the values of the test of `took` in the Mac library
// helpers.py: the two functions give the same text.
func TestTook(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{0, "0.0s"},
		{40 * time.Millisecond, "0.0s"},
		{12460 * time.Millisecond, "12.4s"},
		{59960 * time.Millisecond, "59.9s"},
		{60 * time.Second, "1m 0s"},
		{221900 * time.Millisecond, "3m 41s"},
		{3599900 * time.Millisecond, "59m 59s"},
		{3600 * time.Second, "1h 0m"},
		{3725 * time.Second, "1h 2m"},
	} {
		if got := Took(c.d); got != c.want {
			t.Errorf("Took(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}
