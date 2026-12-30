// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// deFunciones lleva lo que pintan las veinte: aspecto, texto, recorte, volteo, fondo, gráficos
// con sus rótulos, animaciones con sus tiempos y una tabla.
func deFunciones(t *testing.T) string {
	t.Helper()
	foto := pngDe(t, 60, 40, color.NRGBA{R: 14, G: 116, B: 144, A: 255})
	return strings.NewReplacer("FOTO", foto, "FONDO", pngDe(t, 32, 18, color.NRGBA{R: 220, G: 252, B: 231, A: 255})).Replace(`{"slides":[` +
		`{"id":"a","boxes":[` +
		`{"id":"t","x":6,"y":6,"w":44,"h":30,"html":"<p style=\"text-align: justify; margin-left: 40px\">Agua: H<sub>2</sub>O y 10 m<sup>2</sup>. Un texto justificado que ocupa tres líneas o más dentro de su caja.</p>","valign":"middle","pad":16},` +
		`{"id":"f","x":56,"y":8,"w":18,"h":24,"kind":"shape","html":"","shape":"rect","fill":"#FEF3C7","strokeWidth":6,"dash":"dash","shadow":true},` +
		`{"id":"g","x":78,"y":8,"w":16,"h":24,"kind":"shape","html":"","shape":"star","fill":"#DC2626","opacity":0.5,"link":"https://example.org/informe"},` +
		`{"id":"i","x":6,"y":50,"w":30,"h":36,"kind":"image","html":"","src":"FOTO","crop":{"t":0,"r":0.25,"b":0,"l":0},"flipH":true,"anims":[{"type":"fade","order":1,"dur":900,"delay":250},{"type":"pulse","order":2,"trigger":"after"}]},` +
		`{"id":"c","x":42,"y":42,"w":54,"h":52,"kind":"chart","html":"","chart":{"type":"bar","grid":[["","Norte","Sur"],["Ene","10","6"],["Feb","15","9"],["Mar","12","14"]],"title":"Ventas por zona","legend":"right","labels":true}}],` +
		`"connectors":[{"id":"k","kind":"straight","from":{"x":50,"y":36},"to":{"x":56,"y":20},"endArrow":true,"strokeWidth":4,"dash":"dot"}],` +
		`"transition":"fade","transitionMs":800,"advance":12,"notes":"notas del ponente"},` +
		`{"id":"b","bgImage":"FONDO","boxes":[{"id":"d","x":8,"y":10,"w":40,"h":70,"kind":"chart","html":"","chart":{"type":"pie","variant":"doughnut","grid":[["","A"],["Uno","3"],["Dos","5"],["Tres","2"]],"legend":"bottom","labels":true}},` +
		`{"id":"h","x":52,"y":10,"w":40,"h":36,"kind":"chart","html":"","chart":{"type":"bar","variant":"barh","grid":[["","A"],["Uno","3"],["Dos","5"]]}},` +
		`{"id":"j","x":52,"y":54,"w":40,"h":36,"kind":"chart","html":"","chart":{"type":"line","variant":"area","grid":[["","A","B"],["Uno","3","1"],["Dos","5","2"],["Tres","4","6"]]}}]},` +
		`{"id":"e","boxes":[{"id":"q","x":10,"y":20,"w":70,"h":40,"html":"<table><tbody><tr><td>Mes</td><td>Ventas</td></tr><tr><td>Enero</td><td>120</td></tr></tbody></table>"}]},` +
		`{"id":"o","boxes":[],"hidden":true},{"id":"z","boxes":[{"id":"y","x":10,"y":40,"w":80,"h":20,"html":"<h1 style=\"text-align: center\">Gracias</h1>"}]}]}`)
}

// TestCapturasDeLasVeinte deja en SYTUE_CAPTURAS lo nuevo de la cinta, los paneles, el visor y
// el teléfono, en claro y en oscuro. Sin la variable no hace nada: es la cámara.
func TestCapturasDeLasVeinte(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone quien lanza el test
		t.Fatal(err)
	}
	sinTic(t)
	defer tema.Elegir("")
	for _, variante := range []string{"claro", "oscuro"} {
		for _, telefono := range []bool{false, true} {
			volver := ui.TactilDePrueba(telefono)
			tema.Elegir(variante)
			fin := "-escritorio-" + variante
			if telefono {
				fin = "-telefono-" + variante
			}
			foto := func(w fyne.Window, nombre string) {
				t.Helper()
				fyne.DoAndWait(func() {})
				f, err := os.Create(filepath.Join(dir, nombre+fin+".png")) //nolint:gosec // la ruta la pone quien lanza el test
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, w.Canvas().Capture()); err != nil {
					t.Fatal(err)
				}
				_ = f.Close()
			}
			capturarEditor(t, telefono, foto)
			capturarVisor(t, telefono, foto)
			volver()
		}
	}
}

func capturarEditor(t *testing.T, telefono bool, foto func(fyne.Window, string)) {
	ctx := &editor.Contexto{Tipo: editor.Presentacion, Estado: editor.Listo, Zoom: 100, T: traductor(t), Titulo: "Resultados"}
	e := NuevoEditor(ctx)
	e.Programar = func(time.Duration, func()) {}
	e.ElegirImagen = func(func([]byte)) {}
	ctx.Lienzo = e
	ctx.SoloLectura = !e.Cargar(deFunciones(t))
	ctx.Paneles = panelesDe(e, nil)
	marco := editor.NuevoMarco(ctx, Registro(e), func() {})
	cromo := ctx.Refrescar
	ctx.Refrescar = func() { cromo(); e.Refrescar() }
	ctx.Refrescar()
	w := test.NewTempWindow(t, container.NewStack(marco.Montado(), e.Avisos()))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	if telefono {
		w.Resize(fyne.NewSize(390, 788))
	}
	fyne.CurrentApp().Settings().SetTheme(fyne.CurrentApp().Settings().Theme())
	foto(w, "editor")
	ver := func(id, panel, nombre string) {
		e.SeleccionarSolo(id)
		e.abajo = panel
		e.recomponer()
		ctx.Refrescar()
		foto(w, nombre)
	}
	ver("t", abajoObjeto, "objeto-texto")
	ver("f", abajoObjeto, "objeto-forma")
	ver("i", abajoObjeto, "objeto-imagen")
	ver("", abajoObjeto, "objeto-nada")
	ver("c", abajoGrafico, "grafico")
	ver("i", abajoAnim, "animaciones")
	e.abajo = ""
	if telefono {
		e.SeleccionarSolo("")
		ctx.Refrescar()
		dock := buscarEn[*editor.DockMovil](w)
		dock.AbrirHojaFormato()
		seg := buscar[*ui.Segmentado](w.Canvas().Overlays().Top())[0]
		foto(w, "hoja-texto")
		seg.Elegir(2)
		seg.AlElegir(2)
		foto(w, "hoja-diapositiva")
		dock.CerrarHoja()
		dock.AbrirHojaMas()
		foto(w, "hoja-mas")
		dock.CerrarHoja()
		return
	}
	e.SeleccionarSolo("f")
	e.alternarPincel()
	foto(w, "pincel")
	e.soltarPincel()
	ctx.AbrirPanel(editor.PanelBuscar)
	e.busca.Buscar("agua", false, false)
	ctx.Refrescar()
	foto(w, "buscar")
	ctx.AbrirPanel(editor.PanelBuscar)
	e.Elegir(1)
	foto(w, "graficos-y-fondo")
	e.Elegir(2)
	e.EmpezarEscritura("q")
	buscarEn[*editor.Cinta](w).Elegir(1)
	foto(w, "tabla")
	e.TerminarEscritura()
	for _, id := range []string{"cloud", "leftRightArrow", "bracePair"} {
		e.NuevaForma(id)
		c := &e.m.Diapos[e.activa].Cajas[len(e.m.Diapos[e.activa].Cajas)-1]
		c.X = map[string]float64{"cloud": 2, "leftRightArrow": 35, "bracePair": 68}[id]
	}
	for _, clave := range []string{"slides.shape.more", "slides.shape.change"} {
		e.recomponer()
		ctx.Refrescar()
		for _, b := range buscar[*editor.BotonCinta](w.Canvas().Content()) {
			if b.Rotulo == ctx.Traducir(clave) {
				b.AlPulsar()
				break
			}
		}
		foto(w, clave)
		for _, o := range w.Canvas().Overlays().List() {
			w.Canvas().Overlays().Remove(o)
		}
	}
}

func capturarVisor(t *testing.T, telefono bool, foto func(fyne.Window, string)) {
	p, w := presentando(t, deFunciones(t))
	w.Resize(fyne.NewSize(1280, 800))
	if telefono {
		w.Resize(fyne.NewSize(390, 788))
	}
	p.Ir(0, Pasos(p.M.Diapos[0]))
	p.alternarLapiz()
	for i := range 30 {
		p.trazar(fyne.NewPos(200+float32(i)*12, 260+float32(i%6)*9), i == 0)
	}
	p.trazar(fyne.NewPos(700, 420), true)
	foto(w, "visor-lapiz")
	p.alternarLapiz()
	p.alternarCuadricula()
	foto(w, "visor-cuadricula")
	p.alternarCuadricula()
	ahora := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	p.Ahora = func() time.Time { return ahora }
	p.Ir(1, 0)
	p.Ensayar(nil)
	ahora = ahora.Add(75 * time.Second)
	p.Refresh()
	p.r.contar()
	foto(w, "visor-ensayo")
	p.verAyuda()
	foto(w, "visor-teclas")
}
