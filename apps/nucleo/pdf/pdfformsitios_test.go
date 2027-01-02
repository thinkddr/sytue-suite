// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"
)

// formularioDeSitios es un impreso de dos hojas con cada campo donde lo dejan los programas
// de verdad: repetido, con un nodo de más en medio, fuera de la lista u oculto.
func formularioDeSitios(t *testing.T) *PDFDoc {
	t.Helper()
	const ap = `/AP << /N << /%s 30 0 R /Off 30 0 R >> >>`
	conAP := func(estado string) string { return fmt.Sprintf(ap, estado) }
	return abrir(t, pdfMinimo(t, `<< /Size 31 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 0 Tf 0 g) /Fields [5 0 R 8 0 R 13 0 R 17 0 R 20 0 R 21 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		// La primera hoja va por filas: a la derecha, un punto más arriba, está «ciudad».
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Tabs /R /Annots [21 0 R 18 0 R 6 0 R 15 0 R 20 0 R 10 0 R 23 0 R 24 0 R] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [7 0 R 11 0 R 12 0 R 22 0 R 25 0 R 26 0 R] >>`,
		// 5: el nombre, en las dos hojas y con otra letra en la segunda
		`<< /FT /Tx /T (nombre) /Kids [6 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [20 500 120 520] /DA (/Helv 9 Tf 1 0 0 rg) /MK << /BG [1 1 0] >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [20 400 220 440] /DA (/Helv 12 Tf 0 0 1 rg) /Q 2 /MK << /R 90 >> >>`,
		// 8: un grupo con dos opciones que valen lo mismo, y un nodo sin nombre en medio
		`<< /FT /Btn /Ff 49152 /T (sexo) /Opt [(M) (F) (F)] /V /1 /Kids [10 0 R 9 0 R] >>`,
		`<< /Parent 8 0 R /V /1 /Kids [11 0 R 12 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 8 0 R /Rect [20 300 34 314] /AS /Off ` + conAP("0") + ` >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /Rect [20 300 34 314] /AS /1 /MK << /CA (4) >> ` + conAP("1") + ` >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /Rect [60 300 74 314] /AS /Off ` + conAP("2") + ` >>`,
		// 13: un campo con un nodo sin nombre que repite el valor
		`<< /FT /Tx /T (calle) /V (vieja) /DA (/Helv 7 Tf 0 1 0 rg) /Kids [14 0 R] >>`,
		`<< /Parent 13 0 R /V (vieja) /Kids [15 0 R 16 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 14 0 R /Rect [20 450 120 470] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 14 0 R /Rect [20 450 120 470] >>`, // en ninguna hoja
		// 17: la lista nombra al padre de uno oculto
		`<< /FT /Tx /T (oculto) /Kids [18 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 17 0 R /F 2 /Rect [20 10 120 30] >>`,
		`<< /FT /Tx /T (suelto) /Kids [22 0 R] >>`, // 19: no está en la lista
		`<< /Type /Annot /Subtype /Widget /FT /Ch /Ff 393216 /T (ciudad) /Opt [(Soria) (Cuenca)] /Rect [200 501 300 521] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /T (acepto) /Rect [20 200 34 214] /AS /No /V /No ` + conAP("No") + ` >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 19 0 R /Rect [20 100 120 120] >>`,
		// 23 y 24: un grupo escrito como campos sueltos, y ninguno en la lista
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 32768 /T (pago) /Rect [20 150 34 164] /AS /Off ` + conAP("Tarjeta") + ` >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 32768 /T (pago) /Rect [60 150 74 164] /AS /Off ` + conAP("Efectivo") + ` >>`,
		`<< /Type /Annot /Subtype /Widget /T (sintipo) /Rect [20 60 120 80] >>`,
		`<< /Type /Annot /Subtype /Text /Contents (nota) /Rect [200 60 220 80] >>`,
		`<< >>`, `<< >>`, `<< >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length 0 >>\nstream\n\nendstream",
	}))
}

func TestSitiosDeCampo(t *testing.T) {
	doc := formularioDeSitios(t)
	campos := doc.CamposDelFormulario()
	nombres := make([]string, 0, len(campos))
	turno := map[int]string{}
	for _, c := range campos {
		nombres = append(nombres, c.Nombre)
		for _, s := range c.Sitios {
			turno[s.Orden] = fmt.Sprintf("%s@%d:%v,%v", c.Nombre, s.Pagina, s.Rect[0], s.Rect[1])
		}
	}
	if got, quiero := strings.Join(nombres, " "), "nombre sexo calle oculto ciudad acepto pago suelto"; got != quiero {
		t.Errorf("campos = %q, quiero %q", got, quiero)
	}
	// Por filas en la primera, de izquierda a derecha aunque uno esté un punto más arriba;
	// en la segunda, como están en /Annots. El oculto cuenta su turno, pero no se pulsa.
	quiero := map[int]string{
		0: "nombre@0:20,500", 1: "ciudad@0:200,501", 2: "calle@0:20,450", 3: "sexo@0:20,300", 4: "acepto@0:20,200",
		5: "pago@0:20,150", 6: "pago@0:60,150",
		8: "nombre@1:20,400", 9: "sexo@1:20,300", 10: "sexo@1:60,300", 11: "suelto@1:20,100",
	}
	if !maps.Equal(turno, quiero) {
		t.Errorf("turnos = %v\nquiero %v", turno, quiero)
	}

	if got, quiero := campoDe(t, doc, "nombre").Sitios, []SitioDeCampo{
		{Rect: [4]float64{20, 500, 120, 520}, Tamano: 9, Fuente: "Helvetica", Color: "#ff0000", Fondo: "#ffff00", widget: 6},
		{Pagina: 1, Orden: 8, Rect: [4]float64{20, 400, 220, 440}, Tamano: 12, Fuente: "Helvetica", Color: "#0000ff", Giro: 90, widget: 7},
	}; !reflect.DeepEqual(got, quiero) {
		t.Errorf("nombre = %+v", got)
	}
	if s := campoDe(t, doc, "calle").Sitios[0]; s.Tamano != 7 || s.Color != "#00ff00" || s.Fuente != "Helvetica" {
		t.Errorf("la letra del padre: %+v", s)
	}
	// Dos opciones que valen «F» se distinguen por su estado; la que está sola, por su valor.
	sexo := campoDe(t, doc, "sexo")
	valores := make([]string, 0, len(sexo.Sitios))
	for _, s := range sexo.Sitios {
		valores = append(valores, fmt.Sprint(s.Valor, s.Opcion, s.Marcado, s.Marca))
	}
	if got := strings.Join(valores, " "); got != "Mfalsecirculo 1Ftrueuve 2Ffalsecirculo" {
		t.Errorf("sexo = %q", got)
	}
	if c := campoDe(t, doc, "ciudad"); !c.Editable || c.Sitios[0].Tamano != 0 || c.Sitios[0].Marca != "" {
		t.Errorf("ciudad = %+v", c)
	}
	if c := campoDe(t, doc, "pago"); len(c.Sitios) != 2 || strings.Join(c.Opciones, " ") != "Tarjeta Efectivo" {
		t.Errorf("pago = %+v", c)
	}
}

// Rellenar llega a todos los sitios, y a cada uno con lo suyo.
func TestRellenarCadaSitio(t *testing.T) {
	doc := formularioDeSitios(t)
	out, err := RellenarFormularioPDF(doc, map[string]string{
		"nombre": "Ana", "calle": "Mayor", "sexo": "2", "acepto": "No", "pago": "Efectivo", "suelto": "aquí", "ciudad": "Lugo",
	})
	if err != nil {
		t.Fatal(err)
	}
	d := abrir(t, out)
	widget := func(pagina int, x, y float64) pdfDict {
		t.Helper()
		anots, _ := d.resolver(d.paginas[pagina].dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ad, _ := d.resolver(a).(pdfDict)
			if r, _ := (&lienzo{d: d}).rectangulo(ad["Rect"]); r[0] == x && r[1] == y {
				return ad
			}
		}
		t.Fatalf("no hay nada en %v,%v de la hoja %d", x, y, pagina)
		return nil
	}
	dibujo := func(w pdfDict) (string, pdfArray) {
		ap, _ := d.resolver(w["AP"]).(pdfDict)
		st, _ := d.resolver(ap["N"]).(*pdfStream)
		if st == nil {
			return "", nil
		}
		caja, _ := d.resolver(st.Dict["BBox"]).(pdfArray)
		datos, err := d.datosDeFlujo(st)
		if err != nil {
			t.Fatal(err)
		}
		return string(datos), caja
	}
	for _, c := range []struct {
		pagina        int
		x, y          float64
		tamano, color string
		ancho, alto   float64
	}{
		{0, 20, 500, " 9 Tf", "1 0 0 rg", 100, 20},
		{1, 20, 400, " 12 Tf", "0 0 1 rg", 40, 200}, // girado: su ancho es el alto de la caja
		{0, 20, 450, " 7 Tf", "0 1 0 rg", 100, 20},
		{1, 20, 100, " Tf", "0 0 0 rg", 100, 20},
	} {
		texto, caja := dibujo(widget(c.pagina, c.x, c.y))
		if !strings.Contains(texto, c.tamano) || !strings.Contains(texto, c.color) {
			t.Errorf("el de %v,%v se dibuja %q", c.x, c.y, texto)
		}
		if len(caja) != 4 || comoReal(caja[2]) != c.ancho || comoReal(caja[3]) != c.alto {
			t.Errorf("el de %v,%v mide %v, quiero %v × %v", c.x, c.y, caja, c.ancho, c.alto)
		}
	}
	// La segunda va a la derecha (/Q 2), y es la única.
	if texto, _ := dibujo(widget(1, 20, 400)); strings.Contains(texto, "1 0 0 1 1 ") {
		t.Errorf("la alineada a la derecha empieza a la izquierda: %q", texto)
	}
	for _, c := range []struct {
		pagina int
		x, y   float64
		as     pdfName
	}{
		{0, 20, 300, "Off"},
		{1, 20, 300, "Off"},
		{1, 60, 300, "2"},
		{0, 20, 200, "No"},
		{0, 20, 150, "Off"},
		{0, 60, 150, "Efectivo"},
	} {
		if as, _ := widget(c.pagina, c.x, c.y)["AS"].(pdfName); as != c.as {
			t.Errorf("el de %v,%v queda en %q, quiero %q", c.x, c.y, as, c.as)
		}
	}
	// El nodo de en medio no se queda con el valor de antes.
	medio, _ := d.resolver(widget(0, 20, 450)["Parent"]).(pdfDict)
	if v := d.valorDeCampo(medio["V"]); v != "Mayor" {
		t.Errorf("el nodo de en medio dice %q", v)
	}
	if c := campoDe(t, d, "ciudad"); c.Valor != "Lugo" {
		t.Errorf("ciudad = %q", c.Valor)
	}
}

// Por columnas (/Tabs /C) se baja por cada una antes de pasar a la de la derecha. Y una casilla
// con dos sitios, uno para el sí y otro para el no, se marca en el que se pulsa.
func TestSitiosPorColumnas(t *testing.T) {
	const ap = `/AP << /N << /%s 9 0 R /Off 9 0 R >> >>`
	doc := abrir(t, pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R 5 0 R 6 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Tabs /C /Annots [4 0 R 5 0 R 7 0 R 8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (derecha) /Rect [200 500 300 520] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (abajo) /Rect [25 100 125 120] >>`,
		`<< /FT /Btn /T (hijos) /Kids [7 0 R 8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [20 400 34 414] /AS /Off ` + fmt.Sprintf(ap, "Yes") + ` >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [40 300 54 314] /AS /Off ` + fmt.Sprintf(ap, "No") + ` >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length 0 >>\nstream\n\nendstream",
	}))
	var orden [4]string
	for _, c := range doc.CamposDelFormulario() {
		for _, s := range c.Sitios {
			orden[s.Orden] = c.Nombre + s.Valor
		}
	}
	if orden != [4]string{"hijosYes", "hijosNo", "abajo", "derecha"} {
		t.Errorf("por columnas: %q", orden)
	}
	out, err := RellenarFormularioPDF(doc, map[string]string{"hijos": "No"})
	if err != nil {
		t.Fatal(err)
	}
	c := campoDe(t, abrir(t, out), "hijos")
	if c.Valor != "No" || c.Sitios[0].Marcado || !c.Sitios[1].Marcado {
		t.Errorf("marcado el no: %+v", c)
	}
}

// En un documento firmado no se rellena lo que no está en la lista del formulario.
func TestCampoSueltoEnUnFirmado(t *testing.T) {
	doc := abrir(t, pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /SigFlags 3 /Fields [4 0 R 5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R 5 0 R 6 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (firma) /Rect [0 0 0 0] /V 7 0 R >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (dentro) /Rect [20 500 120 520] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (suelto) /Rect [20 400 120 420] >>`,
		`<< /Type /Sig /Filter /Adobe.PPKLite /SubFilter /adbe.pkcs7.detached /ByteRange [0 10 20 10] /Contents <00> >>`,
	}))
	nombres := func() (out string) {
		for _, c := range doc.CamposDelFormulario() {
			out += c.Nombre + " "
		}
		return out
	}
	if n := nombres(); n != "firma dentro " {
		t.Errorf("firmado: %s", n)
	}
	doc.PermitirInvalidarFirmas()
	if n := nombres(); n != "firma dentro suelto " {
		t.Errorf("sin conservar la firma: %s", n)
	}
}

// Un campo que cuelga de sí mismo es uno.
func TestCampoQueCuelgaDeSiMismo(t *testing.T) {
	doc := abrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [5 0 R] >>`,
		`<< /T (a) /Kids [4 0 R 5 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /FT /Tx /T (b) /Rect [20 500 120 520] >>`,
	}))
	if c := doc.CamposDelFormulario(); len(c) != 1 || c[0].Nombre != "a.b" {
		t.Fatalf("campos = %+v", c)
	}
}

func TestCalcularFormulario(t *testing.T) {
	js := func(k, codigo string) string { return `/` + k + ` << /S /JavaScript /JS (` + codigo + `) >>` }
	formato := js("F", `AFNumber_Format\(2, 2, 0, 0, " EUR", false\);`)
	doc := abrir(t, pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R 5 0 R 6 0 R 7 0 R 8 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R 5 0 R 6 0 R 7 0 R 8 0 R] >>`,
		`<< /Subtype /Widget /FT /Tx /T (a) /V (1) /Rect [20 500 120 520] /AA << ` + formato + ` ` + js("K", `AFNumber_Keystroke\(2, 2, 0, 0, "", false\);`) + ` >> >>`,
		`<< /Subtype /Widget /FT /Ch /Ff 131072 /T (talla) /Opt [[(10) (Grande)] [(5) (Normal)]] /V (5) /Rect [20 400 120 420] >>`,
		`<< /Subtype /Widget /FT /Btn /T (envio) /Rect [20 300 34 314] /AP << /N << /3 9 0 R >> >> >>`,
		`<< /Subtype /Widget /FT /Tx /T (total) /V (6) /Rect [20 200 120 220] /AA << ` + js("C", `AFSimple_Calculate\("SUM", new Array \("a", "talla", "envio"\)\);`) + ` ` + formato + ` >> >>`,
		`<< /Subtype /Widget /FT /Tx /T (libre) /Rect [20 100 120 120] >>`,
	}))
	antes := string(doc.buf)
	for _, c := range []struct {
		valores         map[string]string
		total, verTotal string
		visibles        int
	}{
		{map[string]string{}, "6", "6,00 EUR", 1},
		{map[string]string{"a": "1000,5"}, "1005.5", "1.005,50 EUR", 2},
		// Suma lo que vale la opción, no cómo se llama; una casilla, su estado.
		{map[string]string{"talla": "Grande"}, "11", "11,00 EUR", 1},
		{map[string]string{"envio": "si"}, "9", "9,00 EUR", 1},
		{map[string]string{"envio": "3", "talla": "Grande", "a": "2"}, "15", "15,00 EUR", 2},
		{map[string]string{"envio": ""}, "6", "6,00 EUR", 1},
		{map[string]string{"libre": "x"}, "6", "6,00 EUR", 1},
	} {
		r, err := doc.CalcularFormulario(c.valores)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Valores) != 1 || r.Valores["total"] != c.total || r.Visibles["total"] != c.verTotal || len(r.Visibles) != c.visibles {
			t.Errorf("con %v: %+v, quiero %s y %s", c.valores, r, c.total, c.verTotal)
		}
		// Y es lo mismo que quedará al guardar.
		if len(c.valores) == 0 {
			continue
		}
		out, err := RellenarFormularioPDF(doc, c.valores)
		if err != nil {
			t.Fatal(err)
		}
		if v := campoDe(t, abrir(t, out), "total").Valor; v != c.total {
			t.Errorf("con %v se guarda %q, quiero %q", c.valores, v, c.total)
		}
	}
	if _, err := doc.CalcularFormulario(map[string]string{"a": "nada"}); !errors.Is(err, ErrValorDeCampo) {
		t.Errorf("letras en un importe: %v", err)
	}
	if string(doc.buf) != antes {
		t.Error("calcular ha tocado el documento")
	}
	r, err := ApplyFormOperation(doc, FormOperationInput{Fields: map[string]string{"op": "calcular", "valores": `{"a":"2"}`}})
	if err != nil || string(r.Data) != `{"valores":{"total":"7"},"visibles":{"a":"2,00 EUR","total":"7,00 EUR"}}` {
		t.Errorf("la operación: %s, %v", r.Data, err)
	}
}

// Las casillas que se rellenan en la página llevan la letra y el estilo del campo (/DA y /DR),
// tanto los alias estándar de Acrobat como las fuentes propias del widget o del formulario.
func TestSitioDeCampoTraeLetraDelDA(t *testing.T) {
	t.Parallel()
	doc := abrir(t, pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Mono 10 Tf 0 g) /DR << /Font << /Mono 8 0 R >> >> /Fields [4 0 R 5 0 R 6 0 R 7 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R 5 0 R 6 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (codigo) /Rect [20 500 120 520] /DA (/Cour 11 Tf 0 g) >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (titulo) /Rect [20 460 120 480] /DA (/TiBo 10 Tf 0 g) >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (propia) /Rect [20 420 120 440] /DA (/F1 9 Tf 0 g) /DR << /Font << /F1 9 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (heredada) /Rect [20 380 120 400] >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Courier-Oblique >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Times-BoldItalic >>`,
	}))
	for _, c := range []struct {
		nombre                             string
		fuente                             string
		negrita, cursiva, remate, anchoFij bool
	}{
		{"codigo", "Courier", false, false, false, true},
		{"titulo", "Times-Bold", true, false, true, false},
		{"propia", "Times-BoldItalic", true, true, true, false},
		{"heredada", "Courier-Oblique", false, true, false, true},
	} {
		s := campoDe(t, doc, c.nombre).Sitios[0]
		if s.Fuente != c.fuente || s.Negrita != c.negrita || s.Cursiva != c.cursiva || s.Remate != c.remate || s.AnchoFijo != c.anchoFij {
			t.Errorf("%s: %+v; quería fuente=%q B=%v I=%v R=%v M=%v",
				c.nombre, s, c.fuente, c.negrita, c.cursiva, c.remate, c.anchoFij)
		}
	}
}
