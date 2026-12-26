// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El mensaje de estado propio dentro de un menú: lo usan el de cuenta de todas las apps y
// el de «tu estado» de Sytue Rooms, porque es UN estado. Quién lo guarda y cuándo se
// quita solo lo lleva la sesión (`sesion.Suite.PonerEstado`).

// Caducidad es `StatusExpiry` de estado.ts: la opción de «Quitar dentro de».
type Caducidad int

// Las cinco, en el orden de `EXPIRY_OPTIONS`.
const (
	NoCaduca Caducidad = iota
	Caduca30m
	Caduca1h
	CaducaHoy
	CaducaSemana
)

var clavesCaducidad = [...]string{"never", "30m", "1h", "today", "week"}

// CaducaEn es `expiryAt`: cuándo se borra el estado, o el cero si no caduca. «Hoy» es la
// próxima medianoche local y «esta semana», la medianoche del lunes que viene.
func CaducaEn(c Caducidad, ahora time.Time) time.Time {
	switch c {
	case Caduca30m:
		return ahora.Add(30 * time.Minute)
	case Caduca1h:
		return ahora.Add(time.Hour)
	case CaducaHoy, CaducaSemana:
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day()+1, 0, 0, 0, 0, ahora.Location())
		for c == CaducaSemana && fin.Weekday() != time.Monday {
			fin = fin.AddDate(0, 0, 1)
		}
		return fin
	case NoCaduca:
	}
	return time.Time{}
}

// maxRunasEstado es el `maxLength={100}` del campo.
const maxRunasEstado = 100

// BloqueEstado es la etiqueta (`.sytue-label font-medium`), la caja, «Quitar dentro de»
// con su selector y la fila de «Quitar» y «Guardar», con el `px-3 py-1.5` de los demás
// textos del menú.
type BloqueEstado struct {
	widget.BaseWidget

	t       *i18n.Translator
	actual  string
	caja    *Entrada
	plazo   *Selector
	quitar  *Enlace
	guarda  *Boton
	fallo   *PistaCampo
	columna *fyne.Container

	// AlGuardar recibe el texto y la caducidad; «Quitar» manda el texto vacío.
	AlGuardar func(texto string, c Caducidad)
}

var _ fyne.Widget = (*BloqueEstado)(nil)

// NuevoBloqueEstado crea el bloque con el estado vigente en la caja.
func NuevoBloqueEstado(t *i18n.Translator, actual string, alGuardar func(string, Caducidad)) *BloqueEstado {
	b := &BloqueEstado{t: t, AlGuardar: alGuardar}
	b.ExtendBaseWidget(b)
	b.caja = NuevaEntrada(t.T("account.status.placeholder", nil))
	b.caja.Rotulo = t.T("account.status", nil)
	b.caja.AlCambiar(func(s string) {
		if r := []rune(s); len(r) > maxRunasEstado {
			b.caja.PonerTexto(string(r[:maxRunasEstado]))
		}
	})
	b.caja.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
			b.guardar()
			return true
		}
		return false
	}
	opciones := make([]string, len(clavesCaducidad))
	for i, k := range clavesCaducidad {
		opciones[i] = t.T("account.status.expiry."+k, nil)
	}
	b.plazo = NuevoSelector(opciones, nil)
	b.plazo.Rotulo = t.T("account.status.clearAfter", nil)
	b.quitar = NuevoEnlace(t.T("account.status.clear", nil), tema.TextoXS, Normal, "text-subtle", func() { b.mandar("", NoCaduca) })
	b.quitar.Boton, b.quitar.Subrayado = true, true
	b.guarda = NuevoBoton(t.T("ui.save", nil), b.guardar).Con(Primario, TallaSM)
	b.fallo = NuevaPistaCampo("").ConTono(AyudaPeligro)
	b.fallo.Hide()

	etiqueta := func(clave string) fyne.CanvasObject {
		return NuevoRotulo(t.T(clave, nil), tema.TextoXS, Medio, "text-muted")
	}
	b.columna = container.New(Columna{Hueco: tema.Espacio(2)},
		container.New(Columna{Hueco: tema.Espacio(1)}, etiqueta("account.status"), b.caja),
		container.New(Columna{Hueco: tema.Espacio(1)}, etiqueta("account.status.clearAfter"), b.plazo),
		b.fallo,
		container.NewBorder(nil, nil, b.quitar, b.guarda))
	b.Poner(actual)
	return b
}

// Caja es la del texto.
func (b *BloqueEstado) Caja() *Entrada { return b.caja }

// Plazo es el selector de la caducidad.
func (b *BloqueEstado) Plazo() *Selector { return b.plazo }

// Poner dice cuál es el estado vigente. Lo que se esté escribiendo no se pisa.
func (b *BloqueEstado) Poner(actual string) {
	if b.caja.Texto() == b.actual {
		b.caja.PonerTexto(actual)
	}
	b.actual = actual
	if actual == "" {
		b.quitar.Hide()
	} else {
		b.quitar.Show()
	}
}

// PonerFallo dice bajo los campos por qué no se ha guardado; "" lo quita.
func (b *BloqueEstado) PonerFallo(texto string) {
	b.fallo.Texto = texto
	b.fallo.Refresh()
	if texto == "" {
		b.fallo.Hide()
	} else {
		b.fallo.Show()
	}
	b.Refresh()
}

func (b *BloqueEstado) guardar() {
	b.mandar(strings.TrimSpace(b.caja.Texto()), Caducidad(max(b.plazo.Elegida, 0)))
}

func (b *BloqueEstado) mandar(texto string, c Caducidad) {
	if b.AlGuardar != nil {
		b.AlGuardar(texto, c)
	}
}

// CreateRenderer monta la columna con su `px-3 py-1.5`.
func (b *BloqueEstado) CreateRenderer() fyne.WidgetRenderer { return &bloqueEstadoRenderer{b: b} }

type bloqueEstadoRenderer struct{ b *BloqueEstado }

func (r *bloqueEstadoRenderer) MinSize() fyne.Size {
	m := r.b.columna.MinSize()
	return fyne.NewSize(m.Width+2*tema.Espacio(3), m.Height+2*tema.Espacio(1.5))
}

func (r *bloqueEstadoRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.b.columna} }
func (r *bloqueEstadoRenderer) Destroy()                     {}

func (r *bloqueEstadoRenderer) Layout(t fyne.Size) {
	r.b.columna.Move(fyne.NewPos(tema.Espacio(3), tema.Espacio(1.5)))
	r.b.columna.Resize(fyne.NewSize(max(t.Width-2*tema.Espacio(3), 0), max(t.Height-2*tema.Espacio(1.5), 0)))
}

func (r *bloqueEstadoRenderer) Refresh() { r.Layout(r.b.Size()) }
