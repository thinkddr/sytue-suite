// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
Lo que se dibuja pulsando cada esquina —polilínea, polígono, nube, perímetro, área, ángulo, radio por
tres puntos y volumen—: `porPuntos.ts` y `DibujoPorPuntos.tsx` de la web.

La franja con «Terminar» sale al coger la herramienta y no con la primera esquina, como en
la web: allí flota sobre la página, y aquí empujaría el documento bajo el puntero a medio
dibujar.
*/

// vaPorPuntos, seCierra y mide son los de la web.
func vaPorPuntos(h Herramienta) bool {
	return h == Polilinea || h == Perimetro || seCierra(h) || deTres(h)
}

func seCierra(h Herramienta) bool { return h == Poligono || h == Nube || h == Area || h == Volumen }

// deTres son las que tienen tres puntos justos, y acaban con el tercero.
func deTres(h Herramienta) bool { return h == Angulo || h == RadioDeArco }

func mide(h Herramienta) bool { return slices.Contains(medir, h) || slices.Contains(masMedidas, h) }

// tipoDeAnotacion es el `tipo` del motor de cada herramienta de línea o de puntos: el
// nombre que la herramienta tiene en la web.
var tipoDeAnotacion = map[Herramienta]string{
	Linea: "linea", Flecha: "flecha", Medida: "medida", Llamada: "llamada",
	Polilinea: "polilinea", Poligono: "poligono", Nube: "nube", Perimetro: "perimetro", Area: "area",
	Angulo: "angulo", Diametro: "diametro", Radio: "radio", RadioDeArco: "arco", AreaDeCirculo: "circulo", Volumen: "volumen",
}

// bastan dice si con esos puntos ya hay algo que dibujar.
func bastan(h Herramienta, puntos [][2]float64) bool {
	if seCierra(h) || deTres(h) {
		return len(puntos) >= 3
	}
	return len(puntos) >= 2
}

// pulsar es una pulsación más: añade el punto o, si repite el último —el doble clic— o
// vuelve al primero de una figura cerrada, la termina.
func pulsar(h Herramienta, puntos [][2]float64, en [2]float64, tolerancia float64) (hechos [][2]float64, fin bool) {
	cerca := func(a [2]float64, t float64) bool { return math.Hypot(a[0]-en[0], a[1]-en[1]) <= t }
	if n := len(puntos); n > 0 && cerca(puntos[n-1], tolerancia) {
		return puntos, bastan(h, puntos)
	}
	if seCierra(h) && len(puntos) >= 3 && cerca(puntos[0], 2*tolerancia) {
		return puntos, true
	}
	van := append(slices.Clone(puntos), en)
	if !deTres(h) || len(van) < 3 {
		return van, false
	}
	if _, _, ok := circuloPor(van); h == RadioDeArco && !ok {
		// Tres puntos en línea no son de ningún arco: el tercero, en otro sitio.
		return puntos, false
	}
	return van, true
}

// circuloPor es la circunferencia que pasa por tres puntos. En línea no hay ninguna.
func circuloPor(p [][2]float64) (centro [2]float64, radio float64, ok bool) {
	if len(p) != 3 {
		return centro, 0, false
	}
	bx, by, cx, cy := p[1][0]-p[0][0], p[1][1]-p[0][1], p[2][0]-p[0][0], p[2][1]-p[0][1]
	cruz, b2, c2 := bx*cy-by*cx, bx*bx+by*by, cx*cx+cy*cy
	if math.Abs(cruz) <= 1e-4*max(b2, c2) {
		return centro, 0, false
	}
	x, y := (cy*b2-by*c2)/(2*cruz), (bx*c2-cx*b2)/(2*cruz)
	return [2]float64{p[0][0] + x, p[0][1] + y}, math.Hypot(x, y), true
}

// arcoPor es el arco que va del primero al último pasando por el segundo, en puntos seguidos; si no lo hay,
// los tres.
func arcoPor(p [][2]float64) [][2]float64 {
	c, radio, ok := circuloPor(p)
	if !ok {
		return p
	}
	desde := math.Atan2(p[0][1]-c[1], p[0][0]-c[0])
	// Lo que falta hasta otro punto, siempre girando hacia el mismo lado.
	hasta := func(q [2]float64) float64 {
		return math.Mod(math.Atan2(q[1]-c[1], q[0]-c[0])-desde+4*math.Pi, 2*math.Pi)
	}
	barrido := hasta(p[2])
	if hasta(p[1]) > barrido {
		barrido -= 2 * math.Pi
	}
	const trozos = 64
	arco := make([][2]float64, 0, trozos+1)
	for i := range trozos + 1 {
		s, co := math.Sincos(desde + barrido*float64(i)/trozos)
		arco = append(arco, [2]float64{c[0] + radio*co, c[1] + radio*s})
	}
	return arco
}

// alturaEscrita es `alturaDe`: un número mayor que cero, o ninguno.
func alturaEscrita(s string) float64 {
	n, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), 64)
	if err != nil || !(n > 0) || math.IsInf(n, 1) {
		return 0
	}
	return n
}

// escalaEscrita es `escalaDe`: un número mayor que cero, o la del papel.
func escalaEscrita(s string) float64 {
	if n := alturaEscrita(s); n > 0 {
		return n
	}
	return 1
}

// ponerPuntos cambia lo que se lleva dibujado en la hoja.
func (h *Hoja) ponerPuntos(puntos [][2]float64) {
	h.mu.Lock()
	h.puntos = puntos
	if len(puntos) == 0 {
		h.sigue = nil
	}
	h.mu.Unlock()
	h.refrescarPrevia()
}

// seguir lleva la última línea al puntero.
func (h *Hoja) seguir(pos fyne.Position) {
	h.mu.Lock()
	hay := len(h.puntos) > 0 && h.zoom > 0
	if hay {
		h.sigue = &[2]float64{float64(pos.X) / h.zoom, float64(pos.Y) / h.zoom}
	}
	h.mu.Unlock()
	if hay {
		h.refrescarPrevia()
	}
}

// enCurso es el gesto que se enseña: el arrastre o lo dibujado por puntos. Con el cerrojo
// de la hoja echado.
func (h *Hoja) enCurso() *Gesto {
	if !vaPorPuntos(h.herramienta) {
		if h.gesto == nil {
			return nil
		}
		g := h.ajustado(*h.gesto)
		return &g
	}
	if len(h.puntos) == 0 {
		return nil
	}
	t := append([][2]float64{}, h.puntos...)
	if h.sigue != nil {
		t = append(t, h.iman.en(h.zoom, *h.sigue))
	}
	if seCierra(h.herramienta) {
		t = append(t, h.puntos[0])
	}
	if h.herramienta == RadioDeArco {
		t = arcoPor(t)
	}
	return &Gesto{Desde: t[0], Hasta: t[0], Trazo: t}
}

// puntosEnCurso devuelve las esquinas reales de la geometría en curso (con el puntero si sigue),
// en puntos SVG, sin el cierre visual ni el muestreo del arco. Con el cerrojo echado.
func (h *Hoja) puntosEnCurso() [][2]float64 {
	if !vaPorPuntos(h.herramienta) {
		if h.gesto == nil {
			return nil
		}
		g := h.ajustado(*h.gesto)
		return [][2]float64{g.Desde, g.Hasta}
	}
	if len(h.puntos) == 0 {
		return nil
	}
	t := append([][2]float64{}, h.puntos...)
	if h.sigue != nil {
		t = append(t, h.iman.en(h.zoom, *h.sigue))
	}
	return t
}

// pulsarEn es una pulsación sobre la hoja con una de estas herramientas.
func (p *Pantalla) pulsarEn(h *Hoja, en [2]float64) {
	if p.Trabajando || p.dibujando != nil && p.dibujando != h {
		// Una esquina en la página de al lado no es de este dibujo.
		return
	}
	puntos, fin := pulsar(h.Herramienta(), h.puntos, h.iman.en(h.zoom, en), 4/max(h.zoom, 0.1))
	p.dibujando = h
	h.ponerPuntos(puntos)
	if fin {
		p.terminarDibujo()
		return
	}
	if n := len(puntos); bastan(h.Herramienta(), puntos) != bastan(h.Herramienta(), puntos[:n-1]) {
		p.Recomponer() // «Terminar» ya vale
	}
}

// dejarDibujo borra lo que se llevara dibujado.
func (p *Pantalla) dejarDibujo() {
	if h := p.dibujando; h != nil {
		p.dibujando = nil
		h.ponerPuntos(nil)
	}
}

// terminarDibujo escribe lo dibujado, si da para algo.
func (p *Pantalla) terminarDibujo() {
	h := p.dibujando
	if h == nil {
		return
	}
	hm, puntos := h.Herramienta(), h.puntos
	altura := alturaEscrita(p.altura)
	if hm == Volumen && altura == 0 && bastan(hm, puntos) {
		// La base ya está: falta escribir la altura.
		h.trasSoltar = func() {
			c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
			if c != nil && p.dibujando == h && p.campoAltura != nil {
				c.Focus(p.campoAltura)
			}
		}
		h.trasSoltar()
		return
	}
	p.dejarDibujo()
	defer p.Recomponer()
	if !bastan(hm, puntos) {
		return
	}
	hex, _ := p.tintaElegida()
	a := AnotacionNueva{
		Pagina: h.pagina.Numero - 1, Tipo: tipoDeAnotacion[hm], Puntos: make([][2]float64, len(puntos)),
		Color: ColorARGB(hex), Opacidad: 1, Grosor: float64(p.barra.trazo().grosor),
	}
	for i, q := range puntos {
		a.Puntos[i][0], a.Puntos[i][1] = APDF(h.pagina, q[0], q[1])
	}
	if mide(hm) {
		a.Escala = p.escalaParaMedir(h.pagina, a.Puntos[0][0], a.Puntos[0][1])
		a.Decimal = p.separadorDecimal()
	}
	if hm == Volumen {
		a.Altura = altura
	}
	p.comentar([]AnotacionNueva{a})
}

// teclaDeDibujo atiende las teclas a medio dibujar: Intro termina, Retroceso quita la
// última esquina y Escape lo deja, sin soltar la herramienta.
func (p *Pantalla) teclaDeDibujo(n fyne.KeyName) bool {
	h := p.dibujando
	if h == nil {
		return false
	}
	switch n {
	case fyne.KeyReturn, fyne.KeyEnter:
		p.terminarDibujo()
	case fyne.KeyBackspace:
		if len(h.puntos) > 1 {
			h.ponerPuntos(h.puntos[:len(h.puntos)-1])
		} else {
			p.dejarDibujo()
		}
		p.Recomponer()
	case fyne.KeyEscape:
		p.dejarDibujo()
		p.Recomponer()
	default:
		return false
	}
	return true
}

// franjaDibujo dice cómo se dibuja por puntos, con «Terminar» —en una pantalla táctil no
// hay tecla Intro— y «Cancelar».
func (p *Pantalla) franjaDibujo() fyne.CanvasObject {
	if !vaPorPuntos(p.barra.Herramienta) || !p.barra.PuedeAnotar {
		return nil
	}
	cancelar := accionDeFranja(p.t("pdf.cancel"), "text", false, func() {
		p.dejarDibujo()
		p.Recomponer()
	})
	cancelar.PY = tema.Espacio(1)
	cancelar.Inerte = p.dibujando == nil
	ayuda := "pdf.points.help"
	switch p.barra.Herramienta {
	case Angulo:
		ayuda = "pdf.points.help.angle"
	case RadioDeArco:
		ayuda = "pdf.points.help.arc"
	case Volumen:
		ayuda = "pdf.points.help.volume"
	default:
	}
	acciones := []fyne.CanvasObject{cancelar}
	hecho := NuevaAccion(p.t("pdf.points.finish"), p.terminarDibujo)
	hecho.PX, hecho.PY = tema.Espacio(3), tema.Espacio(1)
	hecho.Fondo, hecho.FondoEncima, hecho.Tinta = "primary", "primary-hover", "on-primary"
	apagar := func() {
		hecho.Inerte = p.Trabajando || p.dibujando == nil || !bastan(p.barra.Herramienta, p.dibujando.puntos) ||
			p.barra.Herramienta == Volumen && alturaEscrita(p.altura) == 0
	}
	apagar()
	if p.barra.Herramienta == Volumen {
		acciones = append(acciones, p.campoDeAltura(func() { apagar(); hecho.Refresh() }))
	}
	if !deTres(p.barra.Herramienta) { // esas acaban solas
		acciones = append(acciones, hecho)
	}
	f := nuevaFranja("bg-subtle", "text", p.t(ayuda), p.anchoVentana, acciones...)
	f.entreAcciones = tema.Espacio(2)
	return f
}

var (
	_ desktop.Mouseable = (*tapaHoja)(nil)
	_ desktop.Hoverable = (*tapaHoja)(nil)
)

// MouseDown pone la esquina al bajar el botón, como la web. Esperar al clic suelto sería
// tarde: con el doble clic atendido, Fyne lo retiene por si llega otro, y dos esquinas
// seguidas se quedaban en una.
func (t *tapaHoja) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary {
		t.esquina(e.Position)
	}
}

// MouseUp: la esquina ya está puesta, pero Fyne quita el foco al soltar en lo que no lo coge.
func (t *tapaHoja) MouseUp(*desktop.MouseEvent) {
	if f := t.h.trasSoltar; f != nil {
		t.h.trasSoltar = nil
		go fyne.Do(f)
	}
}

// MouseIn no hace nada: lo que importa es por dónde se va moviendo.
func (t *tapaHoja) MouseIn(*desktop.MouseEvent) {}

// MouseOut deja la línea donde estaba.
func (t *tapaHoja) MouseOut() {
	if t.h.AlPasar != nil {
		t.h.AlPasar(t.h, [2]float64{}, false)
	}
}

// MouseMoved lleva la línea en curso al puntero, y dice por dónde va.
func (t *tapaHoja) MouseMoved(e *desktop.MouseEvent) {
	t.h.seguir(e.Position)
	if z := t.h.zoom; z > 0 && t.h.AlPasar != nil {
		t.h.AlPasar(t.h, [2]float64{float64(e.Position.X) / z, float64(e.Position.Y) / z}, true)
	}
}

// esquina entrega una esquina de lo que se dibuja por puntos.
func (t *tapaHoja) esquina(pos fyne.Position) {
	if z := t.h.zoom; z > 0 && t.h.AlPulsar != nil && vaPorPuntos(t.h.Herramienta()) {
		t.h.AlPulsar(t.h, [2]float64{float64(pos.X) / z, float64(pos.Y) / z})
	}
}

// campoDeAltura es la del volumen que se mide. Intro y Escape son del dibujo; Retroceso, suyo.
func (p *Pantalla) campoDeAltura(cambia func()) fyne.CanvasObject {
	campo := ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Tactil: true,
	})
	campo.Ancho = tema.Espacio(16)
	campo.Rotulo = p.t("pdf.measure.height")
	campo.PonerTexto(p.altura)
	campo.AlCambiar(func(s string) {
		p.altura = s
		cambia()
		if p.dibujando != nil {
			p.dibujando.refrescarPrevia()
		}
	})
	campo.AlTeclear = func(e *fyne.KeyEvent) bool {
		return e.Name != fyne.KeyBackspace && p.teclaDeDibujo(e.Name)
	}
	p.campoAltura = campo
	return container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, ui.NuevoRotulo(campo.Rotulo, tema.TextoXS, ui.Normal, "text-muted"), campo)
}

// campoDeEscala es la escala del plano que se mide: «1 :» y su número. A 1:100, un
// centímetro del papel es un metro del plano.
func (b *Barra) campoDeEscala() *ui.Entrada {
	campo := ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Tactil: true,
	})
	campo.Ancho = tema.Espacio(14)
	campo.PonerTexto(b.Escala)
	campo.AlCambiar(func(s string) {
		b.Escala = s
		if b.AlCambiarEscala != nil {
			b.AlCambiarEscala(s)
		}
	})
	campo.AlEnfocar = func(dentro bool) {
		if !dentro && b.AlConfirmarEscala != nil {
			b.AlConfirmarEscala()
		}
	}
	campo.AlTeclear = func(e *fyne.KeyEvent) bool {
		if (e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter) && b.AlConfirmarEscala != nil {
			soltarFoco(campo)
			b.AlConfirmarEscala()
			return true
		}
		return false
	}
	return campo
}
