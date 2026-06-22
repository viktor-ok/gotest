// Package syncro is a collection of functions for concurrency control
package syncro

import "sync"

type Counter struct {
	mt    sync.Mutex
	value int
}

func NewCounter() *Counter {
	return &Counter{}
}

func (c *Counter) Inc() {
	c.mt.Lock()
	defer c.mt.Unlock()
	c.value++
}

func (c *Counter) Value() int {
	return c.value
}

// Un error común entre los principiantes de Go es abusar de los canales
// y las goroutines simplemente porque es posible o porque resulta divertido.
// No temas usar un `sync.Mutex` si es la mejor opción para tu problema.
// Go es pragmático: te permite usar las herramientas que mejor resuelven
// tu problema y no te obliga a usar un estilo de código específico.

// * Utilice canales al transferir la propiedad de los datos.
// * Utilice mutexes para gestionar el estado.

// INFO: Recuerda usar `go vet`
// en tus scripts de compilación,
// ya que puede alertarte sobre algunos errores sutiles en tu código
// antes de que afecten a los usuarios.
