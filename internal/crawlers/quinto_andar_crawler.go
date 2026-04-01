package crawlers

import (
	"time"

	"github.com/Israel-Ferreira/crawler-go/internal/entities"
)

type QuintoAndarCrawler struct {
	url string
}

func (qac *QuintoAndarCrawler) Run(imoveisChan chan []entities.Imovel) {
	time.Sleep(5 * time.Second)
	imoveis := []entities.Imovel{
		*entities.NewImovel("Apartamento c/ vista para a Serra do Japi no Vianelo", "", entities.APARTAMENTO, 3, 2, 64),
		*entities.NewImovel("Casa com amplo quintal e duas vagas na garagem no Retiro", "", entities.CASA, 4, 1, 150),
		*entities.NewImovel("Studio Anhangabaú perto do Jundiai Shopping e da Rodoviaria", "", entities.STUDIO, 1, 1, 20),
	}

	imoveisChan <- imoveis
}

func (qac *QuintoAndarCrawler) RunSync() []entities.Imovel {
	time.Sleep(5 * time.Second)
	
	return []entities.Imovel{
		*entities.NewImovel("Apartamento c/ vista para a Serra do Japi no Vianelo", "", entities.APARTAMENTO, 3, 2, 64),
		*entities.NewImovel("Casa com amplo quintal e duas vagas na garagem no Retiro", "", entities.CASA, 4, 1, 150),
		*entities.NewImovel("Studio Anhangabaú perto do Jundiai Shopping e da Rodoviaria", "", entities.STUDIO, 1, 1, 20),
	}
}
