package main

// ui is the text for the only market served so far, /es/.
var ui = uiText{
	Lang:                 "es",
	SearchLabel:          "Buscar en Tezenis",
	SearchPlaceholder:    "pijama, sujetador, calcetines…",
	SearchButton:         "Buscar",
	About:                "Acerca de",
	NotFoundTitle:        "Página no encontrada",
	NotFoundMessage:      "Esta dirección no existe.",
	NotAffiliated:        "velato no tiene relación con Tezenis ni con Calzedonia.",
	ServerError:          "Error interno",
	SourceCode:           "Código fuente",
	TooManyTitle:         "Demasiadas páginas seguidas",
	TooManyMessage:       "Se han pedido muchas páginas seguidas desde tu conexión. Vuelve a intentarlo dentro de %d s.",
	PausedTitle:          "Tezenis pide un respiro",
	PausedMessage:        "Tezenis ha pedido que vayamos más despacio, así que velato espera antes de volver a pedirle nada. Vuelve a intentarlo dentro de %d min.",
	UpstreamErrorTitle:   "Tezenis no responde",
	UpstreamErrorMessage: "No se ha podido cargar la página de Tezenis. Vuelve a intentarlo en un rato.",
	ReadErrorTitle:       "No se ha podido leer la página",
	ReadErrorMessage:     "Tezenis ha cambiado algo en su web y velato todavía no lo entiende.",
	SeeAll:               "Ver todo",
	BadRequestTitle:      "Dirección no válida",
	BadRequestMessage:    "Algún dato de la dirección no es válido.",
	CrumbsLabel:          "Estás en",
	ProductsCountFormat:  "%d productos",
	SortTitle:            "Ordenar por",
	SortButton:           "Ordenar",
	SortLabels: map[string]string{
		"":                        "Recomendados",
		"top-sellers":             "Más vendidos",
		"new-arrivals-cs":         "Novedades",
		"price-low-to-high":       "Precio: de menor a mayor",
		"price-high-to-low":       "Precio: de mayor a menor",
		"product-name-ascending":  "Nombre: de la A a la Z",
		"product-name-descending": "Nombre: de la Z a la A",
	},
	NewLabel:   "Nuevo",
	NoProducts: "Esta página no tiene productos.",
	PagesLabel: "Páginas",
	Previous:   "‹ Anterior",
	Next:       "Siguiente ›",
	AboutSections: []aboutSection{
		{
			Title: "Qué es velato",
			Paragraphs: []string{
				"velato es un proyecto personal, independiente y sin ánimo de lucro. No tiene relación con Tezenis ni con Calzedonia S.p.A., y ninguna de las dos lo patrocina ni lo respalda. «Tezenis» es una marca de su propietario y aquí solo se usa para decir con qué funciona este programa.",
				"No es una tienda, ni un revendedor, ni un intermediario: velato no vende nada, no tiene cesta, no toma pedidos ni pagos y no tiene cuentas de usuario. Para comprar, cada producto enlaza a su página oficial en tezenis.com.",
			},
		},
		{
			Title: "Qué hace",
			Paragraphs: []string{
				"Cuando buscas o abres un producto, velato pide en ese momento la misma información pública que tezenis.com carga para un visitante sin cuenta, y te la enseña como HTML sencillo, sin rastreadores, sin anuncios y sin JavaScript. Solo cambia la forma de mostrarla.",
			},
		},
		{
			Title: "Qué no hace",
			Items: []string{
				"No guarda nada: ni base de datos ni nada escrito en disco. Los datos solo se quedan en memoria, y solo el tiempo que tezenis.com deja guardarlos a un navegador. Al reiniciar se pierden.",
				"No apunta en sus registros lo que buscas ni los productos que abres.",
				"No guarda ni reenvía cookies, y nunca manda a Tezenis su analítica ni su rastreo de recomendaciones.",
				"No es un rastreador: no recorre, copia ni redistribuye el catálogo. Solo pide lo que una persona pide.",
				"Nunca se salta inicios de sesión, CAPTCHAs ni ningún otro control de acceso. Si alguno se interpusiera, velato se pararía antes que saltárselo.",
			},
			Paragraphs: []string{
				"Los nombres, fotos y precios de los productos son de sus propietarios y se muestran tal cual llegan. Lo que diga la web oficial siempre manda.",
			},
		},
		{
			Title: "Características",
			Items: []string{
				"Un escaparate: todas las secciones y categorías en la portada, con desplegables que funcionan sin JavaScript, sacadas del propio menú de Tezenis en el momento en que la abres.",
				"Páginas de categoría como un escaparate: fotos, precios, ofertas y colores, 24 productos por página como en Tezenis, con orden y con sus subcategorías al lado. Una sola petición a Tezenis por página.",
				"Tu navegador solo se conecta a velato, también para las fotos: pasan por velato con la misma ruta que en el servicio de imágenes de Tezenis.",
				"Sin JavaScript, sin cookies, sin rastreadores y sin anuncios.",
				"Ligero: sin fuentes web ni imágenes propias.",
				"Las mismas direcciones que tezenis.com: basta con cambiar el dominio.",
			},
		},
		{
			Title: "Licencia y contacto",
			Paragraphs: []string{
				"velato es software libre con licencia AGPL-3.0 y se ofrece «tal cual», sin garantía de ningún tipo. Quien monte su propia instancia es responsable de cumplir la ley y las condiciones de los servicios implicados, incluidos los registros de su propio servidor web.",
				"Si representas a Tezenis y algo de este proyecto te preocupa, abre una incidencia en el repositorio y se atenderá de buena fe.",
			},
		},
	},
}