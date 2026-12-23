// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"image"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// conReglasPuestas es un documento con las reglas a la vista, en puntos.
func conReglasPuestas(t *testing.T, c *Contenido) *Pantalla {
	t.Helper()
	p, w := pantallaConDocumento(t, c, PanelPaginas)
	t.Cleanup(w.Close)
	p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas, v.Unidad = true, "pt" })
	return p
}

func arrastre(x, y, dx, dy float32) *fyne.DragEvent {
	return &fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}, Dragged: fyne.NewDelta(dx, dy)}
}

// guiasPuestas son las que se ven, como «página eje sitio».
func guiasPuestas(p *Pantalla) []string {
	var son []string
	for _, h := range p.hojas {
		for _, g := range h.guias {
			eje := "y"
			if g.g.vertical {
				eje = "x"
			}
			son = append(son, strconv.Itoa(h.Numero())+" "+eje+" "+strconv.FormatFloat(g.g.en, 'f', 2, 64))
		}
	}
	return son
}

func numerosDe(r *reglaDelVisor) (textos []string, en []fyne.Position) {
	for _, o := range test.WidgetRenderer(r).Objects() {
		if x, ok := o.(*canvas.Text); ok {
			textos, en = append(textos, x.Text), append(en, x.Position())
		}
	}
	return textos, en
}

// Se ponen desde la cinta, en la unidad que se elija, y se recuerda con lo mismo que la web.
func TestLasReglasDesdeLaCinta(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoDePrueba(), PanelPaginas)
	defer w.Close()
	memoria := memoriaDePrueba{}
	p.Almacen = memoria
	mando := func(clave string) *ui.BotonIcono {
		for _, o := range p.barra.botonesDeReglas() {
			var es *ui.BotonIcono
			todos(o, func(x fyne.CanvasObject) {
				if b, ok := x.(*ui.BotonIcono); ok && b.Rotulo == p.t(clave) {
					es = b
				}
			})
			if es != nil {
				return es
			}
		}
		t.Fatalf("no está %q", clave)
		return nil
	}
	if p.bandas[0] != nil || mando("view.ruler").Pulsado || mando("sheet.gridlines").Pulsado || !mando("pdf.snap").Pulsado {
		t.Error("no empiezan quitadas y ajustando")
	}
	ancho := p.desplazar.Size().Width
	mando("view.ruler").AlPulsar()
	if !p.conReglas() || !mando("view.ruler").Pulsado || p.bandas[0] == nil {
		t.Fatal("no se ponen")
	}
	if d := ancho - p.desplazar.Size().Width; d != gruesoDeRegla {
		t.Errorf("le quitan %v al documento", d)
	}
	if textos, _ := numerosDe(p.bandas[0]); len(textos) < 3 || textos[0] != "0" {
		t.Errorf("los números: %v", textos)
	}
	mando("sheet.gridlines").AlPulsar()
	mando("pdf.snap").AlPulsar()
	p.ponerMedidas(func(v *vistaDeReglas) { v.Unidad = "mm" })
	var guardado map[string]any
	if err := json.Unmarshal([]byte(memoria[claveReglas]), &guardado); err != nil {
		t.Fatal(err)
	}
	if guardado["reglas"] != true || guardado["cuadricula"] != true || guardado["ajustar"] != false || guardado["unidad"] != "mm" {
		t.Errorf("se guarda %v", guardado)
	}
	// Otro documento las encuentra igual, y sin las guías de este.
	p.ponerGuia(guia{pagina: 1, en: 40}, false)
	p.dejarDocumento()
	if p.medidas != (vistaDeReglas{Reglas: true, Cuadricula: true, Unidad: "mm"}) || len(p.guias) != 0 {
		t.Errorf("al abrir otro: %+v y %d guías", p.medidas, len(p.guias))
	}
}

// Los números y las rayas salen de la esquina de la página que se mira, y la siguen.
func TestLasReglasMidenLaPagina(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoDePrueba(), PanelPaginas)
	defer w.Close()
	p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas, v.Unidad = true, "pt" })
	h := p.hojas[0]
	comprueba := func() {
		t.Helper()
		o := p.origenDeHoja(p.hojaActual())
		for i, b := range p.bandas {
			textos, en := numerosDe(b)
			if len(textos) < 2 {
				t.Fatalf("la regla %d no tiene números", i)
			}
			for j, s := range textos {
				n, _ := strconv.ParseFloat(s, 64)
				quiero, got := o.X+3, en[j].X
				if b.vertical {
					quiero, got = o.Y+1, en[j].Y
				}
				// ColocarTexto centra la letra en su línea, así que hay un pelo de más.
				if d := got - quiero - float32(n*h.zoom); d < -2 || d > 2 {
					t.Errorf("regla %d: el %s está en %v; quería %v", i, s, got, quiero+float32(n*h.zoom))
				}
			}
		}
	}
	comprueba()
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 130))
	p.alDesplazar()
	comprueba()
	p.desplazar.ScrollToOffset(fyne.NewPos(0, p.hojas[1].Position().Y+20))
	p.alDesplazar()
	if p.PaginaActual != 2 {
		t.Fatalf("se mira la %d", p.PaginaActual)
	}
	comprueba()
	w.Resize(fyne.NewSize(1100, 800))
	comprueba()
	// El ajuste al ancho cuenta con ellas.
	if doc, seVe := p.rejilla.MinSize().Width, p.desplazar.Size().Width; doc > seVe {
		t.Errorf("la página pide %v y hay %v", doc, seVe)
	}

	// Las rayas: donde acaba un número entero, de lado a lado; fuera de la página, ninguna.
	x := test.WidgetRenderer(p.bandas[0]).(*reglaRenderer)
	ancho := int(p.bandas[0].Size().Width)
	img := x.pintar(ancho, int(gruesoDeRegla))
	alto := func(en int) (n int) {
		for y := range int(gruesoDeRegla) {
			if _, _, _, a := img.At(en, y).RGBA(); a > 0 {
				n++
			}
		}
		return n
	}
	cada, partes := unidad("pt").divisiones(h.zoom)
	en := func(puntos float64) int { return int(x.origen + puntos*h.zoom + 0.5) }
	if got := alto(en(float64(cada))); got != int(gruesoDeRegla) {
		t.Errorf("la raya del número mide %d", got)
	}
	if got := alto(en(float64(cada) / float64(partes))); got != 6 {
		t.Errorf("la de en medio mide %d", got)
	}
	if x.origen > 2 && alto(int(x.origen)-2) != 0 {
		t.Error("mide fuera de la página")
	}
	total := 0
	for i := range ancho {
		if alto(i) > 0 {
			total++
		}
	}
	if quiero := int(h.pagina.Ancho*float64(partes)/float64(cada)) + 1; total != quiero {
		t.Errorf("%d rayas; quería %d", total, quiero)
	}
}

// Una guía sale de la regla y cae en la página que hay debajo; fuera, no.
func TestSacarUnaGuiaDeLaRegla(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h, o := p.hojas[0], p.origenDeHoja(p.hojas[0])
	z := float32(h.zoom)
	arriba, izquierda := p.bandas[0], p.bandas[1]
	arriba.Dragged(arrastre(o.X+50, gruesoDeRegla+o.Y+60*z, 0, 0))
	if arriba.saca == nil || !cerca32(*arriba.saca, o.Y+60*z) || len(guiasPuestas(p)) != 0 {
		t.Errorf("mientras sale: %v, %v", arriba.saca, guiasPuestas(p))
	}
	n := len(test.WidgetRenderer(arriba).Objects())
	arriba.DragEnd()
	if arriba.saca != nil || len(test.WidgetRenderer(arriba).Objects()) != n-1 {
		t.Error("se queda la que se sacaba")
	}
	izquierda.Dragged(arrastre(gruesoDeRegla+o.X+30*z, o.Y+50, 0, 0))
	izquierda.DragEnd()
	quiero := []string{"1 y 60.00", "1 x 30.00"}
	if got := guiasPuestas(p); !slices.Equal(got, quiero) {
		t.Errorf("quedan %v", got)
	}
	// A la izquierda de la página, y por debajo de lo que se ve, no hay página.
	for _, e := range []*fyne.DragEvent{arrastre(o.X-5, gruesoDeRegla+o.Y+60, 0, 0), arrastre(o.X+50, gruesoDeRegla+p.desplazar.Size().Height+20, 0, 0)} {
		arriba.Dragged(arrastre(o.X+50, gruesoDeRegla+o.Y+60, 0, 0))
		arriba.Dragged(e)
		if arriba.saca != nil {
			t.Errorf("en %v se enseña", e.Position)
		}
		arriba.DragEnd()
	}
	// Cancelar no pone ninguna.
	arriba.Dragged(arrastre(o.X+50, gruesoDeRegla+o.Y+60, 0, 0))
	arriba.CancelarArrastre()
	arriba.DragEnd()
	if got := guiasPuestas(p); !slices.Equal(got, quiero) {
		t.Errorf("quedan %v", got)
	}
	// Está en su sitio de la hoja, y se ve de lado a lado.
	g := h.guias[1]
	if !contieneObjeto(test.WidgetRenderer(h).Objects(), g) {
		t.Error("no se pinta")
	}
	if got := g.Position().X + g.Size().Width/2; !cerca32(got, 30*z) {
		t.Errorf("la vertical está en %v; quería %v", got, 30*z)
	}
	_, alto := MedidaPapel(h.pagina, h.zoom)
	if raya := test.WidgetRenderer(g).Objects()[0]; !cerca32(raya.Size().Height, alto) || !cerca32(raya.Position().Y+g.Position().Y, 0) {
		t.Errorf("mide %v; la hoja, %v", raya.Size(), alto)
	}
	quitar := func() *Accion {
		botones := p.barra.botonesDeReglas()
		return botones[len(botones)-1].(*Accion)
	}
	if b := quitar(); b.Nombre != p.t("pdf.guides.clear") || b.Inerte {
		t.Errorf("%q no deja", b.Nombre)
	}
	quitar().AlPulsar()
	if got := guiasPuestas(p); len(got) != 0 || !quitar().Inerte || contieneObjeto(test.WidgetRenderer(h).Objects(), g) {
		t.Errorf("siguen %v", got)
	}
}

// Con el teclado se pone en medio de lo que se ve, se mueve y se quita.
func TestLasGuiasConElTeclado(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h, o := p.hojas[0], p.origenDeHoja(p.hojas[0])
	tecla := func(x fyne.Focusable, n fyne.KeyName) { x.TypedKey(&fyne.KeyEvent{Name: n}) }
	tecla(p.bandas[0], fyne.KeyReturn)
	tecla(p.bandas[1], fyne.KeySpace)
	if len(h.guias) != 2 {
		t.Fatalf("hay %v", guiasPuestas(p))
	}
	g, v := h.guias[0], h.guias[1]
	if quiero := float64((p.desplazar.Size().Height+o.Y)/2-o.Y) / h.zoom; !casiIgual(g.g.en, quiero) {
		t.Errorf("la horizontal está en %v; quería %v", g.g.en, quiero)
	}
	if !casiIgual(v.g.en, h.pagina.Ancho/2) {
		t.Errorf("la vertical está en %v; quería %v", v.g.en, h.pagina.Ancho/2)
	}
	rotulo := func(g *guiaPuesta) string {
		for _, o := range test.WidgetRenderer(g).Objects() {
			if x, ok := o.(*canvas.Text); ok {
				return x.Text
			}
		}
		return ""
	}
	if !v.enfocada || rotulo(v) != v.medida() || rotulo(g) != "" {
		t.Errorf("la que se pone no se queda con el teclado, o no dice dónde está: %q y %q", rotulo(v), rotulo(g))
	}
	if s := v.AccessibilityLabel(); !strings.HasPrefix(s, p.t("pdf.guide.x")+", "+unidad("pt").medida(v.g.en, "es")) || !strings.HasSuffix(s, p.t("pdf.guide.keys")) {
		t.Errorf("se anuncia %q", s)
	}
	if s := g.AccessibilityLabel(); !strings.HasPrefix(s, p.t("pdf.guide.y")) {
		t.Errorf("se anuncia %q", s)
	}
	antes := v.g.en
	tecla(v, fyne.KeyRight)
	tecla(v, fyne.KeyRight)
	tecla(v, fyne.KeyLeft)
	if !casiIgual(v.g.en, antes+1) || !cerca32(v.Position().X+v.Size().Width/2, float32(v.g.en*h.zoom)) {
		t.Errorf("con las flechas va a %v desde %v", v.g.en, antes)
	}
	tecla(g, fyne.KeyLeft) // no es suya
	antes = g.g.en
	tecla(g, fyne.KeyDown)
	if !casiIgual(g.g.en, antes+1) {
		t.Errorf("hacia abajo va a %v desde %v", g.g.en, antes)
	}
	if h.guias[0] != g || h.guias[1] != v {
		t.Error("al moverlas son otras: el teclado se pierde")
	}
	// Lo que se ajusta la sigue.
	if h.iman.verticales[0] != v.g.en || h.iman.horizontales[0] != g.g.en {
		t.Errorf("se ajusta a %+v", h.iman)
	}
	g.g.en, v.g.en = 0.5, h.pagina.Ancho-0.5
	tecla(g, fyne.KeyUp)
	tecla(v, fyne.KeyRight)
	if g.g.en != 0 || v.g.en != h.pagina.Ancho {
		t.Errorf("se salen: %v y %v", g.g.en, v.g.en)
	}
	tecla(g, fyne.KeyDelete)
	tecla(v, fyne.KeyBackspace)
	if v.enfocada {
		t.Error("el teclado se queda en la que ya no está")
	}
	if got := guiasPuestas(p); len(got) != 0 {
		t.Errorf("siguen %v", got)
	}
	// Con la página ya empezada, en medio de lo que asoma.
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 400))
	tecla(p.bandas[0], fyne.KeyEnter)
	if en, quiero := h.guias[0].g.en, float64(400-rellenoVisor+p.desplazar.Size().Height/2)/h.zoom; !casiIgual(en, quiero) {
		t.Errorf("a media página cae en %v; quería %v", en, quiero)
	}
}

// Se arrastra, y sacarla de la página la quita.
func TestArrastrarUnaGuia(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h := p.hojas[0]
	z := float32(h.zoom)
	p.ponerGuia(guia{pagina: 1, vertical: true, en: 100}, false)
	g := h.guias[0]
	g.Dragged(arrastre(0, 0, 10*z, 40))
	g.Dragged(arrastre(0, 0, 13*z, 0))
	if !casiIgual(g.g.en, 123) {
		t.Errorf("va por %v", g.g.en)
	}
	g.CancelarArrastre()
	g.DragEnd()
	if !casiIgual(g.g.en, 100) {
		t.Errorf("al cancelar queda en %v", g.g.en)
	}
	// A ella la llama la cuadrícula, no las demás guías.
	p.ponerGuia(guia{pagina: 1, vertical: true, en: 121}, false)
	p.ponerMedidas(func(v *vistaDeReglas) { v.Cuadricula = true })
	g.Dragged(arrastre(0, 0, 12*z, 0))
	if !casiIgual(g.g.en, 110) {
		t.Errorf("con la cuadrícula va por %v", g.g.en)
	}
	g.Dragged(arrastre(0, 0, 6*z, 0)) // 118 de verdad: no ha perdido lo que la cuadrícula se quedó
	if !casiIgual(g.g.en, 120) {
		t.Errorf("con la cuadrícula va por %v", g.g.en)
	}
	g.DragEnd()
	if h.iman.verticales[0] != 120 {
		t.Errorf("se ajusta a %v", h.iman.verticales)
	}
	g.Dragged(arrastre(0, 0, -200*z, 0))
	g.DragEnd()
	if got := guiasPuestas(p); !slices.Equal(got, []string{"1 x 121.00"}) {
		t.Errorf("quedan %v", got)
	}
}

// Lo que se dibuja cae en las guías y en la cuadrícula, mientras se dibuja y al soltarlo; a
// mano alzada y al seleccionar texto, no.
func TestLoQueSeDibujaSeAjusta(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h := p.hojas[0]
	p.ponerGuia(guia{pagina: 1, vertical: true, en: 43}, false)
	g := Gesto{Desde: [2]float64{41, 111}, Hasta: [2]float64{117, 203}, Trazo: [][2]float64{{41, 111}, {117, 203}}}
	prueba := func(hm Herramienta, quiero Gesto) {
		t.Helper()
		elegir(p, hm)
		h.mu.Lock()
		h.gesto = &g
		curso := copiaGesto(h.enCurso())
		h.gesto = nil
		h.mu.Unlock()
		if curso.Desde != quiero.Desde || curso.Hasta != quiero.Hasta {
			t.Errorf("%v: mientras, de %v a %v; quería %v a %v", hm, curso.Desde, curso.Hasta, quiero.Desde, quiero.Hasta)
		}
		if got := h.ajustado(g); got.Desde != quiero.Desde || got.Hasta != quiero.Hasta || got.Trazo[0] != g.Trazo[0] {
			t.Errorf("%v: sale %+v", hm, got)
		}
	}
	prueba(Rectangulo, Gesto{Desde: [2]float64{43, 111}, Hasta: g.Hasta})
	prueba(Lapiz, g)
	prueba(Resaltar, g)
	p.ponerMedidas(func(v *vistaDeReglas) { v.Cuadricula = true })
	prueba(Rectangulo, Gesto{Desde: [2]float64{40, 110}, Hasta: [2]float64{120, 200}})
	prueba(Lapiz, g)
	p.ponerMedidas(func(v *vistaDeReglas) { v.Ajustar = false })
	prueba(Rectangulo, g)
	if en := p.guiaEn(41); en != 41 {
		t.Errorf("sin ajustar, una guía suelta en 41 cae en %v", en)
	}
	// La distancia es de la pantalla: a otro zoom son otros puntos.
	iman := imanDeHoja{verticales: []float64{50}}
	if dx, _ := iman.corre(1, [2]float64{46, 0}); dx != 4 {
		t.Errorf("a 100 %%, corre %v", dx)
	}
	if dx, _ := iman.corre(2, [2]float64{46, 0}); dx != 0 {
		t.Errorf("a 200 %%, corre %v", dx)
	}
}

// Al motor llega ajustado: las esquinas del rectángulo son las de la cuadrícula.
func TestAlMotorLlegaAjustado(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	p.ponerMedidas(func(v *vistaDeReglas) { v.Cuadricula, v.Unidad = true, "pt" })
	elegir(p, Rectangulo)
	h := p.hojas[0]
	z := float32(h.zoom)
	h.Arrastrar(fyne.NewPos(41*z, 111*z), fyne.NewDelta(0, 0))
	h.Arrastrar(fyne.NewPos(117*z, 203*z), fyne.NewDelta(76*z, 92*z))
	h.Soltar()
	esperarRed(t, listo)
	a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	// 842 de alto: de 110 a 200 desde arriba es de 642 a 732.
	if len(a) != 1 || !casiIgual(a[0].Rect[0], 40) || !casiIgual(a[0].Rect[1], 642) || !casiIgual(a[0].Rect[2], 120) || !casiIgual(a[0].Rect[3], 732) {
		t.Errorf("llega %+v", a)
	}
}

func TestPorPuntosTambienSeAjusta(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h := p.hojas[0]
	p.ponerGuia(guia{pagina: 1, en: 80}, false)
	elegir(p, Poligono)
	p.pulsarEn(h, [2]float64{50, 78})
	h.mu.Lock()
	h.sigue = &[2]float64{90, 83}
	puntos, curso := slices.Clone(h.puntos), copiaGesto(h.enCurso())
	h.mu.Unlock()
	if len(puntos) != 1 || puntos[0] != [2]float64{50, 80} {
		t.Errorf("el punto queda en %v", puntos)
	}
	if curso.Trazo[1] != [2]float64{90, 80} {
		t.Errorf("el que sigue al puntero: %v", curso.Trazo)
	}
}

// Lo que se mueve cae por cualquiera de sus bordes; un tirador, por él; y las flechas no saltan.
func TestLoQueSeMueveSeAjusta(t *testing.T) {
	p := conReglasPuestas(t, documentoComentado())
	h := p.hojas[0]
	p.ponerGuia(guia{pagina: 1, vertical: true, en: 252}, false)
	desde := enHoja(p, 100, 650)
	mueve := func(dx float64) CajaSVG {
		h.AlGesto(h, Gesto{Desde: desde, Hasta: [2]float64{desde[0] + dx, desde[1]}}, false)
		if h.marco == nil {
			t.Fatal("no se coge")
		}
		caja, _ := h.marco.comoQueda()
		return caja
	}
	// Su borde derecho está en 200: a 50 se queda a dos de la guía.
	if c := mueve(50); !casiIgual(c.X, 152) {
		t.Errorf("va a %v", c.X)
	}
	if c := mueve(30); !casiIgual(c.X, 130) {
		t.Errorf("lejos va a %v", c.X)
	}
	m := h.marco
	m.dejar()
	// El tirador de abajo a la derecha, por partes: solo mira el suyo, y lo que se queda la guía
	// no se pierde.
	p.ponerGuia(guia{pagina: 1, vertical: true, en: 151}, false)
	z := float32(h.zoom)
	pos := fyne.NewPos(float32(m.mangos()[2][0])*z, float32(m.mangos()[2][1])*z).Subtract(m.Position())
	borde := func(mas float32) float64 {
		pos = pos.AddXY(mas*z, 0)
		m.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: pos}, Dragged: fyne.NewDelta(mas*z, 0)})
		c, _ := m.comoQueda()
		if !casiIgual(c.X, 100) {
			t.Fatalf("se mueve entero: %+v", c)
		}
		return c.X + c.Ancho
	}
	for _, x := range []struct {
		mas    float32
		quiero float64
	}{{50, 252}, {1, 252}, {9, 260}} {
		if got := borde(x.mas); !casiIgual(got, x.quiero) {
			t.Errorf("tras %v más, el tirador va a %v; quería %v", x.mas, got, x.quiero)
		}
	}
	m.dejar()
	// Las flechas no saltan, y lo que se arrastre después sigue desde ahí.
	antes, _ := m.comoQueda()
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	c, _ := m.comoQueda()
	paso := c.X - antes.X
	m.arrastrar(-1, m.crudo[0]+20, m.crudo[1])
	if c, _ := m.comoQueda(); paso <= 0 || !casiIgual(c.X, antes.X+paso+20) {
		t.Errorf("tras una flecha de %v va a %v desde %v", paso, c.X, antes.X)
	}
}

// Con la vista girada no hay reglas ni guías, y pedirlas la endereza.
func TestLasReglasConLaVistaGirada(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h := p.hojas[0]
	p.ponerGuia(guia{pagina: 1, en: 80}, false)
	p.ponerMedidas(func(v *vistaDeReglas) { v.Cuadricula = true })
	seVen := func() (guia, cuadricula, banda bool) {
		todos(p.Objeto(), func(o fyne.CanvasObject) {
			guia = guia || len(h.guias) > 0 && o == fyne.CanvasObject(h.guias[0])
			cuadricula = cuadricula || o == fyne.CanvasObject(test.WidgetRenderer(h).(*hojaRenderer).cuadricula)
			banda = banda || o == fyne.CanvasObject(p.bandas[0])
		})
		return guia, cuadricula, banda
	}
	h.mu.Lock()
	h.estado = HojaDibujada
	h.mu.Unlock()
	h.Refresh()
	if a, b, c := seVen(); !a || !b || !c {
		t.Errorf("derecha: guía %v, cuadrícula %v, regla %v", a, b, c)
	}
	p.girarVista()
	if a, b, c := seVen(); a || b || c {
		t.Errorf("girada: guía %v, cuadrícula %v, regla %v", a, b, c)
	}
	if h.iman.paso != 0 || len(h.iman.horizontales) != 0 {
		t.Errorf("se ajusta a %+v", h.iman)
	}
	p.ponerMedidas(func(*vistaDeReglas) {})
	if a, b, c := seVen(); p.giro != 0 || !a || !b || !c {
		t.Errorf("al pedirlas, a %d: guía %v, cuadrícula %v, regla %v", p.giro, a, b, c)
	}
}

func TestLaCuadriculaDeLaHoja(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	h := p.hojas[0]
	w, alto := int(h.pagina.Ancho*2), int(h.pagina.Alto*2)
	if img := h.generarCuadricula(w, alto); img.Bounds() != image.Rect(0, 0, w, alto) || !vacia(img) {
		t.Error("sin pedirla se pinta")
	}
	p.ponerMedidas(func(v *vistaDeReglas) { v.Cuadricula = true })
	img := h.generarCuadricula(w, alto)
	alfa := func(x, y int) uint32 { _, _, _, a := img.At(x, y).RGBA(); return a >> 8 }
	if a, b, c := alfa(20, 5), alfa(100, 5), alfa(29, 5); a != 51 || b != 115 || c != 0 {
		t.Errorf("a 10, 50 y 14,5 puntos: %d, %d, %d", a, b, c)
	}
	if a, b := alfa(5, 20), alfa(5, 100); a != 51 || b != 115 {
		t.Errorf("las horizontales: %d, %d", a, b)
	}
}

func vacia(img image.Image) bool {
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y += 3 {
		for x := range img.Bounds().Max.X {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return false
			}
		}
	}
	return true
}

// Con el dedo se coge de un asa de 44, y no de toda la guía, que taparía el desplazamiento.
func TestLaGuiaConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p := conReglasPuestas(t, documentoDePrueba())
	h := p.hojas[0]
	p.ponerGuia(guia{pagina: 1, vertical: true, en: 60}, false)
	g := h.guias[0]
	if s := g.Size(); s.Width != ui.SueloTactilBarra || s.Height != ui.SueloTactilBarra {
		t.Errorf("mide %v", s)
	}
	if b := p.bandas[0].Size(); b.Height != ui.SueloTactilBarra {
		t.Errorf("la regla se coge de %v", b)
	}
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 200))
	p.alDesplazar()
	if got, quiero := g.Position().Y, -p.origenDeHoja(h).Y; quiero <= 0 || !cerca32(got, quiero) {
		t.Errorf("el asa está en %v; asoma desde %v", got, quiero)
	}
}

// Lo que está enfocado sobre la página no se queda el «atrás» del teléfono ni el Escape de un
// diálogo que haya encima.
func TestElAtrasPasaDeLoEnfocado(t *testing.T) {
	p := conReglasPuestas(t, documentoDePrueba())
	c := fyne.CurrentApp().Driver().CanvasForObject(p.bandas[0])
	p.bandas[0].TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	p.alternarLupa()
	atras := 0
	ui.AlAtras(c, func() bool { atras++; return true })
	for i, x := range []interface {
		fyne.CanvasObject
		fyne.Focusable
	}{p.bandas[0], p.bandas[1], p.hojas[0].guias[0], p.lupa} {
		x.TypedKey(&fyne.KeyEvent{Name: mobile.KeyBack})
		if atras != i+1 {
			t.Errorf("%T se queda el «atrás»", x)
			atras = i + 1
		}
	}
	for _, x := range []fyne.Focusable{p.bandas[0], p.hojas[0].guias[0]} {
		cerrado := false
		d := ui.NuevoDialogo("Encima", canvas.NewText("algo", nil))
		d.AlCerrar = func() { cerrado = true; d.Cerrar() }
		d.Mostrar(c)
		x.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
		if !cerrado {
			t.Errorf("con el teclado en %T, Escape no llega al diálogo", x)
		}
	}
}
