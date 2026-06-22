// Package ctx contains examples of Go's context package.
package ctx

import (
	"context"
	"fmt"
	"net/http"
)

type Store interface {
	Fetch(ctx context.Context) (string, error)
}

func Server(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := store.Fetch(r.Context())
		if err != nil {
			// todo: log error however you like
			return
		}

		fmt.Fprint(w, data)
	}
}
