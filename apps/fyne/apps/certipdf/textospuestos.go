// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
Los textos del documento, en su página, con la herramienta «Editar texto»: se eligen, se mueven,
se les cambia el ancho y la letra y se quitan. Escribir en ellos, o añadir otro, es cosa de
textoescribir.go.
*/

// letra es cómo va un texto, o una parte de él.
type letra struct {
	// Tamano es 0 y Color, vacío, si no va todo igual.
	Tamano    float64 `json:"tamano"`
	Color     string  `json:"color"`
	Negrita   bool    `json:"negrita"`
	Cursiva   bool    `json:"cursiva"`
	Remate    bool    `json:"remate"`
	AnchoFijo bool    `json:"ancho_fijo"`
	Subrayado bool    `json:"subrayado"`
	Tachado   bool    `json:"tachado"`
	// Subida son los puntos que sube sobre el renglón, o baja: la de un superíndice o un subíndice.
	Subida float64 `json:"subida"`
	// EntreLetras son los puntos de más que hay detrás de cada letra, y AnchoLetra, lo ancha que va,
	// en tanto por ciento; con cero, como es. Si no va todo igual, sinComun.
	EntreLetras float64 `json:"entre_letras"`
	AnchoLetra  float64 `json:"ancho_letra"`
}

// TextoPuesto es un bloque de texto de una página (`TextoDePagina` del motor).
type TextoPuesto struct {
	letra
	ID     string `json:"id"`
	Pagina int    `json:"pagina"`
	// Texto lleva un salto de línea entre párrafos.
	Texto string `json:"texto"`
	// Rect es su caja en la página; Ancho y Alto, los del bloque derecho, con el mismo centro, y
	// Giro, cuánto se gira, en grados como el reloj según se ve la hoja.
	Rect         Rect    `json:"rect"`
	Ancho        float64 `json:"ancho"`
	Alto         float64 `json:"alto"`
	Giro         float64 `json:"giro"`
	Interlineado float64 `json:"interlineado"`
	// Los puntos de más que hay entre dos párrafos, y en cada espacio.
	EntreParrafos float64 `json:"entre_parrafos"`
	EntrePalabras float64 `json:"entre_palabras"`
	Alinear       string  `json:"alinear"`
	// Lista es su viñeta, o el primero de sus números, si todos sus párrafos llevan uno.
	Lista string `json:"lista"`
	// SoloMover es por qué no se puede escribir en él: «letras» o «escritura».
	SoloMover string `json:"solo_mover"`
	// Los enlazados son un solo texto, que sigue de uno en otro: Cadena es el ID del primero,
	// PaginaCadena su página si empieza en otra y Lugar cuál es este, desde 1.
	Cadena       string `json:"cadena"`
	PaginaCadena *int   `json:"pagina_cadena,omitempty"`
	Lugar        int    `json:"lugar"`
	// Tramos es cómo va cada parte, si no va todo igual.
	Tramos []struct {
		letra
		Hasta int `json:"hasta"`
	} `json:"tramos"`
}

func (t TextoPuesto) enPagina() int { return t.Pagina }
func (t TextoPuesto) suID() string  { return t.ID }

// origenCadena es la página (0-based) del primer bloque de su cadena.
func (t TextoPuesto) origenCadena() int {
	if t.PaginaCadena != nil {
		return *t.PaginaCadena
	}
	return t.Pagina
}

// esquinas son las suyas en el SVG, desde donde empieza a leerse y a lo largo del renglón.
func (t TextoPuesto) esquinas(pag Pagina) [][2]float64 {
	c := RectEnSVG(pag, t.Rect)
	x, y := c.X+c.Ancho/2, c.Y+c.Alto/2
	sen, cos := math.Sincos(t.Giro * math.Pi / 180)
	out := make([][2]float64, 4)
	for i, q := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		a, b := q[0]*t.Ancho/2, q[1]*t.Alto/2
		out[i] = [2]float64{x + a*cos - b*sen, y + a*sen + b*cos}
	}
	return out
}

// enEjes son las coordenadas del punto respecto al centro del bloque, alineadas con su renglón.
func (t TextoPuesto) enEjes(pag Pagina, q [2]float64) (a, b float64) {
	c := RectEnSVG(pag, t.Rect)
	x, y := q[0]-c.X-c.Ancho/2, q[1]-c.Y-c.Alto/2
	sen, cos := math.Sincos(t.Giro * math.Pi / 180)
	return x*cos + y*sen, y*cos - x*sen
}

// contiene dice si ese punto del SVG cae dentro.
func (t TextoPuesto) contiene(pag Pagina, q [2]float64) bool {
	a, b := t.enEjes(pag, q)
	return math.Abs(a) <= t.Ancho/2 && math.Abs(b) <= t.Alto/2
}

// letraDe es cómo va lo que hay entre esas dos runas: la negrita, la cursiva y las rayas, si lo va todo.
func (t TextoPuesto) letraDe(desde, hasta int) letra {
	out, ini, alguno := t.letra, 0, false
	for _, x := range t.Tramos {
		if x.Hasta > desde && ini < max(hasta, desde+1) {
			if !alguno {
				out, alguno = x.letra, true
			}
			out = out.comun(x.letra)
		}
		ini = x.Hasta
	}
	return out
}

// comun es lo que tienen igual las dos.
func (l letra) comun(o letra) letra {
	if math.Abs(l.Tamano-o.Tamano) > 0.05 {
		l.Tamano = 0
	}
	if l.Color != o.Color {
		l.Color = ""
	}
	l.Negrita, l.Cursiva = l.Negrita && o.Negrita, l.Cursiva && o.Cursiva
	l.Subrayado, l.Tachado = l.Subrayado && o.Subrayado, l.Tachado && o.Tachado
	if l.Subida*o.Subida <= 0 { // no van las dos arriba, ni las dos abajo
		l.Subida = 0
	}
	if l.EntreLetras != o.EntreLetras {
		l.EntreLetras = sinComun
	}
	if l.anchura() != o.anchura() {
		l.AnchoLetra = sinComun
	}
	return l
}

// interlineadoNuevo es el de un texto que se añade, en em, como el del motor.
const interlineadoNuevo = 1.2

// con le cambia la letra o la alineación.
func (t *TextoPuesto) con(cambio map[string]any) {
	if v, ok := cambio["tamano"].(float64); ok {
		if t.Tamano == 0 {
			t.Tamano, t.Interlineado = v, interlineadoNuevo*v
		}
		crece := v / t.Tamano
		t.Tamano, t.Interlineado = v, t.Interlineado*crece
		t.EntreParrafos, t.EntrePalabras, t.EntreLetras = t.EntreParrafos*crece, t.EntrePalabras*crece, t.EntreLetras*crece
	}
	if v, ok := cambio["color"].(string); ok {
		t.Color = v
	}
	for campo, suyo := range map[string]*bool{
		"negrita": &t.Negrita, "cursiva": &t.Cursiva, "subrayado": &t.Subrayado, "tachado": &t.Tachado,
	} {
		if v, ok := cambio[campo].(bool); ok {
			*suyo = v
		}
	}
	if v, ok := cambio["fuente"].(string); ok {
		t.Remate = v == "remate"
	}
	if v, ok := cambio["alinear"].(string); ok {
		t.Alinear = v
	}
}

// ultimaLetra es con la que empieza un texto nuevo: la última que se puso.
func (p *Pantalla) ultimaLetra() *TextoPuesto {
	if p.ultima.Tamano == 0 {
		p.ultima.con(map[string]any{"tamano": 12.0, "color": "#000000", "alinear": "izquierda"})
	}
	return &p.ultima
}

// seguirConLosTextos vuelve a elegir lo que se acaba de cambiar, y sigue con lo que se estuviera
// escribiendo.
func (p *Pantalla) seguirConLosTextos() {
	e, x, leida := p.bloques.reencontrar()
	if !leida {
		return
	}
	if x.trasLeer != nil && x.trasLeer(e) {
		return
	}
	if x.antes != nil {
		e.ids = x.antes.nuevos(p.bloques.de[x.pagina])
	}
	if len(e.ids) == 0 && len(x.puestos) == 1 {
		// Al cambiarlo se ha juntado con otro, o se ha partido.
		if k := p.textoDonde(x.pagina, x.donde); k >= 0 {
			e.ids = []string{p.bloques.de[x.pagina][k].ID}
		}
	}
	if p.escribe != nil {
		p.escribe.alReleer(e)
	}
	if p.barra.Herramienta != EditarTexto { // se ha guardado al cambiar a otra
		e = elegidos{}
	}
	if p.escribe == nil {
		p.elegirTextos(e)
	}
	p.marcoEnfocado = p.marcoEnfocado && len(e.ids) > 0
}

// empiezaEn es un punto de su primera letra, en el PDF.
func (t TextoPuesto) empiezaEn(p *Pantalla) [2]float64 {
	pag, _ := p.paginaDe(t.Pagina + 1)
	q := t.esquinas(pag)
	sen, cos := math.Sincos(t.Giro * math.Pi / 180)
	a, b := 0.2*t.Tamano, 0.5*t.Tamano
	x, y := APDF(pag, q[0][0]+a*cos-b*sen, q[0][1]+a*sen+b*cos)
	return [2]float64{x, y}
}

// textoDonde es el puesto del que hay en ese punto del PDF; -1, ninguno.
func (p *Pantalla) textoDonde(pagina int, en [2]float64) int {
	pag, ok := p.paginaDe(pagina + 1)
	if !ok {
		return -1
	}
	x, y := ASVG(pag, en[0], en[1])
	return p.textoEn(pag, [2]float64{x, y})
}

// textoEn es el puesto del que hay en ese punto del SVG, el más pequeño si hay varios; -1,
// ninguno.
func (p *Pantalla) textoEn(pag Pagina, q [2]float64) int {
	mejor, area := -1, math.Inf(1)
	for i, t := range p.bloques.de[pag.Numero-1] {
		if a := t.Ancho * t.Alto; a <= area && t.contiene(pag, q) {
			mejor, area = i, a
		}
	}
	return mejor
}

// Talla mínima en píxeles de pantalla para elegir un renglón fino con poco zoom (`TextosEnPagina.tsx`).
const (
	minToqueTextoPx     = 24.0
	minToqueTextoDedoPx = 44.0
)

// holguraDeTexto es el margen en puntos de la hoja para que un renglón fino se elija al tocar cerca.
func holguraDeTexto(ancho, alto, zoom, minimoPx float64) (hx, hy float64) {
	z := max(zoom, 0.05)
	return max(0, (minimoPx-ancho*z)/2) / z, max(0, (minimoPx-alto*z)/2) / z
}

// textoEnConHolgura es como textoEn, pero si el toque cae a unos píxeles de un renglón fino con
// poco zoom elige el más cercano en lugar de abrir un bloque nuevo (`textoCercano` de la web).
func (p *Pantalla) textoEnConHolgura(pag Pagina, q [2]float64, zoom float64, tactil bool) int {
	minimoPx := minToqueTextoPx
	if tactil {
		minimoPx = minToqueTextoDedoPx
	}
	exacto, areaExacta := -1, math.Inf(1)
	cercano, distCercana, areaCercana := -1, math.Inf(1), math.Inf(1)
	for i, t := range p.bloques.de[pag.Numero-1] {
		a, b := t.enEjes(pag, q)
		area := t.Ancho * t.Alto
		if math.Abs(a) <= t.Ancho/2 && math.Abs(b) <= t.Alto/2 {
			if area <= areaExacta {
				exacto, areaExacta = i, area
			}
			continue
		}
		hx, hy := holguraDeTexto(t.Ancho, t.Alto, zoom, minimoPx)
		if hx == 0 && hy == 0 {
			continue
		}
		if math.Abs(a) <= t.Ancho/2+hx && math.Abs(b) <= t.Alto/2+hy {
			dx := max(0, math.Abs(a)-t.Ancho/2)
			dy := max(0, math.Abs(b)-t.Alto/2)
			dist := math.Hypot(dx, dy)
			if dist < distCercana-1e-6 || math.Abs(dist-distCercana) <= 1e-6 && area < areaCercana {
				cercano, distCercana, areaCercana = i, dist, area
			}
		}
	}
	if exacto >= 0 {
		return exacto
	}
	return cercano
}

// textosDeLaHoja son sus zonas. El ratón los coge la tapa, que está encima; con el tabulador se
// llega a ellas y con Intro se eligen.
func (p *Pantalla) textosDeLaHoja(h *Hoja) []fyne.CanvasObject {
	suyos := p.bloques.de[h.pagina.Numero-1]
	enVarias := p.bloques.elegidas.enVarias()
	marcados := p.bloques.elegidas.idsEn(h.pagina.Numero - 1)
	out := make([]fyne.CanvasObject, len(suyos))
	for i, t := range suyos {
		z := nuevoEnlaceHoja(Enlace{Pagina: t.Pagina, Rect: t.Rect}, p.nombreDeTexto(t), func() {
			p.pulsarTexto(h, t.ID, mayusculas())
		})
		z.editable, z.tenue, z.papel = true, !enVarias || !slices.Contains(marcados, t.ID), h.papel
		z.alFoco = func() { p.asomar(z) }
		out[i] = z
	}
	return out
}

// nombreDeTexto es como se anuncia: por como empieza y, si está enlazado, cuál es de cuántos.
func (p *Pantalla) nombreDeTexto(t TextoPuesto) string {
	const cabe = 80
	s := []rune(strings.Join(strings.Fields(t.Texto), " "))
	if len(s) > cabe {
		s = append(s[:cabe], '…')
	}
	nombre := p.tv("pdf.block.name", i18n.Vars{"text": string(s)})
	if t.Cadena == "" {
		return nombre
	}
	origen, total := t.origenCadena(), 0
	for _, lista := range p.bloques.de {
		for _, x := range lista {
			if x.Cadena == t.Cadena && x.origenCadena() == origen {
				total++
			}
		}
	}
	total = max(t.Lugar, total)
	return nombre + " (" + p.tv("pdf.block.linked", i18n.Vars{"n": t.Lugar, "total": total}) + ")"
}

// pasarPor resalta lo que hay bajo el puntero, que es lo que se elegiría.
func (p *Pantalla) pasarPor(h *Hoja, q [2]float64, dentro bool) {
	p.pasarPorObjetos(h, q, dentro)
	p.pasarPorTintas(h, q, dentro)
	k := -1
	if dentro && h.Herramienta() == EditarTexto && p.escribe == nil {
		k = p.textoEnConHolgura(h.pagina, q, h.zoom, ui.EsTactil())
	}
	for i, o := range h.bloques {
		z, _ := o.(*enlaceHoja)
		switch {
		case i == k && !z.Encima():
			z.MouseIn(nil)
		case i != k && z.Encima():
			z.MouseOut()
		}
	}
}

// pulsarTexto lo elige; con `sumar`, junto a los que hubiera (incluso de otra página), o lo quita.
func (p *Pantalla) pulsarTexto(h *Hoja, id string, sumar bool) {
	if p.escribe != nil {
		p.escribe.salir(nil)
		return
	}
	if p.Trabajando {
		return
	}
	e := elegidos{pagina: h.pagina.Numero - 1, ids: []string{id}}
	if sumar {
		e = p.bloques.elegidas.conEnPaginas(e.pagina, id)
	}
	p.elegirTextos(e)
	if h.marco != nil {
		h.marco.tomarFoco()
	}
}

func (p *Pantalla) elegirTextos(e elegidos) {
	if p.bloques.elegidas.son(e) {
		return
	}
	antesVarias := p.bloques.elegidas.enVarias()
	p.bloques.elegidas = e
	if antesVarias || e.enVarias() {
		p.ponerPuestos()
		return
	}
	p.ponerMarcos()
}

// gestoSobreTexto elige y mueve el texto que hay donde empieza el gesto, o abre dónde escribir
// otro si no hay ninguno. Si ya se está escribiendo, lo deja. Dice si había alguno.
func (p *Pantalla) gestoSobreTexto(h *Hoja, g Gesto, fin, sumar bool) bool {
	if p.escribe != nil {
		if fin {
			p.escribe.salir(nil)
		}
		return true
	}
	pagina, id := h.pagina.Numero-1, ""
	if k := p.textoEnConHolgura(h.pagina, g.Desde, h.zoom, ui.EsTactil()); k >= 0 {
		id = p.bloques.de[pagina][k].ID
	}
	switch {
	case p.Trabajando || id == "" && sumar:
	case id == "":
		p.elegirTextos(elegidos{})
		if fin {
			p.anadirTexto(h, g)
		}
	case sumar || g.Clics == 2:
		if fin {
			p.pulsarTexto(h, id, sumar)
		}
		if fin && !sumar {
			p.escribirElElegido(h, "")
			p.escribe.ponerCursorEn(h, g.Desde)
		}
	default:
		e := p.bloques.elegidas
		if !slices.Contains(e.idsEn(pagina), id) {
			p.elegirTextos(elegidos{pagina: pagina, ids: []string{id}})
		} else if e.enVarias() {
			return true
		}
		if h.marco != nil {
			h.marco.seguir(g, fin)
		}
	}
	return id != ""
}

// marcoDeTextos es el marco de los elegidos si son de esa hoja; nil si no, o si se escribe.
func (p *Pantalla) marcoDeTextos(h *Hoja) *marcoMovil {
	e := p.bloques.elegidas
	suyos, _ := p.bloques.ahora(e)
	pagina := h.pagina.Numero - 1
	if p.escribe != nil || e.pagina != pagina || len(suyos) == 0 {
		return nil
	}
	var enEsta []TextoPuesto
	for _, t := range suyos {
		if t.Pagina == pagina {
			enEsta = append(enEsta, t)
		}
	}
	if len(enEsta) == 0 {
		return nil
	}
	mismaPagina := !e.enVarias()
	c := cogible{
		rect: enEsta[0].Rect, nombre: p.nombreDeTexto(suyos[0]), teclas: p.t("pdf.block.keys"),
		quieto:  !mismaPagina,
		cambiar: func(cambio map[string]any, hecho func(bool)) { p.cambiarTextos(e, cambio, hecho) },
		borrar:  func() { p.cambiarTextos(e, map[string]any{"quitar": true}, nil) },
		soltar:  func() { p.elegirTextos(elegidos{}) },
		pulsar: func(g Gesto) {
			if p.textoEnConHolgura(h.pagina, g.Desde, h.zoom, ui.EsTactil()) >= 0 {
				p.gestoSobreTexto(h, g, true, mayusculas())
			}
		},
	}
	if mismaPagina {
		c.abrir = func() { p.escribirElElegido(h, "") }
		c.teclear = func(r rune) { p.escribirElElegido(h, string(r)) }
	}
	for _, t := range enEsta[1:] {
		c.rect = juntas(c.rect, t.Rect)
	}
	todos, nombre := p.resumenDeTextos(suyos)
	c.nombre = nombre
	if mismaPagina && len(suyos) == 1 {
		c.cerrada = true
		for _, q := range suyos[0].esquinas(h.pagina) {
			x, y := APDF(h.pagina, q[0], q[1])
			c.puntos = append(c.puntos, [2]float64{x, y})
		}
		if todos.SoloMover == "" {
			c.asas = porLados
		}
	}
	cambiar := func(cambio map[string]any) {
		if !p.Trabajando {
			p.cambiarTextos(e, cambio, nil)
		}
	}
	var acomodarFn func(string)
	if mismaPagina {
		acomodarFn = func(como string) {
			if !p.Trabajando {
				p.acomodarTextos(h.pagina, e, como)
			}
		}
	}
	mas := p.menuDeTextos(func() map[string]bool { return loQueCabe(suyos) }, func(que string) { cambiar(map[string]any{"hacer": que}) })
	return p.nuevoMarco(h, c, p.opcionesDeTexto(todos, suyos, cambiar, acomodarFn, mas))
}

func (p *Pantalla) resumenDeTextos(suyos []TextoPuesto) (TextoPuesto, string) {
	todos, solo := suyos[0], ""
	nombre := p.nombreDeTexto(suyos[0])
	for i, t := range suyos {
		todos.letra = todos.comun(t.letraDe(0, math.MaxInt))
		if t.Alinear != todos.Alinear {
			todos.Alinear = ""
		}
		if t.Lista != todos.Lista {
			todos.Lista = listasDistintas
		}
		if solo == "" {
			solo = t.SoloMover
		}
		if i > 0 {
			nombre += ", " + p.nombreDeTexto(t)
		}
	}
	todos.SoloMover = solo
	return todos, nombre
}

// alineaciones son las que hay, como en la cinta de Docus.
var alineaciones = []struct {
	valor, clave string
	icono        iconos.Ed
}{
	{"izquierda", "align.left", iconos.EdAlinearIzq},
	{"centro", "align.center", iconos.EdAlinearCentro},
	{"derecha", "align.right", iconos.EdAlinearDer},
	{"justificado", "align.justify", iconos.EdJustificar},
}

// opcionesDeTexto es lo que se les puede hacer, junto a ellos: a todo o, escribiendo, a lo que se
// tenga seleccionado. El primero es lo que tienen en común.
func (p *Pantalla) opcionesDeTexto(t TextoPuesto, suyos []TextoPuesto, cambiar func(map[string]any), acomodarFn func(string), mas *Accion) fyne.CanvasObject {
	boton := func(i iconos.Ed, clave string, activo bool, campo string, valor any) fyne.CanvasObject {
		b := editor.NuevoBotonCinta(i, p.t(clave), func() { cambiar(map[string]any{campo: valor}) })
		b.Activo = activo
		return b
	}
	tinta := colorDePapel(t.Color, color.NRGBA{A: 255})
	muestra := ui.NuevaMuestraColor(tinta, p.t("brand.ink"), func() {
		p.elegirColor(p.t("brand.ink"), hexDe(tinta), func(hex string) { cambiar(map[string]any{"color": hex}) })
	})
	muestra.Lado = ladoMuestraBarra
	fila := []fyne.CanvasObject{p.cuerpoDeTexto(t.Tamano, cambiar), nuevaDianaMuestra(muestra)}
	if t.SoloMover == "" {
		fila = append(fila,
			boton(iconos.EdNegrita, "format.bold", t.Negrita, "negrita", !t.Negrita),
			boton(iconos.EdCursiva, "format.italic", t.Cursiva, "cursiva", !t.Cursiva),
			boton(iconos.EdSubrayado, "format.underline", t.Subrayado, "subrayado", !t.Subrayado),
			boton(iconos.EdTachado, "format.strike", t.Tachado, "tachado", !t.Tachado))
		if p.escribe != nil {
			fila = append(fila, p.indicesDeTexto(t.letra, p.escribe.como.parte, cambiar)...)
		}
		fila = append(fila, p.fuenteDeTexto(t, cambiar))
		for _, a := range alineaciones {
			fila = append(fila, boton(a.icono, a.clave, t.Alinear == a.valor, "alinear", a.valor))
		}
		fila = append(fila, p.menuDeListas(t.Lista, func(lista string) { cambiar(map[string]any{"lista": lista}) }),
			p.botonDeEspaciado(suyos, t.letra, cambiar))
	} else {
		clave := "pdf.block.letters"
		if t.SoloMover == "escritura" {
			clave = "pdf.block.script"
		}
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		fila = append(fila, ui.NuevoParrafo(p.t(clave), tema.Texto2XS, ui.Normal, "text-muted", v).A(16*tema.Rem))
	}
	if acomodarFn != nil {
		fila = append(fila, altoTactil(p.menuDeAcomodo(acomodosSinIgualar, len(suyos), acomodarFn)))
	}
	fila = append(fila, altoTactil(mas))
	if p.escribe == nil {
		fila = p.conElegirVarios(fila)
	}
	quitar := enlaceBoton(p.t("pdf.edit.imageRemove"), "danger-text", func() { cambiar(map[string]any{"quitar": true}) })
	quitar.Alto = ui.SueloTactil(MedidaAccion(quitar).Height)
	fila = append(fila, quitar)
	return enCajaDeOpciones(p.enFlujo(tema.Espacio(1), fila))
}

// enFlujo pone la fila de opciones en varias líneas si no cabe en la ventana.
func (p *Pantalla) enFlujo(hueco float32, fila []fyne.CanvasObject) *fyne.Container {
	flujo := ui.Flujo{Hueco: hueco}
	if cabe := p.anchoVentana() - tema.Espacio(12); flujo.MinSize(fila).Width > cabe {
		flujo.Ancho = cabe
	}
	return container.New(flujo, fila...)
}

// cuerpoDeTexto es el campo de su tamaño: en blanco si no va todo igual.
func (p *Pantalla) cuerpoDeTexto(tamano float64, cambiar func(map[string]any)) fyne.CanvasObject {
	actual := ""
	if tamano > 0 {
		actual = strconv.FormatFloat(math.Round(tamano*10)/10, 'f', -1, 64)
	}
	return p.numeroDeLoElegido("font.size", actual, 1, 2000, func(n float64) { cambiar(map[string]any{"tamano": n}) })
}

// numeroDeLoElegido es un campo de la barra de lo elegido. Al acabar, el teclado vuelve a ello.
func (p *Pantalla) numeroDeLoElegido(clave, antes string, desde, hasta float64, cambiar func(float64)) fyne.CanvasObject {
	c := p.nuevaCasillaDeNumero(clave, desde, hasta, cambiar, func(fyne.KeyName) { p.volverALoElegido() })
	c.poner(antes)
	return c.campo
}

// casillaDeNumero se guarda al salir de ella o con Intro, y Escape la deja como estaba. Lo que se
// sale de sus límites no vale.
type casillaDeNumero struct {
	campo        *ui.Entrada
	desde, hasta float64
	cambiar      func(float64)
	// antes es lo que decía sin tocarla.
	antes string
}

func (p *Pantalla) nuevaCasillaDeNumero(clave string, desde, hasta float64, cambiar func(float64), tras func(fyne.KeyName)) *casillaDeNumero {
	py := tema.Espacio(1)
	py += (ui.SueloTactil(tema.TextoXS.Linea+2*py+2*tema.Borde) - tema.TextoXS.Linea - 2*py - 2*tema.Borde) / 2
	c := &casillaDeNumero{campo: nuevoCampoPanel("", py, tema.RadioMD, tema.Espacio(13)), desde: desde, hasta: hasta, cambiar: cambiar}
	c.campo.Rotulo = p.t(clave)
	c.campo.AlEnfocar = func(dentro bool) {
		if !dentro {
			c.guardar()
		}
	}
	c.campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		switch k.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			c.guardar()
		case fyne.KeyEscape:
			c.campo.PonerTexto(c.antes)
		default:
			return false
		}
		tras(k.Name)
		return true
	}
	return c
}

func (c *casillaDeNumero) guardar() {
	n := numeroEscrito(c.campo.Texto())
	if c.campo.Texto() == c.antes || !(n >= c.desde && n <= c.hasta) { // tampoco NaN
		c.campo.PonerTexto(c.antes)
		return
	}
	c.antes = c.campo.Texto()
	c.cambiar(n)
}

// poner dice lo que hay ahora; lo que se esté escribiendo se queda.
func (c *casillaDeNumero) poner(ahora string) {
	if c.campo.Texto() == c.antes {
		c.campo.PonerTexto(ahora)
	}
	c.antes = ahora
}

// volverALoElegido devuelve el teclado al texto que se escribe o al marco.
func (p *Pantalla) volverALoElegido() {
	if p.escribe != nil {
		p.escribe.tomarFoco()
		return
	}
	for _, h := range p.hojas {
		if h.marco != nil {
			h.marco.tomarFoco()
			return
		}
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
		c.Unfocus()
	}
}

// fuenteDeTexto elige entre la suya y las dos con las que se puede escribir cualquier cosa.
func (p *Pantalla) fuenteDeTexto(t TextoPuesto, cambiar func(map[string]any)) fyne.CanvasObject {
	claves, valores := []string{"pdf.block.font.sans", "pdf.block.font.serif"}, []string{"sans", "remate"}
	actual := 0
	switch {
	case t.ID != "":
		claves, valores = append([]string{"pdf.block.font.own"}, claves...), append([]string{""}, valores...)
	case t.Remate:
		actual = 1
	}
	textos := make([]string, len(claves))
	for i, c := range claves {
		textos[i] = p.t(c)
	}
	s := ui.NuevoSelector(textos, func(k int) {
		if valores[k] != "" {
			cambiar(map[string]any{"fuente": valores[k]})
		}
	})
	s.Elegida, s.Propio, s.Rotulo = actual, selectorPequeno(), p.t("font.family")
	s.Propio.Alto = ui.SueloTactil(s.Propio.Alto)
	return s
}

// cambiarTextos cambia esos textos y los deja elegidos como queden.
func (p *Pantalla) cambiarTextos(e elegidos, cambio map[string]any, hecho func(bool)) {
	if e.enVarias() {
		p.cambiarTextosEnVarias(e, cambio, hecho)
		return
	}
	suyos, puestos := p.bloques.ahora(e)
	if len(puestos) == 0 {
		responder(hecho, false)
		return
	}
	datos := map[string]any{"pagina": e.pagina, "ids": e.ids}
	maps.Copy(datos, movimiento(suyos, cambio))
	p.ultimaLetra().con(cambio)
	donde := suyos[0].empiezaEn(p)
	if m, ok := datos["mover"].([2]float64); ok {
		donde[0], donde[1] = donde[0]+m[0], donde[1]+m[1]
	}
	x := porElegir{pagina: e.pagina, total: len(p.bloques.de[e.pagina]), puestos: puestos, donde: donde}
	switch {
	case cambio["quitar"] == true:
		x.total, x.puestos = x.total-len(puestos), nil
	case cambio["hacer"] == trazarTextos:
		x.puestos = nil // ya no son texto
	case cambio["hacer"] == unirTextos || cambio["hacer"] == partirTexto:
		x.puestos, x.antes = nil, p.losDeAhora(e.pagina)
	}
	p.aplicarTextos(api.PDFCambio{Op: "editar-bloque", Datos: datos}, x, hecho)
}

// cambiarTextosEnVarias aplica un cambio a bloques elegidos en páginas distintas: enlazar en una
// sola orden (`paginas` + `ids` paralelos), y lo demás página a página en el orden elegido.
func (p *Pantalla) cambiarTextosEnVarias(e elegidos, cambio map[string]any, hecho func(bool)) {
	suyos, _ := p.bloques.ahora(e)
	if len(suyos) == 0 {
		responder(hecho, false)
		return
	}
	refs := e.refs()
	if cambio["hacer"] == enlazarTextos {
		paginas, ids := make([]int, len(refs)), make([]string, len(refs))
		var extras []int
		for i, r := range refs {
			paginas[i], ids[i] = r.pagina, r.id
			if r.pagina != e.pagina && !slices.Contains(extras, r.pagina) {
				extras = append(extras, r.pagina)
			}
		}
		enUltima, puestosUlt := p.bloques.ahora(elegidos{pagina: e.pagina, ids: e.ids})
		var donde [2]float64
		if len(enUltima) > 0 {
			donde = enUltima[0].empiezaEn(p)
		}
		datos := map[string]any{"pagina": refs[0].pagina, "paginas": paginas, "ids": ids}
		maps.Copy(datos, cambio)
		x := porElegir{pagina: e.pagina, total: len(p.bloques.de[e.pagina]), puestos: puestosUlt, paginasExtra: extras, donde: donde}
		p.aplicarTextos(api.PDFCambio{Op: "editar-bloque", Datos: datos}, x, hecho)
		return
	}
	type pasoPagina struct {
		pagina int
		ids    []string
	}
	var grupos []pasoPagina
	for _, r := range refs {
		if i := slices.IndexFunc(grupos, func(g pasoPagina) bool { return g.pagina == r.pagina }); i >= 0 {
			grupos[i].ids = append(grupos[i].ids, r.id)
		} else {
			grupos = append(grupos, pasoPagina{pagina: r.pagina, ids: []string{r.id}})
		}
	}
	p.ultimaLetra().con(cambio)
	var seguir func(i int)
	seguir = func(i int) {
		g := grupos[i]
		sub := elegidos{pagina: g.pagina, ids: g.ids}
		suyosPag, puestos := p.bloques.ahora(sub)
		if len(puestos) == 0 {
			responder(hecho, false)
			return
		}
		datos := map[string]any{"pagina": g.pagina, "ids": g.ids}
		maps.Copy(datos, cambio)
		x := porElegir{pagina: g.pagina, total: len(p.bloques.de[g.pagina]), puestos: puestos, donde: suyosPag[0].empiezaEn(p)}
		if cambio["quitar"] == true {
			x.total, x.puestos = x.total-len(puestos), nil
		} else if cambio["hacer"] == trazarTextos {
			x.puestos = nil
		}
		if i+1 < len(grupos) {
			x.paginasExtra = []int{grupos[i+1].pagina}
			x.trasLeer = func(elegidos) bool {
				seguir(i + 1)
				return true
			}
			p.aplicarTextos(api.PDFCambio{Op: "editar-bloque", Datos: datos}, x, func(bien bool) {
				if !bien {
					responder(hecho, false)
				}
			})
			return
		}
		p.aplicarTextos(api.PDFCambio{Op: "editar-bloque", Datos: datos}, x, hecho)
	}
	seguir(0)
}

type saltoDeTexto struct {
	idx   int
	mover [2]float64
}

// acomodarTextos alinea, centra o reparte los textos elegidos en una página (`acomodar` de la web).
func (p *Pantalla) acomodarTextos(pag Pagina, e elegidos, como string) {
	suyos, _ := p.bloques.ahora(e)
	if len(suyos) == 0 || e.enVarias() {
		return
	}
	cajas := make([]CajaSVG, len(suyos))
	for i, t := range suyos {
		cajas[i] = RectEnSVG(pag, t.Rect)
	}
	despues := acomodar(pag, cajas, como)
	var utiles []saltoDeTexto
	for i := range suyos {
		ox, oy := APDF(pag, cajas[i].X, cajas[i].Y)
		px, py := APDF(pag, despues[i].X, despues[i].Y)
		if dx, dy := px-ox, py-oy; math.Abs(dx) > 1e-6 || math.Abs(dy) > 1e-6 {
			utiles = append(utiles, saltoDeTexto{idx: i, mover: [2]float64{dx, dy}})
		}
	}
	if len(utiles) == 0 {
		return
	}
	// Si todos se corren exactamente lo mismo (centrar en página o uno solo), basta un guardado.
	primero := utiles[0].mover
	mismo := len(utiles) == len(suyos) && !slices.ContainsFunc(utiles[1:], func(s saltoDeTexto) bool {
		return math.Abs(s.mover[0]-primero[0]) >= 1e-6 || math.Abs(s.mover[1]-primero[1]) >= 1e-6
	})
	if mismo {
		p.cambiarTextos(e, map[string]any{"mover": primero}, nil)
		return
	}
	p.aplicarSaltosTextos(e, suyos, utiles)
}

func (p *Pantalla) aplicarSaltosTextos(e elegidos, suyos []TextoPuesto, utiles []saltoDeTexto) {
	// Cada bloque con desplazamiento propio: uno a uno, reencontrando el resto tras cada paso.
	actuales := slices.Clone(e.ids)
	dondes := make([][2]float64, len(suyos))
	for i, t := range suyos {
		dondes[i] = t.empiezaEn(p)
	}
	var paso func(k int)
	paso = func(k int) {
		s := utiles[k]
		id := actuales[s.idx]
		if id == "" {
			return
		}
		dondes[s.idx] = [2]float64{dondes[s.idx][0] + s.mover[0], dondes[s.idx][1] + s.mover[1]}
		x := porElegir{
			pagina: e.pagina,
			total:  len(p.bloques.de[e.pagina]),
			trasLeer: func(elegidos) bool {
				p.reencontrarTextos(e.pagina, dondes, actuales)
				if k+1 < len(utiles) {
					paso(k + 1)
					return true
				}
				p.terminarAcomodoTextos(e.pagina, actuales)
				return true
			},
		}
		datos := map[string]any{"pagina": e.pagina, "ids": []string{id}, "mover": s.mover}
		p.aplicarTextos(api.PDFCambio{Op: "editar-bloque", Datos: datos}, x, nil)
	}
	paso(0)
}

func (p *Pantalla) reencontrarTextos(pagina int, dondes [][2]float64, actuales []string) {
	for i, d := range dondes {
		if j := p.textoDonde(pagina, d); j >= 0 {
			actuales[i] = p.bloques.de[pagina][j].ID
		}
	}
}

func (p *Pantalla) terminarAcomodoTextos(pagina int, actuales []string) {
	var quedan []string
	for _, q := range actuales {
		if q != "" && !slices.Contains(quedan, q) {
			quedan = append(quedan, q)
		}
	}
	if p.barra.Herramienta == EditarTexto {
		p.elegirTextos(elegidos{pagina: pagina, ids: quedan})
	}
	p.marcoEnfocado = p.marcoEnfocado && len(quedan) > 0
}

func (p *Pantalla) aplicarTextos(c api.PDFCambio, despues porElegir, hecho func(bool)) {
	p.Aplicar(c, p.t("pdf.saved.annotated"), func(bien bool) {
		if bien {
			p.bloques.alLeer = &despues // el documento nuevo aún se está leyendo
		}
		if hecho != nil {
			hecho(bien)
		}
	})
}

// movimiento pone, en vez de la caja a la que se han llevado, cuánto se corren, que es lo que
// espera el motor.
func movimiento(suyos []TextoPuesto, cambio map[string]any) map[string]any {
	r, ok := cambio["rect"].(Rect)
	if !ok {
		return cambio
	}
	x, y := math.Inf(1), math.Inf(1)
	for _, t := range suyos {
		x, y = min(x, t.Rect[0]), min(y, t.Rect[1])
	}
	return map[string]any{"mover": [2]float64{r[0] - x, r[1] - y}}
}

func (p *Pantalla) conFranjaDeTextos() bool {
	return p.barra.Herramienta == EditarTexto && p.barra.PuedeAnotar
}

// franjaTextos dice qué se puede hacer con la herramienta puesta, y deja añadir uno.
func (p *Pantalla) franjaTextos() fyne.CanvasObject {
	if !p.conFranjaDeTextos() {
		return nil
	}
	anadir := NuevaAccion(p.t("pdf.block.new"), p.anadirTextoSinDecirDonde)
	anadir.PX, anadir.PY = tema.Espacio(3), tema.Espacio(1)
	anadir.Fondo, anadir.FondoEncima, anadir.Tinta = "primary", "primary-hover", "on-primary"
	anadir.Inerte = p.Trabajando
	clave := "pdf.block.hint"
	if ui.EsTactil() {
		clave = "pdf.block.hint.touch"
	}
	texto := p.t(clave)
	if p.sinTexto() {
		texto += " " + p.t("pdf.edit.noText")
	}
	return nuevaFranja("bg-subtle", "text", texto, p.anchoVentana, anadir)
}

// sinTexto dice si la página que se mira se ha leído y no tiene en qué pulsar: escaneada, en
// blanco o de solo dibujos. Si no se ha podido leer, ya lo dice el error.
func (p *Pantalla) sinTexto() bool {
	suyos, leida := p.bloques.de[p.PaginaActual-1]
	return leida && len(suyos) == 0 && p.Error == ""
}
