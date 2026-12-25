// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
Cómo se ven los comentarios elegidos: su color, su relleno, cuánto dejan ver, su línea y su letra;
si están bloqueados, y dibujar los próximos igual. Son `PropiedadesDeComentarios.tsx` y
`aspectoDeComentario.ts` de la web. Cada cosa se guarda al cambiarla, y el panel sigue abierto.
*/

// ---- Qué se le puede cambiar a cada uno ----

func esTexto(a AnotacionLeida) bool { return a.Tipo == "FreeText" }

func seRiza(a AnotacionLeida) bool {
	return slices.Contains([]string{"Square", "Circle", "Polygon"}, a.Tipo)
}

func llevaPuntas(a AnotacionLeida) bool { return a.Tipo == "Line" || a.Tipo == "PolyLine" }

func seRellena(a AnotacionLeida) bool { return esTexto(a) || seRiza(a) || llevaPuntas(a) }

// llevaLinea: tiene una a la que cambiarle el grosor; la de un texto y la de una forma pueden no
// estar.
func llevaLinea(a AnotacionLeida) bool { return seRellena(a) || a.Tipo == "Ink" }

// llevaColor: un sello trae los suyos.
func llevaColor(a AnotacionLeida) bool { return a.Tipo != "Stamp" }

// grosorMinimo es el menor que admite: ninguno, si queda algo que ver.
func grosorMinimo(a AnotacionLeida) float64 {
	if esTexto(a) || seRiza(a) && a.Relleno != nil {
		return 0
	}
	return 0.1
}

func conGrosor(a AnotacionLeida, v float64) map[string]any {
	if esTexto(a) || seRiza(a) {
		return map[string]any{"borde": v}
	}
	return map[string]any{"grosor": v}
}

// grosorDeGuiones es para el que se miden los suyos: sin borde, para uno de un punto.
func grosorDeGuiones(a AnotacionLeida) float64 {
	if a.Grosor > 0 {
		return a.Grosor
	}
	return 1
}

func lineaDe(a AnotacionLeida) string {
	switch {
	case a.Nube > 0:
		return enNube
	case len(a.Guiones) == 0:
		return seguida
	case a.Guiones[0] > 1.5*grosorDeGuiones(a):
		return conGuiones
	}
	return conPuntos
}

func ponerLineaA(a AnotacionLeida, linea string) map[string]any {
	cambio := map[string]any{"guiones": guionesDe(linea, grosorDeGuiones(a))}
	if seRiza(a) {
		cambio["nube"] = 0
		if linea == enNube {
			cambio["nube"] = 1
		}
	}
	return cambio
}

// opacidadDe es en tanto por ciento.
func opacidadDe(a AnotacionLeida) float64 {
	if a.Opacidad == 0 {
		return 100
	}
	return math.Round(100 * a.Opacidad)
}

func colorPuesto(a AnotacionLeida) string { return hexDeComentario(a.Color) }

// rellenoPuesto es «no» sin él.
func rellenoPuesto(a AnotacionLeida) string {
	if a.Relleno == nil {
		return "no"
	}
	return hexDeComentario(a.Relleno)
}

func puntasDe(a AnotacionLeida) [2]string {
	if a.Puntas == nil {
		return [2]string{sinPunta, sinPunta}
	}
	return *a.Puntas
}

// ---- Dibujar otros igual ----

var herramientaDeTipo = map[string]Herramienta{
	"Highlight": Resaltar, "Underline": Subrayar, "Squiggly": Ondular, "StrikeOut": Tachar, "Caret": Insertar,
	"Text": Nota, "Ink": Lapiz, "Square": Rectangulo, "Circle": Elipse, "Polygon": Poligono,
	"PolyLine": Polilinea, "FreeText": TextoLibre, "Line": Linea,
}

// herramientaDe es con la que se dibuja otro igual; [Mano], ninguna: un sello o un fichero no se
// dibujan.
func herramientaDe(a AnotacionLeida) Herramienta {
	switch {
	case a.Tipo == "Line" && a.Puntas != nil:
		return Flecha
	case a.Tipo == "Polygon" && a.Nube > 0:
		return Nube
	}
	return herramientaDeTipo[a.Tipo]
}

// comoTrazo es lo suyo, para dibujar con ello con esa herramienta.
func comoTrazo(a AnotacionLeida, h Herramienta) cambioDeTrazo {
	c := cambioDeTrazo{Color: new(colorPuesto(a)), Opacidad: new(max(1, int(opacidadDe(a)))), Puntas: a.Puntas}
	if slices.Contains(seRellenan, h) {
		c.Relleno = new("")
		if a.Relleno != nil {
			*c.Relleno = rellenoPuesto(a)
		}
	}
	if !llevaLinea(a) {
		return c
	}
	c.Linea = new(lineaDe(a))
	if h == Nube {
		*c.Linea = seguida
	}
	switch {
	case esTexto(a):
		c.Borde, c.Tamano, c.Alineacion = &a.Grosor, &a.Tamano, &a.Alineacion
	case a.Grosor > 0:
		c.Grosor = new(min(max(int(math.Round(a.Grosor)), GrosorMin), GrosorMax))
	case seRiza(a):
		c.Borde = new(0.0)
	}
	return c
}

// yaDibuja dice si esa herramienta ya lo hace así.
func (ts trazos) yaDibuja(h Herramienta, c cambioDeTrazo) bool {
	otros := maps.Clone(ts)
	if otros == nil {
		otros = trazos{}
	}
	otros.cambiar(h, c)
	return reflect.DeepEqual(otros.de(h), ts.de(h))
}

// ---- El panel ----

type propiedadesDeComentarios struct {
	p      *Pantalla
	cuales []int
	suyos  []AnotacionLeida
	panel  *ui.Emergente
	// primera es la muestra por la que se empieza; nil, con ninguna.
	primera *ui.MuestraColor
	// alDia son los que ponen en cada mando lo que hay.
	alDia []func()
	// guardando: se ha pedido un cambio, y lo que hay aún no lo lleva.
	guardando bool
}

// botonDePropiedades abre las de esos.
func (p *Pantalla) botonDePropiedades(cuales []int, suyos []AnotacionLeida) fyne.CanvasObject {
	b := botonSimple(iconos.Ajustes, p.t("drawing.properties"), nil)
	b.AlPulsar = func() {
		x := &propiedadesDeComentarios{p: p, cuales: cuales, suyos: suyos}
		filas := container.New(ui.Columna{Hueco: tema.Espacio(2)}, x.filas()...)
		x.ponerAlDia()
		p.propiedades = x
		x.panel = ui.MostrarPopover(b, filas)
		x.panel.Rotulo = p.t("drawing.properties")
		x.panel.AlRecogerse = func() { p.propiedades = nil }
		// Va dentro de su diana, y el popover no la encuentra.
		if m := x.primera; m != nil && !m.Inerte {
			fyne.CurrentApp().Driver().CanvasForObject(p.raiz).Focus(m)
		}
	}
	if x := p.propiedades; x != nil {
		x.panel.Colgar(b)
	}
	return b
}

// releer pone lo que dice el documento recién leído.
func (x *propiedadesDeComentarios) releer() {
	if x == nil {
		return
	}
	anots := x.p.Contenido.Anotaciones
	if !slices.Equal(x.p.comentarios, x.cuales) || slices.Max(x.cuales) >= len(anots) {
		x.dejar()
		return
	}
	x.suyos = make([]AnotacionLeida, len(x.cuales))
	for i, n := range x.cuales {
		x.suyos[i] = anots[n]
	}
	x.guardando = false
	x.ponerAlDia()
	x.panel.Recolocar()
}

// dejar lo cierra sin guardar lo que se estuviera escribiendo.
func (x *propiedadesDeComentarios) dejar() {
	if x != nil {
		x.panel.Cerrar()
	}
}

func (x *propiedadesDeComentarios) ponerAlDia() {
	for _, f := range x.alDia {
		f()
	}
}

// cambiar guarda en cada uno lo suyo. Lo que no se llega a guardar vuelve a como estaba.
func (x *propiedadesDeComentarios) cambiar(cambio func(AnotacionLeida) map[string]any) {
	if x.p.Trabajando || x.guardando {
		x.ponerAlDia()
		return
	}
	cambios := make([]map[string]any, len(x.suyos))
	for i, a := range x.suyos {
		cambios[i] = cambio(a)
	}
	x.guardando = true
	x.p.cambiarComentarios(x.cuales, cambios, func(bien bool) {
		if !bien {
			x.guardando = false
			x.ponerAlDia()
		}
	})
}

// todosCon es el mismo cambio para todos.
func (x *propiedadesDeComentarios) todosCon(campo string, v any) {
	x.cambiar(func(AnotacionLeida) map[string]any { return map[string]any{campo: v} })
}

func (x *propiedadesDeComentarios) todos(como func(AnotacionLeida) bool) bool {
	return !slices.ContainsFunc(x.suyos, func(a AnotacionLeida) bool { return !como(a) })
}

// quieto: bloqueado no se toca nada más que el candado.
func (x *propiedadesDeComentarios) quieto() bool {
	return slices.ContainsFunc(x.suyos, func(a AnotacionLeida) bool { return a.Bloqueado })
}

// comun es el de todos, si es el mismo.
func comun[T comparable](suyos []AnotacionLeida, de func(AnotacionLeida) T) (v T, uno bool) {
	v = de(suyos[0])
	for _, a := range suyos {
		if de(a) != v {
			return *new(T), false
		}
	}
	return v, true
}

func (x *propiedadesDeComentarios) filas() (filas []fyne.CanvasObject) {
	fila := func(clave string, mandos ...fyne.CanvasObject) {
		rotulo := container.New(ui.Margen{Der: tema.Espacio(4)}, ui.NuevoRotulo(x.p.t(clave), tema.TextoSM, ui.Normal, "text"))
		filas = append(filas, container.New(aLosLados{}, rotulo, container.New(filaCentrada{hueco: tema.Espacio(1)}, mandos...)))
	}
	if x.todos(llevaColor) {
		fila("palette.colorLabel", x.color("palette.colorLabel", "color", colorPuesto))
	}
	if x.todos(seRellena) {
		fila("group.fill", x.color("group.fill", "relleno", rellenoPuesto), x.sinRelleno())
	}
	fila("pdf.opacity", x.numero("pdf.opacity", 1, 100, opacidadDe, func(_ AnotacionLeida, v float64) map[string]any {
		return map[string]any{"opacidad": v / 100}
	}).campo)
	if x.todos(llevaLinea) {
		grosor := x.numero("pdf.thickness", 0, maxGrosorDeLinea, func(a AnotacionLeida) float64 { return a.Grosor }, conGrosor)
		x.alDia = append(x.alDia, func() {
			grosor.desde = 0
			for _, a := range x.suyos {
				grosor.desde = max(grosor.desde, grosorMinimo(a))
			}
		})
		fila("pdf.thickness", grosor.campo)
		fila("border.style", x.elegir("border.style", lineasPara(x.todos(seRiza)), lineaDe, ponerLineaA))
	}
	if x.todos(llevaPuntas) {
		for cual, clave := range []string{"pdf.ending.start", "pdf.ending.end"} {
			fila(clave, x.elegir(clave, puntasDeLinea, func(a AnotacionLeida) string { return puntasDe(a)[cual] },
				func(a AnotacionLeida, v string) map[string]any {
					ps := puntasDe(a)
					ps[cual] = v
					return map[string]any{"puntas": ps}
				}))
		}
	}
	if x.todos(esTexto) {
		fila("font.size", x.numero("font.size", 1, maxTamanoDeTexto, func(a AnotacionLeida) float64 { return a.Tamano },
			func(_ AnotacionLeida, v float64) map[string]any { return map[string]any{"tamano": v} }).campo)
		fila("group.alignment", x.elegir("group.alignment", alineacionesDeTexto,
			func(a AnotacionLeida) string { return strconv.Itoa(a.Alineacion) },
			func(_ AnotacionLeida, v string) map[string]any {
				n, _ := strconv.Atoi(v)
				return map[string]any{"alineacion": n}
			}))
	}
	filas = append(filas, x.candado())
	if h := herramientaDe(x.suyos[0]); len(x.suyos) == 1 && h != Mano {
		filas = append(filas, container.New(alPrincipio{}, x.paraLosProximos(h)))
	}
	return filas
}

var alineacionesDeTexto = []opcion{{"0", "align.left"}, {"1", "align.center"}, {"2", "align.right"}}

func (x *propiedadesDeComentarios) color(clave, campo string, de func(AnotacionLeida) string) fyne.CanvasObject {
	m := x.p.muestraDeLoElegido(clave, func(hex string) { x.todosCon(campo, ColorARGB(hex)) })
	x.primera = cmp.Or(x.primera, m.muestra)
	x.alDia = append(x.alDia, func() {
		hex, _ := comun(x.suyos, de)
		m.muestra.Inerte = x.quieto()
		m.ensenar(hex, x.p.t(clave), x.p.t("pdf.fill.none"), x.p.t("pdf.objects.mixed"))
	})
	return m
}

func (x *propiedadesDeComentarios) sinRelleno() fyne.CanvasObject {
	var b *ui.BotonIcono
	b = botonSimple(iconos.Cerrar, x.p.t("pdf.fill.none"), func() {
		if !b.Pulsado {
			x.todosCon("relleno", []float64{})
		}
	})
	b.FondoPulsado = "selected"
	x.alDia = append(x.alDia, func() {
		hex, _ := comun(x.suyos, rellenoPuesto)
		b.Pulsado = hex == "no"
		// Sin borde ni relleno no se vería.
		b.Inerte = x.quieto() || slices.ContainsFunc(x.suyos, func(a AnotacionLeida) bool { return seRiza(a) && a.Grosor == 0 })
		b.Refresh()
	})
	return b
}

func (x *propiedadesDeComentarios) numero(clave string, desde, hasta float64, de func(AnotacionLeida) float64, cambio func(AnotacionLeida, float64) map[string]any) *casillaDeNumero {
	c := x.p.nuevaCasillaDeNumero(clave, desde, hasta, func(v float64) {
		x.cambiar(func(a AnotacionLeida) map[string]any { return cambio(a, v) })
	}, func(tecla fyne.KeyName) {
		if tecla == fyne.KeyEscape {
			x.panel.Cerrar()
		}
	})
	x.alDia = append(x.alDia, func() {
		texto := ""
		if v, uno := comun(x.suyos, de); uno {
			texto = strconv.FormatFloat(math.Round(100*v)/100, 'f', -1, 64)
		}
		c.poner(texto)
		c.campo.Inerte(x.quieto())
	})
	return c
}

func (x *propiedadesDeComentarios) elegir(clave string, opciones []opcion, de func(AnotacionLeida) string, cambio func(AnotacionLeida, string) map[string]any) fyne.CanvasObject {
	s := x.p.selectorDeOpciones(clave, opciones, func(v string) {
		x.cambiar(func(a AnotacionLeida) map[string]any { return cambio(a, v) })
	})
	x.alDia = append(x.alDia, func() {
		v, _ := comun(x.suyos, de)
		s.Elegida = cualDe(opciones, v)
		s.Inerte(x.quieto())
	})
	return s
}

func (x *propiedadesDeComentarios) candado() fyne.CanvasObject {
	c := casillaDeFirma(x.p.t("pdf.comment.locked"), false, func(si bool) { x.todosCon("bloqueado", si) })
	c.esc, c.hueco = tema.TextoSM, tema.Espacio(2)
	x.alDia = append(x.alDia, func() {
		c.marcada = x.todos(func(a AnotacionLeida) bool { return a.Bloqueado })
		c.Inerte = slices.ContainsFunc(x.suyos, func(a AnotacionLeida) bool { return a.SoloLectura })
		c.Refresh()
	})
	if ui.EsTactil() {
		return container.New(&centradoEnAlto{alto: ui.SueloTactilBarra, llena: true}, c)
	}
	return c
}

func (x *propiedadesDeComentarios) paraLosProximos(h Herramienta) fyne.CanvasObject {
	barra := x.p.barra
	b := NuevaAccion(x.p.t("pdf.comment.asDefault"), func() {
		barra.cambiarTrazo(h, comoTrazo(x.suyos[0], h))
		x.ponerAlDia()
		x.panel.Recolocar()
	})
	b.Peso, b.Hueco, b.TamIcono = ui.Normal, tema.Espacio(1), tema.Espacio(4)
	x.alDia = append(x.alDia, func() {
		ya := barra.trazos.yaDibuja(h, comoTrazo(x.suyos[0], h))
		b.Icono = iconos.Ninguno
		if ya {
			b.Icono = iconos.Tic
		}
		x.p.decirPuesto(b, ya)
	})
	return altoTactil(b)
}
