// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

const secreto = "El expediente de Ana Ruiz"

func enLaFranja(p *Pantalla, rotulo string) *Accion {
	for _, o := range p.censura.mandos.puestos {
		if a := o.(*Accion); a.Texto == rotulo {
			return a
		}
	}
	return nil
}

func pulsarFranja(t *testing.T, p *Pantalla, rotulo string) {
	t.Helper()
	fyne.DoAndWait(func() {
		if enLaFranja(p, rotulo) == nil {
			t.Fatalf("en la franja no está «%s»", rotulo)
		}
		enLaFranja(p, rotulo).AlPulsar()
	})
}

// diceLaFranja dice si alguna franja lo pone.
func diceLaFranja(p *Pantalla, texto string) bool {
	return slices.ContainsFunc(objetosDe(p.raiz), func(o fyne.CanvasObject) bool {
		f, ok := o.(*franja)
		return ok && (f.texto == texto || f.nota == texto)
	})
}

func optarPor(t *testing.T, p *Pantalla, rotulo, opcion string) {
	t.Helper()
	s := selectorDe(t, p.dialogo, rotulo)
	s.AlElegir(slices.Index(s.Opciones, opcion))
}

func escribirEn(t *testing.T, w fyne.Window, rotulo, texto string) {
	t.Helper()
	for _, o := range objetosDe(w.Canvas().Overlays().Top()) {
		switch e := o.(type) {
		case *ui.Entrada:
			if e.Rotulo == rotulo {
				e.PonerTexto(texto)
				return
			}
		case *ui.AreaTexto:
			if e.Rotulo == rotulo {
				e.PonerTexto(texto)
				return
			}
		}
	}
	t.Fatalf("no está el campo «%s»", rotulo)
}

// arrastrarEn marca con la herramienta esa caja de la página, en puntos desde arriba.
func arrastrarEn(h *Hoja, x0, y0, x1, y1 float64) {
	z := h.zoom
	h.Arrastrar(fyne.NewPos(float32(x1*z), float32(y1*z)), fyne.NewDelta(float32((x1-x0)*z), float32((y1-y0)*z)))
	h.Soltar()
}

func guardadas(t *testing.T, p *Pantalla) {
	t.Helper()
	antes := p.Contenido
	pulsarFranja(t, p, "Guardar las marcas")
	hasta(t, func() bool { return p.Contenido != antes && p.censura.de == p.Contenido || p.Error != "" })
	if p.Error != "" {
		t.Fatal(p.Error)
	}
	abierto(t, p)
}

func reabrirla(t *testing.T, p *Pantalla) {
	t.Helper()
	fyne.DoAndWait(func() { p.Abrir(p.doc) })
	abierto(t, p)
}

// Lo marcado se guarda en el PDF con su motivo, sin borrar nada, y al volver a abrirlo no se ve ni
// se avisa hasta que se elige «Censurar».
func TestLasMarcasDeCensuraVanEnElDocumento(t *testing.T) {
	guardado := memoriaDePrueba{}
	p, d, w := abrirDeVerdad(t, paginasDeTexto(2, secreto), func(p *Pantalla) { p.Almacen = guardado })
	fyne.DoAndWait(func() { elegir(p, Censura) })
	if !diceLaFranja(p, "Arrastra sobre lo que tenga que desaparecer.") || enLaFranja(p, "Guardar las marcas") != nil {
		t.Error("sin nada marcado, la franja no dice qué hacer u ofrece guardar")
	}
	pulsarFranja(t, p, "Aspecto…")
	fyne.DoAndWait(func() {
		optarPor(t, p, "Códigos del motivo", "Reglamento (CE) 1049/2001")
		pulsarElDe(t, w, "Art. 4(1)(b)")
		pulsarElDe(t, w, "Art. 4(3)")
		optarPor(t, p, "Recuadro", "Blanco")
		pulsarElDe(t, w, "Aplicar")
		arrastrarEn(p.hojas[0], 60, 60, 260, 100)
	})
	motivo := motor.EncimaRedaccion{Relleno: "#ffffff", Texto: "Art. 4(1)(b), Art. 4(3)"}
	if len(p.zonas) != 1 || aspectoPuesto(p.zonas[0].Encima) != motivo {
		t.Fatalf("se ha marcado %+v", p.zonas)
	}
	if !diceLaFranja(p, "Guardar las marcas no borra lo que hay debajo: eso solo lo hace censurar.") {
		t.Error("la franja no dice que guardar no borra")
	}
	guardadas(t, p)
	if d.versiones(d.ficheros[0].ID) != 2 || len(d.ficheros) != 1 || !strings.Contains(textoDelPDF(t, d.datosDe(t, "Contrato.pdf"), ""), "Ana Ruiz") {
		t.Error("guardar las marcas ha hecho una copia o ha borrado lo de debajo")
	}
	if enLaFranja(p, "Guardar las marcas") != nil || len(p.zonas) != 1 || p.zonas[0].Indice == nil {
		t.Errorf("ya guardadas, se ofrece guardarlas o no son las del documento: %+v", p.zonas)
	}

	reabrirla(t, p)
	fyne.DoAndWait(func() {})
	if len(p.zonas) != 0 || p.conFranjaDeCensura() {
		t.Error("al abrir el documento ya están las zonas")
	}
	fyne.DoAndWait(func() { elegir(p, Censura) })
	hasta(t, func() bool { return len(p.zonas) == 1 })
	if aspectoPuesto(p.zonas[0].Encima) != motivo || enLaFranja(p, "Guardar las marcas") != nil {
		t.Errorf("vuelven como %+v", *p.zonas[0].Encima)
	}

	// Quitarlas es también algo que guardar.
	pulsarFranja(t, p, "Quitar las marcas")
	if !diceLaFranja(p, "No queda ninguna zona marcada. El documento conserva las suyas hasta que guardes las marcas.") {
		t.Error("la franja no dice que el documento conserva las suyas")
	}
	guardadas(t, p)
	if _, doc := d.ultimo(t); len(doc.MarcasDeCensura()) != 0 {
		t.Errorf("en el documento quedan %+v", doc.MarcasDeCensura())
	}
}

// Censurar escribe el motivo en la copia y suelta la herramienta: el documento abierto conserva sus
// marcas, y con ella volverían.
func TestCensurarConSuMotivo(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, secreto), func(p *Pantalla) {
		p.Almacen = memoriaDePrueba{claveCensura: `{"encima":{"texto":"(b)(6)"},"codigos":[]}`}
	})
	fyne.DoAndWait(func() {
		elegir(p, Censura)
		arrastrarEn(p.hojas[0], 40, 40, 400, 120)
	})
	pulsarFranja(t, p, "Censurar y guardar una copia")
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Censurar y guardar una copia") })
	hasta(t, func() bool { return p.Copia != "" || p.Error != "" })
	nombre, _ := d.ultimo(t)
	if texto := textoDelPDF(t, d.datosDe(t, nombre), ""); strings.Contains(texto, "Ana Ruiz") || !strings.Contains(texto, "(b)(6)") {
		t.Errorf("en %s se lee %q", nombre, texto)
	}
	if len(p.zonas) != 0 || p.barra.Herramienta != Mano || p.conFranjaDeCensura() {
		t.Error("tras censurar siguen las marcas, la franja o la herramienta")
	}
}

// Sin saber qué marcas lleva el documento no se guarda nada: se borrarían las de otra persona.
func TestGuardarLeeAntesLasDelDocumento(t *testing.T) {
	doc, err := motor.LeerPDF(paginasDeTexto(1, secreto))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := motor.GuardarMarcasDeCensuraPDF(doc, []ZonaCensura{{Pagina: 0, Rect: Rect{100, 100, 200, 120}}}, "Otra persona")
	if err != nil {
		t.Fatal(err)
	}
	p, d, _ := abrirDeVerdad(t, datos)
	fyne.DoAndWait(func() {
		p.zonas = []ZonaCensura{{Pagina: 0, Rect: Rect{100, 300, 200, 320}}}
		p.guardarCensura()
	})
	hasta(t, func() bool { return d.versiones(d.ficheros[0].ID) == 2 || p.Error != "" })
	_, doc = d.ultimo(t)
	marcas := doc.MarcasDeCensura()
	if len(marcas) != 2 || marcas[0].Autor != "Otra persona" {
		t.Errorf("en el documento hay %+v", marcas)
	}
}

func TestCambiarYQuitarUnaZona(t *testing.T) {
	guardado := memoriaDePrueba{}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, secreto), func(p *Pantalla) { p.Almacen = guardado })
	fyne.DoAndWait(func() {
		elegir(p, Censura)
		arrastrarEn(p.hojas[0], 60, 60, 260, 100)
		arrastrarEn(p.hojas[0], 60, 200, 260, 240)
		// Un clic con la herramienta, aunque el puntero se mueva un poco.
		arrastrarEn(p.hojas[0], 100, 210, 102, 212)
	})
	if len(p.zonas) != 2 || p.dialogo == nil || p.dialogo.dlg.Titulo != "Zona marcada 2" {
		t.Fatalf("un clic en la segunda no la abre, o marca otra: %d", len(p.zonas))
	}
	fyne.DoAndWait(func() {
		escribirEn(t, w, "Texto encima", "Secreto comercial")
		pulsarElDe(t, w, "Aplicar")
	})
	if p.zonas[0].Encima != nil || p.zonas[1].Encima == nil || p.zonas[1].Encima.Texto != "Secreto comercial" || guardado[claveCensura] != "" {
		t.Errorf("las zonas quedan %+v; se recuerda %q", p.zonas, guardado[claveCensura])
	}

	// Con la mano y el teclado se llega a cada una, y al quitar la última el foco no se pierde.
	c := w.Canvas()
	fyne.DoAndWait(func() { elegir(p, Mano) })
	for quedan := 1; quedan >= 0; quedan-- {
		fyne.DoAndWait(func() {
			x := p.hojas[0].censuras[0].(*enlaceHoja)
			if !contieneObjeto(test.WidgetRenderer(p.hojas[0]).Objects(), x) {
				t.Fatal("con la mano no se puede pulsar la zona")
			}
			// Está donde la zona, y no solo en la hoja.
			z := RectEnSVG(p.hojas[0].pagina, p.zonas[0].Rect)
			cerca(t, "la zona pulsable x", x.Position().X, float32(z.X*p.hojas[0].zoom))
			cerca(t, "la zona pulsable y", x.Position().Y, float32(z.Y*p.hojas[0].zoom))
			cerca(t, "su ancho", x.Size().Width, float32(z.Ancho*p.hojas[0].zoom))
			c.Focus(x)
			x.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			pulsarElDe(t, w, "Quitar esta marca")
		})
		if len(p.zonas) != quedan {
			t.Fatalf("quedan %d", len(p.zonas))
		}
	}
	if p.conFranjaDeCensura() || c.Focused() != nil {
		t.Errorf("sin zonas sigue la franja, o el foco está en %T", c.Focused())
	}
}

// El aspecto elegido vale para las nuevas y, si se pide, para las que ya había; las que no cambian
// no se tocan.
func TestElAspectoParaTodas(t *testing.T) {
	guardado := memoriaDePrueba{}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, secreto), func(p *Pantalla) { p.Almacen = guardado })
	igual := &motor.EncimaRedaccion{Texto: "(b)(6)", Relleno: "#000000", Color: "#FFFFFF", Alineacion: "centro"}
	fyne.DoAndWait(func() {
		p.ponerZonasCensura([]ZonaCensura{{Rect: Rect{10, 10, 90, 30}}, {Rect: Rect{10, 50, 90, 70}, Encima: igual}})
		p.abrirAspecto(-1)
		escribirEn(t, w, "Texto encima", "(b)(6)")
		optarPor(t, p, "Para qué zonas", "Para las nuevas y todas las marcadas")
		pulsarElDe(t, w, "Aplicar")
	})
	if aspectoPuesto(p.zonas[0].Encima).Texto != "(b)(6)" || p.zonas[1].Encima != igual {
		t.Errorf("quedan %+v", p.zonas)
	}
	if guardado[claveCensura] != `{"encima":{"texto":"(b)(6)"},"codigos":[]}` {
		t.Errorf("se recuerda %s", guardado[claveCensura])
	}
	fyne.DoAndWait(func() {
		p.abrirAspecto(-1)
		escribirEn(t, w, "Texto encima", "otro")
		pulsarElDe(t, w, "Aplicar")
	})
	if p.zonas[0].Encima.Texto != "(b)(6)" {
		t.Error("sin pedirlo, cambia también las marcadas")
	}
	// Lo que se busca para censurar toma el mismo.
	fyne.DoAndWait(func() { p.marcarCensura([]ZonaCensura{{Rect: Rect{10, 100, 90, 120}}}) })
	if x := p.zonas[2].Encima; x == nil || x.Texto != "otro" {
		t.Errorf("la nueva sale %+v", x)
	}
}

func TestLosCodigosPropios(t *testing.T) {
	guardado := memoriaDePrueba{}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, secreto), func(p *Pantalla) { p.Almacen = guardado })
	fyne.DoAndWait(func() {
		p.abrirAspecto(-1)
		optarPor(t, p, "Códigos del motivo", "Códigos propios")
		escribirEn(t, w, "Código nuevo", " RGPD art. 9 ")
		pulsarElDe(t, w, "Añadir")
	})
	if guardado[claveCensura] != `{"encima":{},"codigos":["RGPD art. 9"]}` {
		t.Errorf("se recuerda %s", guardado[claveCensura])
	}
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Aplicar"); p.abrirAspecto(-1) })
	if x := p.ajustesDeCensura().Encima.Texto; x != "RGPD art. 9" {
		t.Errorf("el código no se ha puesto: %q", x)
	}
	// Se abre por ellos, y olvidar uno no lo quita del texto.
	fyne.DoAndWait(func() {
		for _, o := range objetosDe(w.Canvas().Overlays().Top()) {
			if b, ok := o.(*ui.BotonIcono); ok && b.Rotulo == "Olvidar «RGPD art. 9»" {
				b.AlPulsar()
				return
			}
		}
		t.Error("no se puede olvidar un código")
	})
	if a := p.ajustesDeCensura(); len(a.Codigos) != 0 || a.Encima.Texto != "RGPD art. 9" {
		t.Errorf("tras olvidarlo queda %+v", a)
	}
}

func TestElTamanoDeLaLetraDeLaCensura(t *testing.T) {
	for _, x := range []struct {
		escrito string
		quiero  float64
	}{{"", 0}, {" 7,5 ", 7.5}, {"200", 200}, {"0", -1}, {"201", -1}, {"NaN", -1}, {"x", -1}} {
		if tam, vale := tamanoEscrito(x.escrito); vale != (x.quiero >= 0) || vale && tam != x.quiero {
			t.Errorf("%q es %g, %v", x.escrito, tam, vale)
		}
	}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, secreto))
	fyne.DoAndWait(func() {
		p.abrirAspecto(-1)
		escribirEn(t, w, "Texto encima", "(b)(6)")
		escribirEn(t, w, "Tamaño en puntos", "500")
	})
	if !p.dialogo.botonAplicar.Inerte {
		t.Error("deja aplicar un tamaño que el motor no admite")
	}
}

func TestAlternarCodigo(t *testing.T) {
	for _, x := range [][3]string{
		{"", "(b)(6)", "(b)(6)"},
		{"(b)(6)", "(b)(7)(C)", "(b)(6), (b)(7)(C)"},
		{"(b)(6), (b)(7)(C)", "(b)(6)", "(b)(7)(C)"},
		{"(b)(7)(C)", "(b)(7)", "(b)(7)(C), (b)(7)"}, // no es un trozo de otro
		{"Secreto, Art. 4(2), y más", "Art. 4(2)", "Secreto, y más"},
	} {
		if y := alternarCodigo(x[0], x[1]); y != x[2] {
			t.Errorf("%q con %q da %q", x[0], x[1], y)
		}
	}
}

// Al releer el documento, lo que aquí se ha cambiado y no se ha guardado sigue como estaba.
func TestPonerAlDiaLasMarcas(t *testing.T) {
	en := func(y float64, texto string) ZonaCensura {
		z := ZonaCensura{Rect: Rect{0, y, 100, y + 10}}
		if texto != "" {
			z.Encima = &motor.EncimaRedaccion{Texto: texto}
		}
		return z
	}
	antes := []ZonaCensura{en(0, "a"), en(20, "b"), en(40, "c"), en(100, "d")}
	// Se ha quitado la primera, cambiado la segunda y puesto otra; en el documento, la tercera
	// dice otra cosa, hay una nueva, ya no está la cuarta y todo se ha movido una pizca.
	zonas := []ZonaCensura{en(20, "mía"), en(40, "c"), en(60, "nueva"), en(100, "d")}
	ahora := []ZonaCensura{en(0.01, "a"), en(20.01, "b"), en(40.01, "de otro"), en(80, "")}
	quedan := marcasAlDia(zonas, antes, ahora)
	dicen := make([]string, len(quedan))
	for i, z := range quedan {
		dicen[i] = aspectoPuesto(z.Encima).Texto
	}
	if !slices.Equal(dicen, []string{"mía", "de otro", "", "nueva"}) {
		t.Errorf("quedan %q", dicen)
	}
	if !mismasMarcas([]ZonaCensura{en(0, "a"), en(20, "b")}, []ZonaCensura{en(20.01, "b"), en(0, "a")}) {
		t.Error("el orden o el redondeo hacen que no sean las mismas")
	}
	if mismasMarcas([]ZonaCensura{en(0, "a")}, []ZonaCensura{en(0, "")}) {
		t.Error("con otro aspecto son las mismas")
	}
}

// Con el dedo se acierta cerca de la zona, y con el ratón, dentro.
func TestTocarUnaZonaConElDedo(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, secreto))
	fyne.DoAndWait(func() {
		p.zonas = []ZonaCensura{{Rect: Rect{100, 700, 200, 710}}, {Rect: Rect{100, 670, 200, 680}}}
		elegir(p, Censura)
		h := p.hojas[0]
		junto := Gesto{Desde: [2]float64{150, 145}, Hasta: [2]float64{150, 145}} // a 3 de la primera
		if p.tocarCensura(h, junto, true) {
			t.Error("con el ratón, fuera de la zona la abre")
		}
		defer ui.TactilDePrueba(true)()
		if en := p.zonaEn(h.pagina, [2]float64{150, 158}, 22); en != 1 {
			t.Errorf("la más cercana es la %d", en)
		}
		if en := p.zonaEn(h.pagina, [2]float64{150, 145}, 22); en != 0 {
			t.Errorf("a 3 de la primera y a 17 de la otra, es la %d", en)
		}
		if p.tocarCensura(h, junto, false) || !p.tocarCensura(h, junto, true) || p.dialogo == nil {
			t.Error("con el dedo no se abre la que se roza, o se abre sin soltar")
		}
	})
}

// Con la vista girada, su texto gira con la página; al coger una herramienta se endereza con ella.
func TestLaZonaGiraConLaVista(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, secreto))
	giros := func() (out []int) {
		for _, m := range p.hojas[0].marcas {
			if z, es := m.objeto.(*zonaCensurada); es {
				_, girada := test.WidgetRenderer(z).Objects()[0].(*canvas.Raster)
				if out = append(out, z.giro); girada != (z.giro != 0) {
					t.Errorf("a %d grados no se dibuja girada", z.giro)
				}
			}
		}
		return out
	}
	fyne.DoAndWait(func() {
		p.ponerZonasCensura([]ZonaCensura{{Rect: Rect{100, 700, 200, 720}}})
		p.girarVista()
		if g := giros(); !slices.Equal(g, []int{90}) {
			t.Errorf("con la vista girada está a %v", g)
		}
		elegir(p, Censura)
		if g := giros(); !slices.Equal(g, []int{0}) {
			t.Errorf("con la vista derecha está a %v", g)
		}
	})
}

// Una nota más larga que el texto no se mete debajo de los mandos: los baja.
func TestLaNotaDeLaFranjaHaceSitio(t *testing.T) {
	test.NewTempApp(t)
	alto := func(ancho float32) float32 {
		f := nuevaFranja("bg-subtle", "text", "Poco", func() float32 { return ancho }, NuevaAccion("Guardar", nil))
		f.nota = "Una nota que dice bastante más que el texto de la franja."
		return f.MinSize().Height
	}
	junto := alto(1000)
	if ancho := ui.Medir("Una nota que dice bastante más que el texto de la franja.", tema.TextoXS, ui.Normal).Width; alto(ancho+2*franjaPX) <= junto {
		t.Error("los mandos se pisan con la nota")
	}
}

// La zona se ve con su recuadro, su texto y el contorno rojo, también girada.
func TestLaZonaSeVeComoQuedara(t *testing.T) {
	ver := func(x *motor.EncimaRedaccion, giro int) (image.Image, map[color.NRGBA]int) {
		z := nuevaZonaCensurada(x, 100, 40, giro)
		z.pendiente = true
		w := ventanaSinRelleno(z)
		defer w.Close()
		tam := fyne.NewSize(200, 80)
		if giro%180 != 0 {
			tam = fyne.NewSize(80, 200)
		}
		w.Resize(tam)
		img := w.Canvas().Capture()
		veces := map[color.NRGBA]int{}
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				veces[color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)]++
			}
		}
		return img, veces
	}
	rojo, negro, blanco, azul := color.NRGBA{R: 255, A: 255}, color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	if img, veces := ver(nil, 0); color.NRGBAModel.Convert(img.At(100, 0)) != rojo || veces[negro] < 13000 || veces[blanco] != 0 {
		t.Errorf("sin nada encima se ve %v", veces)
	}
	if _, veces := ver(&motor.EncimaRedaccion{Texto: "(b)(6)"}, 0); veces[blanco] < 100 {
		t.Errorf("el texto no se lee sobre el negro: %d", veces[blanco])
	}
	x := &motor.EncimaRedaccion{Texto: "i", Color: "#0000ff", Relleno: "#ffffff", Alineacion: "izquierda", Tamano: 20}
	donde := func(img image.Image) (c image.Rectangle) {
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				if color.NRGBAModel.Convert(img.At(x, y)) == azul {
					c = c.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		return c
	}
	derecha, _ := ver(x, 0)
	girada, _ := ver(x, 90)
	if c := donde(derecha); c.Empty() || c.Max.X > 30 {
		t.Errorf("a la izquierda cae en %v", c)
	}
	if c := donde(girada); c.Empty() || c.Max.Y > 30 {
		t.Errorf("girada, en %v", c)
	}
}

// Reordenar o borrar páginas mientras hay marcas de censura sin guardar las recoloca en sus nuevas
// páginas, clona las duplicadas sin índice y descarta las de páginas borradas.
func TestReordenarMarcasDeCensura(t *testing.T) {
	idx := 2
	marcas := []ZonaCensura{
		{Pagina: 0, Rect: Rect{10, 10, 50, 30}, Indice: &idx},
		{Pagina: 1, Rect: Rect{20, 20, 60, 40}},
		{Pagina: 2, Rect: Rect{30, 30, 70, 50}},
	}
	// Duplicar pág. 1 (0-based 0), mover pág. 3 al final, borrar pág. 2: orden [0, 0, 2].
	rem := reordenarMarcas(marcas, []int{0, 0, 2})
	if len(rem) != 3 || rem[0].Pagina != 0 || rem[1].Pagina != 1 || rem[2].Pagina != 2 {
		t.Fatalf("reordenarMarcas [0,0,2] = %+v", rem)
	}
	if rem[0].Indice == nil || *rem[0].Indice != 2 || rem[1].Indice != nil {
		t.Errorf("la primera conserva el índice y la copia lo suelta: %v y %v", rem[0].Indice, rem[1].Indice)
	}
	if got := ordenDePaginas(map[string]string{"op": "invertir"}, 3, nil, 3); !slices.Equal(got, []int{2, 1, 0}) {
		t.Errorf("invertir = %v", got)
	}
	if got := ordenDePaginas(map[string]string{"op": "borrar", "paginas": "2"}, 3, nil, 2); !slices.Equal(got, []int{0, 2}) {
		t.Errorf("borrar 2 = %v", got)
	}
	if got := ordenDePaginas(map[string]string{"op": "extraer", "paginas": "3,1,1"}, 3, nil, 3); !slices.Equal(got, []int{2, 0, 0}) {
		t.Errorf("extraer 3,1,1 = %v", got)
	}
	if got := ordenDePaginas(map[string]string{"op": "insertar", "tras": "1"}, 2, nil, 3); !slices.Equal(got, []int{0, -1, 1}) {
		t.Errorf("insertar tras 1 = %v", got)
	}
	if got := ordenDePaginas(map[string]string{"op": "reemplazar", "paginas": "2"}, 3, nil, 4); !slices.Equal(got, []int{0, -1, -1, 2}) {
		t.Errorf("reemplazar 2 = %v", got)
	}

	// En pantalla: cargarCon + reordenarCensura remapea p.zonas, p.censura.leidas y las marcas de cada hoja.
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(3, secreto))
	fyne.DoAndWait(func() {
		p.ponerZonasCensura([]ZonaCensura{
			{Pagina: 0, Rect: Rect{10, 10, 80, 30}},
			{Pagina: 2, Rect: Rect{20, 20, 90, 40}},
		})
		orden := ordenDePaginas(map[string]string{"op": "invertir"}, 3, p.Contenido.Paginas, 3)
		p.cargarCon(p.claveUsada, func(*Contenido) { p.reordenarCensura(orden) })
	})
	hasta(t, func() bool {
		return len(p.zonas) == 2 && p.zonas[0].Pagina == 0 && p.zonas[0].Rect == (Rect{20, 20, 90, 40}) && p.zonas[1].Pagina == 2 && p.zonas[1].Rect == (Rect{10, 10, 80, 30})
	})
	if len(p.hojas[0].marcas) != 1 || len(p.hojas[1].marcas) != 0 || len(p.hojas[2].marcas) != 1 {
		t.Errorf("tras invertir: zonas=%+v marcas=[%d,%d,%d]", p.zonas, len(p.hojas[0].marcas), len(p.hojas[1].marcas), len(p.hojas[2].marcas))
	}
	// Borrar la página 1 (0-based 0) descarta su marca y sube la de la 3 (0-based 2) a la 2 (0-based 1),
	// también en leidas.
	fyne.DoAndWait(func() {
		p.censura.leidas = []ZonaCensura{{Pagina: 2, Rect: Rect{10, 10, 80, 30}}}
		p.reordenarCensura(ordenDePaginas(map[string]string{"op": "borrar", "paginas": "1"}, 3, p.Contenido.Paginas, 2))
	})
	if len(p.zonas) != 1 || p.zonas[0].Pagina != 1 || p.zonas[0].Rect != (Rect{10, 10, 80, 30}) || len(p.censura.leidas) != 1 || p.censura.leidas[0].Pagina != 1 {
		t.Errorf("tras borrar la primera queda zonas=%+v leidas=%+v", p.zonas, p.censura.leidas)
	}
	// Si op="paginas" deja una copia (sin tocar el abierto), las zonas del abierto no se alteran.
	antes := slices.Clone(p.zonas)
	fyne.DoAndWait(func() {
		p.Aplicar(api.PDFCambio{Op: "paginas", Campos: map[string]string{"op": "invertir"}}, "", nil)
	})
	hasta(t, func() bool { return !p.Trabajando && p.Copia != "" && len(d.nombres()) == 2 })
	if !slices.Equal(p.zonas, antes) {
		t.Errorf("una copia tocó las zonas del abierto: %+v vs %+v", p.zonas, antes)
	}
}
