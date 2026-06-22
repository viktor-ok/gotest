// Package selection tests
package selection

import (
	"fmt"
	"net/http"
	"time"
)

var timeout = 10 * time.Millisecond

// Racer func to test
func Racer(a, b string) (winner string, error error) {
	return configurableRacer(a, b, timeout)
}

// configurableRacer implementation details
func configurableRacer(a, b string, timeout time.Duration) (winner string, error error) {
	select {
	case <-ping(a):
		return a, nil
	case <-ping(b):
		return b, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("timed out waiting for %s and %s", a, b)
	}
}

// ping implementation details
func ping(url string) chan struct{} {
	ch := make(chan struct{})

	go func() {
		http.Get(url)
		close(ch)
	}()

	return ch
}

// First solution
// func Racer(u1, u2 string) (winner string) {
// 	a := measureResponseTime(u1)
// 	b := measureResponseTime(u2)
//
// 	if a < b {
// 		return u1
// 	}
//
// 	return u2
// }
//
// func measureResponseTime(url string) time.Duration {
// 	start := time.Now()
// 	http.Get(url)
// 	duration := time.Since(start)
//
// 	return duration
// }
