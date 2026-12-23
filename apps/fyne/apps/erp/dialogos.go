// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Lo que comparten los diálogos del ERP que se rehacen con cada cambio.

// dialogoVivo es un diálogo cuyo cuerpo y pie se vuelven a armar enteros al cambiar algo:
// los campos que se teclean viven fuera, en quien lo abre, y no pierden el foco.
type dialogoVivo struct {
	*ui.Dialogo

	// Cuerpo recibe el ancho que tiene; Pie son sus acciones, la principal la última.
	Cuerpo func(v tema.Variante, ancho float32) fyne.CanvasObject
	Pie    func() []fyne.CanvasObject

	p      *Pantalla
	cuerpo vivo
}

// nuevoDialogoVivo lo prepara y no lo enseña: eso es `abrir`.
func (p *Pantalla) nuevoDialogoVivo(titulo string, talla ui.TallaDialogo) *dialogoVivo {
	x := &dialogoVivo{p: p, cuerpo: nuevoVivo(canvas.NewRectangle(color.NRGBA{}))}
	x.Dialogo = ui.NuevoDialogo(titulo, x.cuerpo.c).Con(talla, nil)
	x.RotuloCerrar = p.t("ui.close")
	return x
}

func (x *dialogoVivo) pintar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := anchoCuerpoDialogo(x.Talla, x.p.Ventana.Width)
	x.cuerpo.poner(ui.AlAncho(ancho, x.Cuerpo(v, ancho)))
	if x.Pie != nil {
		x.CambiarPie(container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, x.Pie()...))
	}
	x.Recolocar()
}

func (x *dialogoVivo) abrir() {
	x.pintar()
	x.Mostrar(x.p.lienzo)
}

// alIntro es el `onSubmit` de un formulario de un campo: Intro hace `f`.
func alIntro(f func()) func(*fyne.KeyEvent) bool {
	return func(e *fyne.KeyEvent) bool {
		if e.Name != fyne.KeyReturn && e.Name != fyne.KeyEnter {
			return false
		}
		f()
		return true
	}
}

func varianteActual() tema.Variante { return tema.De(fyne.CurrentApp().Settings().ThemeVariant()) }

// columna apila bloques en un diálogo, cada uno con el alto que pide a su ancho.
func columna(hueco float32, hijos ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: hueco}, hijos...)
}

// altoFijo es un hueco con el alto ya calculado: el hijo lo llena.
type altoFijo float32

func (a altoFijo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, float32(a)) }

func (altoFijo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.Position{})
		o.Resize(t)
	}
}

// avisoEn es el `InlineHelp` a un ancho dado.
func avisoEn(texto string, tono ui.TonoAyuda, ancho float32) fyne.CanvasObject {
	a := ui.NuevaAyudaEnLinea(texto).ConTono(tono)
	return container.New(altoFijo(ui.AltoAyudaEnLinea(a, ancho)), a)
}

// parrafoEn es un texto que se parte a ese ancho.
func parrafoEn(texto string, escalon tema.Escalon, peso ui.Peso, tinta string, v tema.Variante, ancho float32) fyne.CanvasObject {
	return ui.NuevoParrafo(texto, escalon, peso, tinta, v).A(ancho)
}

// notaEn es la letra pequeña de un diálogo: `text-text-muted text-xs`.
func notaEn(texto string, v tema.Variante, ancho float32) fyne.CanvasObject {
	return parrafoEn(texto, tema.TextoXS, ui.Normal, "text-muted", v, ancho)
}

// flujo es `flex flex-wrap items-center gap-2` a un ancho dado.
func flujo(ancho float32, hijos ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Flujo{Hueco: HuecoCabecera, Ancho: ancho}, hijos...)
}

// cajaCon es `border-border rounded border` con su fondo y su margen.
func cajaCon(fondo color.NRGBA, radio, margen float32, v tema.Variante, contenido fyne.CanvasObject) fyne.CanvasObject {
	r := canvas.NewRectangle(fondo)
	r.CornerRadius, r.StrokeWidth, r.StrokeColor = radio, tema.Borde, tema.Color("border", v)
	m := margen + tema.Borde
	return container.New(encimaDe{}, r, container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, contenido))
}

// encimaDe superpone los hijos y mide por el mayor: un `NewStack` no sabe el alto de un
// texto repartido a su ancho.
type encimaDe struct{}

func (encimaDe) MinSize(objs []fyne.CanvasObject) (t fyne.Size) {
	for _, o := range objs {
		t = t.Max(o.MinSize())
	}
	return t
}

func (encimaDe) AltoCon(objs []fyne.CanvasObject, ancho float32) (h float32) {
	for _, o := range objs {
		h = max(h, ui.AltoA(o, ancho))
	}
	return h
}

func (encimaDe) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.Position{})
		o.Resize(t)
	}
}

// conAire deja una fila de una línea en `alto`, con lo que sobra repartido arriba y abajo: ni
// se pega al filete ni se queda en lo alto de sus 44 px.
func conAire(alto float32, e tema.Escalon, o fyne.CanvasObject) fyne.CanvasObject {
	aire := max((alto-e.Linea)/2, 0)
	return container.New(ui.Margen{Arr: aire, Abj: aire}, o)
}

// conSangria aparta el hijo de la izquierda.
func conSangria(izq float32, o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: izq}, o)
}

// listaConFiletes es `divide-y`: las filas con un filete entre ellas.
func listaConFiletes(v tema.Variante, filas ...fyne.CanvasObject) fyne.CanvasObject {
	hijos := make([]fyne.CanvasObject, 0, 2*len(filas))
	for i, f := range filas {
		if i > 0 {
			d := canvas.NewRectangle(tema.Color("border", v))
			d.SetMinSize(fyne.NewSize(0, tema.Borde))
			hijos = append(hijos, d)
		}
		hijos = append(hijos, f)
	}
	return columna(0, hijos...)
}

// extremos pone `izq` elástico y `der` pegado a la derecha, centrados: la fila «texto …
// importe» de casi todos estos diálogos.
func extremos(ancho float32, izq func(ancho float32) fyne.CanvasObject, der ...fyne.CanvasObject) fyne.CanvasObject {
	libre := ancho
	for _, o := range der {
		libre -= o.MinSize().Width + HuecoCabecera
	}
	hijos := append([]fyne.CanvasObject{ui.AlAncho(max(libre, 0), izq(max(libre, 0)))}, der...)
	return container.New(ui.FilaAuto{Hueco: HuecoCabecera, Derecha: 1}, hijos...)
}
