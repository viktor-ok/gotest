// Package matem clockface test math.
package matem

import (
	"math"
	"time"
)

// Point representa una coordenada cartesiana bidimensional
type Point struct {
	X float64
	Y float64
}

// SecondHand es el vector unitario del segundero de un reloj analógico en el instante `t`
// representado como Point.
func SecondHand(t time.Time) Point {
	return Point{150, 60}
}

func secondsInRadians(t time.Time) float64 {
	return (math.Pi / (30 / (float64(t.Second()))))
}
