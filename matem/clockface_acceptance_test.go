package matem_test

import (
	"testing"
	"time"

	"unit/tests/matem"
)

func TestSecondHandAtMidnight(t *testing.T) {
	tm := time.Date(1337, time.January, 1, 0, 0, 0, 0, time.UTC)

	want := matem.Point{X: 150, Y: 150 - 90}
	got := matem.SecondHand(tm)

	if got != want {
		t.Errorf("Wanted %v, got %v", want, got)
	}
}

// func TestSecondHandAt30Seconds(t *testing.T) {
// 	tm := time.Date(1337, time.January, 1, 0, 0, 30, 0, time.UTC)
//
// 	want := matem.Point{X: 150, Y: 150 + 90}
// 	got := matem.SecondHand(tm)
//
// 	if got != want {
// 		t.Errorf("Got %v, wanted %v", got, want)
// 	}
// }
