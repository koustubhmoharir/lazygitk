package gui

import (
	"fmt"
	"math"
	"time"
)

// The scale is absolute even when reviewing a historical revision. A logarithm
// gives recent weeks more of the available contrast than distant years.
func blameAgeStyle(now time.Time, authorTime int64, uncommitted bool, appearance fileHighlightAppearance) string {
	const black, white = "\x1b[30m", "\x1b[97m"
	if uncommitted {
		if appearance.lightBackground {
			if appearance.trueColor {
				return black + trueColourBackground("#aed5a5")
			}
			return black + indexedBackground(151)
		}
		if appearance.trueColor {
			return white + trueColourBackground("#255b30")
		}
		return white + indexedBackground(22)
	}
	days := max(0, now.Sub(time.Unix(authorTime, 0)).Hours()/24)
	t := min(1, math.Log1p(days)/math.Log1p(5*365.25))
	if !appearance.trueColor {
		i := int(math.Round(t * 5))
		if appearance.lightBackground {
			return black + indexedBackground([...]int{178, 220, 221, 222, 229, 254}[i])
		}
		if i < 2 {
			return black + indexedBackground([...]int{178, 136}[i])
		}
		return white + indexedBackground([...]int{94, 58, 235, 234}[i-2])
	}
	start, end := [3]int{214, 165, 0}, [3]int{48, 48, 45}
	fg := black
	if appearance.lightBackground {
		start, end = [3]int{232, 183, 55}, [3]int{231, 231, 226}
	} else if t > .4 {
		// Switch near the luminance where white becomes easier to read.
		fg = white
	}
	for i := range start {
		start[i] += int(math.Round(t * float64(end[i]-start[i])))
	}
	return fmt.Sprintf("%s\x1b[48;2;%d;%d;%dm", fg, start[0], start[1], start[2])
}
