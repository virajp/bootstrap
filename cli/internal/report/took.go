package report

import (
	"fmt"
	"time"
)

// Took gives the text of the time <d>: 12.4s below 60 seconds, 3m 41s below
// 60 minutes, else 1h 2m. It drops the rest and never rounds up.
func Took(d time.Duration) string {
	switch {
	case d < time.Minute:
		tenths := d / (100 * time.Millisecond)
		return fmt.Sprintf("%d.%ds", tenths/10, tenths%10)
	case d < time.Hour:
		return fmt.Sprintf("%dm %ds", d/time.Minute, d%time.Minute/time.Second)
	default:
		return fmt.Sprintf("%dh %dm", d/time.Hour, d%time.Hour/time.Minute)
	}
}
