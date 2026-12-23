// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLaTiraDePestanasAvisaYSeCorreConFlechas: la tira de pestañas de la cinta que no
// cabe se funde en su fondo (`bg-subtle`) por cada lado que esconde algo y, con ratón,
// lleva en ese lado la flecha que la corre, como `Ribbon.tsx` con `mascaraScrollX` +
// `FlechasTira`. No avisaba de nada: a 360, «Revisar» y «Vista» quedaban detrás del
// canto sin que nada dijera que la fila seguía, y con ratón no había forma de correrla a
// clics. Y la pestaña elegida no se queda debajo del difuminado.
func TestLaTiraDePestanasAvisaYSeCorreConFlechas(t *testing.T) {
	defer ui.TactilDePrueba(false)()
	ctx := &Contexto{Tipo: Documento, Zoom: 100, Estado: Listo, T: func(k string, _ i18n.Vars) string { return k }}
	c := NuevaCinta(ctx, Genericas())
	w := test.NewTempWindow(t, c)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, c.Alto(360)))

	var aviso *fyne.Container
	for _, o := range test.WidgetRenderer(c).Objects() {
		if d, es := ui.TiraDe(o); es && d == c.tira {
			if k, es := o.(*fyne.Container); es {
				aviso = k
			}
		}
	}
	if aviso == nil {
		t.Fatal("la tira de pestañas no lleva el aviso de ui.ConFundidos")
	}
	if c.tira.AnchoContenido() <= c.tira.Size().Width {
		t.Fatalf("a 360 la tira debería no caber: %g de %g", c.tira.AnchoContenido(), c.tira.Size().Width)
	}
	// [caja, difuminado derecho, difuminado izquierdo, flecha izquierda, flecha derecha].
	der, izq, fIzq, fDer := aviso.Objects[1], aviso.Objects[2], aviso.Objects[3], aviso.Objects[4]
	if !der.Visible() || izq.Visible() || !fDer.Visible() || fIzq.Visible() {
		t.Fatalf("al principio: fundidos der=%v izq=%v, flechas der=%v izq=%v",
			der.Visible(), izq.Visible(), fDer.Visible(), fIzq.Visible())
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for _, o := range test.WidgetRenderer(der.(fyne.Widget)).Objects() {
		if g, es := o.(*canvas.LinearGradient); es && g.EndColor != tema.Color("bg-subtle", v) {
			t.Errorf("el difuminado acaba en %v y no en el fondo de la tira", g.EndColor)
		}
	}
	fDer.(fyne.Tappable).Tapped(&fyne.PointEvent{})
	if c.tira.X() < 1 {
		t.Fatal("la flecha no corre la tira")
	}
	if !izq.Visible() || !fIzq.Visible() {
		t.Fatal("corrida, el principio se esconde sin aviso ni flecha para volver")
	}

	// La pestaña elegida queda fuera del difuminado, salvo en los extremos de la tira: a
	// 360, «Revisar» acababa a 9 px del canto, entera pero debajo del difuminado.
	c.tira.Mostrar(0, 0)
	c.Elegir(1)
	d := fyne.CurrentApp().Driver()
	p := c.tiras[1]
	ini := d.AbsolutePositionForObject(p).X - d.AbsolutePositionForObject(c.tira).X
	if fin := ini + p.Size().Width; fin > c.tira.Size().Width-ui.AnchoDifuminado+0.5 {
		t.Errorf("la pestaña elegida acaba en %.1f, debajo del difuminado (la tira mide %.1f)", fin, c.tira.Size().Width)
	}
}
