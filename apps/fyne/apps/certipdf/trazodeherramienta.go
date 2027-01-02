// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// Con qué dibuja cada herramienta de comentar: el `trazoDeHerramienta.ts` de la web. Cada una lleva
// lo suyo y se recuerda de un documento a otro: quien resalta en amarillo y tacha en rojo no lo
// elige cada vez.

// estiloDeTrazo lleva los colores en `#rrggbb`, sin relleno si va vacío, y la opacidad en tanto por
// ciento.
type estiloDeTrazo struct {
	color, relleno   string
	grosor, opacidad int
	linea            string
	// Lo que se toma de un comentario ya puesto («Usar para los próximos»); a cero, como siempre.
	puntas     *[2]string
	borde      *float64
	tamano     float64
	alineacion int
}

// cambioDeTrazo es lo que se ha cambiado de uno.
type cambioDeTrazo struct {
	Color      *string    `json:"color,omitempty"`
	Relleno    *string    `json:"relleno,omitempty"`
	Grosor     *int       `json:"grosor,omitempty"`
	Opacidad   *int       `json:"opacidad,omitempty"`
	Linea      *string    `json:"estilo,omitempty"`
	Puntas     *[2]string `json:"puntas,omitempty"`
	Borde      *float64   `json:"borde,omitempty"`
	Tamano     *float64   `json:"tamano,omitempty"`
	Alineacion *int       `json:"alineacion,omitempty"`
}

// Cómo es una línea.
const (
	seguida    = "seguida"
	conGuiones = "guiones"
	conPuntos  = "puntos"
	enNube     = "nube"

	sinPunta = "None"
)

// opcion es una de las que se ofrecen, y la clave de su nombre.
type opcion struct{ valor, clave string }

// estilosDeLinea son los que se ofrecen, y puntasDeLinea, en qué puede empezar y acabar una, con los nombres de la
// norma (ISO 32000-2, tabla 179).
var (
	estilosDeLinea = []opcion{
		{seguida, "border.style.solid"},
		{conGuiones, "border.style.dashed"},
		{conPuntos, "border.style.dotted"},
		{enNube, "pdf.tool.cloud"},
	}
	puntasDeLinea = []opcion{
		{sinPunta, "sheet.paste.op.none"},
		{"OpenArrow", "pdf.ending.OpenArrow"},
		{"ClosedArrow", "pdf.ending.ClosedArrow"},
		{"ROpenArrow", "pdf.ending.ROpenArrow"},
		{"RClosedArrow", "pdf.ending.RClosedArrow"},
		{"Circle", "pdf.mark.circle"},
		{"Square", "pdf.ending.Square"},
		{"Diamond", "slides.shape.diamond"},
		{"Butt", "pdf.ending.Butt"},
		{"Slash", "pdf.ending.Slash"},
	}
)

// cualDe es la que se llama así; -1, ninguna.
func cualDe(opciones []opcion, valor string) int {
	return slices.IndexFunc(opciones, func(o opcion) bool { return o.valor == valor })
}

// trazos es lo cambiado de cada herramienta. Lo elegido con la mano puesta es para la próxima que se
// coja.
type trazos map[string]cambioDeTrazo

const (
	// claveTrazos y claveSeguir es dónde se recuerdan, y si la herramienta sigue puesta tras
	// comentar o se vuelve a la mano.
	claveTrazos = "pdfTrazos"
	claveSeguir = "pdfSeguir"
	sinSeguir   = "no"
	conLaMano   = "mano"
)

// clave: las marcas de rellenar van juntas, que el mismo impreso lleva unas y otras. Con la de ampliar
// no se dibuja: lo que se elija es para la siguiente, como con la mano.
func (h Herramienta) clave() string {
	switch {
	case h == Mano || h == Ampliar || h == Calibrar:
		return conLaMano
	case esMarca(h):
		return "marca"
	}
	suya, _ := buscarHerramienta(h)
	return suya.clave
}

func (ts trazos) de(h Herramienta) estiloDeTrazo {
	e := estiloDeTrazo{color: ColoresAnotacion[0].Hex, grosor: GrosorPorDefecto, opacidad: 100, linea: seguida}
	if esMarca(h) {
		e.color = ColoresAnotacion[len(ColoresAnotacion)-1].Hex // tinta: se rellena como con bolígrafo
	}
	if h == Resaltar || h == ResaltarZona {
		e.opacidad = 40 // deja leer lo de debajo
	}
	c := ts[h.clave()]
	poner(&e.color, c.Color)
	poner(&e.relleno, c.Relleno)
	poner(&e.grosor, c.Grosor)
	poner(&e.opacidad, c.Opacidad)
	poner(&e.linea, c.Linea)
	poner(&e.tamano, c.Tamano)
	poner(&e.alineacion, c.Alineacion)
	e.puntas, e.borde = c.Puntas, c.Borde
	return e
}

func poner[T any](donde, v *T) {
	if v != nil {
		*donde = *v
	}
}

func (ts trazos) cambiar(h Herramienta, c cambioDeTrazo) {
	suyo := ts[h.clave()]
	// Una que iba sin borde vuelve a tenerlo al darle grosor, y al quitarle el relleno: no se vería.
	if b := suyo.Borde; b != nil && *b == 0 && (c.Grosor != nil || c.Relleno != nil && *c.Relleno == "") {
		suyo.Borde = nil
	}
	ts[h.clave()] = cambioDeTrazo{
		Color: cmp.Or(c.Color, suyo.Color), Relleno: cmp.Or(c.Relleno, suyo.Relleno),
		Grosor: cmp.Or(c.Grosor, suyo.Grosor), Opacidad: cmp.Or(c.Opacidad, suyo.Opacidad),
		Linea: cmp.Or(c.Linea, suyo.Linea), Puntas: cmp.Or(c.Puntas, suyo.Puntas),
		Borde: cmp.Or(c.Borde, suyo.Borde), Tamano: cmp.Or(c.Tamano, suyo.Tamano),
		Alineacion: cmp.Or(c.Alineacion, suyo.Alineacion),
	}
}

// coger: la que se coge se queda con lo que se eligió con la mano.
func (ts trazos) coger(h Herramienta) (cambia bool) {
	c, hay := ts[conLaMano]
	if !hay || h.clave() == conLaMano {
		return false
	}
	ts.cambiar(h, c)
	delete(ts, conLaMano)
	return true
}

// leerTrazos lee lo guardado; de cada uno solo vale lo que tiene sentido.
func leerTrazos(guardado string) trazos {
	ts := trazos{}
	if json.Unmarshal([]byte(guardado), &ts) != nil || ts == nil {
		return trazos{}
	}
	color := func(s string) bool { return colorEscrito(s) == s }
	for h, c := range ts {
		siVale(&c.Color, color)
		siVale(&c.Relleno, color)
		siVale(&c.Grosor, entre(GrosorMin, GrosorMax))
		siVale(&c.Opacidad, entre(1, 100))
		siVale(&c.Linea, func(s string) bool { return cualDe(estilosDeLinea, s) >= 0 })
		siVale(&c.Puntas, func(ps [2]string) bool { return cualDe(puntasDeLinea, ps[0]) >= 0 && cualDe(puntasDeLinea, ps[1]) >= 0 })
		siVale(&c.Borde, entre[float64](0, maxGrosorDeLinea))
		siVale(&c.Tamano, entre[float64](1, maxTamanoDeTexto))
		siVale(&c.Alineacion, entre(0, 2))
		ts[h] = c
	}
	return ts
}

// siVale quita lo que no.
func siVale[T any](v **T, vale func(T) bool) {
	if *v != nil && !vale(**v) {
		*v = nil
	}
}

func entre[T int | float64](desde, hasta T) func(T) bool {
	return func(v T) bool { return v >= desde && v <= hasta }
}

// Los topes del motor.
const (
	maxGrosorDeLinea = 100
	maxTamanoDeTexto = 2000
)

// Las que se rellenan, las que se rizan y las que llevan una línea.
var (
	seRizan    = []Herramienta{Rectangulo, Elipse, Poligono}
	seRellenan = append(slices.Clone(seRizan), Nube, TextoLibre, Llamada)
	conLinea   = append(slices.Clone(seRizan), Nube, Linea, Flecha, Polilinea, Medida, Perimetro, Area, Angulo, Diametro, Radio, RadioDeArco, AreaDeCirculo, Volumen, Lapiz)
)

// guionesDe es lo que miden sus trazos y sus huecos, según lo gruesa que es.
func guionesDe(linea string, grosor float64) []float64 {
	switch linea {
	case conGuiones:
		return []float64{4 * grosor, 2 * grosor}
	case conPuntos:
		return []float64{grosor, 2 * grosor}
	}
	return []float64{}
}

// conEstilo pone a lo que se va a dibujar con esa herramienta lo suyo.
func (e estiloDeTrazo) conEstilo(h Herramienta, a AnotacionNueva) AnotacionNueva {
	a.Opacidad = float64(e.opacidad) / 100
	if e.relleno != "" && a.ColorInterior == nil && slices.Contains(seRellenan, h) {
		rgb := ColorARGB(e.relleno)
		a.ColorInterior = &rgb
	}
	if g := guionesDe(e.linea, a.Grosor); len(g) > 0 && slices.Contains(conLinea, h) {
		a.Guiones = g
	}
	if e.linea == enNube && slices.Contains(seRizan, h) {
		a.Nube = 1
	}
	a.Puntas, a.Borde = cmp.Or(e.puntas, a.Puntas), cmp.Or(e.borde, a.Borde)
	a.Tamano, a.Alineacion = cmp.Or(e.tamano, a.Tamano), cmp.Or(e.alineacion, a.Alineacion)
	return a
}

// trazo es con lo que dibuja la herramienta puesta.
func (b *Barra) trazo() estiloDeTrazo { return b.trazos.de(b.Herramienta) }

func (b *Barra) ponerTrazo(c cambioDeTrazo) { b.cambiarTrazo(b.Herramienta, c) }

func (b *Barra) cambiarTrazo(h Herramienta, c cambioDeTrazo) {
	b.trazos.cambiar(h, c)
	b.guardarTrazos()
	b.cambio()
}

// coger pone esa herramienta.
func (b *Barra) coger(h Herramienta) {
	if b.trazos.coger(h) {
		b.guardarTrazos()
	}
	b.Herramienta = h
	b.cambio()
}

func (b *Barra) guardarTrazos() {
	if b.pant == nil {
		return
	}
	ts := maps.Clone(b.trazos)
	delete(ts, conLaMano)
	b.pant.guardarJSON(claveTrazos, ts, len(ts) == 0)
}

// botonDeSeguir es la chincheta: la herramienta sigue puesta tras comentar.
func (b *Barra) botonDeSeguir() fyne.CanvasObject {
	bot := botonSimple(iconos.Chincheta, b.t("pdf.tool.keep"), func() {
		b.suelta = !b.suelta
		b.pant.guardar(claveSeguir, map[bool]string{true: sinSeguir}[b.suelta])
		b.cambio()
	})
	bot.FondoPulsado, bot.Pulsado = "selected", !b.suelta
	return b.conPista(bot)
}

// comentar pone lo dibujado con la herramienta puesta, y con lo suyo.
func (p *Pantalla) comentar(anots []AnotacionNueva) {
	h, e := p.barra.Herramienta, p.barra.trazo()
	for i := range anots {
		anots[i] = e.conEstilo(h, anots[i])
	}
	p.anotar(anots, func(puesto bool) {
		// Con el lápiz se escribe: cada raya es un comentario, y no se suelta a la primera.
		if puesto && p.barra.suelta && p.barra.Herramienta == h && h != Lapiz {
			p.barra.coger(Mano)
		}
	})
}
