// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	_ "embed"
	"encoding/json"
	"maps"
	"math"
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Qué capas se pueden añadir, con qué empiezan y qué mandos tiene cada una lo dice la web
// (`editor/catalogo.ts`), y aquí va su copia: la escribe `ACTUALIZAR_CATALOGO=1 bun test
// catalogo`, y la misma prueba, sin la variable, falla si se queda atrás.
//
//go:embed catalogo.json
var catalogoWeb []byte

// Las clases de mando.
const (
	mandoDeslizador  = "deslizador"
	mandoLista       = "lista"
	mandoColor       = "color"
	mandoInterruptor = "interruptor"
	mandoDegradado   = "degradado"
	mandoCurva       = "curva"
	mandoTexto       = "texto"
	mandoFormula     = "formula"
	mandoMatriz      = "matriz"
	mandoFichas      = "fichas"
	mandoFoto        = "foto"
	mandoForma       = "forma"
	mandoAcciones    = "acciones"
	mandoQR          = "qr"
)

// mandoDeCapa es uno de los mandos de una capa.
type mandoDeCapa struct {
	Que, P, Rotulo string
	// Formato y Limites son de un deslizador; Opciones y Desde, de una lista, cuyo valor es el
	// sitio en ella; Tres, los tres parámetros de un color, y Colores, con cuántos empieza un
	// degradado.
	Formato  string
	Limites  [2]float64
	Opciones []string
	Desde    int
	Tres     [3]string
	Colores  int
	// Opcional es de una curva o de una foto: se puede no llevar ninguna. Variables, lo que
	// entiende una fórmula en cada uno de sus espacios de color.
	Opcional  bool
	Variables []string
	// Lo de una capa que lleva varias veces lo mismo (puntos, luces, tramas): cómo se llama cada
	// una, cómo empieza otra, cuántas caben y los mandos de una, que son sus números.
	Una, Anyadir   string
	Nueva          []float64
	Minimo, Maximo int
	Mandos         []mandoDeCapa
	// Espectro es que se eligen en la foto de las ondas.
	Espectro bool

	// Lo de una forma (catalogo_formas.go). Si es cuándo hace algo; De y N, de qué es, si el rótulo solo no
	// lo dice, y su número. Medida es lo que se enseña de un parámetro que no es él; Cual, los colores de un
	// degradado; Plana, la curva que no cambia nada, si no es la recta, y Elegible, que se ve cuál de las
	// acciones está puesta.
	Si       []siDeMando
	De       string
	N        int
	Medida   string
	Cual     string
	Plana    []float64
	Acciones []accionDeMando
	Elegible bool
}

// corrector es una manera de corregir, y cómo se usa.
type corrector struct{ ID, Rotulo, Pista string }

type grupoDeCapas struct {
	Rotulo string
	Tipos  []string
}

type grupoDeMandos struct {
	Rotulo string
	Mandos []mandoDeCapa
}

// conRotulo es un modo de fusión, un tipo de máscara, un pincel o un ajuste de la lente.
type conRotulo struct {
	ID, Rotulo string
	Mandos     []mandoDeCapa
	Paso       api.PasoReceta
	// Signo es el de una operación entre las partes de una máscara.
	Signo string
}

// efectoDelCatalogo es uno de los de una capa. Sus mandos dependen de lo que lleve puesto: los de
// un contorno, de con qué se rellena; los de un relieve, de cuántas luces tiene.
type efectoDelCatalogo struct {
	ID, Rotulo string
	Nuevo      model.Efecto
	Formas     [][]mandoDeCapa
}

// modoDePintar es una manera de usar una de las herramientas que pintan: si lleva pincel y color, y
// sus mandos.
type modoDePintar struct {
	Rotulo, Pista string
	Punta, Color  bool
	Grupos        []grupoDeMandos
}

// queCambia es algo de una punta que puede cambiar a lo largo del trazo.
type queCambia struct{ Que, Rotulo string }

// pincelDeSerie es uno de los que trae la app, y claseDePinceles, los que van juntos.
type pincelDeSerie struct {
	ID, Rotulo    string
	Radio, Dureza float64
	Punta         model.Punta
}

type claseDePinceles struct {
	ID, Rotulo string
	Pinceles   []pincelDeSerie
}

// etiquetaDeCapa es uno de los colores con que se marca una.
type etiquetaDeCapa struct{ Rotulo, Color string }

type catalogoDeCapas struct {
	Capas   []grupoDeCapas
	Rotulos map[string]string
	Nuevas  map[string]api.PasoReceta
	Mandos  map[string][]mandoDeCapa
	Efectos []grupoDeMandos
	Sombra  map[string]float64
	Mezclas []conRotulo
	Nudos   nudosDelCatalogo

	// Seleccion es lo de seleccionar: las formas de cada herramienta, cómo se enseña, lo que se
	// coge de una vez y los mandos de llevarla a otro sitio.
	Seleccion struct {
		Modos, Marcos, Lazos, Brochas, Vistas []conRotulo
		DeUnaVez                              []struct {
			Rotulo   string
			Opciones []struct {
				Rotulo  string
				Mascara model.Mascara
			}
		}
		Modelos []string
		Sitio   []mandoDeCapa
	}

	// Pintar es, de cada herramienta que pinta, sus maneras de usarla, y los pinceles por clases.
	// Pinceles son los de ajuste.
	Pintar struct {
		Usos   map[string][]modoDePintar
		Clases []claseDePinceles
		// Punta es lo de hacerse uno (editor_pincel.go): los mandos de cada parte, qué cambia a lo
		// largo del trazo y de qué depende, y las formas y los papeles que hay hechos.
		Punta struct {
			Dentro, General, Formas, Papel []mandoDeCapa
			Dinamica                       []queCambia
			CualForma                      queCambia
			Mandan, Series, Papeles, Con   []conRotulo
			// BordeMojado es la curva del borde mojado que no lleva la suya.
			BordeMojado []float64
		}
	}

	Mascaras, Pinceles, Lente []conRotulo
	Licuar, Letras            []string
	// Malla es cuánta queda de la de licuar.
	Malla mandoDeCapa
	// Retoque son las maneras de corregir, lo que se lleva un parche, los mandos de lo que se copia
	// y los tonos en los que se notan aclarar y oscurecer.
	Retoque struct {
		Correctores      []corrector
		Parches          []conRotulo
		Clonar, Corregir []mandoDeCapa
		Tonos            []string
	}

	EfectosDeCapa []efectoDelCatalogo
	// Luces es lo que pone cada una de más en un relieve.
	Luces       []map[string]float64
	Interior    mandoDeCapa
	Afinar      []mandoDeCapa
	Operaciones []conRotulo
	Etiquetas   []etiquetaDeCapa
	Ayudas      ayudasDelCatalogo    // ayudas_vista.go
	Visores     visoresDelCatalogo   // panel_visores.go
	Historial   historialDelCatalogo // panel_historial.go
	Formas      formasDelCatalogo    // catalogo_formas.go
	Compartido  []conRotulo
	// Lo que vale un parámetro que no se lleva, si no es cero.
	DeOficio, DeOficioDeEfecto map[string]float64
}

// catalogo se lee la primera vez que hace falta.
var catalogo = sync.OnceValue(func() (c catalogoDeCapas) {
	if err := json.Unmarshal(catalogoWeb, &c); err != nil {
		panic("photos: catalogo.json no se entiende: " + err.Error()) // va embebido: lo diría cualquier prueba
	}
	return c
})

// capaNueva es una capa de ese tipo con lo que trae al empezar.
func capaNueva(tipo string) api.PasoReceta { return catalogo().Nuevas[tipo].Clonar() }

// capaDePincel es la que pinta ese pincel, todavía sin trazos. `tonos`, de los del catálogo: el
// primero son todos.
func capaDePincel(id string, tonos int, conserva float64) api.PasoReceta {
	if tonos > 0 && conTonos(id) {
		valor := 0.4
		if id == pincelOscurecer {
			valor = -0.4
		}
		return conParams(capaNueva(model.PasoTonos), map[string]float64{"rango": float64(tonos - 1), "valor": valor, "conserva": conserva})
	}
	for _, p := range catalogo().Pinceles {
		if p.ID == id {
			return p.Paso.Clonar()
		}
	}
	return api.PasoReceta{}
}

// conTonos dice si con ese pincel se elige en cuáles se nota.
func conTonos(pincel string) bool { return pincel == pincelAclarar || pincel == pincelOscurecer }

// opacidadDeCapa es el mando que tienen todas.
var opacidadDeCapa = mandoDeCapa{Que: mandoDeslizador, P: mandoOpacidad, Rotulo: "editor.opacity", Formato: "porciento", Limites: [2]float64{0, 1}}

// Los pinceles de ajuste en los que se elige en qué tonos.
const (
	pincelAclarar   = "aclarar"
	pincelOscurecer = "oscurecer"
)

// mandosDeUnaCapa son los suyos, sin los que, tal como está, no harían nada.
func mandosDeUnaCapa(p api.PasoReceta) []mandoDeCapa {
	mandos := catalogo().Mandos[p.Tipo]
	switch {
	case p.Tipo == model.PasoSeparacion && p.Params["metodo"] != separarPorBilateral:
		return slices.DeleteFunc(slices.Clone(mandos), func(m mandoDeCapa) bool { return m.P == "tolerancia" })
	case p.Tipo == model.PasoLicuar && p.Params["modo"] == model.LicuarMalla:
		return []mandoDeCapa{catalogo().Malla}
	case p.Tipo == model.PasoLicuar && p.Params["modo"] > model.LicuarMalla:
		return nil // congelarla entera no lleva pincel
	case p.Tipo == model.PasoPlanos && p.Params["caras"] == 1:
		// Lo de uno solo ya se corta por donde acaba.
		return slices.DeleteFunc(slices.Clone(mandos), func(m mandoDeCapa) bool { return m.P != "" })
	case p.Tipo == model.PasoProyeccion && p.Params["modo"] != model.ProyeccionEsfera:
		return slices.DeleteFunc(slices.Clone(mandos), func(m mandoDeCapa) bool { return slices.Contains(deEsfera, m.P) })
	}
	return mandos
}

const separarPorBilateral = 2

// deEsfera son los de hacia dónde mira una vista de 360°.
var deEsfera = []string{"giro", "cabeceo", "alabeo", "campo"}

// conParams es el paso con esos parámetros cambiados.
func conParams(p api.PasoReceta, params map[string]float64) api.PasoReceta {
	p = p.Clonar()
	if p.Params == nil {
		p.Params = map[string]float64{}
	}
	maps.Copy(p.Params, params)
	return p
}

// escribir es un valor como se lee en ese idioma (`escribir` de Campos.tsx).
func escribir(l i18n.Locale, x float64, formato string) string {
	switch formato {
	case "porciento":
		// Un radio del 0,2 % y uno del 0,3 % se notan distintos; un 40 y un 40,1 no.
		decimales := 0
		if x != 0 && math.Abs(x) < 0.0995 {
			decimales = 1
		}
		return i18n.FormatFixed(l, 100*x, decimales) + " %"
	case "entero":
		return i18n.FormatFixed(l, x, 0)
	case "grados":
		decimales := 0
		if x != math.Trunc(x) {
			decimales = 1
		}
		return i18n.FormatFixed(l, x, decimales) + "°"
	}
	return i18n.FormatFixed(l, x, 2)
}
