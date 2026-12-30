// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/json"
	"image"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que se tiene a la vista encima de las fotos
//
// Las guías y la cuadrícula van con la foto; qué se ve de ellas, en qué se mide y a qué se pega lo que
// se mueve es de cada persona en este dispositivo. Es el mismo JSON que guarda la web (`lib/ayudas.ts`),
// con los casos de `testdata/personal.json`.

const claveAyudas = "sytue-fotos-ayudas"

// Lo que se enseña o no, con los nombres con los que se guarda.
const (
	verReglas     = "reglas"
	verGuias      = "guias"
	verColumnas   = "columnas"
	verMargenes   = "margenes"
	verCuadricula = "cuadricula"
	verPixeles    = "pixeles"
)

const (
	unidadPixel = "px"
	unidadPorc  = "%"

	maxImanes         = 12
	letrasDeIman      = 80
	alcanceMinimo     = 1
	alcanceMaximo     = 50
	candidatasMinimas = 1
	candidatasMaximas = 20
)

// ayudasDelCatalogo es lo que se puede elegir: `catalogo-ayudas.ts`.
type ayudasDelCatalogo struct {
	Vista          []conRotulo
	Ver            map[string]bool
	Tintas, Velos  map[string]float64
	Clases, Planos []string
	Hechas         []rejillaHecha
	Iman           ayudas.Iman
	// Opciones son a qué se pega lo que se mueve; Pixel, cómo, y OpcionesCandidatas, de cuáles.
	Opciones, Pixel, OpcionesCandidatas []opcionDeIman
	Candidatas                          []conRotulo
	Imanes                              []imanHecho
	Medidas                             []string
}

// rejillaHecha es una cuadrícula de las que ya vienen: hacia dónde van sus ejes, y cuánto mide cada uno
// en veces el primero.
type rejillaHecha struct {
	Rotulo string
	Params map[string]float64
	Veces  []float64
}

// opcionDeIman es una de las suyas; las que dicen Con solo cuentan con esa puesta.
type opcionDeIman struct{ ID, Rotulo, Con string }

// imanHecho es una configuración de las que ya vienen: solo dice a qué se pega.
type imanHecho struct {
	Rotulo string
	Iman   map[string]any
}

// imanPropio es una de las que se guarda cada persona.
type imanPropio struct {
	Nombre string      `json:"nombre"`
	Iman   ayudas.Iman `json:"iman"`
}

// vistaDeAyudas es lo guardado.
type vistaDeAyudas struct {
	Ver     map[string]bool `json:"ver"`
	Unidad  string          `json:"unidad"`
	Iman    ayudas.Iman     `json:"iman"`
	Propios []imanPropio    `json:"propios"`
	tarjetasDeAbajo
	// Modelo es cómo se dice el color de debajo del puntero ([visores.Valores]).
	Modelo int `json:"modelo"`
	// Momentos es que cada uno del historial lleve su miniatura y su hora.
	Momentos bool `json:"momentos"`
}

// tarjetasDeAbajo es que el navegador y la información estén abiertos.
type tarjetasDeAbajo struct {
	Navegador   bool `json:"navegador"`
	Informacion bool `json:"informacion"`
}

// anchoDeLasDos es lo que tiene que medir la mesa para que quepan a la vez.
const anchoDeLasDos = 520

// queCaben son las que se ven: si no caben las dos, la información.
func (y tarjetasDeAbajo) queCaben(mesa float32) tarjetasDeAbajo {
	return tarjetasDeAbajo{y.Navegador && (mesa >= anchoDeLasDos || !y.Informacion), y.Informacion}
}

// conNavegador y conInformacion es lo que queda al abrir o cerrar una. Donde no caben las dos, solo ella.
func (y tarjetasDeAbajo) conNavegador(mesa float32) tarjetasDeAbajo {
	return tarjetasDeAbajo{!y.queCaben(mesa).Navegador, mesa >= anchoDeLasDos && y.Informacion}
}

func (y tarjetasDeAbajo) conInformacion(mesa float32) tarjetasDeAbajo {
	return tarjetasDeAbajo{mesa >= anchoDeLasDos && y.Navegador, !y.Informacion}
}

// ---- El imán, por los nombres de sus opciones ----

func enMapa(m ayudas.Iman) map[string]any {
	sale := map[string]any{}
	b, _ := json.Marshal(m) // interruptores, números y un texto: no falla
	_ = json.Unmarshal(b, &sale)
	return sale
}

// conIman es ese con las opciones que se digan en su sitio.
func conIman(m ayudas.Iman, nuevas map[string]any) ayudas.Iman {
	todas := enMapa(m)
	maps.Copy(todas, nuevas)
	b, _ := json.Marshal(todas)
	_ = json.Unmarshal(b, &m)
	return m
}

// esElPuesto dice si lo que dice esa configuración es lo que hay.
func esElPuesto(m ayudas.Iman, nuevas map[string]any) bool {
	puesto := enMapa(m)
	for k, v := range nuevas {
		if puesto[k] != v {
			return false
		}
	}
	return true
}

func leerIman(guardado any) ayudas.Iman {
	siempre := catalogo().Ayudas.Iman
	v, _ := guardado.(map[string]any)
	leido := map[string]any{}
	for k, si := range enMapa(siempre) {
		switch si.(type) {
		case bool:
			if x, vale := v[k].(bool); vale {
				leido[k] = x
			}
		case string:
			if x, vale := v[k].(string); vale && slices.ContainsFunc(catalogo().Ayudas.Candidatas, func(c conRotulo) bool { return c.ID == x }) {
				leido[k] = x
			}
		case float64:
			if x, vale := v[k].(float64); vale {
				entre := [2]float64{alcanceMinimo, alcanceMaximo}
				if k == "cuantas" {
					entre = [2]float64{candidatasMinimas, candidatasMaximas}
				}
				leido[k] = acotado(float64(redondeo(x)), entre[0], entre[1])
			}
		}
	}
	return conIman(siempre, leido)
}

// leerAyudas sanea lo guardado: lo que falta o no vale es lo de siempre.
func leerAyudas(guardado string) vistaDeAyudas {
	var v struct{ Ver, Unidad, Iman, Propios, Navegador, Informacion, Modelo, Momentos any }
	_ = json.Unmarshal([]byte(guardado), &v)
	sale := vistaDeAyudas{Ver: maps.Clone(catalogo().Ayudas.Ver), Unidad: unidadPixel, Iman: leerIman(v.Iman), Propios: []imanPropio{}}
	sale.Navegador, _ = v.Navegador.(bool)
	sale.Informacion, _ = v.Informacion.(bool)
	sale.Momentos, _ = v.Momentos.(bool)
	if m, _ := v.Modelo.(float64); m > 0 && m < float64(len(catalogo().Visores.Modelos)) && m == math.Trunc(m) {
		sale.Modelo = int(m)
	}
	ver, _ := v.Ver.(map[string]any)
	for k := range sale.Ver {
		if x, vale := ver[k].(bool); vale {
			sale.Ver[k] = x
		}
	}
	if u, _ := v.Unidad.(string); u == encuadrar.UnidadReal || slices.Contains(encuadrar.Unidades, u) {
		sale.Unidad = u
	}
	propios, _ := v.Propios.([]any)
	for _, x := range propios {
		suyo, _ := x.(map[string]any)
		nombre, _ := suyo["nombre"].(string)
		if nombre = strings.TrimSpace(nombre); nombre != "" && len(sale.Propios) < maxImanes {
			sale.Propios = append(sale.Propios, imanPropio{nombre, leerIman(suyo["iman"])})
		}
	}
	return sale
}

// ---- Una cuadrícula ya hecha ----

var deLosEjes = regexp.MustCompile(`^(?:angulo\d|elevacion|orientacion|alabeo|rejilla|plano|cada[23]|partes[23])$`)

// conRejillaHecha son esas ayudas con los ejes de una de ellas: la separación, las divisiones, el sitio y
// los colores son los de antes.
func conRejillaHecha(a model.Ayudas, x rejillaHecha, cada float64) model.Ayudas {
	nueva := *a.Clonar()
	maps.DeleteFunc(nueva.Params, func(k string, _ float64) bool { return deLosEjes.MatchString(k) })
	if nueva.Params == nil {
		nueva.Params = map[string]float64{}
	}
	nueva.Params["cada1"] = cada
	for i, k := range x.Veces {
		if k != 1 {
			nueva.Params["cada"+strconv.Itoa(i+1)] = cada * k
		}
	}
	maps.Copy(nueva.Params, x.Params)
	return nueva
}

// ---- Decir lo que mide algo ----

// enQueMide es en qué se mide una foto: la unidad que se ha elegido, y lo que ella dice de sí misma.
type enQueMide struct {
	unidad string
	q      map[string]float64
	hoja   image.Point
	ppp    float64
}

// unidadEn son los píxeles que hay en una unidad de la regla de ese eje.
func (m enQueMide) unidadEn(eje int) float64 {
	return encuadrar.DeRegla(m.unidad, m.q, m.hoja, eje, m.ppp)
}

func (m enQueMide) enHoja() ayudas.Hoja {
	return ayudas.Hoja{W: float64(m.hoja.X), H: float64(m.hoja.Y)}
}

// compas es cada cuántas de las suyas va una marca en la regla de ese eje; `escala`, los puntos de la
// pantalla que ocupa un píxel.
func (m enQueMide) compas(eje int, escala float64) ayudas.Compas {
	return ayudas.CompasDe(m.unidadEn(eje), escala, m.unidad == unidadPixel)
}

// minimoEntreLineas es lo menos que hay entre dos de la cuadrícula, en puntos de la pantalla.
const minimoEntreLineas = 4

// familias son las líneas de la cuadrícula a esa escala.
func (m enQueMide) familias(escala float64) []ayudas.Familia {
	var enPixeles [2]ayudas.Compas
	for eje := range enPixeles {
		enPixeles[eje] = m.compas(eje, escala)
		enPixeles[eje].Cada *= m.unidadEn(eje)
	}
	suyas := ayudas.Familias(m.q, m.enHoja(), enPixeles)
	for i, f := range suyas {
		suyas[i] = f.Fina(minimoEntreLineas / escala)
	}
	return suyas
}

// rotulo es cómo se llama; sin decir lo que mide de verdad, la real son píxeles.
func (m enQueMide) rotulo() string {
	if m.unidad != encuadrar.UnidadReal {
		return m.unidad
	}
	if m.q["metros"] <= 0 {
		return unidadPixel
	}
	cual := model.MedidaDeOficio
	if v, hay := m.q["medida"]; hay {
		cual = int(v)
	}
	return catalogo().Ayudas.Medidas[cual]
}

// enDiagonal es el eje de un largo que no va por ninguno.
const enDiagonal = -1

func (m enQueMide) escrito(l i18n.Locale, v float64, unidad string) string {
	decimales := 2
	switch unidad {
	case unidadPixel:
		decimales = 1
	case "in", "mi":
		decimales = 3
	}
	k := math.Pow(10, float64(decimales))
	return i18n.FormatNumber(l, math.Round(v*k)/k) + " " + unidad
}

// largo dice uno; el que va en diagonal no tiene por ciento, y se dice en píxeles.
func (m enQueMide) largo(l i18n.Locale, px float64, eje int) string {
	if eje == enDiagonal && m.unidad == unidadPorc {
		return m.escrito(l, px, unidadPixel)
	}
	return m.escrito(l, px/m.unidadEn(max(eje, 0)), m.rotulo())
}

func (m enQueMide) area(l i18n.Locale, px float64) string {
	if m.unidad == unidadPorc {
		return m.escrito(l, px, unidadPixel) + "²"
	}
	u := m.unidadEn(0)
	return m.escrito(l, px/(u*u), m.rotulo()) + "²"
}

func decirGrados(l i18n.Locale, g float64) string {
	return i18n.FormatNumber(l, math.Round(g*10)/10) + "°"
}
