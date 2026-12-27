// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// pdfConVPConstruido monta un PDF real de dos páginas: la página 1 lleva dos zonas /VP (general
// 1:100 en [0 0 595 842] y detalle 1:20 en [50 50 150 150]); la página 2 lleva /VP 1:50.
func pdfConVPConstruido(t *testing.T) []byte {
	t.Helper()
	c100 := mmPorPunto * 100 / 1000 // en m
	c20 := mmPorPunto * 20 / 10     // en cm
	c50 := mmPorPunto * 50 / 1000   // en m
	pag1 := fmt.Sprintf(
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /VP [`+
			`<< /Type /Viewport /Name (General) /BBox [0 0 595 842] /Measure << /Type /Measure /Subtype /RL /R (1:100) /X [<< /Type /NumberFormat /U (m) /C %.9f >>] >> >> `+
			`<< /Type /Viewport /Name (Detalle) /BBox [50 50 150 150] /Measure << /Type /Measure /Subtype /RL /R (1:20) /X [<< /Type /NumberFormat /U (cm) /C %.9f >>] >> >>`+
			`] >>`, c100, c20)
	pag2 := fmt.Sprintf(
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /VP [`+
			`<< /Type /Viewport /Name (Planta) /BBox [0 0 595 842] /Measure << /Type /Measure /Subtype /RL /R (1:50) /X [<< /Type /NumberFormat /U (m) /C %.9f >>] >> >>`+
			`] >>`, c50)
	return pdfDeObjetos([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		pag1,
		pag2,
	})
}

func TestEscalaPorPaginaYVPDelPlano(t *testing.T) {
	p, _, w := abrirDeVerdad(t, pdfConVPConstruido(t))
	p.Idioma = "es"
	p.sincronizarBarraEscala()

	// Al abrir, la página 1 hereda 1:100 del /VP principal y tiene dos viewports.
	if p.barra.Escala != "100" {
		t.Fatalf("página 1 arranca con escala %q; quería 100", p.barra.Escala)
	}
	if vp, ok := p.escalaVieneDelPlano(1); !ok || math.Abs(vp-100) > 1e-4 {
		t.Fatalf("escalaVieneDelPlano(1) = %v, %v; quería 100, true", vp, ok)
	}
	if len(p.Contenido.Paginas[0].Escalas) != 2 {
		t.Fatalf("la página 1 trae %d viewports; quería 2", len(p.Contenido.Paginas[0].Escalas))
	}

	// Dentro de la zona de detalle [50..150, 50..150] usa 1:20; fuera, 1:100.
	pag1 := p.Contenido.Paginas[0]
	if got := p.escalaParaMedir(pag1, 100, 100); math.Abs(got-20) > 1e-4 {
		t.Errorf("en el viewport de detalle usa escala %v; quería 20", got)
	}
	if got := p.escalaParaMedir(pag1, 300, 300); math.Abs(got-100) > 1e-4 {
		t.Errorf("fuera del detalle usa escala %v; quería 100", got)
	}

	// Al elegir «Medida», la franja indica que la escala viene del plano.
	p.barra.coger(Medida)
	quierePlano := p.tv("pdf.measure.fromPlan", i18n.Vars{"n": "100"})
	unoDe(t, w.Content(), func(f *franja) bool { return strings.Contains(f.texto, quierePlano) })

	// Pasar a la página 2 actualiza la escala de la cinta a 1:50.
	p.IrA(2)
	p.pararSalto()
	if p.barra.Escala != "50" {
		t.Fatalf("en página 2 la escala de la cinta es %q; quería 50", p.barra.Escala)
	}

	// Cambiar la escala de la página 2 a 200 solo cambia la página 2.
	p.ponerEscalaEscrita("200")
	p.barra.Escala = "200"
	p.Recomponer()
	if _, ok := p.escalaVieneDelPlano(2); ok {
		t.Error("tras editar la página 2 sigue diciendo que viene del plano")
	}
	if got := p.escalaDePagina(2); got != 200 {
		t.Errorf("escala de página 2 = %v; quería 200", got)
	}
	if got := p.escalaDePagina(1); math.Abs(got-100) > 1e-4 {
		t.Errorf("editar la página 2 cambió la página 1 a %v", got)
	}

	// Volver a la página 1 recupera 100; aplicar a todas iguala las dos.
	p.IrA(1)
	p.pararSalto()
	if p.barra.Escala != "100" {
		t.Errorf("al volver a la página 1 la escala es %q; quería 100", p.barra.Escala)
	}
	p.medir.todasLasPaginas = true
	p.aplicarEscalaATodas()
	if got := p.escalaDePagina(2); math.Abs(got-100) > 1e-4 {
		t.Errorf("tras aplicar a todas, página 2 = %v; quería 100", got)
	}
}

func TestGuardarEscalaEnPDFConVP(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "plano"))
	p.Idioma = "es"
	p.barra.coger(Medida)

	// Guardar 1:75 solo en la página 1.
	p.ponerEscalaEscrita("75")
	p.barra.Escala = "75"
	p.medir.todasLasPaginas = false
	p.guardarEscalaEnPDF()
	hasta(t, func() bool {
		return !p.Trabajando && p.Aviso == p.t("pdf.measure.savedScale") && p.escalaDelPlano(1) > 0
	})

	if vp, ok := p.escalaVieneDelPlano(1); !ok || math.Abs(vp-75) > 1e-4 {
		t.Fatalf("página 1 tras guardar /VP: %v, %v; quería 75, true", vp, ok)
	}
	if vp := p.escalaDelPlano(2); vp != 0 {
		t.Errorf("página 2 no debía tener /VP y tiene %v", vp)
	}

	// Guardar 1:125 en todas las páginas (sin campo «pagina»).
	p.medir.todasLasPaginas = true
	p.ponerEscalaEscrita("125")
	p.barra.Escala = "125"
	p.Aviso = ""
	p.guardarEscalaEnPDF()
	hasta(t, func() bool {
		return !p.Trabajando && p.Aviso == p.t("pdf.measure.savedScale") && p.escalaDelPlano(2) > 0
	})

	for _, n := range []int{1, 2} {
		if vp, ok := p.escalaVieneDelPlano(n); !ok || math.Abs(vp-125) > 1e-4 {
			t.Errorf("página %d tras guardar en todas: %v, %v; quería 125, true", n, vp, ok)
		}
	}
}

func TestCalibrarEscalaConLineaConocida(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(2, "plano"))
	p.Idioma = "es"
	p.barra.coger(Medida)

	// Entrar a calibrar: cambia la herramienta y enseña la indicación.
	p.iniciarCalibracion()
	if p.barra.Herramienta != Calibrar {
		t.Fatalf("tras iniciarCalibracion, herramienta = %v; quería Calibrar", p.barra.Herramienta)
	}
	unoDe(t, w.Content(), func(f *franja) bool { return strings.Contains(f.texto, p.t("pdf.measure.calibrateHint")) })

	// Mientras se arrastra la línea de calibración de 72 pt (1 pulgada = 25,4 mm), la pastilla muestra «25,4 mm».
	h := p.hojas[0]
	z := float32(h.zoom)
	h.Arrastrar(fyne.NewPos(172*z, 100*z), fyne.NewDelta(72*z, 0))
	if h.medidaActual != "25,4 mm" {
		t.Errorf("lectura viva al calibrar = %q; quería 25,4 mm", h.medidaActual)
	}

	// Soltar abre los controles de longitud conocida + unidad + Aplicar escala.
	h.Soltar()
	if !p.medir.calibLista {
		t.Fatal("tras soltar la línea de calibración no se quedó lista")
	}
	if p.medir.campoCalib == nil {
		t.Fatal("no se montó el campo de longitud conocida")
	}

	// 72 pt en el papel (= 25,4 mm) representan 2,54 m reales → escala 1:100.
	p.medir.campoCalib.PonerTexto("2,54")
	p.medir.calibUnidad = "m"
	p.aplicarCalibracion()

	if p.barra.Herramienta != Medida {
		t.Errorf("tras calibrar volvió a %v; quería Medida", p.barra.Herramienta)
	}
	if got := p.escalaDePagina(1); math.Abs(got-100) > 1e-4 {
		t.Errorf("escala calibrada = %v; quería 100", got)
	}
	if p.barra.Escala != "100" {
		t.Errorf("campo de escala en cinta = %q; quería 100", p.barra.Escala)
	}
	if p.medir.unidades[1] != "m" {
		t.Errorf("unidad recordada = %q; quería m", p.medir.unidades[1])
	}

	// Escape sale de calibrar sin tocar la escala.
	p.iniciarCalibracion()
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if p.barra.Herramienta != Medida {
		t.Errorf("Escape desde calibrar dejó herramienta %v; quería Medida", p.barra.Herramienta)
	}
}

func TestLecturaVivaMientrasSeArrastraYDecimalesPorIdioma(t *testing.T) {
	// Prueba directa de medidaVivaDe para las 10 herramientas en español (coma) e inglés (punto).
	casos := []struct {
		nombre string
		hm     Herramienta
		pts    [][2]float64
		escala float64
		altura float64
		es, en string
	}{
		{"distancia mm", Medida, [][2]float64{{10, 10}, {82, 10}}, 1, 0, "25,4 mm", "25.4 mm"},
		{"distancia m", Medida, [][2]float64{{10, 10}, {82, 10}}, 100, 0, "2,54 m", "2.54 m"},
		{"perimetro", Perimetro, [][2]float64{{10, 10}, {82, 10}, {82, 82}}, 1, 0, "50,8 mm", "50.8 mm"},
		{"area", Area, [][2]float64{{0, 0}, {72, 0}, {72, 72}, {0, 72}}, 1, 0, "6,5 cm²", "6.5 cm²"},
		{"angulo", Angulo, [][2]float64{{100, 20}, {20, 20}, {20, 100}}, 1, 0, "90,0°", "90.0°"},
		{"diametro", Diametro, [][2]float64{{10, 10}, {82, 10}}, 1, 0, "Ø 25,4 mm", "Ø 25.4 mm"},
		{"radio", Radio, [][2]float64{{10, 10}, {82, 10}}, 1, 0, "R 25,4 mm", "R 25.4 mm"},
		{"arco", RadioDeArco, [][2]float64{{20, 100}, {70, 150}, {120, 100}}, 100, 0, "R 1,76 m", "R 1.76 m"},
		{"circulo", AreaDeCirculo, [][2]float64{{100, 100}, {136, 100}}, 1, 0, "5,1 cm²", "5.1 cm²"},
		{"volumen sin altura", Volumen, [][2]float64{{0, 0}, {72, 0}, {72, 72}, {0, 72}}, 100, 0, "6,45 m²", "6.45 m²"},
		{"volumen con altura", Volumen, [][2]float64{{0, 0}, {72, 0}, {72, 72}, {0, 72}}, 100, 2, "12,903 m³", "12.903 m³"},
		{"calibrar", Calibrar, [][2]float64{{10, 10}, {82, 10}}, 100, 0, "25,4 mm", "25.4 mm"},
	}
	for _, c := range casos {
		if got := medidaVivaDe(c.hm, c.pts, c.escala, c.altura, ","); got != c.es {
			t.Errorf("%s (es): %q; quería %q", c.nombre, got, c.es)
		}
		if got := medidaVivaDe(c.hm, c.pts, c.escala, c.altura, "."); got != c.en {
			t.Errorf("%s (en): %q; quería %q", c.nombre, got, c.en)
		}
	}

	// En la hoja real: la pastilla aparece al arrastrar, cambia al soltar y respeta el separador del idioma.
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	p.Idioma = "es"
	elegir(p, Medida)
	h := p.hojas[0]
	z := float32(h.zoom)
	h.Arrastrar(fyne.NewPos(172*z, 100*z), fyne.NewDelta(72*z, 0))
	if h.medidaActual != "25,4 mm" || h.r.medidaTexto.Hidden || h.r.medidaTexto.Text != "25,4 mm" {
		t.Errorf("pastilla en español: actual=%q texto=%q oculta=%v", h.medidaActual, h.r.medidaTexto.Text, h.r.medidaTexto.Hidden)
	}
	h.Soltar()
	esperarRed(t, listo)
	if h.medidaActual != "" || !h.r.medidaTexto.Hidden {
		t.Errorf("al soltar la pastilla sigue visible: %q", h.medidaActual)
	}
	anots := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(anots) != 1 || anots[0].Decimal != "," {
		t.Errorf("anotación en español: %+v; quería Decimal=\",\"", anots)
	}

	// En inglés: pastilla y anotación usan punto decimal.
	p.Idioma = "en"
	h.Arrastrar(fyne.NewPos(172*z, 120*z), fyne.NewDelta(72*z, 0))
	if h.medidaActual != "25.4 mm" || h.r.medidaTexto.Text != "25.4 mm" {
		t.Errorf("pastilla en inglés: actual=%q texto=%q", h.medidaActual, h.r.medidaTexto.Text)
	}
	h.Soltar()
	esperarRed(t, listo)
	anots = anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(anots) != 1 || anots[0].Decimal != "." {
		t.Errorf("anotación en inglés: %+v; quería Decimal=\".\"", anots)
	}

	// En una herramienta por puntos (Perímetro), mover el ratón actualiza la lectura viva.
	p.Idioma = "es"
	elegir(p, Perimetro)
	test.Tap(h.r.tapa) // no dibuja con puntos hasta MouseDown
	p.pulsarEn(h, [2]float64{100, 100})
	h.seguir(fyne.NewPos(172*z, 100*z))
	if h.medidaActual != "25,4 mm" {
		t.Errorf("lectura viva de perímetro al mover = %q; quería 25,4 mm", h.medidaActual)
	}
	p.dejarDibujo()
	if !h.r.medidaTexto.Hidden {
		t.Error("tras cancelar el dibujo por puntos la pastilla sigue visible")
	}
}

func TestMedidaEnViewportRealConMotor(t *testing.T) {
	// Prueba de extremo a extremo con el motor real: una medida dentro del viewport 1:20
	// en idioma español graba su escala 20 y su coma decimal en el PDF.
	p, _, _ := abrirDeVerdad(t, pdfConVPConstruido(t))
	p.Idioma = "es"
	p.barra.coger(Medida)
	h := p.hojas[0]
	pag := h.pagina
	// Punto dentro del viewport de detalle [50..150, 50..150] en coordenadas PDF: (60, 100) a (132, 100) (72 pt).
	sx1, sy1 := ASVG(pag, 60, 100)
	sx2, sy2 := ASVG(pag, 132, 100)
	z := float32(h.zoom)
	h.Arrastrar(fyne.NewPos(float32(sx2)*z, float32(sy2)*z), fyne.NewDelta(float32(sx2-sx1)*z, float32(sy2-sy1)*z))
	// 72 pt = 25,4 mm * 20 = 508,0 mm.
	if h.medidaActual != "508,0 mm" {
		t.Errorf("lectura viva en viewport 1:20 = %q; quería 508,0 mm", h.medidaActual)
	}
	h.Soltar()
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == 1 })
	if got := p.Contenido.Anotaciones[0].Texto; got != "508,0 mm" {
		t.Errorf("texto guardado por el motor en el PDF = %q; quería 508,0 mm", got)
	}
}

func TestSeparadorDecimalDe(t *testing.T) {
	for idioma, quiero := range map[string]string{
		"es": ",", "es-ES": ",", "fr": ",", "de": ",", "it": ",", "pt": ",",
		"en": ".", "en-US": ".", "mt": ".", "": ".",
	} {
		if got := separadorDecimalDe(idioma); got != quiero {
			t.Errorf("separadorDecimalDe(%q) = %q; quería %q", idioma, got, quiero)
		}
	}
	// Verifica también motor.EscalaEnPunto exportado correctamente a través de motor.
	vps := []motor.ViewportDeMedida{{BBox: [4]float64{0, 0, 100, 100}, Escala: 50}}
	if e, ok := motor.EscalaEnPunto(vps, 50, 50); !ok || e != 50 {
		t.Errorf("EscalaEnPunto = %v, %v", e, ok)
	}
}
