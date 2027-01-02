// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Los mandos que no son de un número, como los usa una persona. Los de la web, en
// `editor-filtros.test.tsx`.
// VISTO EN ROJO (2026-12-28) cada una, rompiendo a mano lo que mira.

// conUnaCapa abre el editor con una foto de esa y la capa elegida.
func conUnaCapa(t *testing.T, tipo string) (*App, fyne.Window, *estadoEditor) {
	t.Helper()
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	e.pestana = pestanaDeCapas
	e.taller.anyadir(tipo)
	return a, w, e
}

// pulsarNombrado pulsa el mando con ese texto ya traducido.
func pulsarNombrado(t *testing.T, e *estadoEditor, texto string) {
	t.Helper()
	m := mandoCon(e.capa, texto)
	if m == nil {
		t.Fatalf("no hay mando %q", texto)
	}
	m.Tapped(&fyne.PointEvent{})
}

func deslizadorDe(t *testing.T, a *App, clave string) *ui.Deslizador {
	t.Helper()
	return enElEditor(t, a.ed, func(d *ui.Deslizador) bool { return d.Rotulo == a.v.Traduce(clave) })
}

func validaLaReceta(t *testing.T, e *estadoEditor) {
	t.Helper()
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestCadaPuntoTieneLosSuyos: un campo de desenfoque se lleva por sus puntos en la foto y en el
// panel, el que se arrastra se abre, y no se puede quedar sin ninguno ni pasar de los que caben.
func TestCadaPuntoTieneLosSuyos(t *testing.T) {
	a, _, e := conUnaCapa(t, model.PasoCampo)
	numero := func(n int) string { return a.v.Traduce("editor.pointN", i18n.Vars{"n": n}) }
	abiertos := func() (n int) {
		recorrer(e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if d, es := o.(*ui.Deslizador); es && d.Rotulo == a.v.Traduce("editor.radius") {
				n++
			}
		})
		return n
	}
	if abiertos() != 1 {
		t.Fatalf("de entrada hay %d puntos abiertos", abiertos())
	}
	deslizadorDe(t, a, "editor.radius").AlCambiar(0.05)
	if p := e.elegida().Puntos; p[2] != 0.05 || p[5] != 0.03 {
		t.Fatalf("el radio del primero deja %v", p)
	}
	arrastrarFoto(e.lienzo, punto{0.15, 0.15}, punto{0.3, 0.4})
	e.lienzo.DragEnd()
	if p := e.elegida().Puntos; !casi(p[3], 0.3) || !casi(p[4], 0.4) || p[0] != 0.5 {
		t.Fatalf("arrastrado el segundo queda en %v", p)
	}
	deslizadorDe(t, a, "editor.radius").AlCambiar(0.07)
	if p := e.elegida().Puntos; p[2] != 0.05 || p[5] != 0.07 {
		t.Errorf("el arrastrado no es el abierto: %v", p)
	}
	if s := e.lienzo.sobre.Asas; len(s) != 2 || s[0].Suya || !s[1].Suya {
		t.Errorf("en la foto se marca %+v", s)
	}
	pulsarNombrado(t, e, numero(2))
	if abiertos() != 0 {
		t.Error("tocar el nombre no lo cierra")
	}
	pulsarNombrado(t, e, numero(1))
	if deslizadorDe(t, a, "editor.radius").Valor != 0.05 {
		t.Error("el que se abre no es el suyo")
	}

	pulsarNombrado(t, e, a.v.Traduce("editor.removeNamed", i18n.Vars{"name": numero(1)}))
	if p := e.elegida().Puntos; len(p) != 3 || !casi(p[0], 0.3) {
		t.Errorf("quitado el primero queda %v", p)
	}
	if mandoCon(e.capa, a.v.Traduce("editor.removeNamed", i18n.Vars{"name": numero(1)})) != nil {
		t.Error("deja quitar el único que queda")
	}
	for range 15 {
		pulsarEditor(t, a, "editor.pointAdd")
	}
	if p := e.elegida().Puntos; len(p) != 48 || mandoCon(e.capa, a.v.Traduce("editor.pointAdd")) != nil {
		t.Errorf("hay %d números y se puede añadir otro", len(p))
	}
	if abiertos() != 1 || len(e.lienzo.sobre.Asas) != 16 || !e.lienzo.sobre.Asas[15].Suya {
		t.Error("el último añadido no se queda abierto")
	}
	pintadas := test.WidgetRenderer(e.lienzo).(*lienzoEditorRenderer).encima.asas
	if vista, otra := pintadas[15], pintadas[14]; !vista.Visible() || !otra.Visible() || vista.StrokeWidth <= otra.StrokeWidth {
		t.Error("en la foto no se ven los dieciséis, con el abierto marcado")
	}
	arrastrarFoto(e.lienzo, punto{0.3, 0.4}, punto{0.2, 0.2})
	e.lienzo.DragEnd()
	validaLaReceta(t, e)
}

// TestUnaLuzVaDeUnSitioAOtro: cada extremo se lleva por separado, y otra capa empieza por la
// primera de las suyas.
func TestUnaLuzVaDeUnSitioAOtro(t *testing.T) {
	a, _, e := conUnaCapa(t, model.PasoIluminacion)
	s := e.lienzo.sobre
	if len(s.Asas) != 2 || !slices.Equal(s.Lineas[len(s.Lineas)-1], []punto{{0.2, 0.1}, {0.5, 0.5}}) {
		t.Fatalf("la luz se ve %+v con %v", s.Asas, s.Lineas)
	}
	arrastrarFoto(e.lienzo, punto{0.5, 0.5}, punto{0.8, 0.7})
	e.lienzo.DragEnd()
	if p := e.elegida().Puntos; p[1] != 0.2 || p[2] != 0.1 || !casi(p[3], 0.8) || !casi(p[4], 0.7) {
		t.Errorf("llevada la punta queda %v", p)
	}
	pulsarEditor(t, a, "editor.lightAdd")
	if len(e.elegida().Puntos) != 24 || e.taller.ficha != 1 {
		t.Errorf("añadir una deja %v, con la %d abierta", e.elegida().Puntos, e.taller.ficha)
	}
	e.taller.anyadir(model.PasoCampo)
	if e.taller.ficha != 0 {
		t.Errorf("otra capa empieza por la %d", e.taller.ficha)
	}
	validaLaReceta(t, e)
}

// TestLoEnfocadoSeLlevaPorSusAsas: la elipse se ensancha y se gira, y la franja solo se gira.
func TestLoEnfocadoSeLlevaPorSusAsas(t *testing.T) {
	_, _, e := conUnaCapa(t, model.PasoProfundidad)
	poner := func(q map[string]float64) {
		e.taller.conCapa("", func(p *api.PasoReceta) { *p = conParams(*p, q) })
	}
	poner(map[string]float64{"modo": 0, "x": 0.5, "y": 0.5, "ancho": 0.2, "alto": 0.1, "angulo": 0})
	// La foto es el doble de ancha: en alto, cada parte del lado largo son dos.
	s := e.lienzo.sobre
	if en := []punto{s.Asas[0].En, s.Asas[1].En, s.Asas[2].En}; !slices.Equal(en, []punto{{0.5, 0.5}, {0.7, 0.5}, {0.5, 0.7}}) {
		t.Fatalf("las asas están en %v", en)
	}
	if n := len(s.Lineas[len(s.Lineas)-1]); n != 65 {
		t.Errorf("la elipse son %d puntos", n)
	}
	arrastrarFoto(e.lienzo, punto{0.5, 0.7}, punto{0.5, 0.9})
	e.lienzo.DragEnd()
	arrastrarFoto(e.lienzo, punto{0.7, 0.5}, punto{0.5, 0.9})
	e.lienzo.DragEnd()
	q := e.elegida().Params
	if !casi(q["alto"], 0.2) || !casi(q["ancho"], 0.2) || q["angulo"] < 85 || q["angulo"] > 95 {
		t.Errorf("queda en %v", q)
	}
	arrastrarFoto(e.lienzo, punto{0.5, 0.5}, punto{0.4, 0.4})
	e.lienzo.DragEnd()
	if q := e.elegida().Params; !casi(q["x"], 0.4) || !casi(q["y"], 0.4) {
		t.Errorf("llevada del centro queda en %v", q)
	}

	poner(map[string]float64{"modo": 1, "x": 0.5, "y": 0.5, "ancho": 0.1, "alto": 0.1, "angulo": 0})
	s = e.lienzo.sobre
	if s.Asas[1].En != (punto{0.75, 0.5}) || len(s.Lineas) < 2 || s.Lineas[len(s.Lineas)-1][0][1] != 0.3 || s.Lineas[len(s.Lineas)-2][0][1] != 0.7 {
		t.Errorf("la franja se ve con %+v y %v", s.Asas, s.Lineas)
	}
	arrastrarFoto(e.lienzo, punto{0.75, 0.5}, punto{0.5, 0.9})
	e.lienzo.DragEnd()
	if q := e.elegida().Params; q["ancho"] != 0.1 || q["angulo"] < 85 || q["angulo"] > 95 {
		t.Errorf("girada la franja queda en %v", q)
	}
	validaLaReceta(t, e)
}

// TestUnaFormulaDiceDondeSeRompe: escribirla cambia la capa, y a medias dice en qué línea.
func TestUnaFormulaDiceDondeSeRompe(t *testing.T) {
	a, _, e := conUnaCapa(t, model.PasoProcedural)
	campo := enElEditor(t, e, func(x *AreaFicha) bool { return x.Rotulo == a.v.Traduce("editor.formula") })
	mandos := catalogo().Mandos[model.PasoProcedural]
	i := slices.IndexFunc(mandos, func(m mandoDeCapa) bool { return m.Que == mandoFormula })
	if campo.Texto() != e.elegida().Texto || !seLee(e.capa, a.v.Traduce("editor.formulaNames", i18n.Vars{"names": mandos[i].Variables[0]})) {
		t.Fatalf("en el campo pone %q, y no se dice con qué se cuenta", campo.Texto())
	}
	campo.PonerTexto("r = l\ng = (l")
	mal := a.v.Traduce("editor.formulaBad", i18n.Vars{"line": 2, "column": 7})
	if p := e.elegida(); p.Texto != "r = l\ng = (l" || !seLee(e.capa, mal) {
		t.Errorf("a medias guarda %q sin decir dónde", p.Texto)
	}
	campo.PonerTexto("r = 1")
	if seLee(e.capa, mal) {
		t.Error("bien escrita sigue quejándose")
	}
	// En la lista se llama por lo que es, y no por lo que pone en ella.
	if nombre := nombreDeCapa(a.v, *e.elegida()); nombre != a.v.Traduce("editor.procedural") {
		t.Errorf("se llama %q", nombre)
	}
	validaLaReceta(t, e)
}

// TestLoQueEntiendeUnaFormula: lo que dice la ayuda es lo que hay, ni más ni menos.
func TestLoQueEntiendeUnaFormula(t *testing.T) {
	aplicar := make([][]string, model.EspacioLab+1)
	for espacio := range aplicar {
		aplicar[espacio] = render.VariablesDeAplicar(espacio)
	}
	for tipo, suyas := range map[string][][]string{
		model.PasoEcuaciones: {render.VariablesDeEcuaciones}, model.PasoProcedural: {render.VariablesDeProcedural},
		model.PasoAplicar: aplicar,
	} {
		mandos := catalogo().Mandos[tipo]
		dicen := mandos[slices.IndexFunc(mandos, func(m mandoDeCapa) bool { return m.Que == mandoFormula })].Variables
		if len(dicen) != len(suyas) {
			t.Fatalf("%s: la ayuda dice las de %d espacios y hay %d", tipo, len(dicen), len(suyas))
		}
		for i := range suyas {
			dice, hay := strings.Split(dicen[i], ", "), slices.Concat(suyas[i], formula.Nombres())
			slices.Sort(dice)
			slices.Sort(hay)
			if !slices.Equal(dice, hay) {
				t.Errorf("%s: la ayuda dice %v y hay %v", tipo, dice, hay)
			}
		}
	}
}

// TestLosPesosSeEscriben: cada uno en su sitio, y al cambiar de cuadrícula el del centro sigue
// en el centro.
func TestLosPesosSeEscriben(t *testing.T) {
	a, _, e := conUnaCapa(t, model.PasoMatriz)
	celda := func(fila, columna int) *ui.Entrada {
		return enElEditor(t, e, func(x *ui.Entrada) bool {
			return x.Rotulo == a.v.Traduce("editor.kernelCell", i18n.Vars{"row": fila, "column": columna})
		})
	}
	cuadricula := func(i int) {
		enElEditor(t, e, func(s *ui.Segmentado) bool { return s.Rotulo == a.v.Traduce("editor.size") }).AlElegir(i)
	}
	if celda(2, 2).Texto() != "5" {
		t.Fatalf("en el centro pone %q", celda(2, 2).Texto())
	}
	celda(1, 3).PonerTexto("-1,5")
	celda(3, 1).PonerTexto("700")
	celda(3, 2).PonerTexto("-")
	if p := e.elegida().Puntos; !slices.Equal(p, []float64{0, -1, -1.5, -1, 5, -1, 100, -1, 0}) {
		t.Errorf("quedan %v", p)
	}
	cuadricula(1)
	if p := e.elegida().Puntos; len(p) != 25 || p[12] != 5 || p[8] != -1.5 || celda(3, 3).Texto() != "5" {
		t.Errorf("de 5 quedan %v", p)
	}
	cuadricula(0)
	if p := e.elegida().Puntos; !slices.Equal(p, []float64{0, -1, -1.5, -1, 5, -1, 100, -1, 0}) {
		t.Errorf("de vuelta quedan %v", p)
	}
	validaLaReceta(t, e)
}

// TestUnaCurvaQueSePuedeNoLlevar: la de cizalla, recta, es no llevar ninguna.
func TestUnaCurvaQueSePuedeNoLlevar(t *testing.T) {
	_, _, e := conUnaCapa(t, model.PasoCizalla)
	c := enElEditor(t, e, func(*CurvaEditable) bool { return true })
	c.AlCambiar([]float64{0, 0, 0.5, 0.8, 1, 1}, "")
	if len(e.elegida().Puntos) != 6 {
		t.Fatalf("queda %v", e.elegida().Puntos)
	}
	c.AlCambiar([]float64{0, 0, 1, 1}, "")
	if p := e.elegida().Puntos; p != nil {
		t.Errorf("recta queda %v", p)
	}
	validaLaReceta(t, e)
}

// ondasDePrueba es un espectro de 64 de lado con esos puntos: x, y, fuerza.
func ondasDePrueba(puntos ...[3]int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for i := range m.Pix {
		m.Pix[i] = 10
	}
	for _, p := range puntos {
		v := uint8(p[2]) //nolint:gosec // entre 0 y 255
		m.SetNRGBA(p[0], p[1], color.NRGBA{R: v, G: v, B: v, A: 255})
	}
	return m
}

// TestDeUnToqueALaOnda: los mismos casos que `editor/espectro.test.ts`.
func TestDeUnToqueALaOnda(t *testing.T) {
	en := func(x, y float64) punto { return punto{(x + 0.5) / 64, (y + 0.5) / 64} }
	for i, c := range []struct {
		espectro *image.NRGBA
		en, onda punto
	}{
		{ondasDePrueba([3]int{44, 30, 200}), en(42, 29), punto{24, -4}},
		{ondasDePrueba([3]int{44, 30, 200}, [3]int{41, 29, 120}), en(42, 29), punto{24, -4}},
		{ondasDePrueba([3]int{44, 30, 200}, [3]int{32, 32, 255}), en(42, 29), punto{24, -4}},
		{ondasDePrueba([3]int{44, 30, 200}, [3]int{41, 29, 200}), en(42, 29), punto{18, -6}},
		{ondasDePrueba(), en(42, 29), punto{20, -6}},
		{ondasDePrueba([3]int{48, 35, 255}), en(42, 29), punto{20, -6}},
		{ondasDePrueba(), punto{1, 1}, punto{62, 62}},
		{ondasDePrueba(), punto{0, 0}, punto{-64, -64}},
	} {
		if o := ondaEn(c.espectro, 128, c.en); o != c.onda {
			t.Errorf("%d: %v, y es %v", i, o, c.onda)
		}
	}
	if s := sitioDeOnda(128, punto{24, -4}); s != (punto{44.0 / 64, 30.0 / 64}) {
		t.Errorf("se ve en %v", s)
	}
}

// aRayas es una foto gris con una trama de ese periodo a lo ancho.
func aRayas(w, h, periodo int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			v := uint8(100)
			if x%periodo < periodo/2 {
				v = 150
			}
			m.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	return m
}

// TestUnaTramaSeQuitaTocandola: en el visor salen las ondas de lo que hay debajo de la capa;
// tocar la fuerte la añade, y tocarla otra vez, a cualquiera de los dos lados, la abre.
func TestUnaTramaSeQuitaTocandola(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, aRayas(256, 128, 8)) // 32 ondas de lado a lado
	e.pestana = pestanaDeCapas
	e.taller.anyadir(model.PasoFrecuencias)
	esperar(t, "no llegan las ondas", func() bool { return e.taller.ondas.img != nil })
	x := enElEditor(t, e, func(*VisorDeOndas) bool { return true })
	tocar := func(u, v float64) {
		s := sitioDeOnda(e.taller.ondas.cuantas, punto{u, v})
		x.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(s[0])*x.Size().Width, float32(s[1])*x.Size().Width)})
	}
	if x.Size().Width < 100 || x.Size().Width != x.Size().Height || e.taller.ondas.cuantas != 256 {
		t.Fatalf("el visor mide %v y le caben %v", x.Size(), e.taller.ondas.cuantas)
	}
	tocar(35, 2)
	if p := e.elegida().Puntos; !slices.Equal(p, []float64{32, 0, 8}) {
		t.Fatalf("al tocar la trama se añade %v", p)
	}
	pulsarEditor(t, a, "editor.patternAdd")
	if len(e.elegida().Puntos) != 6 || e.taller.ficha != 1 {
		t.Fatalf("el botón deja %v", e.elegida().Puntos)
	}
	tocar(-32, 0)
	if len(e.elegida().Puntos) != 6 || e.taller.ficha != 0 {
		t.Errorf("tocar su otro lado deja %v, con la %d abierta", e.elegida().Puntos, e.taller.ficha)
	}
	// La capa no cambia lo que hay debajo de ella; otra puesta antes, sí.
	clave := e.taller.ondas.clave
	e.taller.anyadir(model.PasoFrecuencias)
	if e.taller.ondas.clave == clave {
		t.Error("con otra capa debajo sigue contando las de antes")
	}
	validaLaReceta(t, e)
}

// TestLasCapasSeLlevanEnUnaTabla: el fichero va a descargas o, en un teléfono, al menú
// Compartir, con lo que es solo color; lo demás se dice.
func TestLasCapasSeLlevanEnUnaTabla(t *testing.T) {
	a, w, e := conUnaCapa(t, api.PasoExposicion)
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Params["valor"] = 1 })
	e.taller.anyadir(model.PasoVineta)
	guardados := map[string][]byte{}
	a.Guardar = func(nombre string, datos []byte) (string, error) {
		guardados[nombre] = datos
		return "/descargas/" + nombre, nil
	}
	exportar := func(formato string) {
		pulsarEditor(t, a, "editor.lutExport")
		recorrer(w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if x, es := o.(*ui.ElementoMenu); es && x.Texto == "."+formato {
				x.Tapped(&fyne.PointEvent{})
			}
		})
	}
	base := strings.TrimSuffix(e.foto.Name, filepath.Ext(e.foto.Name))
	fuera := a.v.Traduce("editor.lutSkipped", i18n.Vars{"names": a.v.Traduce(catalogo().Rotulos[model.PasoVineta])})
	for _, formato := range render.FormatosDeLUT {
		e.aviso = ""
		exportar(formato)
		esperar(t, "no se dice dónde queda", func() bool {
			return e.aviso == a.v.Traduce("editor.lutSaved", i18n.Vars{"path": "/descargas"})+" "+fuera
		})
		if _, vale := render.LeerLUT("x."+formato, guardados[base+"."+formato]); !vale {
			t.Errorf(".%s: lo guardado no se puede leer (hay %v)", formato, slices.Collect(maps.Keys(guardados)))
		}
	}

	con, movil := compartirCon, compartirLUT
	t.Cleanup(func() { compartirCon, compartirLUT = con, movil })
	t.Setenv("TMPDIR", t.TempDir())
	var ruta string
	compartirCon = func(_ fyne.Window, _ fyne.CanvasObject, r []string, _ string) error { ruta = r[0]; return nil }
	compartirLUT = func() bool { return true }
	clear(guardados)
	exportar("cube")
	esperar(t, "no se comparte", func() bool { return ruta != "" })
	datos, err := os.ReadFile(ruta) //nolint:gosec // la ruta es de la prueba
	if _, vale := render.LeerLUT(ruta, datos); err != nil || !vale || filepath.Base(ruta) != base+".cube" || len(guardados) > 0 || e.aviso != fuera {
		t.Errorf("se comparte %q (%v) y se avisa %q", ruta, err, e.aviso)
	}
}
