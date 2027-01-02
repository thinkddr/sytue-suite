// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestLeerYEscribirEscalaVP(t *testing.T) {
	t.Parallel()
	base := paginasDePrueba(t, 3)

	// Sin /VP, no devuelve ninguna escala.
	if got := base.EscalasDePagina(0); len(got) != 0 {
		t.Fatalf("sin /VP devolvió %+v", got)
	}

	// Ida y vuelta en todas las unidades habituales y sin unidad (por defecto).
	for _, c := range []struct {
		escala      float64
		unidad      string
		quieroUnid  string
		quieroRotul string
	}{
		{1, "", "mm", "1:1"},
		{100, "", "m", "1:100"},
		{50, "cm", "cm", "1:50"},
		{25, "mm", "mm", "1:25"},
		{12, "in", "in", "1:12"},
		{48, "ft", "ft", "1:48"},
		{1, "pt", "pt", "1:1"},
	} {
		raw, err := PonerEscalaPaginaPDF(base, 0, c.escala, c.unidad)
		if err != nil {
			t.Fatalf("PonerEscalaPaginaPDF(%v, %q): %v", c.escala, c.unidad, err)
		}
		d := reabrir(t, raw)
		vps := d.EscalasDePagina(0)
		if len(vps) != 1 {
			t.Fatalf("(%v, %q): esperados 1 VP, hay %d", c.escala, c.unidad, len(vps))
		}
		vp := vps[0]
		if math.Abs(vp.Escala-c.escala) > 1e-6 || vp.Unidad != c.quieroUnid || vp.Rotulo != c.quieroRotul {
			t.Errorf("(%v, %q): got %+v", c.escala, c.unidad, vp)
		}
		if vp.BBox != d.paginas[0].Caja {
			t.Errorf("BBox = %v; quería %v", vp.BBox, d.paginas[0].Caja)
		}
		// Summary expone escala y escalas en PageIndex.
		paginas, _ := Summary(d, 0)["paginas"].([]PageIndex)
		if len(paginas) != 3 || math.Abs(paginas[0].Escala-c.escala) > 1e-6 || len(paginas[0].Escalas) != 1 {
			t.Errorf("Summary paginas[0] = %+v", paginas[0])
		}
		if paginas[1].Escala != 0 || len(paginas[1].Escalas) != 0 {
			t.Errorf("la página 2 no debería tener escala: %+v", paginas[1])
		}
	}

	// Varias páginas con escalas distintas y borrado con escala <= 0.
	raw, err := CambiarEscalaPaginasPDF(base, []int{0, 2}, EscalaPagina{Escala: 75, Unidad: "cm", Nombre: "Planta"})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, raw)
	if v := d.EscalasDePagina(0); len(v) != 1 || v[0].Escala != 75 || v[0].Nombre != "Planta" {
		t.Fatalf("página 0: %+v", v)
	}
	if v := d.EscalasDePagina(1); len(v) != 0 {
		t.Fatalf("página 1 no debía cambiar: %+v", v)
	}
	if v := d.EscalasDePagina(2); len(v) != 1 || v[0].Escala != 75 {
		t.Fatalf("página 2: %+v", v)
	}

	// Quitar /VP con escala <= 0.
	for _, cero := range []float64{0, -10} {
		sin, err := PonerEscalaPaginaPDF(d, 0, cero, "")
		if err != nil {
			t.Fatalf("quitar con %v: %v", cero, err)
		}
		d2 := reabrir(t, sin)
		if v := d2.EscalasDePagina(0); len(v) != 0 {
			t.Errorf("con %v quedó /VP en página 0: %+v", cero, v)
		}
		if v := d2.EscalasDePagina(2); len(v) != 1 || v[0].Escala != 75 {
			t.Errorf("quitar página 0 tocó página 2: %+v", v)
		}
	}
}

func TestLeerVPMultiplesYFormatosExternos(t *testing.T) {
	t.Parallel()
	// Dos viewports en la misma página: general 1:100 y detalle 1:20; más uno /GEO ignorado.
	c100 := mmPorPunto * 100 / 1000
	c20 := mmPorPunto * 20 / 10
	vpPDF := pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 300] /VP [` +
			`<< /Type /Viewport /Name (General) /BBox [0 0 400 300] /Measure << /Type /Measure /Subtype /RL /R (1:100) /X [<< /U (m) /C ` + numPDFDecimales(c100, 9) + ` >>] >> >> ` +
			`<< /Type /Viewport /Name (Detalle) /BBox [50 50 150 150] /Measure << /Type /Measure /Subtype /RL /R (1:20) /X [<< /U (cm) /C ` + numPDFDecimales(c20, 9) + ` >>] >> >> ` +
			`<< /Type /Viewport /BBox [0 0 400 300] /Measure << /Subtype /GEO >> >>` +
			`] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 300] /VP [` +
			`<< /BBox [0 0 200 200] /Measure << /R (1 in = 10 ft) >> >> ` +
			`<< /BBox [200 0 400 200] /Measure << /Subtype /RL /R (1:250) /X [<< /U () /C 1 >>] /D [<< /U (in) /C 0.5 >>] >> >>` +
			`] >>`,
	})
	d := reabrir(t, vpPDF)

	vps0 := d.EscalasDePagina(0)
	if len(vps0) != 2 {
		t.Fatalf("página 0: esperados 2 viewports RL, hay %+v", vps0)
	}
	if math.Abs(EscalaPrincipalDeViewports(vps0)-100) > 1e-4 {
		t.Errorf("escala principal = %v; quería 100", EscalaPrincipalDeViewports(vps0))
	}
	if e, ok := EscalaEnPunto(vps0, 100, 100); !ok || math.Abs(e-20) > 1e-4 {
		t.Errorf("dentro del detalle: %v, %v; quería 20", e, ok)
	}
	if e, ok := EscalaEnPunto(vps0, 300, 200); !ok || math.Abs(e-100) > 1e-4 {
		t.Errorf("fuera del detalle: %v, %v; quería 100", e, ok)
	}

	vps1 := d.EscalasDePagina(1)
	if len(vps1) != 2 {
		t.Fatalf("página 1: esperados 2 viewports, hay %+v", vps1)
	}
	// 1 in = 10 ft = 120 in → escala 120.
	if math.Abs(vps1[0].Escala-120) > 1e-6 || vps1[0].Unidad != "ft" {
		t.Errorf("vp 1 in = 10 ft → %+v", vps1[0])
	}
	// /X con /U vacío y /D con /U (in) /C 0.5 → 0.5 in/pt = 36:1.
	if math.Abs(vps1[1].Escala-36) > 1e-6 || vps1[1].Unidad != "in" {
		t.Errorf("vp /X+/D → %+v", vps1[1])
	}
}

func TestCalibrarEscala(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		p1, p2 [2]float64
		real   float64
		unidad string
		quiero float64
	}{
		{[2]float64{0, 0}, [2]float64{72, 0}, 25.4, "mm", 1},
		{[2]float64{0, 0}, [2]float64{72, 0}, 2.54, "cm", 1},
		{[2]float64{0, 0}, [2]float64{72, 0}, 2.54, "m", 100},
		{[2]float64{0, 0}, [2]float64{72, 0}, 1, "in", 1},
		{[2]float64{0, 0}, [2]float64{72, 0}, 10, "ft", 120},
		{[2]float64{0, 0}, [2]float64{36, 0}, 36, "pt", 1},
		{[2]float64{10, 20}, [2]float64{40, 60}, 1.763888888888889, "m", 100}, // 50 pt en diagonal
	} {
		got, err := CalibrarEscala(c.p1, c.p2, c.real, c.unidad)
		if err != nil {
			t.Errorf("CalibrarEscala(%v,%v,%v,%q): %v", c.p1, c.p2, c.real, c.unidad, err)
			continue
		}
		if math.Abs(got-c.quiero) > 1e-4 {
			t.Errorf("CalibrarEscala(%v,%v,%v,%q) = %v; quería %v", c.p1, c.p2, c.real, c.unidad, got, c.quiero)
		}
	}

	// La escala calibrada produce exactamente la longitud conocida al medir.
	esc, err := CalibrarEscala([2]float64{10, 10}, [2]float64{82, 10}, 5, "m")
	if err != nil {
		t.Fatal(err)
	}
	a := Anotacion{Tipo: AnotMedida, Puntos: [][2]float64{{10, 10}, {82, 10}}, Escala: esc}
	if got := a.loQueMide(); got != "5.00 m" {
		t.Errorf("medición calibrada = %q; quería 5.00 m", got)
	}

	// Entradas inválidas.
	for _, caso := range []struct {
		nombre string
		p1, p2 [2]float64
		real   float64
		unidad string
	}{
		{"mismo punto", [2]float64{5, 5}, [2]float64{5, 5}, 10, "mm"},
		{"longitud cero", [2]float64{0, 0}, [2]float64{10, 0}, 0, "mm"},
		{"longitud negativa", [2]float64{0, 0}, [2]float64{10, 0}, -5, "m"},
		{"NaN", [2]float64{math.NaN(), 0}, [2]float64{10, 0}, 5, "m"},
		{"Inf", [2]float64{0, 0}, [2]float64{10, 0}, math.Inf(1), "m"},
		{"unidad desconocida", [2]float64{0, 0}, [2]float64{10, 0}, 5, "leguas"},
		{"unidad vacía", [2]float64{0, 0}, [2]float64{10, 0}, 5, ""},
	} {
		if _, err := CalibrarEscala(caso.p1, caso.p2, caso.real, caso.unidad); err == nil {
			t.Errorf("%s: debía devolver error", caso.nombre)
		}
	}
}

func TestMedicionesConSeparadorDecimalYVP(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	medidas := lasMediciones(t, d)
	for i := range medidas {
		medidas[i].Decimal = ","
	}
	medidas = append(medidas,
		Anotacion{Tipo: AnotMedida, Puntos: [][2]float64{{10, 10}, {82, 10}}, Decimal: ","},
		Anotacion{Tipo: AnotPerimetro, Puntos: [][2]float64{{10, 20}, {82, 20}, {82, 92}}, Decimal: ","},
	)
	conComa := comentado(t, d, medidas...)
	visto := make([]string, 0, len(medidas))
	for _, c := range conComa.comentariosEnumerados() {
		dice := conComa.loQueDice(c.dict)
		visto = append(visto, dice)
		if strings.Contains(dice, ".") {
			t.Errorf("esperaba coma y salió punto en /Contents: %q", dice)
		}
		// El flujo de apariencia (/AP /N) también lleva el rótulo con coma decimal (codificado con la letra incrustada).
		ap, _ := conComa.resolver(c.dict["AP"].(pdfDict)["N"]).(*pdfStream)
		datos, err := conComa.datosDeFlujo(ap)
		if err != nil {
			t.Fatal(err)
		}
		letra := nuevaLetraAnot()
		if esperado := letra.tj(dice); !strings.Contains(string(datos), esperado) {
			t.Errorf("la apariencia de %q no contiene %s: %s", dice, esperado, datos)
		}
		if conPunto := letra.tj(strings.ReplaceAll(dice, ",", ".")); strings.Contains(string(datos), conPunto) {
			t.Errorf("la apariencia de %q no debía contener %s con punto", dice, conPunto)
		}
		// /Measure lleva /RD (,) en sus NumberFormat.
		measure, _ := conComa.resolver(c.dict["Measure"]).(pdfDict)
		xs, _ := conComa.resolver(measure["X"]).(pdfArray)
		nf, _ := conComa.resolver(xs[0]).(pdfDict)
		if rd, _ := conComa.resolver(nf["RD"]).(pdfString); string(rd) != "," {
			t.Errorf("/Measure /X[0] /RD = %q; quería ','", rd)
		}
	}
	quiero := "90,0°|14,4°|Ø 31,8 mm|R 2,54 m|R 1,76 m|R 17,6 mm|5,1 cm²|4,667 m³|25,4 mm|50,8 mm"
	if got := strings.Join(visto, "|"); got != quiero {
		t.Errorf("con coma:\n%s\nquería:\n%s", got, quiero)
	}

	// Separador decimal inválido se rechaza.
	if _, err := AnadirAnotacionesPDF(d, []Anotacion{{
		Tipo: AnotMedida, Puntos: [][2]float64{{10, 10}, {82, 10}}, Decimal: ";",
	}}); err == nil {
		t.Error("separador decimal inválido debía fallar")
	}

	// Si la página tiene /VP 1:100 y la medición no indica escala (0), adopta el /VP.
	conVP, err := PonerEscalaPaginaPDF(d, 0, 100, "m")
	if err != nil {
		t.Fatal(err)
	}
	dVP := reabrir(t, conVP)
	medido := comentado(t, dVP,
		Anotacion{Tipo: AnotMedida, Puntos: [][2]float64{{10, 10}, {82, 10}}, Decimal: ","},            // adopta 1:100 → 2,54 m
		Anotacion{Tipo: AnotMedida, Puntos: [][2]float64{{10, 30}, {82, 30}}, Escala: 1, Decimal: "."}, // explícita 1:1 → 25.4 mm
	)
	cs := medido.comentariosEnumerados()
	if got := medido.loQueDice(cs[0].dict); got != "2,54 m" {
		t.Errorf("sin escala explícita con /VP 1:100: %q; quería 2,54 m", got)
	}
	if got := medido.loQueDice(cs[1].dict); got != "25.4 mm" {
		t.Errorf("con escala explícita 1:1 sobre /VP 1:100: %q; quería 25.4 mm", got)
	}
}

func TestOperacionEscalaPaginaYDeviceSession(t *testing.T) {
	t.Parallel()
	base := paginasDePrueba(t, 2)

	// ApplyEditOperation con op=escala-pagina y campo pagina (1-based).
	res, err := ApplyEditOperation(base, EditOperationInput{Fields: map[string]string{
		"op":     "escala-pagina",
		"pagina": "2",
		"escala": `{"escala":50,"unidad":"cm","nombre":"Alzado"}`,
	}})
	if err != nil || res.ContentType != "application/pdf" {
		t.Fatalf("ApplyEditOperation(escala-pagina): %v, %s", err, res.ContentType)
	}
	d := reabrir(t, res.Data)
	if len(d.EscalasDePagina(0)) != 0 {
		t.Errorf("página 1 no debía tener escala: %+v", d.EscalasDePagina(0))
	}
	if v := d.EscalasDePagina(1); len(v) != 1 || v[0].Escala != 50 || v[0].Unidad != "cm" || v[0].Nombre != "Alzado" {
		t.Errorf("página 2: %+v", v)
	}

	// DeviceSession (respaldo de cmd/pdf-wasm): abrir, aplicar escala-pagina, reabrir y verificar Summary.
	s := NewDeviceSession()
	id, _, err := s.Open(base.buf, "")
	if err != nil {
		t.Fatal(err)
	}
	edit, err := s.Edit(id, map[string]string{
		"op":      "escala-pagina",
		"paginas": "1-2",
		"escala":  `{"escala":200,"unidad":"m"}`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, resumen, err := s.Open(edit.Data, "")
	if err != nil {
		t.Fatal(err)
	}
	rawJSON, err := json.Marshal(resumen["paginas"])
	if err != nil {
		t.Fatal(err)
	}
	var paginas []PageIndex
	if err := json.Unmarshal(rawJSON, &paginas); err != nil {
		t.Fatal(err)
	}
	if len(paginas) != 2 || paginas[0].Escala != 200 || paginas[1].Escala != 200 {
		t.Errorf("DeviceSession paginas = %+v", paginas)
	}
}
