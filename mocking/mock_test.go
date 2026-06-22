package mocking

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

func TestCountdown(t *testing.T) {
	t.Run("print 3 Go!", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		spySleeper := &SpyCountdownOperation{}

		Countdown(buffer, spySleeper)

		got := buffer.String()
		want := `3
2
1
Go!`

		if got != want {
			t.Errorf("got %q and want %q", got, want)
		}
	})

	t.Run("sleep before every print", func(t *testing.T) {
		writeSleep := &SpyCountdownOperation{}

		Countdown(writeSleep, writeSleep)

		want := []string{
			write,
			sleep,
			write,
			sleep,
			write,
			sleep,
			write,
		}

		if !reflect.DeepEqual(want, writeSleep.Calls) {
			t.Errorf("wanted calls %v got %v", want, writeSleep.Calls)
		}
	})
}

func TestConfigSleeper(t *testing.T) {
	sleepTime := 5 * time.Second
	spyTime := &spyTime{}

	sleeper := ConfigSleeper{
		duration: sleepTime,
		sleep:    spyTime.setDurationSlept,
	}

	sleeper.Sleep()

	if spyTime.durationSlept != sleepTime {
		t.Errorf("should hava slept for %v bus slept for %v", sleepTime, spyTime.durationSlept)
	}
}

// ----------------------------------------------------------------------------------
// Mocking

// Los espías son una especie de objeto simulado
// que registra cómo se utiliza una dependencia.

// Esta struct implementa la interface Sleeper.
// para expiar las veces que se llama a Sleep() metodo de tiempo.

const (
	sleep = "sleep"
	write = "write"
)

// SpyCountdownOperation este type implementa al mismo tiempo
// la interface Sleeper y la interface Writer.
// y simula (mock) la llamada a los metodos de tiempo y escritura.
// para correr en los test.
// funcionan como espias del comportamiento de la dependencias.
type SpyCountdownOperation struct {
	Calls []string
}

func (s *SpyCountdownOperation) Sleep() {
	s.Calls = append(s.Calls, sleep)
}

func (s *SpyCountdownOperation) Write(p []byte) (n int, err error) {
	s.Calls = append(s.Calls, write)
	return
}

type spyTime struct {
	durationSlept time.Duration
}

func (s *spyTime) setDurationSlept(duration time.Duration) {
	s.durationSlept = duration
}
