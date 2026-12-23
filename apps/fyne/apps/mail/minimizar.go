// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El redactor a un lado (`BarraMinimizada` de ComposeModal.tsx)
//
// Minimizar esconde el diálogo sin soltar la redacción: `b.redaccion` sigue siendo la misma,
// con su autoguardado, y el resto de Mail se usa igual. Al pie queda una pestaña con el
// asunto que lo devuelve entero. Abrir otro redactor sigue el camino de siempre: guarda este
// y lo cierra.

// Medidas de la pestaña: `h-12 min-w-56 max-w-80`, y en el teléfono encima de la barra de
// abajo (`bottom: 1rem + 4.5rem`).
const (
	altoMinimizado     float32 = 12 * 0.25 * tema.Rem
	anchoMinMinimizado float32 = 56 * 0.25 * tema.Rem
	anchoMaxMinimizado float32 = 80 * 0.25 * tema.Rem
	sobreBarraMovil    float32 = 4.5 * tema.Rem
)

// redactando dice si hay un redactor delante. El minimizado no lo está: los atajos y lo que
// se suelta son del buzón.
func (b *Buzon) redactando() bool { return b.redaccion != nil && !b.redaccion.minimizada }

// sePuedeMinimizar: con un envío en marcha o sin confirmar, el redactor no se aparta; hay
// algo que decidir en él.
func (rd *redaccion) sePuedeMinimizar() bool {
	return !rd.enviando && (rd.privado == nil || rd.privado.outgoing == nil)
}

func (b *Buzon) minimizar(rd *redaccion) {
	if !b.redaccionVigente(rd) || rd.minimizada || !rd.sePuedeMinimizar() {
		return
	}
	rd.minimizada = true
	rd.d.Cerrar()
	t := b.P.T
	asunto := cmp.Or(strings.TrimSpace(rd.r.B.Asunto), t.T("compose.newTitle", nil))
	pestana := ui.NuevoBoton(asunto, func() { b.restaurarRedactor(rd) }).Con(ui.Secundario, ui.TallaMD)
	pestana.Rotulo = t.T("compose.restore", i18n.Vars{"subject": asunto})
	pestana.Icono, pestana.AlInicio = iconos.ChevronArriba, true
	b.P.Minimizado(pestana)
	// El foco viene aquí: si no, se quedaría en un diálogo que ya no está.
	if c := b.P.Lienzo(); c != nil {
		c.Focus(pestana)
	}
}

// restaurarRedactor vuelve a poner delante el minimizado, con todo lo escrito.
func (b *Buzon) restaurarRedactor(rd *redaccion) {
	lienzo := b.P.Lienzo()
	if rd == nil || b.redaccion != rd || !rd.minimizada || lienzo == nil {
		return
	}
	rd.minimizada = false
	b.P.Minimizado(nil)
	rd.d.Mostrar(lienzo)
}

// borradorNoGuardado lo dice con el redactor delante: con lo escrito a un lado, el aviso
// no diría de qué habla.
func (b *Buzon) borradorNoGuardado(rd *redaccion) {
	b.restaurarRedactor(rd)
	b.avisar(ui.AvisoPeligro, "compose.draftFailed", nil)
}

// Minimizado pone al pie la pestaña del redactor; nil la quita.
func (p *Pantalla) Minimizado(pestana *ui.Boton) {
	p.minimizado.Layout, p.minimizado.Objects = nil, nil
	if pestana != nil {
		sombra := ui.NuevaSombra(tema.SombraXL, tema.Forma("radius-control"))
		p.minimizado.Layout = &bajoSombra{sombra: sombra}
		p.minimizado.Objects = []fyne.CanvasObject{sombra.Objeto(), pestana}
	}
	p.minimizado.Refresh()
	p.capaFlotante.Refresh()
	if p.Bandeja.ConMinimizado != (pestana != nil) {
		p.Bandeja.ConMinimizado = pestana != nil
		p.Bandeja.Refresh()
	}
}

// colocarMinimizado la pone a la izquierda del «+» (`x`, donde empieza) o, en el teléfono,
// encima de la barra de abajo: ninguno de los dos se puede quedar debajo.
func (p *Pantalla) colocarMinimizado(t fyne.Size, movil bool, x, centro float32) {
	c := p.minimizado
	verlo(c, len(c.Objects) > 0)
	if !c.Visible() {
		return
	}
	if movil {
		margen := tema.Espacio(4)
		c.Resize(fyne.NewSize(max(t.Width-2*margen, 0), altoMinimizado))
		c.Move(fyne.NewPos(margen, max(t.Height-margen-sobreBarraMovil-altoMinimizado, 0)))
		return
	}
	w := min(max(c.MinSize().Width, anchoMinMinimizado), anchoMaxMinimizado)
	c.Resize(fyne.NewSize(w, altoMinimizado))
	c.Move(fyne.NewPos(max(x-tema.Espacio(3)-w, 0), centro-altoMinimizado/2))
}

// bajoSombra es una pieza flotante con su sombra: la sombra primero y ella encima.
type bajoSombra struct{ sombra *ui.Sombra }

var _ fyne.Layout = (*bajoSombra)(nil)

func (*bajoSombra) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[1].MinSize() }

func (l *bajoSombra) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.sombra.Ajustar(fyne.Position{}, t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	objs[1].Move(fyne.Position{})
	objs[1].Resize(t)
}
