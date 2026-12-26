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
	// Los enlazados son un solo texto, que sigue de uno en otro: Cadena es el ID del primero, y
	// Lugar, cuál es este, desde 1.
	Cadena string `json:"cadena"`
	Lugar  int    `json:"lugar"`
	// Tramos es cómo va cada parte, si no va todo igual.
	Tramos []struct {
		letra
		Hasta int `json:"hasta"`
	} `json:"tramos"`
}

func (t TextoPuesto) enPagina() int { return t.Pagina }
func (t TextoPuesto) suID() string  { return t.ID }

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

// contiene dice si ese punto del SVG cae dentro.
func (t TextoPuesto) contiene(pag Pagina, q [2]float64) bool {
	c := RectEnSVG(pag, t.Rect)
	x, y := q[0]-c.X-c.Ancho/2, q[1]-c.Y-c.Alto/2
	sen, cos := math.Sincos(t.Giro * math.Pi / 180)
	return math.Abs(x*cos+y*sen) <= t.Ancho/2 && math.Abs(y*cos-x*sen) <= t.Alto/2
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

// textosDeLaHoja son sus zonas. El ratón los coge la tapa, que está encima; con el tabulador se
// llega a ellas y con Intro se eligen.
func (p *Pantalla) textosDeLaHoja(h *Hoja) []fyne.CanvasObject {
	suyos := p.bloques.de[h.pagina.Numero-1]
	out := make([]fyne.CanvasObject, len(suyos))
	for i, t := range suyos {
		z := nuevoEnlaceHoja(Enlace{Pagina: t.Pagina, Rect: t.Rect}, p.nombreDeTexto(t), func() {
			p.pulsarTexto(h, t.ID, mayusculas())
		})
		z.editable, z.tenue, z.papel = true, true, h.papel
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
	total := 0
	for _, x := range p.bloques.de[t.Pagina] {
		if x.Cadena == t.Cadena {
			total++
		}
	}
	return nombre + " (" + p.tv("pdf.block.linked", i18n.Vars{"n": t.Lugar, "total": total}) + ")"
}

// pasarPor resalta lo que hay bajo el puntero, que es lo que se elegiría.
func (p *Pantalla) pasarPor(h *Hoja, q [2]float64, dentro bool) {
	p.pasarPorObjetos(h, q, dentro)
	p.pasarPorTintas(h, q, dentro)
	k := -1
	if dentro && h.Herramienta() == EditarTexto && p.escribe == nil {
		k = p.textoEn(h.pagina, q)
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

// pulsarTexto lo elige; con `sumar`, junto a los que hubiera, o lo quita de ellos.
func (p *Pantalla) pulsarTexto(h *Hoja, id string, sumar bool) {
	if p.escribe != nil {
		p.escribe.salir(nil)
		return
	}
	if p.Trabajando {
		return
	}
	e := elegidos{h.pagina.Numero - 1, []string{id}}
	if sumar {
		e = p.bloques.elegidas.con(e.pagina, id)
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
	p.bloques.elegidas = e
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
	if k := p.textoEn(h.pagina, g.Desde); k >= 0 {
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
		if e := p.bloques.elegidas; e.pagina != pagina || !slices.Contains(e.ids, id) {
			p.elegirTextos(elegidos{pagina, []string{id}})
		}
		h.marco.seguir(g, fin)
	}
	return id != ""
}

// marcoDeTextos es el marco de los elegidos si son de esa hoja; nil si no, o si se escribe.
func (p *Pantalla) marcoDeTextos(h *Hoja) *marcoMovil {
	e := p.bloques.elegidas
	suyos, _ := p.bloques.ahora(e)
	if p.escribe != nil || e.pagina != h.pagina.Numero-1 || len(suyos) == 0 {
		return nil
	}
	c := cogible{
		rect: suyos[0].Rect, nombre: p.nombreDeTexto(suyos[0]), teclas: p.t("pdf.block.keys"),
		cambiar: func(cambio map[string]any, hecho func(bool)) { p.cambiarTextos(e, cambio, hecho) },
		borrar:  func() { p.cambiarTextos(e, map[string]any{"quitar": true}, nil) },
		abrir:   func() { p.escribirElElegido(h, "") },
		teclear: func(r rune) { p.escribirElElegido(h, string(r)) },
		soltar:  func() { p.elegirTextos(elegidos{}) },
		pulsar: func(g Gesto) {
			if p.textoEn(h.pagina, g.Desde) >= 0 {
				p.gestoSobreTexto(h, g, true, mayusculas())
			}
		},
	}
	todos, solo := suyos[0], ""
	for i, t := range suyos {
		c.rect = juntas(c.rect, t.Rect)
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
			c.nombre += ", " + p.nombreDeTexto(t)
		}
	}
	todos.SoloMover = solo
	if len(suyos) == 1 {
		c.cerrada = true
		for _, q := range suyos[0].esquinas(h.pagina) {
			x, y := APDF(h.pagina, q[0], q[1])
			c.puntos = append(c.puntos, [2]float64{x, y})
		}
		if solo == "" {
			c.asas = porLados
		}
	}
	cambiar := func(cambio map[string]any) {
		if !p.Trabajando {
			p.cambiarTextos(e, cambio, nil)
		}
	}
	mas := p.menuDeTextos(func() map[string]bool { return loQueCabe(suyos) }, func(que string) { cambiar(map[string]any{"hacer": que}) })
	return p.nuevoMarco(h, c, p.opcionesDeTexto(todos, suyos, cambiar, mas))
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
func (p *Pantalla) opcionesDeTexto(t TextoPuesto, suyos []TextoPuesto, cambiar func(map[string]any), mas *Accion) fyne.CanvasObject {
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
	quitar := enlaceBoton(p.t("pdf.edit.imageRemove"), "danger-text", func() { cambiar(map[string]any{"quitar": true}) })
	quitar.Alto = ui.SueloTactil(MedidaAccion(quitar).Height)
	fila = append(fila, altoTactil(mas), quitar)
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
	suyos, puestos := p.bloques.ahora(e)
	if len(puestos) == 0 {
		if hecho != nil {
			hecho(false)
		}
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
	return nuevaFranja("bg-subtle", "text", p.t("pdf.block.hint"), p.anchoVentana, anadir)
}
