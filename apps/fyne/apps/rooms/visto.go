// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Visto» en un directo: bajo TU último mensaje, cuando la otra persona ya lo ha leído, o
// «Visto por N» en uno de grupo. Es el `seenReceipt` de ChatApp.tsx.

// CadaVisto es el `useSondeo(refrescarReceipts, 15_000)`: no hay trama que avise de que
// alguien ha leído. Solo con un directo abierto y la app a la vista.
const CadaVisto = 15 * time.Second

// ConVisto lo cumple el servicio que sabe hasta cuándo ha leído cada persona (`api.Rooms`).
// Sytue Office no reparte lecturas, y sin él no se dice nada.
type ConVisto interface {
	Receipts(ctx context.Context, canal string) ([]api.RoomsReceipt, error)
}

// VistoPor dice cuál es el último mensaje propio ya confirmado y cuánta gente lo ha leído.
func VistoPor(ms []Mensaje, leidos []api.RoomsReceipt) (indice, personas int) {
	for i, m := range slices.Backward(ms) {
		if !m.Mio || m.Enviando || m.Fallido {
			continue
		}
		for _, r := range leidos {
			if r.LastReadAt != nil && !r.LastReadAt.Before(m.Creado) {
				personas++
			}
		}
		return i, personas
	}
	return -1, 0
}

// ponerVisto deja el rótulo en su mensaje, con lo último que se sabe.
func (sa *Sala) ponerVisto(ms []Mensaje) {
	i, n := VistoPor(ms, sa.leidos)
	if n == 0 {
		return
	}
	ms[i].Visto = sa.P.T.T("message.seen", nil)
	if j := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == sa.abierto }); j >= 0 && len(sa.canales[j].Peers) > 1 {
		ms[i].Visto = sa.P.T.T("message.seenBy", i18n.Vars{"count": n})
	}
}

// abrirVisto empieza de cero con la conversación recién abierta.
func (sa *Sala) abrirVisto() {
	sa.leidos = nil
	sa.refrescarVisto()
}

func (sa *Sala) pararSondeoVisto() {
	if sa.pararVisto != nil {
		sa.pararVisto()
		sa.pararVisto = nil
	}
}

// refrescarVisto lo pregunta y se vuelve a programar. Un fallo deja lo que se sabía, y sin
// nada nuevo no se repinta.
func (sa *Sala) refrescarVisto() {
	sa.pararSondeoVisto()
	s, ok := sa.S.(ConVisto)
	canal := sa.abierto
	if !ok || !sa.esDirecto(canal) || sa.enFondo {
		return
	}
	pedir(sa, func(ctx context.Context) ([]api.RoomsReceipt, error) { return s.Receipts(ctx, canal) },
		func(rs []api.RoomsReceipt, err error) {
			if canal != sa.abierto {
				return
			}
			if h := sa.P.Canal.Historial; err == nil {
				_, antes := VistoPor(h.Mensajes, sa.leidos)
				sa.leidos = rs
				if _, ahora := VistoPor(h.Mensajes, rs); ahora != antes && h.Estado == Listo {
					sa.pintarMensajes()
					h.Refresh()
				}
			}
			if !sa.enFondo {
				sa.pararSondeoVisto()
				sa.pararVisto = sa.Esperar(CadaVisto, sa.refrescarVisto)
			}
		})
}

// ---- En la fila ----

// AireVisto es su `mt-0.5`.
var AireVisto = tema.Espacio(0.5)

func (f *FilaMensaje) montarVisto() {
	if f.Mensaje.Visto == "" {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f.visto = ui.Texto(f.Mensaje.Visto, escalonMeta, ui.Normal, tema.Color("text-subtle", v))
	f.objetos = append(f.objetos, f.visto)
}

func (f *FilaMensaje) altoVisto() float32 {
	if f.visto == nil {
		return 0
	}
	return AireVisto + escalonMeta.Linea
}

// colocarVisto lo pone a la derecha de la columna del texto (`text-right`), bajo todo lo demás.
func (f *FilaMensaje) colocarVisto(y float32) {
	if f.visto == nil {
		return
	}
	_, _, canalon := f.aires()
	ancho := ui.Medir(f.visto.Text, escalonMeta, ui.Normal).Width
	ui.ColocarTexto(f.visto, escalonMeta, f.ancho-canalon-ancho, y+AireVisto)
}
