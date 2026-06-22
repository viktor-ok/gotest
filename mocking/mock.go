// Package mocking to test mock
package mocking

import (
	"fmt"
	"io"
	"iter"
	"os"
	"time"
)

type Sleeper interface {
	Sleep()
}

// ConfigSleeper implementa la interface Sleeper
type ConfigSleeper struct {
	duration time.Duration
	sleep    func(time.Duration)
}

func (c *ConfigSleeper) Sleep() {
	c.sleep(c.duration)
}

const (
	finalWord      = "Go!"
	countdownStart = 3
)

func Countdown(out io.Writer, sleeper Sleeper) {
	for i := range countDownFrom(countdownStart) {
		fmt.Fprintln(out, i)
		sleeper.Sleep()
	}

	fmt.Fprint(out, finalWord)
}

func countDownFrom(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func LocalMain() {
	sleeper := &ConfigSleeper{
		duration: 2 * time.Second,
		sleep:    time.Sleep,
	}
	Countdown(os.Stdout, sleeper)
}

// TODO: añadir iterator to finish
