package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Israel-Ferreira/crawler-go/internal/crawlers"
	"github.com/Israel-Ferreira/crawler-go/internal/entities"
)

func main() {
	fmt.Println("Crawler em Go")

	startTime := time.Now()

	imoveisCapturados := []entities.Imovel{}

	sites := []string{"quinto andar", "loft"}

	imoveisChan := make(chan []entities.Imovel, len(sites))

	timeout := time.After(10 * time.Second)

	for _, site := range sites {

		go func(site string) {
			log.Printf("Instanciando o Crawler do %s \n", site)
			crawler := crawlers.CrawlerFactory(site)

			imoveis := crawler.RunSync()

			imoveisChan <- imoveis
		}(site)
	}

	for range sites {
		select {
		case res := <-imoveisChan:
			imoveisCapturados = append(imoveisCapturados, res...)
		case <-timeout:
			log.Println("Timeout")
		}
	}

	fmt.Printf("Processo Finalizado {Imovéis Capturados: %d, Tempo Total: %.2f}\n", len(imoveisCapturados), time.Since(startTime).Seconds())

}
