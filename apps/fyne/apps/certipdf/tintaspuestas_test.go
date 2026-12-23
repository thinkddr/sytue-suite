// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// conTinta es un PDF de tres hojas: en la primera, cian que se sobreimprime en el amarillo y un
// bloque de cuatro tintas que se pasa; en la segunda, una tinta directa, y en la tercera, nada.
func conTinta() []byte {
	hojas := []string{
		"0 0 1 0 k 100 600 200 100 re f\n/G gs 1 0 0 0 k 200 600 200 100 re f\n1 1 1 1 k 100 100 100 100 re f\n",
		"/P cs 0.5 scn 100 600 200 100 re f\n", "",
	}
	objs := append(make([]string, 0, 3+2*len(hojas)),
		"<< /Type /Catalog /Pages 2 0 R >>", "",
		"<< /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 0.5 1 0] /N 1 >>")
	hijas := make([]string, len(hojas))
	for i, h := range hojas {
		hijas[i] = fmt.Sprintf("%d 0 R", len(objs)+1)
		objs = append(objs,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents %d 0 R /Resources << /ExtGState << /G << /OP true /op true /OPM 1 >> >> /ColorSpace << /P [/Separation /Naranja /DeviceCMYK 3 0 R] >> >> >>", len(objs)+2),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(h), h))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(hijas, " "), len(hojas))
	return pdfDeObjetos(objs)
}

func enTintas(t *testing.T, antes ...func(*Pantalla)) (*Pantalla, *tintasPuestas) {
	t.Helper()
	p, _, _ := abrirDeVerdad(t, conTinta(), antes...)
	fyne.DoAndWait(p.abrirImprenta)
	mirado(t, p)
	fyne.DoAndWait(p.panel.imprentaP.mandos.puestos["ver"].(*casillaNativa).AlPulsar)
	v := p.tintas()
	if v == nil {
		t.Fatal("no se pone")
	}
	separadas(t, p)
	return p, v
}

// separadas espera a que estén todas las que se ven, y pintadas.
func separadas(t *testing.T, p *Pantalla) {
	t.Helper()
	hasta(t, func() bool {
		v := p.tintas()
		if v == nil || v.enVuelo != 0 {
			return false
		}
		for _, n := range p.aLaVista() {
			s := v.hojas[n]
			if s == nil || s.tanda != v.tanda || s.pintando != 0 {
				return false
			}
		}
		return len(p.aLaVista()) > 0
	})
}

// seVe es el color de la hoja en un punto del PDF, como lo enseña la pantalla.
func seVe(h *Hoja, x, y float64) color.RGBA {
	const w, alto = 598, 798
	q := h.generar(w, alto)
	c, _ := color.RGBAModel.Convert(q.At(int(x), int(800-y))).(color.RGBA)
	return c
}

// mismoTono dice si son el mismo color, salvo por el redondeo.
func mismoTono(a color.RGBA, r, g, b int) bool {
	return math.Abs(float64(int(a.R)-r))+math.Abs(float64(int(a.G)-g))+math.Abs(float64(int(a.B)-b)) < 60
}

func pulsarCasilla(p *Pantalla, nombre string) {
	fyne.DoAndWait(p.panel.imprentaP.mandos.puestos[nombre].(*casillaNativa).AlPulsar)
}

func (v *tintasPuestas) dice(nombre string) string {
	return v.a.mandos.puestos[strings.TrimSpace("medida "+nombre)].(*valorDeTinta).AccessibilityLabel()
}

func TestVerLaPaginaComoEnLaImprenta(t *testing.T) {
	p, v := enTintas(t)
	h := p.hojas[0]
	if c := seVe(h, 250, 650); !mismoTono(c, 0, 150, 60) {
		t.Errorf("el cian sobre el amarillo se ve %v, y es verde", c)
	}
	if !diceElPanel(p, "Pasa el puntero por la página, o tócala, para ver cuánta tinta hay en ese punto.") {
		t.Error("no dice cómo se mide")
	}
	// Sin sobreimpresión, el cian borra lo que hay debajo.
	pulsarCasilla(p, "sobreimpresion")
	separadas(t, p)
	if c := seVe(h, 250, 650); !mismoTono(c, 0, 158, 226) {
		t.Errorf("sin sobreimpresión se ve %v, y es cian", c)
	}
	pulsarCasilla(p, "sobreimpresion")
	pulsarCasilla(p, "tinta Cyan")
	separadas(t, p)
	if c := seVe(h, 250, 650); !mismoTono(c, 255, 236, 0) {
		t.Errorf("sin el cian se ve %v, y es amarillo", c)
	}
	if c := seVe(h, 350, 650); !mismoTono(c, 255, 255, 255) {
		t.Errorf("donde solo había cian se ve %v", c)
	}
	// La del panel desaparece, y con ella lo que se había quitado.
	pulsarCasilla(p, "ver")
	if p.tintas() != nil || h.entintada != nil || h.mira != nil || p.panel.imprentaP.mandos.puestos["sobreimpresion"] != nil {
		t.Error("no se deja de ver")
	}
	if c := seVe(h, 350, 650); mismoTono(c, 255, 255, 255) {
		t.Error("el dibujo de siempre no vuelve")
	}
	if v.a.enTintas != nil {
		t.Error("sigue puesta")
	}
}

func TestLasTintasDeCadaPaginaQueSeVe(t *testing.T) {
	p, v := enTintas(t)
	if len(v.filas(200)) != 5 || v.hojas[3] != nil {
		t.Errorf("con la primera hoja hay %d filas y están %v", len(v.filas(200)), len(v.hojas))
	}
	fyne.DoAndWait(func() { p.desplazar.ScrollToOffset(fyne.NewPos(0, p.hojas[1].Position().Y)); p.alDesplazar() })
	hasta(t, func() bool { return v.hojas[2] != nil && v.a.mandos.puestos["tinta Naranja"] != nil })
	separadas(t, p)
	if v.hojas[1] != nil || p.hojas[0].entintada != nil {
		t.Error("la que ya no se ve sigue separada")
	}
	c := seVe(p.hojas[1], 200, 650)
	if !mismoTono(c, 253, 200, 130) {
		t.Errorf("la tinta directa a la mitad se ve %v", c)
	}
	fyne.DoAndWait(func() { p.pasarPor(p.hojas[1], [2]float64{200, 150}, true) })
	if s := v.dice("Naranja"); s != "50\u00a0%" || v.dice("") != s || v.dice("Cyan") != "0\u00a0%" {
		t.Errorf("en ese punto dice %q, en total %q y de cian %q", s, v.dice(""), v.dice("Cyan"))
	}
	pulsarCasilla(p, "tinta Naranja")
	if v.dice("") != "0\u00a0%" || v.dice("Naranja") != "50\u00a0%" {
		t.Errorf("quitada, el total es %q", v.dice(""))
	}
	// Solo cuentan las que están a la vista.
	fyne.DoAndWait(func() { p.pasarPor(p.hojas[1], [2]float64{}, false) })
	if v.dice("Naranja") != "" || v.dice("") != "" {
		t.Error("sin puntero sigue diciendo cuánta hay")
	}
}

func TestMarcarDondeHayDemasiadaTinta(t *testing.T) {
	p, v := enTintas(t)
	pulsarCasilla(p, "marcar")
	separadas(t, p)
	h := p.hojas[0]
	if c := seVe(h, 150, 150); !mismoTono(c, 255, 0, 0) {
		t.Errorf("el bloque de 400 %% se ve %v", c)
	}
	if c := seVe(h, 250, 650); !mismoTono(c, 0, 150, 60) {
		t.Errorf("lo que no se pasa se ve %v", c)
	}
	if !diceElPanel(p, "Lo más cargado de esta página: 400\u00a0%") || !diceElPanel(p, "Se pasa del límite en el 2,1\u00a0% de la página") {
		t.Error("no dice cuánto")
	}
	// El límite es el mismo con el que se mira el documento, y con otro ya no se pasa.
	fyne.DoAndWait(func() { p.panel.imprentaP.abiertos["opciones"] = true; p.panel.imprentaP.rehacer() })
	n := 0
	todos(p.panel.raiz, func(o fyne.CanvasObject) {
		if e, es := o.(*ui.Entrada); es && e.Rotulo == p.t("pdf.press.limit.ink") {
			n++
		}
	})
	if n != 1 {
		t.Errorf("el límite sale %d veces", n)
	}
	v.a.escribir("tinta", "400")
	mirado(t, p)
	separadas(t, p)
	if c := seVe(h, 150, 150); mismoTono(c, 255, 0, 0) || diceElPanel(p, "Se pasa del límite en el 2,1\u00a0% de la página") {
		t.Errorf("con 400 sigue marcado: %v", c)
	}
	v.a.escribir("tinta", "300")
	mirado(t, p)
	pulsarCasilla(p, "tinta Black")
	separadas(t, p)
	if c := seVe(h, 150, 150); mismoTono(c, 255, 0, 0) || !diceElPanel(p, "Lo más cargado de esta página: 300\u00a0%") {
		t.Errorf("sin el negro sigue marcado: %v", c)
	}
}

func TestElPuntoQueSeMide(t *testing.T) {
	p, v := enTintas(t)
	h := p.hojas[0]
	// Un clic lo deja puesto; el puntero manda mientras está encima.
	fyne.DoAndWait(func() { p.alGesto(h, Gesto{Desde: [2]float64{150, 650}, Hasta: [2]float64{150, 650}}, true) })
	if v.dice("") != "400\u00a0%" || h.mira.sobre.Hidden {
		t.Errorf("donde se pulsa hay %q", v.dice(""))
	}
	fyne.DoAndWait(func() { p.pasarPor(h, [2]float64{150, 150}, true) })
	if v.dice("") != "100\u00a0%" || v.dice("Yellow") != "100\u00a0%" {
		t.Errorf("bajo el puntero hay %q", v.dice(""))
	}
	fyne.DoAndWait(func() { p.pasarPor(h, [2]float64{}, false) })
	if v.dice("") != "400\u00a0%" {
		t.Errorf("al irse el puntero dice %q", v.dice(""))
	}
	if o := h.mira.Position().AddXY(ladoDeMira/2, ladoDeMira/2); math.Abs(float64(o.X)-150*h.zoom) > 1 || math.Abs(float64(o.Y)-650*h.zoom) > 1 {
		t.Errorf("la mira está en %v", o)
	}
	if s := h.mira.AccessibilityLabel(); s != "Punto que se mide: muévelo con las flechas, Cian 100\u00a0%, Magenta 100\u00a0%, Amarillo 100\u00a0%, Negro 100\u00a0%, Total 400\u00a0%" {
		t.Errorf("la mira dice %q", s)
	}
	// Arrastrar elige texto, no el punto.
	fyne.DoAndWait(func() { p.alGesto(h, Gesto{Desde: [2]float64{10, 10}, Hasta: [2]float64{50, 10}}, true) })
	if v.fijo.x != 0.25 {
		t.Error("al arrastrar se mueve")
	}
	// Con el teclado.
	tecla := func(k fyne.KeyName) { fyne.DoAndWait(func() { h.mira.TypedKey(&fyne.KeyEvent{Name: k}) }) }
	tecla(fyne.KeyRight)
	tecla(fyne.KeyDown)
	if x, y := (v.fijo.x-0.25)*600*h.zoom, (v.fijo.y-650.0/800)*800*h.zoom; math.Abs(x-2) > 1e-6 || math.Abs(y-2) > 1e-6 {
		t.Errorf("las flechas la mueven %g, %g", x, y)
	}
	tecla(fyne.KeyLeft)
	tecla(fyne.KeyUp)
	if math.Abs(v.fijo.x-0.25) > 1e-9 || math.Abs(v.fijo.y-650.0/800) > 1e-9 {
		t.Errorf("de vuelta está en %v", *v.fijo)
	}
	for range 400 {
		h.mira.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	}
	if v.fijo.x != 0 || v.dice("") == "" {
		t.Error("se sale de la página")
	}
}

// En otra página, al llegar con el tabulador se pone en el centro.
func TestLaMiraConElTabulador(t *testing.T) {
	p, v := enTintas(t)
	m := p.hojas[0].mira
	if !m.sobre.Hidden || v.fijo != nil {
		t.Error("sin elegir punto ya se ve")
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	fyne.DoAndWait(func() { c.Focus(m) })
	if m.sobre.Hidden || v.fijo == nil || v.fijo.x != 0.5 || v.fijo.y != 0.5 {
		t.Errorf("con el teclado se pone en %v", v.fijo)
	}
	fyne.DoAndWait(func() { p.panel.imprentaP.verEnTintas(false) })
	if c.Focused() != nil {
		t.Error("al quitarla, el teclado se queda en ella")
	}
}

func TestLasTintasConLaPaginaGirada(t *testing.T) {
	for _, giro := range []int{90, 180, 270} {
		p, v := enTintas(t)
		for range giro / 90 {
			fyne.DoAndWait(p.girarVista)
		}
		separadas(t, p)
		h := p.hojas[0]
		if h.giro != giro {
			t.Fatalf("está a %d", h.giro)
		}
		// El bloque de cuatro tintas está en (150, 150) del PDF: abajo a la izquierda.
		en := map[int][2]float64{90: {150, 150}, 180: {450, 150}, 270: {650, 450}}[giro]
		tapa := h.mira.tapa
		fyne.DoAndWait(func() {
			tapa.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(en[0]*h.zoom), float32(en[1]*h.zoom))}})
		})
		if v.dice("") != "400\u00a0%" {
			t.Errorf("a %d, ahí hay %q", giro, v.dice(""))
		}
		fyne.DoAndWait(tapa.MouseOut)
		if v.dice("") != "" {
			t.Error("al irse sigue midiendo")
		}
		fyne.DoAndWait(func() {
			tapa.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(en[0]*h.zoom), float32(en[1]*h.zoom))})
		})
		if o := h.mira.Position().AddXY(ladoDeMira/2, ladoDeMira/2); math.Abs(float64(o.X)-en[0]*h.zoom) > 1 || math.Abs(float64(o.Y)-en[1]*h.zoom) > 1 {
			t.Errorf("a %d, la mira está en %v y se pulsó en %v", giro, o, en)
		}
		antes := h.mira.Position()
		fyne.DoAndWait(func() { h.mira.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight}) })
		if d := h.mira.Position().Subtract(antes); math.Abs(float64(d.X)-2) > 0.01 || math.Abs(float64(d.Y)) > 0.01 {
			t.Errorf("a %d, a la derecha se mueve %v", giro, d)
		}
		img := h.generar(int(h.vista().Ancho), int(h.vista().Alto))
		r, g, b, _ := img.At(int(en[0]), int(en[1])).RGBA()
		if r>>8 > 60 || g>>8 > 60 || b>>8 > 60 {
			t.Errorf("a %d, ahí se ve %d %d %d", giro, r>>8, g>>8, b>>8)
		}
	}
}

func TestSeDejanDeVerAlCambiarAlgo(t *testing.T) {
	for nombre, hacer := range map[string]func(p *Pantalla){
		"otra herramienta": func(p *Pantalla) { p.barra.Herramienta = Resaltar; p.Recomponer() },
		"otro panel":       func(p *Pantalla) { p.panel.Abrir(PanelPaginas) },
		"en una columna":   func(p *Pantalla) { p.alternarColumna() },
		"la franja": func(p *Pantalla) {
			todos(p.raiz, func(o fyne.CanvasObject) {
				if b, es := o.(*ui.BotonIcono); es && b.Rotulo == p.t("pdf.press.view.stop") {
					b.AlPulsar()
				}
			})
		},
		"otro documento": func(p *Pantalla) { p.dejarDocumento() },
	} {
		t.Run(nombre, func(t *testing.T) {
			p, _ := enTintas(t)
			h := p.hojas[0]
			franja := func() fyne.CanvasObject { return p.franjaTintas() }
			if franja() == nil || !p.conMandos() {
				t.Fatal("no lo dice la franja")
			}
			fyne.DoAndWait(func() { hacer(p) })
			if p.tintas() != nil || h.entintada != nil || h.mira != nil || franja() != nil {
				t.Error("se siguen viendo")
			}
			if nombre != "otro documento" && p.panel.on == PanelImprenta && p.panel.imprentaP.mandos.puestos["sobreimpresion"] != nil {
				t.Error("el panel sigue como si se vieran")
			}
		})
	}
	// Y al revés: se piden con la mano y con las hojas delante.
	p, _, _ := abrirDeVerdad(t, conTinta())
	fyne.DoAndWait(p.abrirImprenta)
	mirado(t, p)
	fyne.DoAndWait(func() { p.barra.Herramienta = Resaltar; p.Recomponer(); p.panel.imprentaP.verEnTintas(true) })
	if p.tintas() == nil || p.barra.Herramienta != Mano {
		t.Error("con otra herramienta no se pone")
	}
	fyne.DoAndWait(func() {
		p.panel.imprentaP.verEnTintas(false)
		p.leerEnColumna()
		p.Recomponer()
		p.panel.imprentaP.verEnTintas(true)
	})
	if p.tintas() == nil || p.enColumna() != nil {
		t.Error("en una columna no se pone")
	}
}

func TestLasTintasConOtroPapelYOtroTamano(t *testing.T) {
	p, v := enTintas(t)
	a := v.a
	s := v.hojas[1]
	fyne.DoAndWait(func() { a.mandos.puestos["papel"].(*ui.Selector).AlElegir(slices.Index(a.papeles, "ifra26")) })
	if v.hojas[1] != s || p.hojas[0].entintada == nil {
		t.Error("mientras llega la nueva, la de antes no se ve")
	}
	separadas(t, p)
	if v.hojas[1] == s || v.hojas[1].tintas.Tope != 240 {
		t.Errorf("en un periódico aguanta %g", v.hojas[1].tintas.Tope)
	}
	if f, es := p.franjaTintas().(*franja); !es || !strings.Contains(f.texto, "Periódico (IFRA26)") {
		t.Error("la franja no dice en qué papel")
	}
	ancho := v.hojas[1].tintas.Ancho
	fyne.DoAndWait(func() { p.CambiarZoom(0.6) })
	hasta(t, func() bool { return v.hojas[1] != nil && v.hojas[1].tintas != nil && v.hojas[1].tintas.Ancho > ancho })
	separadas(t, p)
	// De noche no cambia: es el papel de la imprenta.
	antes := seVe(p.hojas[0], 500, 400)
	fyne.DoAndWait(func() { p.ponerPapel(papelNoche) })
	if c := seVe(p.hojas[0], 500, 400); c != antes {
		t.Errorf("de noche el papel se ve %v, y antes %v", c, antes)
	}
}

// Con un perfil que no lo es, lo dice el motor y se puede volver a probar.
func TestLasTintasQueNoSeSeparan(t *testing.T) {
	p, v := enTintas(t)
	a := v.a
	fyne.DoAndWait(func() {
		a.perfil, a.papel = ficheroElegido{nombre: "x.icc", datos: []byte("no lo es")}, perfilAjeno
		a.otroPapel()
	})
	separadas(t, p)
	s := v.hojas[1]
	if s.fallo == "" || !diceElPanel(p, s.fallo) || p.hojas[0].entintada != nil || p.hojas[0].mira != nil {
		t.Errorf("no dice que no se puede: %+v", s)
	}
	fyne.DoAndWait(func() { a.papel = "fogra39"; a.mandos.puestos["reseparar"].(*Accion).AlPulsar() })
	separadas(t, p)
	if v.hojas[1].fallo != "" || p.hojas[0].entintada == nil {
		t.Error("al volver a probar no se ven")
	}
}

// Al guardar un cambio, lo de antes se ve hasta que llega lo nuevo.
func TestLasTintasTrasUnCambio(t *testing.T) {
	p, v := enTintas(t)
	c, deAntes := *p.Contenido, v.hojas[1].tintas
	fyne.DoAndWait(func() {
		p.PonerContenido(&c)
		if p.hojas[0].entintada == nil {
			t.Error("al volver a leer se quita")
		}
	})
	separadas(t, p)
	if v.de != &c || v.hojas[1].tintas == deAntes {
		t.Error("no se vuelven a pedir")
	}
	otras := c
	otras.Paginas = slices.Clone(c.Paginas[:2])
	otras.Paginas[0].Alto, otras.Total = 700, 2
	fyne.DoAndWait(func() {
		p.PonerContenido(&otras)
		if p.hojas[0].entintada != nil {
			t.Error("la página es otra y se ve la de antes")
		}
	})
}

func TestLaLupaConLasTintas(t *testing.T) {
	p, _ := enTintas(t)
	fyne.DoAndWait(p.alternarLupa)
	h := p.hojas[0]
	fyne.DoAndWait(func() { p.lupa.mover(p.origenDeHoja(h).AddXY(float32(250*h.zoom), float32(150*h.zoom))) })
	img := p.lupa.generar(320, 200).(*image.RGBA)
	if c := img.RGBAAt(160, 100); !mismoTono(c, 0, 150, 60) {
		t.Errorf("en la lupa se ve %v, y es verde", c)
	}
}

// En la vista dividida se separan las de las dos ventanas.
func TestLasTintasConLaVistaDividida(t *testing.T) {
	p, v := enTintas(t)
	fyne.DoAndWait(func() { p.dividir(ladoALado) })
	separadas(t, p)
	n := 0
	for h := range p.todasLasHojas() {
		if h.Numero() == 1 && h.entintada != nil && h.mira != nil {
			n++
		}
	}
	if n != 2 {
		t.Errorf("se ven en %d ventanas", n)
	}
	otra := p.ventanas[1]
	if otra == p.activa {
		otra = p.ventanas[0]
	}
	fyne.DoAndWait(func() {
		p.con(otra, func() {
			p.desplazar.ScrollToOffset(fyne.NewPos(0, p.hojas[2].Position().Y))
			p.alDesplazar()
		})
	})
	hasta(t, func() bool { return v.hojas[3] != nil })
	separadas(t, p)
	if v.hojas[1] == nil {
		t.Error("la de la otra ventana se ha soltado")
	}
}

// En el teléfono el panel está cerrado: lo que se mide lo dice la franja.
func TestLoQueSeMideEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, w := abrirDeVerdad(t, conTinta())
	fyne.DoAndWait(p.abrirImprenta)
	mirado(t, p)
	pulsarCasilla(p, "ver")
	separadas(t, p)
	v := p.tintas()
	texto := func() string { return p.franjaTintas().(*franja).texto }
	fyne.DoAndWait(func() { p.fijarPunto(p.hojas[0], [2]float64{250, 150}) })
	if s := texto(); s != "Se ve como en la imprenta: Papel estucado (FOGRA39)" {
		t.Errorf("con el panel al lado la franja dice %q", s)
	}
	fyne.DoAndWait(func() {
		w.Resize(fyne.NewSize(390, 844))
		p.PanelAbierto = false
		p.Recomponer()
		v.fijo = nil
	})
	if s := texto(); s != "Se ve como en la imprenta: Papel estucado (FOGRA39)" {
		t.Errorf("sin punto la franja dice %q", s)
	}
	separadas(t, p)
	fyne.DoAndWait(func() { p.fijarPunto(p.hojas[0], [2]float64{250, 150}) })
	se := false
	todos(p.raiz, func(o fyne.CanvasObject) {
		f, es := o.(*franja)
		se = se || es && f.texto == "Cian 100\u00a0%, Amarillo 100\u00a0%, Total 200\u00a0%"
	})
	if !se {
		t.Errorf("la franja dice %q", texto())
	}
}

func TestLaParteDeUnaPagina(t *testing.T) {
	v := &tintasPuestas{a: &panelImprenta{l: &PanelLateral{pant: &Pantalla{Idioma: "es"}}}}
	for n, quiero := range map[float64]string{0.004: "< 0,01\u00a0%", 0.01: "0,01\u00a0%", 2.083: "2,08\u00a0%", 100: "100\u00a0%"} {
		if s := v.parte(n); s != quiero {
			t.Errorf("%g es %q", n, s)
		}
	}
}

func TestLaMiraSeVeSobreCualquierColor(t *testing.T) {
	p, v := enTintas(t)
	m := p.hojas[0].mira
	fyne.DoAndWait(func() { v.fijar(&puntoDeTintas{1, 0.5, 0.5}) })
	if m.sobre.StrokeColor != color.Black || m.aro.StrokeColor != color.White {
		t.Error("va de un solo color")
	}
	fyne.DoAndWait(m.FocusGained)
	if m.sobre.StrokeColor == color.Black {
		t.Error("no se nota que tiene el teclado")
	}
	fyne.DoAndWait(m.FocusLost)
	if m.sobre.StrokeColor != color.Black || m.sobre.Hidden {
		t.Error("al irse el teclado, no queda puesta")
	}
	// La tapa va encima: un clic en la mira es un clic en la página.
	objs := test.WidgetRenderer(p.hojas[0]).Objects()
	if i := slices.Index(objs, fyne.CanvasObject(m)); i < 0 || i > slices.Index(objs, fyne.CanvasObject(p.hojas[0].r.tapa)) {
		t.Error("la mira se come el clic")
	}
}
