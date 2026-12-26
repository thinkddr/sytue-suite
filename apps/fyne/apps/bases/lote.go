// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Un trabajo de muchas filas (`lib/lote.ts`)
//
// El servicio no tiene escrituras en lote, así que es UNA petición por fila, en orden. Se
// cuenta por dónde va, se puede parar y al acabar se dice cuántas no salieron. Un fallo de
// una fila (ya no existe, la enlaza otra, su valor no vale) no para las demás; uno que
// daría lo mismo en todas (sesión caducada, sin permiso, sin red) sí, y lo que falta se
// cuenta como no hecho.

type avanceLote struct{ hechas, fallidas, total int }

type resultadoLote struct {
	avanceLote
	// err es el primer fallo, para decir por qué.
	err error
}

// faltan son las que ni se intentaron.
func (r resultadoLote) faltan() int { return r.total - r.hechas - r.fallidas }

// estadosDeFila son los de un fallo que es de esa fila y no de todas.
var estadosDeFila = []int{
	http.StatusBadRequest, http.StatusNotFound, http.StatusConflict,
	http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity,
}

func estadoDe(err error) int {
	if e, ok := errors.AsType[*api.Error](err); ok {
		return e.Status
	}
	return 0
}

func esDeLaFila(err error) bool { return slices.Contains(estadosDeFila, estadoDe(err)) }

// reintentosFreno es cuántas veces se repite lo que el freno de peticiones rechaza (429).
const reintentosFreno = 5

// reintentar hace una petición y, si el servicio dice que van demasiadas seguidas (429),
// espera y la repite. Va en cada petición y no en la fila: repetir una fila de varias
// celdas volvería a escribir las que ya estaban.
func reintentar(espera time.Duration, pedir func() error) error {
	for i := 0; ; i++ {
		err := pedir()
		if estadoDe(err) != http.StatusTooManyRequests || i >= reintentosFreno {
			return err
		}
		time.Sleep(espera)
	}
}

// pedir hace UNA petición de un trabajo largo: con su propio plazo, que el del trabajo
// entero no puede ser el de una petición, y con sus reintentos.
func (p *Pantalla) pedir(f func(ctx context.Context) error) error {
	return reintentar(p.esperaFreno, func() error {
		ctx, cancelar := p.ctx()
		defer cancelar()
		return f(ctx)
	})
}

func ejecutarLote[C any](cosas []C, hacer func(C) error, alAvanzar func(avanceLote), parado func() bool) resultadoLote {
	r := resultadoLote{avanceLote: avanceLote{total: len(cosas)}}
	for _, cosa := range cosas {
		if parado() {
			break
		}
		if err := hacer(cosa); err == nil {
			r.hechas++
		} else {
			r.fallidas++
			if r.err == nil {
				r.err = err
			}
			if !esDeLaFila(err) {
				break
			}
		}
		alAvanzar(r.avanceLote)
	}
	return r
}

// loteEnMarcha es el que se ve sobre la página: qué hace, por dónde va y su «Parar».
type loteEnMarcha struct {
	rotulo string
	avance avanceLote
	parado atomic.Bool
}

// conLote lanza un trabajo de muchas filas de la base abierta y, al acabar, llama a
// `luego` en el hilo de la interfaz (si la base sigue abierta). Salir de la base lo para:
// sin nadie delante no se sigue escribiendo.
//
// `hacer` corre en segundo plano: lo que cambie en la pantalla se guarda y se pone en
// `luego`, de una vez. Repintar la rejilla entera por cada una de trescientas filas la
// dejaría parada más tiempo que las propias peticiones.
func conLote[C any](p *Pantalla, rotulo string, cosas []C, hacer func(C) error, luego func(resultadoLote)) {
	b := p.abierta
	if b == nil || b.lote != nil {
		return // uno a la vez: dos a la vez se pisarían las filas y la cuenta
	}
	if len(cosas) == 0 {
		luego(resultadoLote{})
		return
	}
	l := &loteEnMarcha{rotulo: rotulo, avance: avanceLote{total: len(cosas)}}
	b.lote = l
	b.Fallo, b.Estado, b.Aviso = "", "", ""
	p.Repintar()
	p.fondo(func() {
		r := ejecutarLote(cosas, hacer, func(a avanceLote) {
			enHilo(func() {
				l.avance = a
				if b.lote == l && b.lineaLote != nil {
					b.lineaLote.Texto = p.cuentaDeLote(l)
					b.lineaLote.Refresh()
					b.barraLote.Fraccion = float64(a.hechas+a.fallidas) / float64(a.total)
					b.barraLote.Refresh()
				}
			})
		}, l.parado.Load)
		enHilo(func() {
			b.lote, b.lineaLote, b.barraLote = nil, nil, nil
			if p.abierta == b {
				b.Aviso = p.balance(r) // aunque ya se mire otra tabla: `luego` puede no llegar a decirlo
				luego(r)
				p.Repintar()
			}
		})
	})
}

func (p *Pantalla) cuentaDeLote(l *loteEnMarcha) string {
	return p.t("batch.progress", i18n.Vars{"n": l.avance.hechas + l.avance.fallidas, "total": l.avance.total})
}

// balance es lo que hay que decir de un resultado, o "" si todo salió.
func (p *Pantalla) balance(r resultadoLote) string {
	if r.fallidas == 0 && r.faltan() == 0 {
		return ""
	}
	porque := ""
	if r.err != nil {
		porque = p.mensajeDeError(r.err)
	}
	if r.total == 1 {
		return porque // de una sola cosa basta el porqué
	}
	cuenta := p.t("batch.result", i18n.Vars{"done": r.hechas, "failed": r.fallidas, "left": r.faltan()})
	return juntar(cuenta, porque)
}

// juntar son las frases que dicen algo, una detrás de otra.
func juntar(frases ...string) string {
	return strings.Join(slices.DeleteFunc(frases, func(s string) bool { return s == "" }), " ")
}

// ponerLote enseña (o quita) la tarjeta del trabajo en marcha. Con una sola cosa no hay
// nada que contar ni que parar.
func (p *Pantalla) ponerLote() {
	if p.capaLote == nil {
		return
	}
	p.capaLote.Objects = nil
	if b := p.abierta; b != nil && b.lote != nil && b.lote.avance.total > 1 {
		p.capaLote.Objects = []fyne.CanvasObject{p.objetoLote(b, b.lote)}
	}
	p.capaLote.Refresh()
}

// objetoLote es `AvanceDeLote` (Lotes.tsx): qué se hace, por dónde va y «Parar».
func (p *Pantalla) objetoLote(b *Base, l *loteEnMarcha) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	que := ui.NuevoRotulo(l.rotulo, tema.TextoSM, ui.Normal, "text")
	que.Truncar = true
	b.lineaLote = ui.NuevoRotulo(p.cuentaDeLote(l), tema.TextoSM, ui.Normal, "text-muted")
	b.barraLote = ui.NuevaBarraProgreso(l.rotulo, float64(l.avance.hechas+l.avance.fallidas)/float64(l.avance.total))
	parar := botonSM(p.t("batch.stop"), ui.Secundario, func() { l.parado.Store(true) })
	return caja(tema.Color("surface", v), tema.RadioLG, tema.Espacio(3), v,
		container.New(extremos{Hueco: tema.Espacio(3), Centro: true},
			container.New(ui.Columna{Hueco: tema.Espacio(1.5)},
				container.New(extremos{Hueco: tema.Espacio(2)}, que, b.lineaLote), b.barraLote),
			parar))
}

// abajoAlCentro es `fixed inset-x-4 bottom-4 mx-auto max-w-*`: su hijo, abajo y centrado.
type abajoAlCentro struct{ Max, Margen float32 }

func (abajoAlCentro) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (a abajoAlCentro) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		ancho, alto := max(min(t.Width-2*a.Margen, a.Max), 0), o.MinSize().Height
		o.Move(fyne.NewPos((t.Width-ancho)/2, t.Height-a.Margen-alto))
		o.Resize(fyne.NewSize(ancho, alto))
	}
}
