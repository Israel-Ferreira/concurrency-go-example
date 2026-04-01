package crawlers

import "github.com/Israel-Ferreira/crawler-go/internal/entities"

type Crawler interface {
	Run(imovelChannel chan []entities.Imovel)
	RunSync() []entities.Imovel
}

func CrawlerFactory(siteImovel string) Crawler {
	switch siteImovel {
	case "loft":
		return &LoftCrawler{}
	case "quinto andar":
		return &QuintoAndarCrawler{}
	}

	return nil
}
