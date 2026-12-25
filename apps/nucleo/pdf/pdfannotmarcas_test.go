// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"math"
	"regexp"
	"strings"
	"testing"
)

// lasMarcas son una de cada, en una hoja de 400 por 300 como se ve.
func lasMarcas(t *testing.T, d *PDFDoc) []Anotacion {
	t.Helper()
	caja := func(x0, y0, x1, y1 float64) [4]float64 { return enPagina(t, d, [4]float64{x0, y0, x1, y1}) }
	p := func(v ...float64) [][2]float64 {
		var out [][2]float64
		for i := 0; i < len(v); i += 2 {
			c := caja(v[i], v[i+1], v[i], v[i+1])
			out = append(out, [2]float64{c[0], c[1]})
		}
		return out
	}
	return []Anotacion{
		{Tipo: AnotPolilinea, Puntos: p(20, 250, 60, 280, 100, 250)},
		{Tipo: AnotNube, Puntos: p(130, 230, 130, 285, 200, 285, 200, 230)},
		{Tipo: AnotPerimetro, Puntos: p(230, 270, 370, 270, 370, 230), Escala: 100},
		{Tipo: AnotArea, Puntos: p(20, 150, 20, 210, 120, 210, 120, 150), Escala: 50},
		{Tipo: AnotLlamada, Puntos: p(150, 150, 210, 180), Texto: "Falta la cota de este hueco, y conviene revisarla", Grosor: 1},
		{Tipo: AnotLlamada, Puntos: p(140, 120, 100, 130), Texto: "Aquí", Grosor: 1},
		{Tipo: AnotInsercion, Puntos: p(60, 80), Texto: "coma"},
		{Tipo: AnotSustitucion, Cuadros: [][4]float64{caja(100, 80, 180, 95)}, Texto: "nuevo"},
		{Tipo: AnotOndulado, Cuadros: [][4]float64{caja(200, 80, 280, 95)}},
		{Tipo: AnotSubrayado, Cuadros: [][4]float64{caja(300, 80, 380, 95)}},
	}
}

// En una página girada, las marcas salen como en una hoja derecha: el tachado va a lo largo
// del texto que se ve, y el cuadro de una llamada se lee.
func TestMarcasEnPaginaGirada(t *testing.T) {
	t.Parallel()
	marcada := func(giro int) *image.RGBA {
		d := paginaEnBlanco(t, hojasGiradas[giro], giro)
		marcas := lasMarcas(t, d)
		for i := range marcas {
			marcas[i].Color = [3]float64{0.1, 0.2, 0.8}
		}
		return pintadaRGBA(t, comentado(t, d, marcas...).buf)
	}
	quiero := marcada(0)
	for _, giro := range []int{90, 180, 270} {
		mismaHoja(t, "girada", marcada(giro), quiero)
	}
}

// Lo que otro lector necesita para seguir editándolas está en su diccionario.
func TestQueDiceCadaMarca(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	d = comentado(t, d, lasMarcas(t, d)...)
	marcas := d.comentariosEnumerados()
	visto := make([]string, 0, len(marcas))
	for _, c := range marcas {
		sub, _ := c.dict["Subtype"].(pdfName)
		it, _ := c.dict["IT"].(pdfName)
		visto = append(visto, string(sub)+" "+string(it)+" "+d.loQueDice(c.dict))
	}
	// 180 puntos a 1:100 son 6,35 m; 100 × 60 a 1:50, 1,87 m².
	quiero := "PolyLine  |Polygon PolygonCloud |PolyLine PolyLineDimension 6.35 m|Polygon PolygonDimension 1.87 m²|" +
		"FreeText FreeTextCallout Falta la cota de este hueco, y conviene revisarla|FreeText FreeTextCallout Aquí|Caret  coma|StrikeOut StrikeOutTextEdit |Caret Replace nuevo|Squiggly  |Underline  "
	if got := strings.Join(visto, "|"); got != quiero {
		t.Errorf("dicen\n%s\nquería\n%s", got, quiero)
	}
	// Lo que mide un perímetro va sobre su tramo más largo, el de arriba.
	ap, _ := d.resolver(marcas[2].dict["AP"].(pdfDict)["N"]).(*pdfStream)
	trazos, err := d.datosDeFlujo(ap)
	if err != nil || !regexp.MustCompile(`1 0 0 1 28\d\S* 27\d\S* Tm`).Match(trazos) {
		t.Errorf("la medida del perímetro no está sobre su tramo más largo: %s", trazos)
	}
	area := marcas[3].dict["Measure"].(pdfDict)
	formato := area["X"].(pdfArray)[0].(pdfDict)
	if string(area["R"].(pdfString)) != "1:50" || math.Abs(formato["C"].(float64)-0.0176389) > 1e-6 || string(formato["U"].(pdfString)) != "m" {
		t.Errorf("la escala es %v", area)
	}
	llamada := marcas[4].dict
	l := &lienzo{d: d}
	caja, _ := l.rectangulo(llamada["Rect"])
	rd, cl := l.reales(llamada["RD"]), l.reales(llamada["CL"])
	if cl[0] != 150 || cl[1] != 150 || cl[4] != 210 || math.Abs(caja[0]+rd[0]-210) > 0.01 || caja[0] >= 150 || caja[1] >= 150 {
		t.Errorf("la llamada señala con %v y su cuadro está en %v menos %v", cl, caja, rd)
	}
	// Señalando a la derecha, el cuadro queda a la izquierda de donde se soltó.
	izquierda := marcas[5].dict
	caja, _ = l.rectangulo(izquierda["Rect"])
	if rd = l.reales(izquierda["RD"]); math.Abs(caja[2]-rd[2]-100) > 0.01 {
		t.Errorf("el cuadro de la otra acaba en %v", caja[2]-rd[2])
	}
}

func TestLasMedidas(t *testing.T) {
	t.Parallel()
	cuadrado := [][2]float64{{0, 0}, {0, 72}, {72, 72}, {72, 0}}
	for _, c := range []struct {
		tipo   TipoAnotacion
		escala float64
		quiero string
	}{
		{AnotMedida, 1, "76.2 mm"},
		{AnotPerimetro, 100, "7.62 m"},
		{AnotArea, 1, "6.5 cm²"},
		{AnotArea, 100, "6.45 m²"},
	} {
		if got := (Anotacion{Tipo: c.tipo, Puntos: cuadrado, Escala: c.escala}).loQueMide(); got != c.quiero {
			t.Errorf("%s a 1:%v es %q; quería %q", c.tipo, c.escala, got, c.quiero)
		}
	}
	if c := centroDe([][2]float64{{0, 0}, {0, 10}, {30, 10}, {30, 0}}); c != [2]float64{15, 5} {
		t.Errorf("el centro es %v", c)
	}
	// Al doble de lado, cuatro veces el área y el doble de perímetro.
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotArea, Puntos: [][2]float64{{20, 20}, {20, 60}, {60, 60}, {60, 20}}, Escala: 100},
		Anotacion{Tipo: AnotPerimetro, Puntos: [][2]float64{{120, 20}, {120, 60}, {160, 60}}, Escala: 100},
	)
	antes := d.AnotacionesDelDocumento()
	d = cambiado(
		t, d,
		ComentarioCambiado{Indice: 0, Puntos: [][2]float64{{20, 20}, {20, 100}, {100, 100}, {100, 20}}},
		ComentarioCambiado{Indice: 1, Puntos: [][2]float64{{120, 20}, {120, 100}, {200, 100}}},
	)
	if ahora := d.AnotacionesDelDocumento(); antes[0].Texto != "1.99 m²" || ahora[0].Texto != "7.96 m²" || antes[1].Texto != "2.82 m" || ahora[1].Texto != "5.64 m" {
		t.Errorf("de %q y %q a %q y %q", antes[0].Texto, antes[1].Texto, ahora[0].Texto, ahora[1].Texto)
	}
}

// Las dos mitades de un reemplazo van juntas: la lista lo dice y borrar una borra las dos,
// reescribiendo o anexando.
func TestUnReemplazoSonDosQueVanJuntas(t *testing.T) {
	t.Parallel()
	for nombre, base := range map[string]*PDFDoc{"sin firmar": docDePrueba(t, "texto"), "firmado": reabrir(t, firmadoConFormulario(t))} {
		habia := len(base.AnotacionesDelDocumento())
		d := comentado(t, base, Anotacion{Tipo: AnotSustitucion, Cuadros: [][4]float64{{20, 20, 60, 30}}, Texto: "otro"})
		leidas := d.AnotacionesDelDocumento()[habia:]
		if len(leidas) != 2 || !leidas[0].Grupo || leidas[0].RespuestaA == nil || *leidas[0].RespuestaA != habia+1 || leidas[1].Grupo || leidas[1].Texto != "otro" {
			t.Fatalf("%s: %+v", nombre, leidas)
		}
		out, err := BorrarAnotacionesPDF(d, []int{habia + 1})
		if err != nil {
			t.Fatal(err)
		}
		if quedan := len(reabrir(t, out).AnotacionesDelDocumento()); quedan != habia {
			t.Errorf("%s: quedan %d, había %d", nombre, quedan, habia)
		}
	}
}

func TestUnaMarcaSinSusPuntosNoSePone(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	for _, a := range []Anotacion{
		{Tipo: AnotPolilinea, Puntos: [][2]float64{{1, 1}}},
		{Tipo: AnotNube, Puntos: [][2]float64{{1, 1}, {2, 2}}},
		{Tipo: AnotLlamada, Puntos: [][2]float64{{1, 1}}, Texto: "x"},
		{Tipo: AnotInsercion},
		{Tipo: AnotSustitucion},
		{Tipo: AnotArea, Puntos: [][2]float64{{1, 1}, {2, 2}, {math.NaN(), 0}}},
	} {
		if _, err := AnadirAnotacionesPDF(d, []Anotacion{a}); err == nil {
			t.Errorf("%s con %v se da por buena", a.Tipo, a.Puntos)
		}
	}
}

// En XFDF viajan enteras, también la letra de lo medido; en FDF, además, su escala.
func TestLasMarcasVanYVuelven(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	marcas := lasMarcas(t, d)
	for i := range marcas {
		marcas[i].Color = azulDeComentario
	}
	d = comentado(t, d, marcas...)
	x, err := d.ExportarComentariosXFDF("a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := ImportarComentariosPDF(paginaEnBlanco(t, "0 0 400 300", 0), x)
	if err != nil {
		t.Fatal(err)
	}
	mismaHoja(t, "traída", pintadaRGBA(t, out), pintadaRGBA(t, d.buf))
	f, err := d.ExportarComentariosFDF("a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if out, _, err = ImportarComentariosPDF(paginaEnBlanco(t, "0 0 400 300", 0), f); err != nil {
		t.Fatal(err)
	}
	traido := reabrir(t, out)
	if m, _ := traido.resolver(traido.comentariosEnumerados()[3].dict["Measure"]).(pdfDict); m["X"] == nil {
		t.Error("el área pierde su escala en FDF")
	}
}
