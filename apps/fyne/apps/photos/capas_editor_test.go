// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// conCapasDePrueba es una receta como las que guarda la web: un retoque, un deslizador, una
// capa con máscara y un texto.
func conCapasDePrueba() api.Receta {
	return api.Receta{Version: 1, Pasos: []api.PasoReceta{
		{Tipo: model.PasoOjosRojos, Params: map[string]float64{"x": 0.5, "y": 0.5, "radio": 0.1}},
		{Tipo: api.PasoExposicion, Params: map[string]float64{"valor": 0.3}},
		{
			Tipo: api.PasoExposicion, Params: map[string]float64{"valor": 1, "opacidad": 1}, Mezcla: "trama",
			Mascara: &model.Mascara{Tipo: model.MascaraPincel, Trazos: []model.Trazo{{Radio: 0.1, Dureza: 1, Puntos: []float64{0.2, 0.2, 0.4, 0.2}}}},
		},
		{Tipo: model.PasoTexto, Texto: "Hola", Params: map[string]float64{
			"x": 0.5, "y": 0.5, "tamanyo": 0.1, "fuente": 1, "angulo": 0, "r": 1, "g": 1, "b": 1, "opacidad": 1,
		}},
	}}
}

func tiposDe(r api.Receta) (tipos []string) {
	for _, p := range r.Pasos {
		tipos = append(tipos, p.Tipo)
	}
	return tipos
}

// TestUnDeslizadorNoTocaLasCapas: mover la exposición cambia su paso y no la capa de
// exposición que pintó el pincel, y el paso nuevo va por debajo de las capas.
func TestUnDeslizadorNoTocaLasCapas(t *testing.T) {
	r := conCapasDePrueba()
	if v := valorDe(r, api.PasoExposicion); v != 0.3 {
		t.Fatalf("el deslizador marca %v: lee la capa", v)
	}
	r = conValor(conValor(r, api.PasoExposicion, 0), model.PasoSombras, 0.4)
	if quedan := []string{model.PasoOjosRojos, model.PasoSombras, api.PasoExposicion, model.PasoTexto}; !slices.Equal(tiposDe(r), quedan) {
		t.Fatalf("quedan %v y tocaba %v", tiposDe(r), quedan)
	}
	if p := r.Pasos[2]; p.Mezcla != "trama" || p.Mascara == nil || len(p.Mascara.Trazos) != 1 {
		t.Errorf("la capa ha perdido lo suyo: %+v", p)
	}
}

// TestLasCapasSeOrdenanYSeDeshacen: subir, bajar, duplicar, ocultar, borrar y la opacidad en
// el editor abierto, y deshacer cada cosa de una vez.
func TestLasCapasSeOrdenanYSeDeshacen(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	guardada := conCapasDePrueba()
	e.historial, e.guardada = historialDe(guardada), guardada.Clonar()
	ponerFoto(a, render.NRGBA(bandas(400, 200)))

	// 0 los ojos rojos, 1 la exposición pintada, 2 el texto.
	ta := e.taller
	for nombre, c := range map[string]struct {
		que    func()
		tipos  []string
		elige  int
		oculta bool
	}{
		"subir":    {func() { ta.cruzar(1, 1) }, []string{model.PasoOjosRojos, api.PasoExposicion, model.PasoTexto, api.PasoExposicion}, 2, false},
		"bajar":    {func() { ta.cruzar(2, -1) }, []string{model.PasoOjosRojos, api.PasoExposicion, model.PasoTexto, api.PasoExposicion}, 1, false},
		"duplicar": {func() { ta.duplicar([]int{2}) }, []string{model.PasoOjosRojos, api.PasoExposicion, api.PasoExposicion, model.PasoTexto, model.PasoTexto}, 3, false},
		"dos":      {func() { ta.duplicar([]int{1, 2}) }, []string{model.PasoOjosRojos, api.PasoExposicion, api.PasoExposicion, api.PasoExposicion, model.PasoTexto, model.PasoTexto}, 4, false},
		"borrar":   {func() { ta.quitarCapas([]int{0}) }, []string{api.PasoExposicion, api.PasoExposicion, model.PasoTexto}, -1, false},
		"ocultar":  {func() { ta.ocultar([]int{2}, true) }, tiposDe(guardada), -1, true},
	} {
		c.que()
		if !slices.Equal(tiposDe(e.receta), c.tipos) || e.capaElegida != c.elige || e.receta.Pasos[len(e.receta.Pasos)-1].Oculto != c.oculta {
			t.Errorf("%s deja %v con la %d elegida", nombre, tiposDe(e.receta), e.capaElegida)
		}
		a.deshacerEditor()
		if !e.receta.Igual(guardada) {
			t.Fatalf("deshacer %s deja %v", nombre, tiposDe(e.receta))
		}
		e.elegir()
	}
	// El retoque se queda debajo: la capa más baja no se cruza con él.
	ta.cruzar(1, -1)
	if !e.receta.Igual(guardada) {
		t.Errorf("una capa ha bajado por debajo del retoque: %v", tiposDe(e.receta))
	}
	// Arrastrar la opacidad es un solo cambio.
	e.elegir(1)
	for _, x := range []float64{0.8, 0.5, 0.2} {
		e.taller.conCapa(mandoOpacidad, func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{mandoOpacidad: x}) })
	}
	if o := e.receta.Pasos[2].Params[mandoOpacidad]; o != 0.2 {
		t.Errorf("la opacidad es %v", o)
	}
	a.deshacerEditor()
	if !e.receta.Igual(guardada) {
		t.Errorf("deshacer la opacidad deja %v", e.receta.Pasos[2])
	}
}

// TestLasPestanasDelEditor: la de capas está siempre, que es donde se estrenan, y una cifrada
// solo se queda sin la de Sytue AI.
func TestLasPestanasDelEditor(t *testing.T) {
	d := Editor{Receta: api.RecetaVacia(), Pestana: pestanaDeCapas}
	if d.pestana() != pestanaDeCapas {
		t.Error("sin capas no hay dónde añadir la primera")
	}
	d.Cifrada = true
	if !slices.Equal(d.pestanas(), []pestana{pestanaDeAjustes, pestanaDeCapas, pestanaDeSeleccion}) {
		t.Errorf("una cifrada enseña %v", d.pestanas())
	}
}

// TestLasCapasSeVenEnSuSitio: lo pintado en la web lleva la máscara en su
// sitio aunque la foto esté recortada.
func TestLasCapasSeVenEnSuSitio(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for i := range src.Pix {
		src.Pix[i] = 100
		if i%4 == 3 {
			src.Pix[i] = 255
		}
	}
	r := api.Receta{Version: 1, Pasos: []api.PasoReceta{
		{Tipo: api.PasoRecorte, Params: map[string]float64{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 1}},
		{Tipo: api.PasoExposicion, Params: map[string]float64{"valor": 1}, Mascara: &model.Mascara{
			Tipo: model.MascaraPincel, Trazos: []model.Trazo{{Radio: 0.1, Dureza: 1, Puntos: []float64{0.9, 0.5}}},
		}},
	}}
	f := fuenteDe(src, r, render.Previa{})
	m := render.NRGBA(render.Capas(f, model.Receta(r), src.Rect.Size()))
	if dentro, fuera := m.NRGBAAt(80, 50).R, m.NRGBAAt(20, 50).R; dentro != 200 || fuera != 100 {
		t.Errorf("donde se pintó hay %d (toca 200) y fuera %d (toca 100)", dentro, fuera)
	}
}

// TestArrastrarUnMandoPintaReducido: si pintar entera se nota, mientras el pulgar se arrastra
// se pinta una copia más pequeña y, al soltar, la foto de verdad. Con el teclado, siempre
// entera, que no hay un «soltar» que la acabe.
//
// VISTO EN ROJO (2026-12-28): sin PonerDeprisa(false) al soltar la foto se queda borrosa; sin
// `deprisa` en pintar, no se reduce nunca.
func TestArrastrarUnMandoPintaReducido(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	// Rayas de un píxel: reducidas se vuelven un gris.
	rayas := image.NewNRGBA(image.Rect(0, 0, 1000, 500))
	for i := range rayas.Pix {
		if i%4 == 3 || i/4%2 == 0 {
			rayas.Pix[i] = 255
		}
	}
	ponerFoto(a, rayas)
	l := e.lienzo
	r := &lienzoEditorRenderer{l: l}
	nitida := func() bool {
		m, bien := r.generar(1000, 500).(*image.NRGBA)
		return bien && m.NRGBAAt(500, 250).R > 200 && m.NRGBAAt(501, 250).R < 60
	}
	if !nitida() {
		t.Fatal("la foto quieta no sale entera")
	}
	m := e.mandos[model.PasoRuido]
	m.Resize(fyne.NewSize(200, 20))
	arrastrar := func(x float32) {
		m.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, 10)}})
	}

	l.tardo = 0
	arrastrar(40)
	if !nitida() {
		t.Error("se reduce aunque pintar entera no se note")
	}
	l.tardo = time.Second
	arrastrar(20)
	if nitida() {
		t.Error("arrastrando se sigue pintando entera")
	}
	m.DragEnd()
	if !nitida() {
		t.Error("al soltar se queda la reducida")
	}
	l.tardo = time.Second
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if !nitida() {
		t.Error("con el teclado no hay soltar: tiene que salir entera")
	}
}
