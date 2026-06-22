// Package concurrency provides functions for checking the status of a website.
package concurrency

type WebsiteChecker func(string) bool

// tipo que recibe la data individualmente.
type result struct {
	string
	bool
}

func CheckWebsites(wc WebsiteChecker, urls []string) map[string]bool {
	results := make(map[string]bool)
	// canal de tipo result para trabajar como tuberia por donde pasa la data
	resultChannel := make(chan result)

	for _, url := range urls {
		// dentro de la goroutine se le envia la data al canal.
		go func() {
			// canal recibe la data desde result su propio tipo,
			// uno por uno.
			resultChannel <- result{url, wc(url)}
		}()
	}

	// recorre el bucle la misma cantidad de veces que el canal que recibe.
	for range len(urls) {
		// var que guarda temporalmente un resultado del canal
		r := <-resultChannel
		// pasa su data individualmente llenando el mapa.
		results[r.string] = r.bool
	}

	return results
}
