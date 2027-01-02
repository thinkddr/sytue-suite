// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Las medidas de FieldGroup (Form.tsx):
//
//	grupo     `flex flex-col gap-1.5`                                hoja
//	rótulo    `text-sm font-semibold text-text`                      hoja
//	asterisco `text-danger-text ml-0.5`, en la letra del rótulo       hoja
//	ayuda     `text-xs text-text-muted`                              hoja
//	error     `flex items-start gap-1 text-xs text-danger-text`,     hoja
//	          con el `<Icon name="danger" size={14}>` delante
var (
	// HuecoGrupoCampo es el `gap-1.5` entre el rótulo, el control y la ayuda.
	HuecoGrupoCampo = tema.Espacio(1.5)
	// MargenAsterisco es el `ml-0.5` del asterisco de «obligatorio».
	MargenAsterisco = tema.Espacio(0.5)
	// HuecoLineaError es el `gap-1` entre el icono y el texto de un error.
	HuecoLineaError = tema.Espacio(1)
)

// LadoIconoError es el `size={14}` del icono de un error de campo.
const LadoIconoError float32 = 14

// GrupoCampo es FieldGroup de Form.tsx: el rótulo del campo —con el asterisco rojo si
// es obligatorio—, el control debajo y, si los hay, la ayuda o el error. El error gana
// a la ayuda, como en la web (`help && !error`).
//
// El «(obligatorio)» que la web añade en `sr-only` no se escribe: es para el lector de
// pantalla, y aquí lo lleva el nombre accesible del control.
func GrupoCampo(rotulo string, obligatorio bool, control fyne.CanvasObject, ayuda, err string) *fyne.Container {
	cabeza := fyne.CanvasObject(NuevoRotulo(rotulo, tema.TextoSM, SemiNegrita, "text"))
	if obligatorio {
		cabeza = container.New(Fila{Hueco: MargenAsterisco}, cabeza,
			NuevoRotulo("*", tema.TextoSM, SemiNegrita, "danger-text"))
	}
	hijos := []fyne.CanvasObject{cabeza, control}
	switch {
	case err != "":
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		hijos = append(hijos, container.New(&errorCampo{},
			iconos.Trazo(iconos.Peligro, LadoIconoError, "danger-text", v).Objeto(),
			NuevoParrafo(err, tema.TextoXS, Normal, "danger-text", v)))
	case ayuda != "":
		// El `<p class="text-xs">` de FieldGroup: parte en el ancho del campo y no lo
		// ensancha. Un rótulo de una línea empujaba la columna fuera de su diálogo.
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		hijos = append(hijos, container.New(&ayudaCampo{}, NuevoParrafo(ayuda, tema.TextoXS, Normal, "text-muted", v)))
	}
	return container.New(Columna{Hueco: HuecoGrupoCampo}, hijos...)
}

// ayudaCampo es el sitio de la ayuda: sin ancho (0 de mínimo, como un `<p>` que no
// ensancha su columna) y de alto las líneas en las que parte AL ANCHO que tenga. Antes
// de colocarse, una línea: un párrafo sin colocar se mide a 1 px, una palabra por línea,
// y el formulario entero pedía de más hasta el primer reparto.
type ayudaCampo struct{ ancho float32 }

func (a *ayudaCampo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	ancho := a.ancho
	if ancho <= 0 {
		ancho = math.MaxFloat32
	}
	return fyne.NewSize(0, AltoA(objs[0], ancho))
}

func (a *ayudaCampo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return AltoA(objs[0], ancho)
}

func (a *ayudaCampo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if t.Width > 0 {
		a.ancho = t.Width
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width, AltoA(objs[0], t.Width)))
}

// errorCampo es el sitio del error, con las mismas reglas que ayudaCampo: parte en el ancho
// del campo y no lo ensancha. El icono se queda con la primera línea (`items-start`). Era un
// rótulo de una línea, y en un teléfono el final del error quedaba fuera del diálogo.
type errorCampo struct{ ancho float32 }

// sangriaError es donde empieza el texto: tras el icono y su hueco.
var sangriaError = LadoIconoError + HuecoLineaError

func (e *errorCampo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	ancho := e.ancho
	if ancho <= 0 {
		ancho = math.MaxFloat32
	}
	return fyne.NewSize(0, e.AltoCon(objs, ancho))
}

func (e *errorCampo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return AltoA(objs[1], max(ancho-sangriaError, 1))
}

func (e *errorCampo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if t.Width > 0 {
		e.ancho = t.Width
	}
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, max((tema.TextoXS.Linea-m.Height)/2, 0)))
	objs[0].Resize(m)
	objs[1].Move(fyne.NewPos(sangriaError, 0))
	objs[1].Resize(fyne.NewSize(max(t.Width-sangriaError, 0), e.AltoCon(objs, t.Width)))
}

// LineaError es el `<p role="alert">` de un campo con error: el icono de peligro de 14
// y el texto `text-xs` en `danger-text`, centrados en la línea.
func LineaError(texto string) *fyne.Container {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	icono := iconos.Trazo(iconos.Peligro, LadoIconoError, "danger-text", v).Objeto()
	return container.New(filaCentrada{Hueco: HuecoLineaError}, icono,
		NuevoRotulo(texto, tema.TextoXS, Normal, "danger-text"))
}

// LineaErrorA es LineaError en un hueco de `ancho`: si el texto no cabe en una línea se
// parte en las de debajo, como el `<p>` de la web, y el icono queda con la primera línea
// (`items-start`). Con un ancho que no se sabe (0), o si cabe, es LineaError. El aviso
// de una pregunta («Ya hay una hoja llamada…») no cabía en el diálogo de 390.
func LineaErrorA(texto string, ancho float32) *fyne.Container {
	sangria := LadoIconoError + HuecoLineaError
	if ancho <= 0 || Medir(texto, tema.TextoXS, Normal).Width+sangria <= ancho {
		return LineaError(texto)
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	icono := iconos.Trazo(iconos.Peligro, LadoIconoError, "danger-text", v).Objeto()
	p := NuevoParrafo(texto, tema.TextoXS, Normal, "danger-text", v).A(ancho - sangria)
	return container.New(&errorPartido{texto: p}, icono, p)
}

// errorPartido coloca el icono de un error a la izquierda, con la PRIMERA línea del
// párrafo partido que va a su derecha: el `items-start` y el `mt-[calc((1lh-14px)/2)]`
// del icono en FieldGroup (Form.tsx). Centrado en el bloque, con un error de tres líneas
// flotaba frente a la segunda.
type errorPartido struct{ texto *Parrafo }

func (e *errorPartido) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(LadoIconoError+HuecoLineaError+e.texto.Ancho, AltoParrafo(e.texto, e.texto.Ancho))
}

func (e *errorPartido) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, max((tema.TextoXS.Linea-m.Height)/2, 0)))
	objs[0].Resize(m)
	objs[1].Move(fyne.NewPos(LadoIconoError+HuecoLineaError, 0))
	objs[1].Resize(MedidaParrafo(e.texto, e.texto.Ancho))
}

// filaCentrada es `flex items-center gap-*`: cada hijo a su tamaño, en fila y centrado
// en vertical en la más alta.
type filaCentrada struct{ Hueco float32 }

var _ fyne.Layout = filaCentrada{}

func (f filaCentrada) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return Fila{Hueco: f.Hueco}.MinSize(objs)
}

func (f filaCentrada) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var x float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width + f.Hueco
	}
}
