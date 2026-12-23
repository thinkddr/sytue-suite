// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Qué sello se pone: uno de los de siempre, uno propio o el que se escriba, con la fecha y
// el nombre si se quiere. El texto va dentro del PDF, así que sale en el idioma de quien
// sella; los propios se quedan en este dispositivo. Es `DialogoDeSello.tsx`.

// sellosListos son los de cualquier oficina, con palabras del catálogo.
var sellosListos = []string{"pdf.stamp.default", "pdf.stamp.draft", "pdf.stamp.confidential", "pdf.stamp.paid"}

type dialogoSello struct {
	dialogoDePaginas
	listo                         func(string)
	texto                         *ui.Entrada
	conFecha, conNombre, recordar bool
	ahora                         time.Time
}

// pedirSello pregunta cuál y lo da ya compuesto; cerrar no llama a nada.
func (p *Pantalla) pedirSello(listo func(texto string)) {
	p.montarDialogo(p.t("pdf.tool.stamp"), ui.DialogoSM, func(a *dialogoAbierto) pintaDialogo {
		d := &dialogoSello{dialogoDePaginas: dialogoDePaginas{a: a}, listo: listo, ahora: time.Now()}
		d.texto = entradaDialogo("", 0)
		d.texto.Rotulo = p.t("pdf.dialog.capas.text")
		d.texto.PonerTexto(p.t("pdf.stamp.default"))
		d.texto.AlCambiar(func(s string) {
			if letras := []rune(s); len(letras) > largoDeSello {
				d.texto.PonerTextoAlFinal(string(letras[:largoDeSello])) // que vuelve a pasar por aquí
				return
			}
			a.rehacer()
		})
		return d.vista
	})
}

// sellosPropios son los guardados, si se dejan leer.
func (p *Pantalla) sellosPropios() []string {
	var lista []string
	_ = json.Unmarshal([]byte(p.leerGuardado(claveSellos)), &lista)
	return lista
}

func (p *Pantalla) ponerSellosPropios(lista []string) {
	p.guardarJSON(claveSellos, lista, len(lista) == 0)
}

func (d *dialogoSello) completo() string {
	nombre, fecha := "", ""
	if d.conNombre {
		nombre = d.a.p.Autor
	}
	if d.conFecha {
		fecha = i18n.FormatDate(i18n.Locale(d.a.p.Idioma), d.ahora)
	}
	return textoDeSello(strings.TrimSpace(d.texto.Texto()), nombre, fecha)
}

func (d *dialogoSello) poner() {
	texto := strings.TrimSpace(d.texto.Texto())
	if texto == "" {
		return
	}
	if d.recordar {
		d.a.p.ponerSellosPropios(guardarSello(d.a.p.sellosPropios(), texto))
	}
	completo := d.completo()
	d.a.cerrar()
	d.listo(completo)
}

func (d *dialogoSello) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.texto.Ancho = ancho
	listos := make([]string, len(sellosListos))
	for i, k := range sellosListos {
		listos[i] = a.t(k)
	}
	propios := a.p.sellosPropios()
	var fichas []fyne.CanvasObject
	for _, s := range listos {
		fichas = append(fichas, d.ficha(s, ancho, nil))
	}
	for _, s := range propios {
		if slices.Contains(listos, s) {
			continue
		}
		fichas = append(fichas, d.ficha(s, ancho, func() {
			a.p.ponerSellosPropios(slices.DeleteFunc(slices.Clone(propios), func(x string) bool { return x == s }))
			a.rehacer()
		}))
	}
	casilla := func(clave string, v *bool) fyne.CanvasObject {
		return casillaDeDialogo(a.t(clave), *v, ancho, func(x bool) { *v = x; a.rehacer() })
	}
	d.pie(a.t("pdf.stamp.place"), strings.TrimSpace(d.texto.Texto()) == "", d.poner)
	return d.montar(
		container.New(&filaQueEnvuelve{hueco: tema.Espacio(1.5), huecoY: tema.Espacio(1.5), ancho: ancho}, fichas...),
		etiquetado(a.t("pdf.dialog.capas.text"), ancho, d.texto),
		casilla("pdf.stamp.withDate", &d.conFecha),
		casilla("pdf.stamp.withName", &d.conNombre),
		casilla("pdf.stamp.remember", &d.recordar),
		muestraDeSello(d.completo(), ancho),
	)
}

// ficha es un sello que elegir; los propios llevan el aspa que los olvida.
func (d *dialogoSello) ficha(s string, ancho float32, olvidar func()) fyne.CanvasObject {
	alto := ui.SueloTactil(tema.Espacio(8))
	b := NuevaAccion(s, func() { d.texto.PonerTexto(s); d.a.rehacer() }).ConBorde()
	b.Peso, b.Radio, b.Alto = ui.Normal, tema.RadioMD, alto
	if d.texto.Texto() == s {
		b.Fondo, b.FondoEncima = "selected", ""
	}
	if olvidar == nil {
		cabeEn(b, ancho)
		return b
	}
	cabeEn(b, ancho-alto)
	aspa := botonBarra(iconos.Cerrar, d.a.p.tv("pdf.stamp.forget", i18n.Vars{"name": s}), alto, 14, olvidar)
	return container.New(ui.Fila{}, b, aspa)
}

// cabeEn reparte en renglones el rótulo que no cabe en una línea de ese ancho.
func cabeEn(b *Accion, ancho float32) {
	if b.MinSize().Width <= ancho {
		return
	}
	alto := b.Alto
	b.Envuelto, b.Ancho, b.Alto = true, ancho, 0
	if b.MinSize().Height < alto {
		b.Alto = alto
	}
}

// muestraDeSello enseña cómo va a quedar escrito.
func muestraDeSello(texto string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := tema.Espacio(2)
	tinta := tema.Color("danger-text", v)
	tinta.A = 102 // `border-danger-text/40`
	borde := canvas.NewRectangle(color.Transparent)
	borde.StrokeColor, borde.StrokeWidth, borde.CornerRadius = tinta, 2, tema.RadioMD
	parrafo := ui.NuevoParrafo(texto, tema.TextoSM, ui.SemiNegrita, "text", v).A(ancho - 2*m)
	parrafo.PartirPalabras, parrafo.Alineacion = true, fyne.TextAlignCenter
	return container.NewStack(borde, container.New(ui.Margen{Izq: m, Arr: tema.Espacio(1.5), Der: m, Abj: tema.Espacio(1.5)}, parrafo))
}
