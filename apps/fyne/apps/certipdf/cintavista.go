// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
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
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Los botones de la cinta que mandan sobre la vista (`vista.go`): cómo se lee, con qué se
// dibuja y los diálogos de páginas. Es `CintaDeVista.tsx`; la cinta solo los monta en su
// grupo, y suelta, sin pantalla detrás, no los lleva.

// botonesDeRastro es volver a donde se estaba tras un salto, y otra vez adelante.
func (b *Barra) botonesDeRastro() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	atras := botonSimple(iconos.Deshacer, b.t("pdf.page.back"), func() { p.seguirRastro(true) })
	atras.Inerte = len(p.rastro.atras) == 0
	adelante := botonSimple(iconos.Rehacer, b.t("pdf.page.forward"), func() { p.seguirRastro(false) })
	adelante.Inerte = len(p.rastro.adelante) == 0
	return []fyne.CanvasObject{b.conPista(atras), b.conPista(adelante)}
}

// botonesDeLectura son leer en una columna, girar la vista, bajar sola, el modo lectura, presentar
// y el color del papel.
func (b *Barra) botonesDeLectura() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	columna := botonSimple(iconos.MenuCorto, b.t("pdf.view.reflow"), p.alternarColumna)
	columna.FondoPulsado, columna.Pulsado = "selected", b.EnColumna
	girar := botonSimple(iconos.Rotar, b.t("pdf.view.rotate"), p.girarVista)
	girar.Inerte = b.EnColumna
	bajar := botonSimple(iconos.ChevronAbajo, b.t("pdf.autoscroll"), p.alternarBajada)
	bajar.FondoPulsado, bajar.Pulsado = "selected", p.bajada.activa
	leer := botonSimple(iconos.Maximizar, b.t("pdf.view.read"), p.alternarLectura)
	presentar := botonSimple(iconos.Reproducir, b.t("slides.present"), p.presentar)
	icono, clave := iconos.Ojo, "comments.hide"
	if p.sinComentarios {
		icono, clave = iconos.OjoTachado, "comments.show"
	}
	comentarios := botonSimple(icono, b.t(clave), func() { p.verComentarios(p.sinComentarios) })
	comentarios.FondoPulsado, comentarios.Pulsado, comentarios.Inerte = "selected", p.sinComentarios, b.EnColumna
	rotulos := make([]string, len(clavesDePapel))
	for i, k := range clavesDePapel {
		rotulos[i] = b.t(k)
	}
	elegir := ui.NuevoSelectorDeFranja(b.t("pdf.view.paper"), rotulos, int(p.papel), func(i int) { p.ponerPapel(papel(i)) }) //nolint:gosec // G115: es una de las tres opciones
	out := append(make([]fyne.CanvasObject, 0, 8),
		b.pista(columna, b.t("pdf.view.reflow")+". "+b.t("pdf.view.reflow.help")),
		b.conPista(girar), b.conPista(bajar), b.conPista(leer), b.conPista(presentar), b.conPista(comentarios),
		b.pista(elegir, b.t("pdf.view.paper")+". "+b.t("pdf.view.paper.help")),
	)
	if b.Ancho > 0 && b.Ancho < md {
		return out // en un teléfono no caben dos
	}
	formas := make([]string, len(clavesDeDivision))
	for i, k := range clavesDeDivision {
		formas[i] = b.t(k)
	}
	dividir := ui.NuevoSelectorDeFranja(b.t("pdf.view.split"), formas, int(p.division), func(i int) { p.dividir(division(i)) }) //nolint:gosec // G115: es una de las que se ofrecen
	return append(out, b.pista(dividir, b.t("pdf.view.split")+". "+b.t("pdf.view.split.help")))
}

// botonesDePaginas abren los diálogos que recolocan el documento.
func (b *Barra) botonesDePaginas() []fyne.CanvasObject {
	if b.pant == nil {
		return nil
	}
	return []fyne.CanvasObject{
		b.botonDialogo("pdf.menu.pages", DialogoPaginas),
		b.botonDialogo("pdf.menu.split", DialogoDividir),
		b.botonDialogo("pdf.menu.recompose", DialogoRecomponer),
		b.botonDialogo("pdf.menu.labels", DialogoRotulos),
		b.botonDialogo("pdf.trans.title", DialogoTransiciones),
		b.botonDialogo("pdf.menu.actions", DialogoAcciones),
	}
}

// botonesDeSacar es sacar una parte: las imágenes sueltas y solo unas páginas en papel. Lo
// que el documento prohíbe sale apagado y con el motivo de pista.
func (b *Barra) botonesDeSacar() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	resumen := b.botonDialogo("pdf.comments.report", DialogoResumen)
	contar := accionBarra(b.t("wordcount.title"), func() { p.abrirDialogo(DialogoRecuento) })
	fotos := b.siSeCopia(accionBarra(b.t("pdf.menu.images"), func() { p.abrirDialogo(DialogoImagenes) }))
	if b.SinImpresion {
		return []fyne.CanvasObject{resumen, contar, fotos}
	}
	algunas := accionBarra(b.t("pdf.print.some"), p.pedirPaginasQueImprimir)
	algunas.Inerte = b.Trabajando || !b.PuedeImprimir
	if b.PuedeImprimir {
		return []fyne.CanvasObject{resumen, contar, fotos, algunas}
	}
	return []fyne.CanvasObject{resumen, contar, fotos, b.pista(algunas, b.t("pdf.blocked.print"))}
}

// siSeCopia apaga el botón, y dice por qué, en un documento que no se deja copiar.
func (b *Barra) siSeCopia(boton *Accion) fyne.CanvasObject {
	if c := b.pant.Contenido; c == nil || puedeCopiar(c.Permisos) {
		return boton
	}
	boton.Inerte = true
	return b.pista(boton, b.t("pdf.blocked.copy"))
}

// puedeCopiar es [puedeImprimir] con el permiso de copiar.
func puedeCopiar(pm Permisos) bool { return pm.Copiar || !pm.SoloConClaveDeDueno }

// ---- Con qué se dibuja ----

// trazoLibre es el color que se quiera, la opacidad, el relleno y cómo es la línea de lo que se
// dibuje con la herramienta puesta, y si sigue puesta al acabar.
func (b *Barra) trazoLibre() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	e := b.trazo()
	hex, tinta := p.tintaElegida()
	deLaPaleta := slices.ContainsFunc(ColoresAnotacion, func(c ColorAnotacion) bool { return c.Hex == hex })
	otro := b.muestraQueAbre(tinta, !deLaPaleta, "pdf.color.other", hex, func(c string) {
		b.ponerTrazo(cambioDeTrazo{Color: &c})
	})

	campo := ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Tactil: true,
	})
	campo.Ancho, campo.Rotulo = tema.Espacio(14), b.t("pdf.opacity")
	campo.PonerTexto(strconv.Itoa(e.opacidad))
	campo.AlCambiar(func(s string) {
		// Vacío o sin sentido, opaco; el campo enseña lo que ha quedado al salir de él.
		n, _ := strconv.Atoi(strings.TrimSpace(s))
		if n == 0 {
			n = 100
		}
		// Sin rehacer la cinta, que se llevaría el campo en el que se escribe.
		b.trazos.cambiar(b.Herramienta, cambioDeTrazo{Opacidad: new(min(max(n, 1), 100))})
		b.guardarTrazos()
	})
	campo.AlEnfocar = func(dentro bool) {
		if !dentro {
			campo.PonerTexto(strconv.Itoa(b.trazo().opacidad))
		}
	}
	out := []fyne.CanvasObject{otro, b.conNombre("pdf.opacity", campo)}

	if slices.Contains(seRellenan, b.Herramienta) {
		fondo := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		if c, ok := tokens.ParseColor(e.relleno); ok {
			fondo = c
		}
		muestra := b.muestraQueAbre(fondo, e.relleno != "", "group.fill", hexDe(fondo), func(c string) {
			b.ponerTrazo(cambioDeTrazo{Relleno: &c})
		})
		nada := botonSimple(iconos.Cerrar, b.t("pdf.fill.none"), func() { b.ponerTrazo(cambioDeTrazo{Relleno: new("")}) })
		nada.FondoPulsado, nada.Pulsado = "selected", e.relleno == ""
		out = append(out, b.conNombre("group.fill", muestra, b.conPista(nada)))
	}
	if slices.Contains(conLinea, b.Herramienta) {
		ofrecidas := lineasPara(slices.Contains(seRizan, b.Herramienta))
		linea := p.selectorDeOpciones("border.style", ofrecidas, func(v string) { b.ponerTrazo(cambioDeTrazo{Linea: &v}) })
		linea.Elegida = max(cualDe(ofrecidas, e.linea), 0)
		out = append(out, container.New(ui.Margen{Izq: tema.Espacio(2)}, b.pista(linea, linea.Rotulo)))
	}
	return append(out, b.botonDeSeguir())
}

// lineasPara son las de una que se riza, o de una que no.
func lineasPara(seRiza bool) []opcion {
	if seRiza {
		return estilosDeLinea
	}
	return estilosDeLinea[:cualDe(estilosDeLinea, enNube)]
}

// selectorDeOpciones da el valor de la que se elige.
func (p *Pantalla) selectorDeOpciones(clave string, opciones []opcion, poner func(string)) *ui.Selector {
	nombres := make([]string, len(opciones))
	for i, o := range opciones {
		nombres[i] = p.t(o.clave)
	}
	s := ui.NuevoSelector(nombres, func(i int) { poner(opciones[i].valor) })
	s.Rotulo = p.t(clave)
	s.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
	s.Propio.Campo.Radio = tema.RadioMD
	return s
}

// conNombre es el `<label class="ml-2 flex items-center gap-1 text-xs">` de la cinta.
func (b *Barra) conNombre(clave string, objs ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: tema.Espacio(2)}, container.New(filaCentrada{hueco: tema.Espacio(1)},
		append([]fyne.CanvasObject{ui.NuevoRotulo(b.t(clave), tema.TextoXS, ui.Normal, "text-muted")}, objs...)...))
}

// muestraQueAbre es el `<input type="color">` de la web: enseña un color y, pulsada, deja
// elegir otro.
func (b *Barra) muestraQueAbre(c color.NRGBA, elegida bool, clave, hex string, f func(string)) fyne.CanvasObject {
	m := ui.NuevaMuestraColor(c, b.t(clave), func() { b.pant.elegirColor(b.t(clave), hex, f) })
	m.Lado, m.Elegida = ladoMuestraBarra, elegida
	var o fyne.CanvasObject = m
	if ui.EsTactil() {
		o = nuevaDianaMuestra(m)
	}
	return b.pista(o, b.t(clave))
}

func hexDe(c color.NRGBA) string {
	const cifras = "0123456789abcdef"
	out := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, x := range []uint8{c.R, c.G, c.B} {
		out[1+2*i], out[2+2*i] = cifras[x>>4], cifras[x&15]
	}
	return string(out)
}

// colorEscrito es «#22c55e» o «22c55e» en `#rrggbb`; vacío si no es un color.
func colorEscrito(s string) string {
	c, ok := editor.Hex("#" + strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if !ok {
		return ""
	}
	return hexDe(c)
}

// Los colores que se ofrecen de un golpe de vista: una fila de grises y los mismos siete
// tonos en oscuro, vivo y claro. Cualquier otro se escribe.
const columnasDeColor = 7

func coloresOfrecidos() []color.NRGBA {
	out := make([]color.NRGBA, 0, 4*columnasDeColor)
	for i := range columnasDeColor {
		g := uint8(255 * i / (columnasDeColor - 1)) //nolint:gosec // G115: de 0 a 255
		out = append(out, color.NRGBA{R: g, G: g, B: g, A: 255})
	}
	for _, luz := range []float64{0.32, 0.5, 0.75} {
		for _, tono := range []float64{0, 30, 50, 130, 190, 220, 285} {
			out = append(out, deHSL(tono, 0.8, luz))
		}
	}
	return out
}

func deHSL(tono, saturacion, luz float64) color.NRGBA {
	a := saturacion * min(luz, 1-luz)
	canal := func(n float64) uint8 {
		k := math.Mod(n+tono/30, 12)
		return uint8(math.Round(255 * (luz - a*max(-1, min(k-3, 9-k, 1)))))
	}
	return color.NRGBA{R: canal(0), G: canal(8), B: canal(4), A: 255}
}

// elegirColor deja elegir uno: de los que se ofrecen, o escrito.
func (p *Pantalla) elegirColor(titulo, actual string, f func(string)) {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		return
	}
	d := &ui.Dialogo{Talla: ui.DialogoSM}
	ancho := ui.AnchoCuerpoDialogo(d, c.Size())
	elegir := func(hex string) {
		if hex != "" {
			d.Cerrar()
			f(hex)
		}
	}
	muestras := make([]fyne.CanvasObject, 0, 4*columnasDeColor)
	for _, x := range coloresOfrecidos() {
		hex := hexDe(x)
		m := ui.NuevaMuestraColor(x, hex, func() { elegir(hex) })
		m.Lado, m.Elegida = tema.Espacio(7), hex == actual
		muestras = append(muestras, container.New(&dianaDe{lado: ui.SueloTactil(tema.Espacio(9))}, m))
	}
	campo := entradaDialogo("#22c55e", ancho)
	campo.PonerTexto(actual)
	campo.Rotulo = titulo
	si := ui.NuevoBoton(p.t("pdf.apply"), func() { elegir(colorEscrito(campo.Texto())) }).Con(ui.Primario, ui.TallaMD)
	campo.AlCambiar(func(s string) { si.Inerte = colorEscrito(s) == ""; si.Refresh() })
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		elegir(colorEscrito(campo.Texto()))
		return true
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		container.New(ui.Rejilla{Fijas: columnasDeColor}, muestras...), campo)
	d = ui.NuevoDialogo(titulo, cuerpo).Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
		ui.NuevoBoton(p.t("pdf.cancel"), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD), si))
	d.Mostrar(c)
}

// dianaDe centra su único hijo, a su medida, en un cuadro de ese lado.
type dianaDe struct{ lado float32 }

func (d *dianaDe) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(d.lado, d.lado) }

func (d *dianaDe) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
	objs[0].Resize(m)
}
