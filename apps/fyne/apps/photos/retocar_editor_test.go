// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// elegirDeLaLista pone esa opción en la lista de ese rótulo.
func (x *seleccionando) elegirDeLaLista(rotulo, opcion string) {
	x.t.Helper()
	s := enElEditor(x.t, x.e, func(s *ui.Selector) bool { return s.Rotulo == x.a.v.Traduce(rotulo) })
	i := slices.Index(s.Opciones, x.a.v.Traduce(opcion))
	if i < 0 {
		x.t.Fatalf("%q no tiene %q: %v", rotulo, opcion, s.Opciones)
	}
	s.AlElegir(i)
}

func (x *seleccionando) deslizar(rotulo string, a float64) {
	x.t.Helper()
	enElEditor(x.t, x.e, func(s *ui.Deslizador) bool { return s.Rotulo == x.a.v.Traduce(rotulo) }).AlCambiar(a)
}

// opcion pulsa una de sí o no.
func (x *seleccionando) opcion(rotulo string) {
	x.t.Helper()
	enElEditor(x.t, x.e, func(b *BotonEditor) bool { return b.Rotulo == x.a.v.Traduce(rotulo) }).AlPulsar()
}

func (x *seleccionando) tocar(p punto) { tocarFoto(x.e.lienzo, p) }

func (x *seleccionando) lee(clave string) bool { return seLee(x.e.capa, x.a.v.Traduce(clave)) }

// solo es el único paso que tiene que haber.
func (x *seleccionando) solo(tipo string) api.PasoReceta {
	x.t.Helper()
	p := x.e.receta.Pasos
	if len(p) != 1 || p[0].Tipo != tipo {
		x.t.Fatalf("queda %+v, y no solo %q", p, tipo)
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		x.t.Fatal(err)
	}
	return p[0]
}

// TestLasManerasDeCorregir: cada una deja su paso y se deshace de una vez, y dice cómo se usa.
func TestLasManerasDeCorregir(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('j')
	for _, c := range catalogo().Retoque.Correctores {
		x.elegirDeLaLista("editor.mode", c.Rotulo)
		if !x.lee(c.Pista) {
			t.Errorf("%s: no dice cómo se usa", c.ID)
		}
	}

	x.elegirDeLaLista("editor.mode", "editor.blemish")
	x.tocar(punto{0.3, 0.5})
	if p := x.solo(model.PasoCorregir); p.Params["dx"] == 0 && p.Params["dy"] == 0 || len(p.Mascara.Trazos[0].Puntos) != 2 {
		t.Errorf("un toque en una mancha deja %+v", p)
	}
	x.a.deshacerEditor()
	// Arrastrándola se dice de dónde, y se ve; un temblor no es arrastrar.
	arrastrarFoto(x.e.lienzo, punto{0.3, 0.5}, punto{0.4, 0.5}, punto{0.5, 0.6})
	if m := x.e.lienzo.sobre.Marca; m == nil || !casi(m[0], 0.5) || !casi(m[1], 0.6) {
		t.Errorf("la señal va por %v", m)
	}
	x.e.lienzo.DragEnd()
	if p := x.solo(model.PasoCorregir); !casi(p.Params["dx"], 0.2) || !casi(p.Params["dy"], 0.1) || len(p.Mascara.Trazos[0].Puntos) != 2 {
		t.Errorf("arrastrar la mancha deja %+v", p)
	}
	if x.e.lienzo.sobre.Marca != nil {
		t.Error("al soltar, la señal sigue")
	}
	x.a.deshacerEditor()
	x.arrastrar(punto{0.3, 0.5}, punto{0.301, 0.5}, punto{0.304, 0.5})
	if p := x.solo(model.PasoCorregir); casi(p.Params["dx"], 0) && casi(p.Params["dy"], 0) {
		t.Errorf("un temblor copia de %+v", p.Params)
	}
	x.a.deshacerEditor()

	x.elegirDeLaLista("editor.mode", "editor.contentFill")
	x.arrastrar(punto{0.3, 0.5}, punto{0.4, 0.5})
	x.arrastrar(punto{0.7, 0.5}, punto{0.8, 0.5})
	if n := len(x.e.receta.Pasos); n != 2 || x.e.receta.Pasos[0].Tipo != model.PasoRellenar {
		t.Fatalf("dos rellenos dejan %+v", x.e.receta.Pasos) // cada uno busca lo suyo
	}
	x.a.deshacerEditor()
	x.e.taller.elegir(0) // «Probar otro» busca de otra manera
	pulsarEditor(t, x.a, "editor.healAgain")
	if p := x.solo(model.PasoRellenar); p.Params["semilla"] != 1 {
		t.Errorf("probar otro deja %+v", p.Params)
	}
	x.a.deshacerEditor()
	x.a.deshacerEditor()
	if len(x.e.receta.Pasos) != 0 {
		t.Errorf("deshacer deja %+v", x.e.receta.Pasos)
	}
}

// TestElParche: se rodea, se lleva —él o el sitio del que copia— y un toque fuera lo suelta.
func TestElParche(t *testing.T) {
	x := aSeleccionar(t)
	l := x.e.lienzo
	x.a.runaEditor('j')
	x.elegirDeLaLista("editor.mode", "editor.patch")
	rodear := func() {
		arrastrarFoto(l, punto{0.1, 0.4}, punto{0.2, 0.4}, punto{0.2, 0.6}, punto{0.1, 0.6})
		if len(l.sobre.Lineas) != 1 || len(l.sobre.Trazo) != 0 || l.sobre.Pincel {
			t.Fatalf("rodeando se dibuja %+v", l.sobre)
		}
		l.DragEnd()
	}
	rodear()
	p := x.solo(model.PasoCorregir)
	if !p.Mascara.Trazos[0].EsZona() || p.Params["dx"] == 0 && p.Params["dy"] == 0 {
		t.Fatalf("rodear deja %+v", p)
	}
	if len(l.sobre.Punteadas) != 1 {
		t.Error("no se ve de dónde copia")
	}
	// Tapando, lo que se lleva es el sitio del que copia.
	x.arrastrar(punto{0.15, 0.5}, punto{0.3, 0.5}, punto{0.65, 0.5})
	q := x.solo(model.PasoCorregir)
	if !reflect.DeepEqual(q.Mascara, p.Mascara) || !casi(q.Params["dx"]-p.Params["dx"], 0.5) || q.Params["dy"] != p.Params["dy"] {
		t.Errorf("llevarlo deja %+v, y estaba en %+v", q.Params, p.Params)
	}
	x.a.deshacerEditor()
	if !reflect.DeepEqual(x.solo(model.PasoCorregir), p) {
		t.Error("llevarlo no se deshace de una vez")
	}
	x.tocar(punto{0.9, 0.9})
	if x.e.capaElegida != -1 {
		t.Error("un toque fuera no lo suelta")
	}
	x.a.deshacerEditor()

	// Copiando, él: lo de debajo va con él.
	enElEditor(t, x.e, func(s *ui.Segmentado) bool { return s.Rotulo == x.a.v.Traduce("editor.patch") }).AlElegir(1)
	if !x.lee("editor.patchCopyHint") {
		t.Error("copiando no dice cómo se usa")
	}
	rodear()
	if p := x.solo(model.PasoCorregir); p.Params["dx"] != 0 || p.Params["dy"] != 0 {
		t.Errorf("sin llevarlo copia de %+v", p.Params)
	}
	x.arrastrar(punto{0.15, 0.5}, punto{0.3, 0.5}, punto{0.65, 0.5})
	p = x.solo(model.PasoCorregir)
	if !casi(p.Params["dx"], -0.5) || !casi(p.Mascara.Trazos[0].Puntos[0], 0.6) {
		t.Errorf("llevarlo deja %+v en %v", p.Params, p.Mascara.Trazos)
	}
}

// TestDeDondeSeClona: alineado, el sitio va con el pincel de un trazo a otro; si no, todos salen del
// mismo. Con Alt se dice otro, y el corrector pasa a copiar de ahí.
func TestDeDondeSeClona(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('s')
	x.tocar(punto{0.6, 0.5})
	x.arrastrar(punto{0.2, 0.5}, punto{0.25, 0.5})
	x.arrastrar(punto{0.3, 0.3}, punto{0.35, 0.3})
	if p := x.solo(model.PasoClonar); len(p.Mascara.Trazos) != 2 || !casi(p.Params["dx"], 0.4) {
		t.Fatalf("alineado deja %+v", p)
	}
	x.opcion("editor.sourceAligned")
	x.arrastrar(punto{0.1, 0.3}, punto{0.15, 0.3})
	if p := x.e.receta.Pasos; len(p) != 2 || !casi(p[1].Params["dx"], 0.5) || !casi(p[1].Params["dy"], 0.2) {
		t.Fatalf("sin alinear deja %+v", p)
	}
	x.alt = true
	x.tocar(punto{0.9, 0.9})
	x.alt = false
	x.arrastrar(punto{0.1, 0.3}, punto{0.15, 0.3})
	if p := x.e.receta.Pasos; len(p) != 3 || !casi(p[2].Params["dx"], 0.8) || !casi(p[2].Params["dy"], 0.6) {
		t.Fatalf("con otro sitio deja %+v", p)
	}
	pulsarEditor(t, x.a, "editor.cloneSource")
	if x.e.lienzo.sobre.Marca != nil || x.e.taller.origen != nil {
		t.Error("«elegir otro origen» no olvida el de antes")
	}

	x.a.runaEditor('j')
	x.alt = true
	x.tocar(punto{0.7, 0.5})
	x.alt = false
	if !x.e.taller.op.aMano || !x.lee("editor.cloneHint") {
		t.Error("con Alt el corrector no pasa a copiar de donde se le dice")
	}
	x.arrastrar(punto{0.2, 0.5}, punto{0.25, 0.5})
	if p := x.e.receta.Pasos; len(p) != 4 || p[3].Tipo != model.PasoCorregir || !casi(p[3].Params["dx"], 0.5) {
		t.Errorf("corregir con lo de un sitio deja %+v", p[len(p)-1])
	}
	x.elegirDeLaLista("editor.copySource", "editor.sourceAuto")
	if x.e.taller.op.aMano || x.e.taller.origen != nil {
		t.Error("volver a lo que más se parezca no olvida el sitio")
	}
}

// TestLoCopiadoGiraYCrece: con su pivote donde se empezó; girarlo de otra manera es otro paso. Y la
// señal va por donde de verdad copia.
func TestLoCopiadoGiraYCrece(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('s')
	pulsarEditor(t, x.a, "editor.copiedLook")
	x.deslizar("editor.angle", 90)
	x.tocar(punto{0.7, 0.5})
	arrastrarFoto(x.e.lienzo, punto{0.2, 0.5}, punto{0.25, 0.5}, punto{0.3, 0.5})
	if m := x.e.lienzo.sobre.Marca; m == nil || !casi(m[0], 0.7) || casi(m[1], 0.5) {
		t.Errorf("girado, la señal va por %v", m)
	}
	x.e.lienzo.DragEnd()
	if p := x.solo(model.PasoClonar); p.Params["giro"] != 90 || !casi(p.Params["x"], 0.2) || !casi(p.Params["y"], 0.5) {
		t.Fatalf("girado deja %+v", p.Params)
	}
	x.e.taller.ponerMandos(map[string]float64{"giro": 0}, "") // en el panel están también los del paso
	x.arrastrar(punto{0.4, 0.5}, punto{0.45, 0.5})
	p := x.e.receta.Pasos
	if len(p) != 2 || !casi(p[1].Params["dx"], 0.3) {
		t.Fatalf("sin girar deja %+v", p) // el sitio es el que se dijo, y se cuenta desde este trazo
	}
	if _, hay := p[1].Params["giro"]; hay {
		t.Errorf("sin girar guarda %v", p[1].Params)
	}
}

// TestElDedo: con los mismos mandos se sigue en el mismo paso, y no puede con más de lo suyo.
func TestElDedo(t *testing.T) {
	x := aSeleccionar(t)
	x.e.taller.radio = 0.2
	x.a.runaEditor('d')
	if r := x.e.lienzo.sobre.Radio; !casi(r, model.MaxRadioDedo) {
		t.Errorf("el círculo mide %v", r)
	}
	x.arrastrar(punto{0.2, 0.5}, punto{0.3, 0.5})
	x.arrastrar(punto{0.4, 0.5}, punto{0.45, 0.5})
	p := x.solo(model.PasoDedo)
	if len(p.Mascara.Trazos) != 2 || p.Params["fuerza"] != 0.8 || p.Mascara.Trazos[0].Radio != model.MaxRadioDedo {
		t.Fatalf("dos pasadas dejan %+v", p)
	}
	x.deslizar("editor.strength", 0.3)
	x.arrastrar(punto{0.6, 0.5}, punto{0.7, 0.5})
	if n := len(x.e.receta.Pasos); n != 2 {
		t.Errorf("con otra fuerza quedan %d pasos", n)
	}
}

// TestElRetoqueTieneTope: con más puntos de los que caben, se dice y no se pone.
func TestElRetoqueTieneTope(t *testing.T) {
	x := aSeleccionar(t)
	muchos := make([]float64, 2*model.MaxPuntosPincel-2)
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{{Tipo: model.PasoDedo, Params: map[string]float64{"fuerza": 0.8}, Mascara: deZona(model.Trazo{Radio: 0.01, Puntos: muchos})}, {Tipo: model.PasoInvertir}}})
	x.a.runaEditor('d')
	x.e.taller.elegir(0) // seguir en el mismo paso tampoco puede pasarse
	x.arrastrar(punto{0.2, 0.5}, punto{0.3, 0.5}, punto{0.3, 0.7})
	if n := model.Receta(x.e.receta).PuntosDePincel(); n != len(muchos)/2 || x.e.aviso != x.a.v.Traduce("editor.tooManyPoints") {
		t.Errorf("quedan %d puntos, y dice %q", n, x.e.aviso)
	}
}

// TestElRetoqueEnSuCapa: con la opción, dentro de una y sin tocar la foto de debajo; lo que siga va
// en la misma.
func TestElRetoqueEnSuCapa(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('d')
	x.opcion("editor.ownLayer")
	x.arrastrar(punto{0.2, 0.5}, punto{0.3, 0.5})
	capa := x.solo(model.PasoRetoque)
	if len(capa.Pasos) != 1 || capa.Pasos[0].Tipo != model.PasoDedo || x.e.capaElegida != 1 {
		t.Fatalf("queda %+v, con la %d elegida", capa, x.e.capaElegida)
	}
	if x.e.retocada != x.e.original {
		t.Error("la foto de debajo ha cambiado")
	}
	x.a.cambiarReceta(api.Receta{Version: 1})
	x.a.runaEditor('y')
	arrastrarFoto(x.e.lienzo, punto{0.6, 0.5}, punto{0.65, 0.5}, punto{0.7, 0.5})
	if x.e.aprisa {
		t.Error("licuar en una capa nueva hace la foto en pequeño, que no cambia")
	}
	x.e.lienzo.DragEnd()
	x.a.deshacerEditor()
	x.a.deshacerEditor()
	x.e.taller.elegir(1)
	x.opcion("editor.ownLayer") // con ella elegida da igual lo que diga la opción
	x.a.runaEditor('y')         // la capa se queda elegida: es donde se está retocando
	arrastrarFoto(x.e.lienzo, punto{0.6, 0.5}, punto{0.65, 0.5}, punto{0.7, 0.5})
	if x.e.aprisa {
		t.Error("licuar en una capa hace la foto en pequeño, que no cambia")
	}
	x.e.lienzo.DragEnd()
	x.a.runaEditor('o')
	x.tocar(punto{0.5, 0.5})
	capa = x.solo(model.PasoRetoque)
	tipos := make([]string, len(capa.Pasos))
	for i, p := range capa.Pasos {
		tipos[i] = p.Tipo
	}
	if !slices.Equal(tipos, []string{model.PasoDedo, model.PasoLicuar, model.PasoOjosRojos}) {
		t.Errorf("dentro quedan %v", tipos)
	}
}

// TestLaSeleccionLimitaElRetoque: lo que cae dentro va sin recorte, y lo que se sale, con él; los dos
// se siguen. Lo que se licúa, siempre.
func TestLaSeleccionLimitaElRetoque(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.e.taller.radio, x.e.taller.dureza = 0.02, 1
	x.a.runaEditor('d')
	x.arrastrar(punto{0.2, 0.3}, punto{0.3, 0.3})
	x.arrastrar(punto{0.2, 0.4}, punto{0.3, 0.4})
	if p := x.solo(model.PasoDedo); p.Mascara.Tipo != model.MascaraPincel || len(p.Mascara.Trazos) != 2 {
		t.Errorf("lo de dentro lleva recorte: %+v", p.Mascara)
	}
	x.arrastrar(punto{0.4, 0.3}, punto{0.7, 0.3})
	p := x.e.receta.Pasos
	if len(p) != 2 || p[1].Mascara.Tipo != model.MascaraCompuesta || p[1].Mascara.Partes[1].Op != model.OpCortar {
		t.Fatalf("lo que se sale deja %+v", p)
	}
	x.arrastrar(punto{0.4, 0.2}, punto{0.7, 0.2})
	if p = x.e.receta.Pasos; len(p) != 2 || len(p[1].Mascara.Partes[0].Trazos) != 2 {
		t.Errorf("no se sigue en el recortado: %+v", p)
	}
	x.arrastrar(punto{0.2, 0.3}, punto{0.3, 0.3}) // y aunque no lo necesite, si es el elegido
	if p = x.e.receta.Pasos; len(p) != 2 || len(p[1].Mascara.Partes[0].Trazos) != 3 {
		t.Errorf("uno de dentro no se sigue en el recortado: %+v", p)
	}
	x.a.runaEditor('y')
	x.arrastrar(punto{0.2, 0.3}, punto{0.3, 0.3})
	x.arrastrar(punto{0.2, 0.2}, punto{0.3, 0.2})
	if p = x.e.receta.Pasos; len(p) != 3 || p[2].Mascara.Tipo != model.MascaraCompuesta || len(p[2].Mascara.Partes[0].Trazos) != 2 {
		t.Errorf("licuar deja %+v", p[len(p)-1])
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestLicuarClonandoYEmpujando: empujar no hace nada hasta moverse, y clonar la deformación pide de
// dónde.
func TestLicuarClonandoYEmpujando(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('y')
	x.tocar(punto{0.3, 0.5})
	if len(x.e.receta.Pasos) != 0 {
		t.Errorf("un toque empujando deja %+v", x.e.receta.Pasos)
	}
	x.elegirDeLaLista("editor.mode", "editor.meshClone")
	if !x.lee("editor.cloneHint") {
		t.Error("no dice que hay que elegir de dónde")
	}
	x.tocar(punto{0.7, 0.5})
	x.arrastrar(punto{0.3, 0.5}, punto{0.35, 0.5})
	if p := x.solo(model.PasoLicuar); p.Params["modo"] != model.LicuarClonar || !casi(p.Params["dx"], 0.4) {
		t.Errorf("clonar la deformación deja %+v", p)
	}
}

// TestLaMalla: se enseña, se congela, se deja a medias y va y vuelve por un fichero.
func TestLaMalla(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('y')
	invertir := func() *ui.Boton {
		return enElEditor(t, x.e, func(b *ui.Boton) bool { return b.Texto == x.a.v.Traduce("editor.freezeInvert") })
	}
	if !invertir().Inerte || x.lee("editor.meshStrength") {
		t.Error("sin malla se puede invertir o medir")
	}
	x.opcion("editor.meshShow")
	if m := x.e.lienzo.sobre.Malla; m == nil || m.nx < 2 || !casi(m.nudos[0][0], 0) {
		t.Fatalf("la malla quieta es %+v", m)
	}
	x.arrastrar(punto{0.3, 0.5}, punto{0.35, 0.5}, punto{0.4, 0.5})
	movida := x.e.lienzo.sobre.Malla
	centro := movida.nudos[(movida.ny/2)*movida.nx+movida.nx*4/10]
	if quieto := float64(movida.nx*4/10) / float64(movida.nx-1); centro[0]-quieto < 0.005 {
		t.Errorf("empujar no mueve la malla: %v desde %v", centro, quieto)
	}
	pulsarEditor(t, x.a, "editor.freezeAll")
	if m := x.e.lienzo.sobre.Malla; m.hielo[0] != 1 || x.e.capaElegida != 1 {
		t.Errorf("congelarla deja %v, con la %d elegida", m.hielo[0], x.e.capaElegida)
	}
	invertir().Tapped(&fyne.PointEvent{})
	if m := x.e.lienzo.sobre.Malla; m.hielo[0] != 0 || len(x.e.receta.Pasos) != 3 {
		t.Errorf("invertir lo congelado deja %v y %d pasos", m.hielo[0], len(x.e.receta.Pasos))
	}

	// Y va con lo licuado, no detrás de lo que se retocara después.
	dedo := api.PasoReceta{Tipo: model.PasoDedo, Params: map[string]float64{"fuerza": 0.5}, Mascara: deZona(model.Trazo{Radio: 0.03, Puntos: []float64{0.2, 0.5, 0.3, 0.5}})}
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: append(x.e.receta.Clonar().Pasos, dedo)})
	x.e.taller.elegir(0)
	pulsarEditor(t, x.a, "editor.freezeAll")
	if p := x.e.receta.Pasos; len(p) != 5 || p[4].Tipo != model.PasoDedo || x.e.capaElegida != 3 {
		t.Errorf("congelar lo de antes deja %+v", p)
	}
	x.a.deshacerEditor()
	x.a.deshacerEditor()
	x.e.taller.elegir(2)

	antes := x.e.hechos()
	for _, cuanta := range []float64{0.8, 0.5, 0} {
		x.deslizar("editor.meshStrength", cuanta)
	}
	if p := x.e.receta.Pasos; len(p) != 4 || p[3].Params["modo"] != model.LicuarMalla || p[3].Params["malla"] != 0 || x.e.hechos() != antes+1 {
		t.Errorf("dejarla en nada deja %+v en %d cambios", p, x.e.hechos()-antes)
	}
	if m := x.e.lienzo.sobre.Malla; !casi(m.nudos[(m.ny/2)*m.nx+m.nx*4/10][0], float64(m.nx*4/10)/float64(m.nx-1)) {
		t.Error("en nada, la malla sigue movida")
	}

	escrito, como := make(chan []byte, 1), escribirComo
	t.Cleanup(func() { escribirComo = como })
	escribirComo = func(_, _ string, datos []byte, _ ...string) (string, error) {
		escrito <- datos
		return "", nil
	}
	pulsarEditor(t, x.a, "editor.meshSave")
	ruta, suyos := filepath.Join(t.TempDir(), "malla.json"), x.e.receta.Clonar().Pasos
	poner := func(datos []byte) {
		t.Helper()
		if err := os.WriteFile(ruta, datos, 0o600); err != nil {
			t.Fatal(err)
		}
		pulsarEditor(t, x.a, "editor.meshLoad")
	}
	x.a.ElegirDelEditor = func() ([]string, error) { return []string{ruta}, nil }
	x.a.cambiarReceta(api.Receta{Version: 1})
	poner(<-escrito)
	esperar(t, "la malla del fichero", func() bool { return len(x.e.receta.Pasos) == len(suyos) })
	if !reflect.DeepEqual(x.e.receta.Pasos, suyos) {
		t.Errorf("vuelve %+v, y era %+v", x.e.receta.Pasos, suyos)
	}
	for _, malo := range []string{"{}", "no", `{"version":1,"pasos":[{"tipo":"exposicion","params":{"valor":1}}]}`} {
		x.e.aviso = ""
		poner([]byte(malo))
		esperar(t, "el aviso de "+malo, func() bool { return x.e.aviso == x.a.v.Traduce("editor.meshBad") })
	}
}

// TestLaSeparacion: sus dos mitades se llaman por lo que llevan, y se clona en la del detalle.
func TestLaSeparacion(t *testing.T) {
	x := aSeleccionar(t)
	x.e.taller.anyadir(model.PasoSeparacion)
	for _, clave := range []string{"editor.groupDetail", "editor.lightAndColor"} {
		filaCon(t, x.e, x.a.v.Traduce(clave))
	}
	dentro := x.e.capaElegida
	x.a.runaEditor('s')
	x.tocar(punto{0.7, 0.5})
	x.arrastrar(punto{0.2, 0.5}, punto{0.25, 0.5})
	capas := capasDe(x.e.receta)
	if len(x.e.receta.Pasos) != 1 || x.e.capaElegida != dentro+1 || capas[dentro].Paso.Tipo != model.PasoRetoque || capas[dentro+1].Paso.Tipo != model.PasoClonar {
		t.Fatalf("clonar deja %+v", x.e.receta.Pasos)
	}
	x.e.taller.elegir(0)
	if x.lee("editor.tolerance") {
		t.Error("separando por desenfoque enseña la tolerancia, que no hace nada")
	}
	x.e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["metodo"] = separarPorBilateral })
	if !x.lee("editor.tolerance") {
		t.Error("separando por parecido no enseña la tolerancia")
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestAclararPorTonos: solo en los que se diga, y sin cambiar el color si no se quiere.
func TestAclararPorTonos(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('n')
	if x.lee("editor.keepColor") {
		t.Error("en todos los tonos se ofrece guardar el color")
	}
	x.elegirDeLaLista("editor.toneRange", "editor.shadows")
	x.opcion("editor.keepColor")
	x.arrastrar(punto{0.2, 0.5}, punto{0.25, 0.5})
	if p := x.solo(model.PasoTonos); p.Params["rango"] != 0 || p.Params["conserva"] != 0 || p.Params["valor"] != 0.4 {
		t.Errorf("aclarar las sombras deja %+v", p.Params)
	}
}

// TestDeDondeCopiaSeLleva: con la de mover, el sitio del que copia un paso va con su asa.
func TestDeDondeCopiaSeLleva(t *testing.T) {
	x := aSeleccionar(t)
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{{
		Tipo: model.PasoClonar, Params: map[string]float64{"dx": 0.3, "dy": 0}, Mascara: deZona(model.Trazo{Radio: 0.03, Dureza: 1, Puntos: []float64{0.2, 0.5}}),
	}}})
	x.e.taller.elegir(0)
	x.e.pestana = pestanaDeCapas
	s := x.e.lienzo.sobre
	if len(s.Asas) != 1 || !casi(s.Asas[0].En[0], 0.5) || len(s.Lineas) != 1 || !casi(s.Lineas[0][0][0], 0.2) {
		t.Fatalf("se dibuja %+v", s)
	}
	x.arrastrar(punto{0.5, 0.5}, punto{0.6, 0.6}, punto{0.8, 0.7})
	if p := x.solo(model.PasoClonar); !casi(p.Params["dx"], 0.6) || !casi(p.Params["dy"], 0.2) {
		t.Errorf("llevarla deja %+v", p.Params)
	}
	// Se funde como una capa, pero no puede quitar lo de debajo.
	x.a.pintarEditor()
	modos := enElEditor(t, x.e, func(s *ui.Selector) bool { return s.Rotulo == x.a.v.Traduce("editor.blend") })
	if slices.Contains(modos.Opciones, x.a.v.Traduce("editor.blendErase")) {
		t.Error("clonar deja borrar la foto")
	}
	x.elegirDeLaLista("editor.blend", "editor.blendMultiply")
	if p := x.solo(model.PasoClonar); p.Mezcla != "multiplicar" {
		t.Errorf("fundirlo deja %q", p.Mezcla)
	}
}

// TestClonarDeOtraFoto: entera, tapada y con el pincel puesto: se ve donde se pinta.
func TestClonarDeOtraFoto(t *testing.T) {
	a, s, _, e := sobreGris(t)
	a.runaEditor('s')
	pulsarEditor(t, a, "editor.cloneFromPhoto")
	llegar()
	teselaParaPoner(e.otras.eligiendo, s.fotos[2].ID).AlPulsar()
	llegar()
	if e.taller.puesta != herramientaPincel || e.elegida() == nil || e.elegida().Tipo != model.PasoImagen || e.elegida().Params["ancho"] != 1 {
		t.Fatalf("queda %q con %+v", e.taller.puesta, e.elegida())
	}
	if c := seVeEn(e, 0.5, 0.5); c != gris {
		t.Errorf("sin pintar se ve %v", c)
	}
	e.taller.dureza = 1
	tocarFoto(e.lienzo, punto{0.5, 0.5})
	if len(e.receta.Pasos) != 1 {
		t.Fatalf("pintar deja %+v", e.receta.Pasos)
	}
	if c := seVeEn(e, 0.5, 0.5); c != azul {
		t.Errorf("donde se pinta se ve %v", c)
	}
	if c := seVeEn(e, 0.8, 0.5); c != gris {
		t.Errorf("y donde no, %v", c)
	}
}

// ---- Fuera del hilo de la interfaz ----

// enCola son los trabajos que se quedan esperando.
type enCola []func()

func (c *enCola) soltar() {
	f := (*c)[0]
	*c = (*c)[1:]
	f()
	llegar()
}

// TestElRetoqueNoParaLaInterfaz: mientras se hace se ve lo de antes, de uno en uno y sin hacer los
// de en medio, y si tarda se dice.
func TestElRetoqueNoParaLaInterfaz(t *testing.T) {
	x := aSeleccionar(t)
	var cola enCola
	x.a.lanzar = func(f func()) { cola = append(cola, f) }
	dedo := func(fuerza float64) {
		x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{{
			Tipo: model.PasoDedo, Params: map[string]float64{"fuerza": fuerza},
			Mascara: deZona(model.Trazo{Radio: 0.05, Dureza: 1, Puntos: []float64{0.2, 0.5, 0.3, 0.5}}),
		}}})
	}
	dedo(0.9)
	if len(cola) != 1 || x.e.retocada != x.e.original {
		t.Fatalf("hay %d en marcha, y se ve otra", len(cola))
	}
	dedo(0.8)
	dedo(0.7)
	if len(cola) != 1 {
		t.Fatalf("hay %d en marcha", len(cola))
	}
	if x.lee("editor.working") {
		t.Error("dice que tarda antes de tardar")
	}
	x.e.retoque.pararReloj()
	esperar(t, "que diga que tarda", func() bool {
		x.e.retoque.reloj.Reset(0)
		return x.e.retoque.tarda
	})
	if !x.lee("editor.working") {
		t.Error("no dice que está en ello")
	}
	cola.soltar()
	if len(cola) != 1 || x.e.retocada != x.e.original {
		t.Fatalf("llega la primera: hay %d en marcha", len(cola)) // y se pide la última
	}
	cola.soltar()
	if len(cola) != 0 || x.e.retocada == x.e.original || x.lee("editor.working") {
		t.Fatalf("al acabar quedan %d en marcha", len(cola))
	}
	quiero := render.NRGBA(render.Fuente(x.e.original, model.Receta(x.e.receta), render.Previa{}))
	if !slices.Equal(x.e.fuente.Pix, quiero.Pix) {
		t.Error("lo que se ve no es lo de la receta")
	}
	x.e.retoque.reloj.Reset(0) // el reloj ya no tiene nada que decir
	time.Sleep(20 * time.Millisecond)
	llegar()
	if x.e.retoque.tarda {
		t.Error("dice que tarda después de llegar")
	}
	// Mover una capa o girar la foto no lo rehace, y deshacer vuelve sin esperar.
	x.a.moverAjuste(api.PasoContraste, 0.25)
	x.a.girarMarco(90)
	if len(cola) != 0 || x.e.fuente.Rect.Size() != image.Pt(400, 800) {
		t.Errorf("girarla pide %d y mide %v", len(cola), x.e.fuente.Rect)
	}
	x.a.cambiarReceta(api.Receta{Version: 1})
	if len(cola) != 0 || x.e.fuente != x.e.original {
		t.Error("sin retoque no se ve la original")
	}
	dedo(0.5)
	x.a.cerrarEditor()
	cola.soltar() // cerrado, lo que llegue no toca nada
}

// TestSeAbreYaRetocada: lo guardado se ve hecho desde el principio, sin pasar por la de antes.
func TestSeAbreYaRetocada(t *testing.T) {
	a, s := appViva(t, 3)
	s.recetas[a.g.fotos[0].ID] = `{"version":1,"pasos":[{"tipo":"dedo","params":{"fuerza":0.9},"mascara":{"tipo":"pincel","trazos":[{"radio":0.05,"dureza":1,"puntos":[0.2,0.5,0.4,0.5]}]}}]}`
	enMarcha, lanzar := 0, a.lanzar
	a.lanzar = func(f func()) { enMarcha++; lanzar(f) }
	e := abrirEditorVivo(t, a)
	if len(e.receta.Pasos) != 1 || e.retocada == e.original || enMarcha != 1 {
		t.Errorf("se abre con %+v en %d viajes", e.receta.Pasos, enMarcha)
	}
}

// TestSeDibujaLaMalla: sus líneas, en su sitio, y lo congelado en azul.
func TestSeDibujaLaMalla(t *testing.T) {
	m := &mallaALaVista{nx: 3, ny: 2, nudos: []punto{{0, 0}, {0.5, 0}, {1, 0}, {0, 1}, {0.5, 1}, {1, 1}}, hielo: []float64{1, 1, 0, 1, 1, 0}}
	img := sobreLaFoto{Malla: m}.dibujar(200, 100, 1, recuadroDeFoto{0, 0, 200, 100, 0})
	if c := img.RGBAAt(50, 50); c.B <= c.R || c.A < 100 {
		t.Errorf("lo congelado se ve %v", c)
	}
	if c := img.RGBAAt(150, 50); c.A >= 100 || c.A == 0 { // a medias entre lo congelado y lo suelto
		t.Errorf("a medias se ve %v", c)
	}
	if c := img.RGBAAt(100, 50); c.R < 100 {
		t.Errorf("en la línea se ve %v", c)
	}
}

// TestLosGuionesSiguenDeUnTramoAlOtro: los de un contorno pintado a mano son más cortos que un guion,
// y sin contarlos seguidos saldría todo lleno.
func TestLosGuionesSiguenDeUnTramoAlOtro(t *testing.T) {
	linea := make([]punto, 101)
	for i := range linea {
		linea[i] = punto{float64(i) / 100, 0.5}
	}
	img := sobreLaFoto{Punteadas: [][]punto{linea}}.dibujar(200, 20, 1, recuadroDeFoto{0, 0, 200, 20, 0})
	llenos := 0
	for i := range 200 {
		if img.RGBAAt(i, 10).A > 127 {
			llenos++
		}
	}
	if llenos < 80 || llenos > 120 {
		t.Errorf("de 200 puntos hay %d llenos", llenos)
	}
}

// TestLaListaConoceElRetoque: lo que lleva una capa de retoque se pliega y se mete en ella, y un
// ajuste no.
func TestLaListaConoceElRetoque(t *testing.T) {
	x := aSeleccionar(t)
	dedo := api.PasoReceta{Tipo: model.PasoDedo, Params: map[string]float64{"fuerza": 0.5}, Mascara: deZona(model.Trazo{Radio: 0.03, Puntos: []float64{0.2, 0.5, 0.3, 0.5}})}
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{
		{Tipo: model.PasoRetoque, Pasos: []api.PasoReceta{dedo}}, {Tipo: api.PasoExposicion, Params: map[string]float64{"valor": 1, "opacidad": 1}},
	}})
	x.e.pestana = pestanaDeCapas
	x.a.pintarEditor()
	capa := x.a.v.Traduce(catalogo().Rotulos[model.PasoRetoque])
	plegar := x.a.v.Traduce("editor.groupCollapse", i18n.Vars{"name": capa})
	enElEditor(t, x.e, func(b *ui.BotonIcono) bool { return b.Rotulo == plegar }).Tapped(&fyne.PointEvent{})
	if len(x.e.taller.filas) != 2 {
		t.Errorf("cerrada quedan %d filas", len(x.e.taller.filas))
	}
	menu := func(nombre string) bool {
		opciones := x.a.v.Traduce("editor.layerOptions", i18n.Vars{"name": nombre})
		enElEditor(t, x.e, func(b *ui.BotonIcono) bool { return b.Rotulo == opciones }).Tapped(&fyne.PointEvent{})
		arriba := x.w.Canvas().Overlays().Top()
		defer x.w.Canvas().Overlays().Remove(arriba)
		return seLee(arriba, x.a.v.Traduce("editor.layerIntoGroup")) || mandoCon(arriba, x.a.v.Traduce("editor.layerIntoGroup")) != nil
	}
	if menu(x.a.v.Traduce(catalogo().Rotulos[api.PasoExposicion])) {
		t.Error("una exposición se deja meter en una capa de retoque")
	}
}
