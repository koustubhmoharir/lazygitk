package gui

import (
	"testing"
	"time"
)

func TestBlameAgeBoundaries(t *testing.T) {
	now := time.Unix(1800000000, 0)
	for _, light := range []bool{false, true} {
		for _, trueColor := range []bool{false, true} {
			a := fileHighlightAppearance{lightBackground: light, trueColor: trueColor}
			today := blameAgeStyle(now, now.Unix(), false, a)
			if today != blameAgeStyle(now, now.Add(time.Hour).Unix(), false, a) {
				t.Fatal("future age not clamped")
			}
			old := blameAgeStyle(now, now.Add(-6*365*24*time.Hour).Unix(), false, a)
			if old != blameAgeStyle(now, now.Add(-10*365*24*time.Hour).Unix(), false, a) {
				t.Fatal("old age not clamped")
			}
			if today == old {
				t.Fatal("age colours equal")
			}
			if today == blameAgeStyle(now, now.Unix(), true, a) {
				t.Fatal("uncommitted colour equal")
			}
		}
	}
}
