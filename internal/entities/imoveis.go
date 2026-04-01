package entities

type TipoImovel string

const (
	APARTAMENTO TipoImovel = "Apartamento"
	CASA        TipoImovel = "Casa"
	STUDIO      TipoImovel = "Studio"
)

type Imovel struct {
	TituloAnuncio string
	Descricao     string
	TipoDoImovel  TipoImovel
	Area          float64
	QtdeBanheiros uint
	QtdeQuartos   uint
	VagasGaragem  uint
	ValorAluguel  float64
	ValorCompra   float64
}

func NewImovel(titulo string, descricao string, tipoImovel TipoImovel, qtdeQuartos uint, qtdeBanheiros uint, area float64) *Imovel {
	return &Imovel{
		TituloAnuncio: titulo,
		Descricao:     descricao,
		TipoDoImovel:  tipoImovel,
		VagasGaragem:  0,
		QtdeQuartos:   qtdeQuartos,
		QtdeBanheiros: qtdeBanheiros,
		Area:          area,
	}
}
