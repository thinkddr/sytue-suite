// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/dibujo"
)

// hojaDePrueba es una de 500 por 300 puntos: cada uno son dos unidades.
func hojaDePrueba(t *testing.T) *lienzoDibujo {
	t.Helper()
	test.NewTempApp(t)
	l := nuevoLienzoDibujo(dibujo.Dibujo{Ancho: 1000, Alto: 600}, "Hoja", func() float32 { return 300 })
	w := test.NewWindow(l)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(500, 300))
	l.Resize(fyne.NewSize(500, 300))
	return l
}

func lapizEn(x, y, presion float32, como ...func(*mobile.PenEvent)) *mobile.PenEvent {
	e := &mobile.PenEvent{Pressure: presion}
	e.Position = fyne.NewPos(x, y)
	for _, f := range como {
		f(e)
	}
	return e
}

func conLaGoma(e *mobile.PenEvent)  { e.Tool = mobile.PenEraser }
func conElBoton(e *mobile.PenEvent) { e.Button = true }

// rayaDeLapiz va de un punto a otro apretando igual.
func rayaDeLapiz(l *lienzoDibujo, x0, y0, x1, y1, presion float32, como ...func(*mobile.PenEvent)) {
	l.PenDown(lapizEn(x0, y0, presion, como...))
	l.PenMoved(lapizEn((x0+x1)/2, (y0+y1)/2, presion, como...))
	l.PenUp(lapizEn(x1, y1, 0, como...))
}

func arrastrar(l *lienzoDibujo, x0, y0, x1, y1 float32) {
	e := &fyne.DragEvent{Dragged: fyne.NewDelta(x1-x0, y1-y0)}
	e.Position = fyne.NewPos(x1, y1)
	l.Dragged(e)
}

func TestElLapizEscribeEnLaHoja(t *testing.T) {
	l := hojaDePrueba(t)
	if !l.PenDown(lapizEn(50, 50, 0)) { // al apoyar aún no se sabe lo que se aprieta
		t.Fatal("no quiere el lápiz")
	}
	medio := lapizEn(150, 50, 0.6)
	medio.Earlier = []mobile.PenSample{{Position: fyne.NewPos(100, 90), Pressure: 0.05}}
	l.PenMoved(medio)
	l.PenUp(lapizEn(200, 50, 0))
	if len(l.hoja.Trazos) != 1 {
		t.Fatalf("deja %d trazos", len(l.hoja.Trazos))
	}
	ps := l.hoja.Trazos[0].Puntos
	if len(ps) != 4 || ps[0].X != 100 || ps[0].Y != 100 || ps[1].X != 200 || ps[1].Y != 180 || ps[3].X != 400 {
		t.Fatalf("no pasa por donde ha ido la punta: %v", ps)
	}
	if ps[0].Ancho != ps[1].Ancho || ps[1].Ancho > 0.5 || ps[2].Ancho != 1 || ps[3].Ancho != 1 {
		t.Errorf("los anchos son %v", ps)
	}
	// Un toque es un punto.
	l.PenDown(lapizEn(300, 200, 0.3))
	l.PenUp(lapizEn(300, 200, 0))
	if n := len(l.hoja.Trazos); n != 2 {
		t.Fatalf("un punto deja %d trazos", n)
	}
	// Si el sistema se lo lleva, no queda nada.
	l.PenDown(lapizEn(10, 10, 0.3))
	l.PenMoved(lapizEn(90, 90, 0.3))
	l.PenCancelled(lapizEn(90, 90, 0))
	if n := len(l.hoja.Trazos); n != 2 || l.enCurso() || l.apoyado {
		t.Errorf("cancelado quedan %d", n)
	}
}

func TestLaManoQueEscribeNoPinta(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	l := hojaDePrueba(t)
	// Antes de usar un lápiz, el dedo dibuja.
	arrastrar(l, 10, 10, 60, 10)
	l.DragEnd()
	if len(l.hoja.Trazos) != 1 || l.hoja.Trazos[0].Puntos[0] != (dibujo.Punto{X: 20, Y: 20, Ancho: anchoSinPresion}) {
		t.Fatalf("el dedo deja %+v", l.hoja.Trazos)
	}
	// La mano se apoya antes que el lápiz, y sigue ahí después.
	arrastrar(l, 400, 250, 420, 260)
	l.PenDown(lapizEn(50, 50, 0.3))
	arrastrar(l, 420, 260, 430, 250)
	l.PenUp(lapizEn(150, 50, 0.3))
	arrastrar(l, 430, 250, 400, 200)
	l.DragEnd()
	l.Tapped(&fyne.PointEvent{Position: fyne.NewPos(400, 250)})
	arrastrar(l, 400, 250, 300, 250)
	l.DragEnd()
	if len(l.hoja.Trazos) != 2 {
		t.Fatalf("la mano pinta: %+v", l.hoja.Trazos)
	}
	for _, p := range l.hoja.Trazos[1].Puntos {
		if p.Y != 100 {
			t.Errorf("el trazo pasa por donde estaba la mano: %v", p)
		}
	}
	if len(l.pasado) != 2 {
		t.Errorf("hay %d pasos que deshacer", len(l.pasado))
	}
	// Y si se pide, el dedo vuelve a dibujar.
	l.conDedo = true
	arrastrar(l, 400, 250, 300, 250)
	l.DragEnd()
	if len(l.hoja.Trazos) != 3 {
		t.Error("pedido, el dedo sigue sin dibujar")
	}
	// Aun así, el arrastre que había al llegar el lápiz se deshace y ya no cuenta, tampoco el de la goma.
	for _, util := range []utilDibujo{utilBoligrafo, utilGoma} {
		l.util = util
		antes := len(l.hoja.Trazos)
		arrastrar(l, 30, 0, 30, 20) // con la goma, se lleva el primero
		l.util = utilBoligrafo
		l.PenDown(lapizEn(50, 150, 0.3))
		l.PenUp(lapizEn(150, 150, 0.3))
		arrastrar(l, 30, 20, 30, 200)
		l.DragEnd()
		if n := len(l.hoja.Trazos); n != antes+1 {
			t.Errorf("con el útil %d la mano deja %d trazos y quiero %d", util, n, antes+1)
		}
	}
}

func TestLaGomaQuitaTrazosEnteros(t *testing.T) {
	for nombre, usar := range map[string]func(l *lienzoDibujo){
		"el extremo que borra": func(l *lienzoDibujo) { rayaDeLapiz(l, 100, 20, 100, 180, 0.3, conLaGoma) },
		"el botón del lado":    func(l *lienzoDibujo) { rayaDeLapiz(l, 100, 20, 100, 180, 0.3, conElBoton) },
		"dos golpes": func(l *lienzoDibujo) {
			l.PenDoubleTapped()
			rayaDeLapiz(l, 100, 20, 100, 180, 0.3)
			l.PenDoubleTapped()
			if l.util != utilBoligrafo {
				t.Error("otros dos golpes no vuelven a escribir")
			}
		},
		"el ratón": func(l *lienzoDibujo) { l.util = utilGoma; arrastrar(l, 100, 20, 100, 180); l.DragEnd() },
	} {
		l := hojaDePrueba(t)
		rayaDeLapiz(l, 50, 50, 200, 50, 0.3)
		rayaDeLapiz(l, 50, 150, 200, 150, 0.3)
		rayaDeLapiz(l, 50, 250, 200, 250, 0.3)
		usar(l)
		if len(l.hoja.Trazos) != 1 || l.hoja.Trazos[0].Puntos[0].Y != 500 {
			t.Errorf("%s: quedan %d", nombre, len(l.hoja.Trazos))
			continue
		}
		l.deshacer() // de una vez
		if len(l.hoja.Trazos) != 3 {
			t.Errorf("%s: deshecho quedan %d", nombre, len(l.hoja.Trazos))
		}
		l.TypedShortcut(&fyne.ShortcutRedo{})
		if len(l.hoja.Trazos) != 1 {
			t.Errorf("%s: rehecho quedan %d", nombre, len(l.hoja.Trazos))
		}
		// Pasarla por donde no hay nada no es un paso, y cancelada no quita.
		n := len(l.pasado)
		rayaDeLapiz(l, 400, 20, 400, 100, 0.3, conLaGoma)
		l.PenDown(lapizEn(100, 240, 0.3, conLaGoma))
		l.PenMoved(lapizEn(100, 260, 0.3, conLaGoma))
		l.PenCancelled(lapizEn(100, 260, 0.3, conLaGoma))
		if len(l.pasado) != n || len(l.hoja.Trazos) != 1 {
			t.Errorf("%s: %d pasos y %d trazos", nombre, len(l.pasado), len(l.hoja.Trazos))
		}
	}
}

func TestDeshacerYVaciarLaHoja(t *testing.T) {
	l := hojaDePrueba(t)
	avisos := 0
	l.alCambiar = func() { avisos++ }
	for y := range 3 {
		rayaDeLapiz(l, 50, float32(50+40*y), 200, float32(50+40*y), 0.3)
	}
	l.vaciar()
	l.vaciar() // ya no hay nada
	if len(l.hoja.Trazos) != 0 || len(l.pasado) != 4 {
		t.Fatalf("vacía quedan %d trazos y %d pasos", len(l.hoja.Trazos), len(l.pasado))
	}
	l.TypedShortcut(&fyne.ShortcutUndo{})
	l.TypedShortcut(&fyne.ShortcutUndo{})
	if len(l.hoja.Trazos) != 2 {
		t.Errorf("deshaciendo dos quedan %d", len(l.hoja.Trazos))
	}
	l.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift})
	if len(l.hoja.Trazos) != 3 {
		t.Errorf("rehaciendo quedan %d", len(l.hoja.Trazos))
	}
	l.deshacer()
	rayaDeLapiz(l, 10, 10, 20, 20, 0.3)
	if len(l.futuro) != 0 {
		t.Error("dibujar no olvida lo deshecho")
	}
	if avisos == 0 {
		t.Error("la barra no se entera")
	}
}

// TestLaCapaEnseñaLoQueHay: pintar solo lo nuevo da lo mismo que pintarlo todo.
func TestLaCapaEnseñaLoQueHay(t *testing.T) {
	l := hojaDePrueba(t)
	r := test.WidgetRenderer(l).(*lienzoDibujoRenderer)
	mirar := func(que string) {
		t.Helper()
		img := r.pintarHechos(500, 300).(*image.RGBA)
		quiero := image.NewRGBA(img.Rect)
		l.hoja.Pintar(quiero)
		if !slices.Equal(img.Pix, quiero.Pix) {
			t.Errorf("%s: la capa no es la hoja", que)
		}
		if !r.alDia() {
			t.Errorf("%s: cree que no está al día", que)
		}
	}
	mirar("vacía")
	rayaDeLapiz(l, 50, 50, 200, 50, 0.3)
	if r.alDia() {
		t.Error("no se entera de un trazo nuevo")
	}
	mirar("con uno")
	l.util = utilRotulador
	rayaDeLapiz(l, 100, 20, 100, 150, 0.3)
	mirar("con un rotulador, que va debajo")
	l.util = utilBoligrafo
	rayaDeLapiz(l, 50, 150, 200, 150, 0.9)
	mirar("con otro")
	l.deshacer()
	rayaDeLapiz(l, 50, 250, 200, 250, 0.9) // tantos como antes, y no los mismos
	mirar("cambiando uno por otro")
	l.vaciar()
	mirar("vaciada")
}

func TestElTrazoVivoSaleDondeEstaLaPunta(t *testing.T) {
	l := hojaDePrueba(t)
	l.PenDown(lapizEn(210, 100, 0.9))
	l.PenMoved(lapizEn(290, 100, 0.9))
	r := test.WidgetRenderer(l).(*lienzoDibujoRenderer)
	if !r.vivo.Visible() {
		t.Fatal("no se ve lo que se está dibujando")
	}
	if tam := r.vivo.Size(); tam.Width >= 500 || tam.Height >= 300 {
		t.Errorf("manda a la pantalla %v para una raya", tam)
	}
	tam := r.vivo.Size()
	img := r.pintarVivo(int(tam.Width)*2, int(tam.Height)*2).(*image.RGBA)
	en := fyne.NewPos(250, 100).Subtract(r.vivo.Position())
	if img.RGBAAt(int(en.X*2), int(en.Y*2)).A != 255 {
		t.Error("la tinta no está bajo la punta")
	}
	l.PenUp(lapizEn(290, 100, 0))
	if r.vivo.Visible() {
		t.Error("acabado, sigue como vivo")
	}
}

// TestLaHojaGuardaSuFormaDondeSeAbra: hecha en una tableta y abierta en un teléfono, o plegándolo.
func TestLaHojaGuardaSuFormaDondeSeAbra(t *testing.T) {
	l := hojaDePrueba(t)
	for _, tam := range []fyne.Size{{Width: 300, Height: 700}, {Width: 900, Height: 200}, {Width: 500, Height: 300}} {
		l.Resize(tam)
		en, hoja, k := l.sitio()
		if math.Abs(float64(hoja.Width/hoja.Height-1000.0/600)) > 0.01 || hoja.Width > tam.Width+.01 || hoja.Height > tam.Height+.01 {
			t.Errorf("en %v la hoja mide %v", tam, hoja)
		}
		if p := l.enHoja(en.AddXY(hoja.Width/2, hoja.Height/2), 1); math.Abs(float64(p.X-500)) > 0.1 || math.Abs(float64(p.Y-300)) > 0.1 {
			t.Errorf("en %v el centro es %v", tam, p)
		}
		l.util, l.grosor = utilBoligrafo, 1
		rayaDeLapiz(l, en.X+10, en.Y+10, en.X+40, en.Y+10, 0.9)
		if g := l.hoja.Trazos[len(l.hoja.Trazos)-1].Grosor * k; math.Abs(float64(g-4)) > 0.01 {
			t.Errorf("en %v pinta con %v puntos", tam, g)
		}
	}
}

func TestLosTextosDelDibujoEnTodosLosIdiomas(t *testing.T) {
	if faltan := textosDibujo.Faltan(); len(faltan) > 0 {
		t.Error(strings.Join(faltan, "\n"))
	}
}

// dibujoAbierto es la hoja que hay encima de la ventana, y sus botones por su rótulo.
func dibujoAbierto(w fyne.Window) (l *lienzoDibujo, botones map[string]func()) {
	botones = map[string]func(){}
	for _, capa := range w.Canvas().Overlays().List() {
		recorrerInterno(capa, func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *lienzoDibujo:
				l = x
			case *ui.Boton:
				if !x.Inerte && !x.Cargando && x.Visible() {
					botones[x.AccessibilityLabel()] = x.AlPulsar
				}
			case *ui.BotonIcono:
				if !x.Inerte && x.Visible() {
					botones[x.Rotulo] = x.AlPulsar
				}
			}
		})
	}
	return l, botones
}

func notaConEditor(t *testing.T) (*Pantalla, *servicioFalso, fyne.Window, *EditorNota) {
	t.Helper()
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, nil, api.Note{ID: "n1", NotebookID: "c1", Kind: "text", Content: "<p>Plano: </p>"})
	falso.eco = map[string]bool{"PUT /notes/n1": true}
	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	p.win = w
	w.Resize(fyne.NewSize(1280, 800))
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	if p.edicion == nil {
		t.Fatal("no se ha abierto el editor")
	}
	return p, falso, w, p.edicion.editor
}

// enElHilo hace algo en el de la interfaz y espera.
func enElHilo[T any](f func() T) (v T) {
	fyne.DoAndWait(func() { v = f() })
	return v
}

// TestUnDibujoVaALaNotaYSeVuelveAAbrir es el viaje entero: «Dibujo…», insertarlo, y editarlo sin
// que la nota se quede con los dos.
func TestUnDibujoVaALaNotaYSeVuelveAAbrir(t *testing.T) {
	p, _, w, ed := notaConEditor(t)
	i := slices.IndexFunc(comandos, func(c comando) bool { return c.id == "dibujo" })
	if c := comandos[i]; !ed.comandoDisponible(c) || ed.rotuloComando(c) != "Dibujo…" || !strings.Contains(ed.descComando(c), "lápiz") {
		t.Fatalf("en el menú sale %q: %q", ed.rotuloComando(c), ed.descComando(c))
	}
	fyne.DoAndWait(func() { ed.aplicarComando(comandos[i]) })
	l, botones := dibujoAbierto(w)
	if l == nil {
		t.Fatal("no se abre la hoja")
	}
	if botones["Insertar"] != nil {
		t.Error("deja insertar una hoja vacía")
	}
	if botones["Dibujar también con el dedo"] != nil {
		t.Error("habla del dedo sin haber visto un lápiz")
	}
	fyne.DoAndWait(func() { rayaDeLapiz(l, 50, 50, 200, 80, 0.4) })
	_, botones = dibujoAbierto(w)
	if botones["Insertar"] == nil || botones["Dibujar también con el dedo"] == nil {
		t.Fatalf("con un trazo de lápiz los botones son %v", botones)
	}
	fyne.DoAndWait(botones["Insertar"])
	adjuntos := func() []Adjunto {
		return enElHilo(func() []Adjunto { n, _ := p.nota("n1"); return n.Adjuntos })
	}
	esperar(t, func() bool { return strings.Contains(enElHilo(ed.HTML), `src="adjunto:`) })
	esperar(t, func() bool { return enElHilo(func() bool { l, _ := dibujoAbierto(w); return l == nil }) })
	as := adjuntos()
	if len(as) != 1 || as[0].Type != "image/png" || as[0].Name != "Dibujo.png" {
		t.Fatalf("en la nota quedan %d adjuntos", len(as))
	}
	src := EsquemaAdjunto + as[0].ID
	if !strings.Contains(enElHilo(ed.HTML), `<img src="`+src+`" alt="Dibujo.png"/>`) || !ed.EsDibujo(src) {
		t.Fatalf("en el texto queda %s", ed.HTML())
	}
	vieja := ed.Imagenes(src)
	if vieja == nil {
		t.Fatal("no se ve en el texto")
	}

	fyne.DoAndWait(func() { ed.AlEditarDibujo(src) })
	l, botones = dibujoAbierto(w)
	if l == nil || len(l.hoja.Trazos) != 1 || botones["Guardar"] != nil {
		t.Fatal("no se vuelve a abrir como estaba")
	}
	fyne.DoAndWait(func() { rayaDeLapiz(l, 50, 150, 200, 180, 0.4) })
	_, botones = dibujoAbierto(w)
	fyne.DoAndWait(botones["Guardar"])
	esperar(t, func() bool { as2 := adjuntos(); return len(as2) == 1 && as2[0].DataURL != as[0].DataURL })
	if _, h, ok := p.dibujoDe(src); !ok || len(h.Trazos) != 2 {
		t.Errorf("guardado quedan %d trazos", len(h.Trazos))
	}
	if ed.Imagenes(src) == vieja {
		t.Error("en el texto se sigue viendo el de antes")
	}
}

// TestCancelarUnDibujoPregunta, y solo si hay algo que perder.
func TestCancelarUnDibujoPregunta(t *testing.T) {
	_, _, w, ed := notaConEditor(t)
	fyne.DoAndWait(ed.AlDibujar)
	_, botones := dibujoAbierto(w)
	fyne.DoAndWait(botones["Cancelar"])
	if l, _ := dibujoAbierto(w); l != nil {
		t.Fatal("una hoja sin tocar no se cierra")
	}
	fyne.DoAndWait(ed.AlDibujar)
	l, botones := dibujoAbierto(w)
	fyne.DoAndWait(func() { rayaDeLapiz(l, 50, 50, 200, 80, 0.4) })
	fyne.DoAndWait(botones["Cancelar"])
	l, botones = dibujoAbierto(w)
	if l == nil || botones["Descartar"] == nil {
		t.Fatal("tira el dibujo sin preguntar")
	}
	fyne.DoAndWait(botones["Descartar"])
	if l, _ := dibujoAbierto(w); l != nil || strings.Contains(ed.HTML(), "<img") {
		t.Error("descartado, sigue ahí")
	}
}

// Con el foco en la hoja, Escape y el «atrás» de Android son «Cancelar».
func TestEscapeSaleDeLaHoja(t *testing.T) {
	_, _, w, ed := notaConEditor(t)
	for _, tecla := range []fyne.KeyName{fyne.KeyEscape, mobile.KeyBack} {
		fyne.DoAndWait(ed.AlDibujar)
		l, _ := dibujoAbierto(w)
		fyne.DoAndWait(func() {
			w.Canvas().Focus(l)
			w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: tecla})
		})
		if l, _ := dibujoAbierto(w); l != nil {
			t.Errorf("%s no cierra la hoja", tecla)
		}
	}
}

// TestElDibujoQueNoSeGuardaSigueAbierto: el servicio lo rechaza, o no cabe en la nota.
func TestElDibujoQueNoSeGuardaSigueAbierto(t *testing.T) {
	p, falso, w, ed := notaConEditor(t)
	falso.mu.Lock()
	falso.eco = nil // contesta sin nota: no ha quedado guardado
	falso.respuesta = map[string]string{"PUT /notes/n1": `{"id":"n1","notebook_id":"c1","kind":"text"}`}
	falso.mu.Unlock()
	fyne.DoAndWait(ed.AlDibujar)
	l, _ := dibujoAbierto(w)
	fyne.DoAndWait(func() { rayaDeLapiz(l, 50, 50, 200, 80, 0.4) })
	_, botones := dibujoAbierto(w)
	fyne.DoAndWait(botones["Insertar"])
	esperar(t, func() bool { return slices.Contains(falso.rutas(), "PUT /notes/n1") })
	esperar(t, func() bool {
		return enElHilo(func() bool { l, b := dibujoAbierto(w); return l != nil && b["Insertar"] != nil })
	})
	if strings.Contains(enElHilo(ed.HTML), "<img") {
		t.Error("el texto nombra una imagen que no está")
	}
	if n := len(l.hoja.Trazos); n != 1 {
		t.Errorf("en la hoja quedan %d trazos", n)
	}
	_ = p
}

// TestLaHojaCabeEnElDialogo en las pantallas de un teléfono, un plegable y una tableta, de pie y
// tumbadas. Con SYTUE_CAPTURAS deja además cómo se ve.
func TestLaHojaCabeEnElDialogo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	for _, c := range []struct {
		nombre      string
		ancho, alto float32
	}{
		{"telefono", 402, 874},
		{"telefono-tumbado", 874, 402},
		{"plegable-cerrado", 466, 678},
		{"plegable-abierto", 669, 951},
		{"plegable-abierto-tumbado", 951, 669},
		{"tableta", 834, 1210},
		{"tableta-tumbada", 1210, 834},
	} {
		p, w := montarCaptura(t, c.ancho, c.alto, "tree")
		p.dibujarEnCuerpo("n1", nil)
		l, _ := dibujoAbierto(w)
		if l == nil {
			t.Fatalf("%s: no se abre", c.nombre)
		}
		l.PenDown(lapizEn(40, 60, 0.2))
		for i := range 60 {
			k := float32(i) / 59
			l.PenMoved(lapizEn(40+k*(l.Size().Width-80), 60+30*float32(math.Sin(float64(k)*14)), 0.05+0.5*k))
		}
		l.PenUp(lapizEn(l.Size().Width-40, 60, 0))
		l.util, l.tinta = utilRotulador, tintasDibujo[2].color
		rayaDeLapiz(l, 60, 60, l.Size().Width/2, 60, 0.4)
		l.util, l.tinta = utilBoligrafo, tintasDibujo[4].color
		llamar0(l.alCambiar)
		en := fyne.CurrentApp().Driver().AbsolutePositionForObject(l)
		if en.X < 0 || en.X+l.Size().Width > c.ancho || en.Y < 0 || en.Y+l.Size().Height > c.alto {
			t.Errorf("%s: la hoja va de %v a %v y la pantalla es de %v por %v", c.nombre, en, en.Add(l.Size()), c.ancho, c.alto)
		}
		recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if s, es := o.(*container.Scroll); es && s.Content.MinSize().Height > s.Size().Height+1 {
				t.Errorf("%s: el cuerpo mide %v y hay que desplazarlo en %v", c.nombre, s.Content.MinSize(), s.Size())
			}
		})
		_, hoja, _ := l.sitio()
		if parte := hoja.Width * hoja.Height / (c.ancho * c.alto); parte < 0.2 && c.alto >= 600 {
			t.Errorf("%s: la hoja mide %v, el %.0f %% de la pantalla", c.nombre, hoja, parte*100)
		}
		capturar(t, w, "dibujo-"+c.nombre)
	}
}
