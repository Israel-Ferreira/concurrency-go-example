package crawlers

import (
	"time"

	"github.com/Israel-Ferreira/crawler-go/internal/entities"
)

type LoftCrawler struct {
	scrapyUrl string
}

func (lc *LoftCrawler) Run(imoveisChan chan []entities.Imovel) {
	time.Sleep(3 * time.Second)

	imoveis := []entities.Imovel{
		*entities.NewImovel("Apartamento Mobiliado com Varanda, Duplex", "", entities.APARTAMENTO, 3, 4, 128),
		*entities.NewImovel("Casa Mobiliada Alto Luxo No Malota", "", entities.CASA, 7, 10, 800),
		*entities.NewImovel("Studio Anhangabaú perto do Jundiai Shopping", "", entities.STUDIO, 1, 1, 20),
	}

	imoveisChan <- imoveis
}

func (lc *LoftCrawler) RunSync() []entities.Imovel {
	time.Sleep(3 * time.Second)

	imoveis := []entities.Imovel{
		*entities.NewImovel("Apartamento Mobiliado com Varanda, Duplex", "", entities.APARTAMENTO, 3, 4, 128),
		*entities.NewImovel("Casa Mobiliada Alto Luxo No Malota", "", entities.CASA, 7, 10, 800),
		*entities.NewImovel("Studio Anhangabaú perto do Jundiai Shopping", "", entities.STUDIO, 1, 1, 20),
	}

	return imoveis

}
