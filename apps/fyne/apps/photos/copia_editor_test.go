// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

func (x *seleccionando) valorDe(rotulo string) float64 {
	x.t.Helper()
	return enElEditor(x.t, x.e, func(s *ui.Deslizador) bool { return s.Rotulo == x.a.v.Traduce(rotulo) }).Valor
}

// TestLoSeleccionadoEnUnaCapa: sin moverla se ve lo mismo, y se lleva, se estira y se gira por lo que
// se ve de ella, no por la foto entera.
func TestLoSeleccionadoEnUnaCapa(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar() // de 0,1 a 0,5: el centro, en 0,3
	x.conCtrl(fyne.KeyJ, 0)
	p := x.solo(model.PasoCopia)
	if !reflect.DeepEqual(p.Mascara, x.e.seleccionada()) || p.Params["hueco"] != 0 || x.e.taller.puesta != herramientaMover {
		t.Fatalf("copiarla deja %+v", p)
	}
	if c := seVeEn(x.e, 0.3, 0.3); c != (color.NRGBA{G: 255, A: 255}) {
		t.Errorf("sin moverla se ve %v", c)
	}
	esperar(t, "su marco", func() bool { return len(x.e.lienzo.sobre.Asas) == 10 })
	if en, m := x.e.lienzo.sobre.Asas[8].En, x.e.lienzo.sobre.Marco; !casi(en[0], 0.3) || !casi(en[1], 0.3) || m == nil || m.Nombre == "" {
		t.Fatalf("el centro está en %v, y el marco es %+v", en, m)
	}
	if v := x.valorDe("editor.width"); !casi(v, 0.4) {
		t.Errorf("el panel dice que mide %v", v)
	}
	x.arrastrar(punto{0.3, 0.3}, punto{0.4, 0.4}, punto{0.8, 0.7})
	if c := seVeEn(x.e, 0.95, 0.7); c != (color.NRGBA{G: 255, A: 255}) { // la tercera parte de su derecha es verde
		t.Errorf("llevada se ve %v", c)
	}
	if c := seVeEn(x.e, 0.3, 0.3); c != (color.NRGBA{G: 255, A: 255}) {
		t.Errorf("donde estaba se ve %v", c)
	}
	esquina := x.e.lienzo.sobre.Asas[0].En
	x.deslizar("editor.width", 0.2)
	if en := x.e.lienzo.sobre.Asas[8].En; !casi(en[0], 0.8) || !casi(en[1], 0.7) {
		t.Errorf("a la mitad se va a %v", en)
	}
	if en := x.e.lienzo.sobre.Asas[0].En; !casi(en[0], esquina[0]+0.1) || !casi(en[1], esquina[1]+0.1) {
		t.Errorf("a la mitad, la esquina pasa de %v a %v", esquina, en)
	}
	// Con las flechas también.
	x.e.lienzo.mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if en := x.e.lienzo.sobre.Asas[8].En; !casi(en[0], 0.8-pasoCapa) || !casi(en[1], 0.7) {
		t.Errorf("la flecha la lleva a %v", en)
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestElMarcoEsElDeLaElegida: mientras se mira lo que lleva otra copia, no se enseña el de la de antes.
func TestElMarcoEsElDeLaElegida(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.conCtrl(fyne.KeyJ, 0)
	x.arrastrar(punto{0.6, 0.6}, punto{0.7, 0.7}, punto{0.9, 0.9}) // se la lleva a otro sitio
	x.a.runaEditor('m')
	x.arrastrar(punto{0.6, 0.6}, punto{0.7, 0.7}, punto{0.9, 0.9})
	var cola enCola
	x.a.lanzar = func(f func()) { cola = append(cola, f) }
	x.conCtrl(fyne.KeyJ, 0)
	if n := len(x.e.lienzo.sobre.Asas); n != 0 {
		t.Errorf("sin saber lo que lleva se enseñan %d asas", n)
	}
	for len(cola) > 0 {
		cola.soltar()
	}
	if a := x.e.lienzo.sobre.Asas; len(a) != 10 || !casi(a[8].En[0], 0.75) {
		t.Errorf("al saberlo se enseñan %+v", a)
	}
}

// TestCortarYDuplicar: cortar tapa lo que deja atrás, que se puede dejar también vacío; sin nada
// seleccionado, el mismo atajo duplica la capa.
func TestCortarYDuplicar(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.conCtrl(fyne.KeyJ, fyne.KeyModifierShift)
	if p := x.solo(model.PasoCopia); p.Params["hueco"] != 2 {
		t.Errorf("cortar deja %+v", p.Params)
	}
	esperar(t, "su marco", func() bool { return len(x.e.lienzo.sobre.Asas) == 10 })
	x.arrastrar(punto{0.3, 0.3}, punto{0.4, 0.4}, punto{0.8, 0.7})
	x.elegirDeLaLista("editor.leftBehind", "editor.leftEmpty")
	if c := seVeEn(x.e, 0.3, 0.3); c.A != 0 {
		t.Errorf("donde estaba se ve %v", c)
	}
	x.conCtrl(fyne.KeyD, 0)
	x.conCtrl(fyne.KeyJ, 0)
	if p := x.e.receta.Pasos; len(p) != 2 || !reflect.DeepEqual(p[0], p[1]) || x.e.capaElegida != 1 {
		t.Errorf("duplicar deja %+v, con la %d elegida", p, x.e.capaElegida)
	}
}

// TestRellenarLoSeleccionado: justo eso; la foto entera no se puede rellenar con nada.
func TestRellenarLoSeleccionado(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	pulsarEditor(t, x.a, "editor.contentFill")
	if p := x.solo(model.PasoRellenar); !reflect.DeepEqual(*p.Mascara, seleccion.ComoMascara(*x.e.seleccionada())) {
		t.Errorf("rellenarla deja %+v", p.Mascara)
	}
	x.a.cambiarReceta(api.Receta{Version: 1})
	x.atajo(&fyne.ShortcutSelectAll{})
	x.e.taller.rellenarSeleccion()
	if len(x.e.receta.Pasos) != 0 {
		t.Errorf("con todo deja %+v", x.e.receta.Pasos)
	}
}

// TestAlPortapapeles: lo que se ve de lo seleccionado, con sus capas y sin lo de alrededor.
func TestAlPortapapeles(t *testing.T) {
	x := aSeleccionar(t)
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{{Tipo: model.PasoInvertir}}})
	x.marcar()
	var copiado []byte
	var fallo error
	antes := ponerImagen
	t.Cleanup(func() { ponerImagen = antes })
	ponerImagen = func(_ context.Context, datos []byte) error { copiado = datos; return fallo }
	x.atajo(&fyne.ShortcutCopy{})
	esperar(t, "el aviso", func() bool { return x.e.aviso == x.a.v.Traduce("editor.selCopied") })
	m, err := png.Decode(bytes.NewReader(copiado))
	if err != nil {
		t.Fatal(err)
	}
	if d := m.Bounds().Size().Sub(image.Pt(320, 160)); max(d.X, -d.X, d.Y, -d.Y) > 1 {
		t.Errorf("mide %v", m.Bounds())
	}
	if c := color.NRGBAModel.Convert(m.At(200, 80)); c != (color.NRGBA{R: 255, B: 255, A: 255}) {
		t.Errorf("se copia %v", c)
	}
	x.conCtrl(fyne.KeyI, fyne.KeyModifierShift) // todo menos eso: sale agujereado
	copiado = nil
	x.atajo(&fyne.ShortcutCopy{})
	esperar(t, "la de fuera", func() bool { return copiado != nil })
	if m, err = png.Decode(bytes.NewReader(copiado)); err != nil {
		t.Fatal(err)
	}
	if _, _, _, dentro := m.At(240, 120).RGBA(); dentro != 0 || m.Bounds().Dx() != 800 {
		t.Errorf("la de fuera mide %v y lleva lo de dentro", m.Bounds())
	}
	fallo = errors.New("no hay portapapeles")
	x.atajo(&fyne.ShortcutCopy{})
	esperar(t, "el otro aviso", func() bool { return x.e.aviso == x.a.v.Traduce("editor.selNotCopied") })
	x.conCtrl(fyne.KeyD, 0)
	copiado = nil
	x.atajo(&fyne.ShortcutCopy{})
	if copiado != nil {
		t.Error("sin nada seleccionado copia algo")
	}
}
