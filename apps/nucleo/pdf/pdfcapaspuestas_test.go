// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func conCapa(t *testing.T, d *PDFDoc, op string, campos map[string]string, fichero ...byte) *PDFDoc {
	t.Helper()
	out, err := ApplyLayerOperation(op, d, campos, fichero)
	if err != nil {
		t.Fatalf("%s %v: %v", op, campos, err)
	}
	return reabrir(t, out)
}

// sinCapas quita las que `quiere` acepte.
func sinCapas(t *testing.T, d *PDFDoc, quiere func(CapaPuesta) bool) *PDFDoc {
	t.Helper()
	var ids []string
	for _, c := range d.CapasPuestas() {
		if quiere(c) {
			ids = append(ids, c.ID)
		}
	}
	return conCapa(t, d, "quitar-capas", map[string]string{"capas": strings.Join(ids, ",")})
}

func textoDeHoja(t *testing.T, d *PDFDoc, i int) string {
	t.Helper()
	s, err := d.TextoPlano(i)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Cada capa trae su letra: con un nombre fijo en los recursos de la página, numerar un
// documento con marca de agua la borraba.
func TestVariasCapasNoSePisan(t *testing.T) {
	t.Parallel()
	d := libroDePrueba(t, "uno", "es")
	blanco := pngDeLaVista(t, d, 0)
	soloMarca := conCapa(t, d, "marca-agua", map[string]string{"texto": "BORRADOR"})
	d = conCapa(t, soloMarca, "bates", map[string]string{"texto": "EXP-"})
	d = conCapa(t, d, "encabezado", map[string]string{"texto": "Zxq wjk"})
	d = conCapa(t, d, "fondo", map[string]string{"texto": "Fondo"})
	for _, quiere := range []string{"BORRADOR", "EXP-000001", "Zxq wjk", "Fondo", "uno pagina 1"} {
		if s := textoDeHoja(t, d, 0); !strings.Contains(s, quiere) {
			t.Errorf("falta %q: %q", quiere, s)
		}
	}
	// Y se ve igual que cuando estaba sola.
	sola := sinCapas(t, d, func(c CapaPuesta) bool { return c.Clase != "marca-agua" })
	if con := pngDeLaVista(t, soloMarca, 0); !bytes.Equal(pngDeLaVista(t, sola, 0), con) || bytes.Equal(con, blanco) {
		t.Error("la marca de agua no se ve como cuando se puso")
	}
}

func TestLasCapasPuestasSeListan(t *testing.T) {
	t.Parallel()
	d := libroDePrueba(t, "uno", "es")
	if c := d.CapasPuestas(); len(c) != 0 {
		t.Fatalf("un documento sin capas: %+v", c)
	}
	d = conCapa(t, d, "marca-agua", map[string]string{"texto": "BORRADOR", "opacidad": "30"})
	d = conCapa(t, d, "bates", map[string]string{"texto": "EXP-", "digitos": "4", "paginas": "1-2,4", "posicion": "superior-derecha"})
	d = conCapa(t, d, "encabezado", map[string]string{"texto": "Acta ñ {pagina}", "tamano": "8"})
	for _, d := range []*PDFDoc{d, reescribirPrueba(t, d)} {
		puestas := d.CapasPuestas()
		for i := range puestas {
			if len(puestas[i].ID) != 12 {
				t.Errorf("ID: %q", puestas[i].ID)
			}
			puestas[i].ID = ""
		}
		got, _ := json.Marshal(puestas)
		const quiere = `[{"id":"","clase":"marca-agua","texto":"BORRADOR","paginas":"","cuantas":4,"campos":{"opacidad":"30","texto":"BORRADOR"}},` +
			`{"id":"","clase":"bates","texto":"EXP-0001","paginas":"1-2,4","cuantas":3,"campos":{"desde":"1","digitos":"4","posicion":"superior-derecha","texto":"EXP-"}},` +
			`{"id":"","clase":"encabezado","texto":"Acta ñ 1","paginas":"","cuantas":4,"campos":{"tamano":"8","texto":"Acta ñ {pagina}"}}]`
		if string(got) != quiere {
			t.Errorf("listadas:\n%s\nquería:\n%s", got, quiere)
		}
	}
	res, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "capas-puestas"}})
	if err != nil || res.ContentType != "application/json" || !strings.HasPrefix(string(res.Data), `{"capas":[{"id":"`) {
		t.Errorf("la operación: %s %v", res.Data, err)
	}
}

func reescribirPrueba(t *testing.T, d *PDFDoc) *PDFDoc {
	t.Helper()
	out, err := d.reescrito()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Quitar una capa deja la página como estaba antes de ponerla: los mismos flujos, sin los q
// y Q con que se envolvieron, y sin sus recursos.
func TestQuitarUnaCapaDejaLaPaginaComoEstaba(t *testing.T) {
	t.Parallel()
	original := reescribirPrueba(t, libroDePrueba(t, "uno", "es"))
	for _, op := range []string{"marca-agua", "fondo", "bates", "encabezado", "pie", "numerar", "marca-agua con un fichero", "fondo con un fichero"} {
		op, _, conFichero := strings.Cut(op, " ")
		var fichero []byte
		if conFichero {
			fichero = pngDeDos(t, 8, 8)
		}
		d := conCapa(t, original, op, map[string]string{"texto": "Zxq", "paginas": "2-3"}, fichero...)
		d = sinCapas(t, d, func(CapaPuesta) bool { return true })
		for i := range d.NumPaginas() {
			antes, _ := original.Pagina(i)
			ahora, _ := d.Pagina(i)
			a, _ := original.contenidoDePagina(antes)
			b, _ := d.contenidoDePagina(ahora)
			if !bytes.Equal(a, b) {
				t.Errorf("%s, página %d: %q; era %q", op, i+1, b, a)
			}
			if _, lista := d.resolver(ahora.dict["Contents"]).(pdfArray); lista {
				t.Errorf("%s, página %d: el contenido, que era un flujo, queda en una lista", op, i+1)
			}
			ra, _ := original.resolver(antes.dict["Resources"]).(pdfDict)
			rb, _ := d.resolver(ahora.dict["Resources"]).(pdfDict)
			if x, _ := d.resolver(rb["XObject"]).(pdfDict); len(x) != 0 || len(d.resolver(rb["Font"]).(pdfDict)) != len(original.resolver(ra["Font"]).(pdfDict)) {
				t.Errorf("%s, página %d: quedan sus recursos: %v", op, i+1, rb)
			}
		}
		if bytes.Contains(d.buf, []byte("SytueCapa")) {
			t.Errorf("%s: queda algo de la capa en el fichero", op)
		}
	}
}

// Cambiar una marca diez veces no deja diez q anidados ni diez formularios.
func TestCambiarUnaCapaNoDejaRastroDeLaAnterior(t *testing.T) {
	t.Parallel()
	d := conCapa(t, libroDePrueba(t, "uno", "es"), "marca-agua", map[string]string{"texto": "V0"})
	d = conCapa(t, d, "pie", map[string]string{"texto": "Pie"})
	tamano := 0
	for n := range 10 {
		campos := map[string]string{"texto": fmt.Sprintf("V%d", n), "sustituye": d.CapasPuestas()[0].ID}
		if d.CapasPuestas()[0].Clase != "marca-agua" {
			campos["sustituye"] = d.CapasPuestas()[1].ID
		}
		d = conCapa(t, d, "marca-agua", campos)
		if n == 1 {
			tamano = len(d.buf)
		}
	}
	p, _ := d.Pagina(0)
	c, _ := d.contenidoDePagina(p)
	if n := bytes.Count(c, []byte("q\n")); n > 4 || len(d.buf) > tamano+200 {
		t.Errorf("%d q y %d bytes, eran %d:\n%s", n, len(d.buf), tamano, c)
	}
	if s := textoDeHoja(t, d, 0); !strings.Contains(s, "V9") || strings.Contains(s, "V8") || !strings.Contains(s, "Pie") {
		t.Errorf("texto: %q", s)
	}
	if n := len(d.CapasPuestas()); n != 2 {
		t.Errorf("quedan %d capas", n)
	}
}

// Un número Bates es el de su hoja: cambiar el prefijo tras mover y quitar páginas no lo
// cuenta de nuevo. Pedir otro principio, u otras páginas, sí.
func TestCambiarBatesConservaElNumeroDeCadaHoja(t *testing.T) {
	t.Parallel()
	d := conCapa(t, libroDePrueba(t, "uno", "es"), "bates", map[string]string{"texto": "A-", "digitos": "3"})
	out, err := ExtraerPaginasPDF(d, []int{3, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	puesta := d.CapasPuestas()[0]
	if puesta.Campos["desde"] != "4" || puesta.Texto != "A-004" {
		t.Fatalf("puesta: %+v", puesta)
	}
	for _, c := range []struct {
		desde, paginas string
		quiere         []string
	}{
		{"4", "", []string{"B-004", "B-002", "B-003"}},
		{"4", "1-3", []string{"B-004", "B-002", "B-003"}},
		{"7", "", []string{"B-007", "B-008", "B-009"}},
		{"4", "2-3", []string{"", "B-004", "B-005"}},
	} {
		n := conCapa(t, d, "bates", map[string]string{"texto": "B-", "digitos": "3", "desde": c.desde, "paginas": c.paginas, "sustituye": puesta.ID})
		for i, quiere := range c.quiere {
			if s := textoDeHoja(t, n, i); !strings.HasSuffix(s, quiere) || strings.Contains(s, "A-") || quiere == "" && strings.Contains(s, "B-") {
				t.Errorf("desde %s en %q, página %d: %q; quería %q", c.desde, c.paginas, i+1, s, quiere)
			}
		}
	}
}

// pdfConCapaAjena es una página como las deja Acrobat: tres XObjects de un encabezado y un
// pie, cada uno con su copia de los ajustes, y una marca de agua cuyo q se cierra dentro de
// la marca siguiente, como en issue12810 y dod_character de pdf.js.
func pdfConCapaAjena(t *testing.T) *PDFDoc {
	t.Helper()
	const contenido = "BT /F1 12 Tf 20 100 Td (cuerpo) Tj ET\n" +
		"/Artifact <</Contents (Arriba)/Subtype /Header /Type /Pagination >>BDC \nq\n1 0 0 1 20 180 cm\n/GS0 gs\n/Fm0 Do\nQ\nEMC \n" +
		"/Artifact <</Subtype /Header /Type /Pagination >>BDC \nq\n1 0 0 1 20 20 cm\n/Fm1 Do\nQ\nEMC \n" +
		"q\n/Artifact <</Subtype /Watermark /Type /Pagination >>BDC \nQ\nq\n0 g\n1 0 0 1 60 60 cm\n/Fm2 Do\nQ\n1 0 0 rg\nEMC\n" +
		"20 40 30 10 re f"
	const ajustes = `<HeaderFooterSettings version = "8.0"><Header><Left>Arriba</Left><Center></Center><Right></Right></Header>` +
		`<Footer><Left></Left><Center></Center><Right><Page offset = "0"/></Right></Footer></HeaderFooterSettings>`
	flujo := func(dict, c string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(c), c)
	}
	forma := func(clase string, n int, c string) string {
		grupo := 14
		if clase == "UPDFTrialWatermark" {
			grupo = 15
		}
		return flujo(fmt.Sprintf(`/Type /XObject /Subtype /Form /BBox [0 -10 100 20] /OC << /Type /OCMD /OCGs %d 0 R >> /Resources << /Font << /F1 9 0 R >> >>
			/PieceInfo << /ADBE_CompoundType << /LastModified (D:2020) /Private /%s /DocSettings %d 0 R >> >> /LastModified (D:2020)`, grupo, clase, n), c)
	}
	return reabrir(t, pdfMinimo(t, `<< /Size 16 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [14 0 R 15 0 R] /D << /Order [14 0 R 15 0 R] /ON [14 0 R] >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 9 0 R >>
			/ExtGState << /GS0 << /ca 0.5 >> >> /Properties << /MC0 15 0 R >> /XObject << /Fm0 5 0 R /Fm1 6 0 R /Fm2 7 0 R /Logo 8 0 R >> >> >>`,
		flujo("", contenido),
		forma("Header", 10, "BT /F1 8 Tf (ARRIBA DIBUJADO) Tj ET"),
		forma("Header", 11, "BT /F1 8 Tf (1) Tj ET"),
		forma("Watermark", 12, "BT /F1 20 Tf (COPIA) Tj ET"),
		forma("UPDFTrialWatermark", 13, "BT /F1 20 Tf (PRUEBA) Tj ET"),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
		flujo("", ajustes), flujo("", ajustes), flujo("", "<WatermarkSettings/>"), flujo("", "<WatermarkSettings/>"),
		`<< /Type /OCG /Name (Encabezado) /Usage << /PageElement << /Subtype /HF >> >> >>`,
		`<< /Type /OCG /Name (Planta) >>`,
	}))
}

func TestLasCapasDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	d := pdfConCapaAjena(t)
	puestas := d.CapasPuestas()
	if len(puestas) != 2 || puestas[0].Clase != "encabezado-y-pie" || puestas[0].Texto != "Arriba · 1" ||
		puestas[1].Clase != "marca-agua" || puestas[1].Texto != "COPIA" || puestas[1].Campos != nil {
		t.Fatalf("puestas: %+v", puestas)
	}
	sinEncabezado := sinCapas(t, d, func(c CapaPuesta) bool { return c.Clase != "marca-agua" })
	p, _ := sinEncabezado.Pagina(0)
	c, _ := sinEncabezado.contenidoDePagina(p)
	if s := textoDeHoja(t, sinEncabezado, 0); s != "cuerpo\nCOPIA" || bytes.Contains(c, []byte("Header")) || bytes.Contains(c, []byte("GS0")) {
		t.Errorf("sin encabezado: %q\n%s", s, c)
	}
	if bytes.Contains(sinEncabezado.buf, []byte("ARRIBA DIBUJADO")) {
		t.Error("el encabezado sigue en el fichero")
	}
	if n := len(sinEncabezado.CapasDelDocumento()); n != 2 {
		t.Errorf("quedan %d capas en el panel: la de la marca de agua aún se usa", n)
	}

	// La marca de agua abre su q fuera de la marca de artefacto y cambia el color dentro:
	// solo se puede quitar el dibujo, y el rectángulo de detrás sigue rojo.
	limpio := sinCapas(t, sinEncabezado, func(CapaPuesta) bool { return true })
	p, _ = limpio.Pagina(0)
	c, _ = limpio.contenidoDePagina(p)
	if _, ok := limpio.contenidoSeCierra(c); !ok || !bytes.Contains(c, []byte("1 0 0 rg")) || textoDeHoja(t, limpio, 0) != "cuerpo" {
		t.Errorf("sin nada:\n%s", c)
	}
	if capas := limpio.CapasDelDocumento(); len(capas) != 1 || capas[0].Nombre != "Planta" {
		t.Errorf("el panel de capas: %+v", capas)
	}
}

// La marca que envuelve una capa se va con ella, salvo que dentro cambie algo que sigue
// valiendo detrás.
func TestLaMarcaDeLaCapaSeVaSiNoGuardaNada(t *testing.T) {
	t.Parallel()
	const detras = "10 10 20 20 re f"
	for contenido, quiere := range map[string]string{
		"/OC /MC0 BDC\nq 2 0 0 2 0 0 cm /Fm0 Do Q\nEMC\n" + detras:  detras,
		"/Artifact BMC\n0 0 1 rg\n/Fm0 Do\nEMC\n" + detras:          "/Artifact BMC\n0 0 1 rg\nEMC\n" + detras,
		"/Span <</Lang (es)>> BDC\nq /Fm0 Do Q\nEMC\n" + detras:     "/Span <</Lang (es)>> BDC\nEMC\n" + detras,
		"/OC /MC0 BDC\n/Artifact BMC\n/Fm0 Do\nEMC\nEMC\n" + detras: detras,
	} {
		d := reabrir(t, pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R 7 0 R] /D << >> >> >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /XObject << /Fm0 5 0 R >> /Properties << /MC0 6 0 R >> >> >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
			"<< /Type /XObject /Subtype /Form /BBox [0 0 9 9] /OC << /Type /OCMD /OCGs [6 0 R 7 0 R] >> /PieceInfo << /ADBE_CompoundType << /Private /Watermark >> >> /Length 10 >>\nstream\n0 0 9 9 re\nendstream",
			`<< /Type /OCG /Name (Marcas) /Usage << /PageElement << /Subtype /BG >> >> >>`,
			`<< /Type /OCG /Name (Planta) >>`,
		}))
		d = sinCapas(t, d, func(c CapaPuesta) bool { return c.Clase == "marca-agua" })
		// La página sigue nombrando uno entre sus propiedades, y el otro no se hizo para la marca.
		if n := len(d.CapasDelDocumento()); n != 2 {
			t.Errorf("quedan %d grupos en el panel de capas", n)
		}
		p, _ := d.Pagina(0)
		c, _ := d.contenidoDePagina(p)
		if got := strings.Join(strings.Fields(string(c)), " "); got != strings.Join(strings.Fields(quiere), " ") {
			t.Errorf("de %q queda %q", contenido, got)
		}
	}
}

func TestEncabezadoOPieSegunDondeHayTexto(t *testing.T) {
	t.Parallel()
	const vacia = "<Left></Left><Center></Center><Right></Right>"
	for ajustes, quiere := range map[string]string{
		"<Header><Left>A</Left><Center></Center><Right></Right></Header><Footer>" + vacia + "</Footer>": "encabezado",
		"<Header>" + vacia + "</Header><Footer><Left></Left><Center>A</Center><Right></Right></Footer>": "pie",
		"<Header>" + vacia + "</Header><Footer>" + vacia + "</Footer>":                                  claseEncabezadoYPie,
		"": claseEncabezadoYPie,
	} {
		if got := claseDeAjustes("Header", []byte(ajustes)); got != quiere {
			t.Errorf("%s: %q, quería %q", ajustes, got, quiere)
		}
	}
}

// Un fichero que dice traer una capa nuestra de una clase que no hay: se lista por su letra y
// lo que dice su marca, y sin campos que ofrecer.
func TestUnaClaseDeCapaInventadaNoSeOfrece(t *testing.T) {
	t.Parallel()
	for op, quiere := range map[string]string{"pie": "pie true", "piefalso": "encabezado false"} {
		d := reabrir(t, pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /XObject << /Capa 5 0 R >> >> >>`,
			"<< /Length 59 >>\nstream\n/Artifact <</Subtype /Header>> BDC\nq\n/Capa Do\nQ\nEMC\nendstream",
			`<< /Type /XObject /Subtype /Form /BBox [0 0 9 9] /Resources << /Font << /SytueCapaF 6 0 R >> >>
				/PieceInfo << /SytueCapa << /Private << /Ajustes << /op (` + op + `) >> /Numero 1 >> >> >> /Length 10 >>` + "\nstream\n0 0 9 9 re\nendstream",
			`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
		}))
		puestas := d.CapasPuestas()
		if len(puestas) != 1 || fmt.Sprint(puestas[0].Clase, " ", puestas[0].Campos != nil) != quiere {
			t.Errorf("%s: %+v, quería %s", op, puestas, quiere)
		}
	}
}

func conCapaDeAntes(t *testing.T, contenido string) *PDFDoc {
	t.Helper()
	contenido = "BT /F1 12 Tf 20 100 Td (cuerpo) Tj ET\n" + contenido
	return reabrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R /SytueCapaF 5 0 R >> /ExtGState << /SytueCapaGS << /ca 0.5 >> >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(contenido), contenido),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}))
}

// Los documentos hechos antes llevan la capa escrita en la página, con la letra en sus
// recursos. También se quitan, girada la página o no.
func TestLasCapasDeAntesTambienSeQuitan(t *testing.T) {
	t.Parallel()
	const capa = "/Artifact <</Type /Pagination /Subtype /Footer>> BDC\nq\n/SytueCapaGS gs\n0 g\nBT\n/SytueCapaF 9 Tf\n100 36 Td\n(1 / 1) Tj\nET\nQ\nEMC\n"
	for _, contenido := range []string{capa, "q 0 1 -1 0 200 0 cm\n" + capa + "Q\n"} {
		d := conCapaDeAntes(t, contenido)
		puestas := d.CapasPuestas()
		if len(puestas) != 1 || puestas[0].Clase != "pie" || puestas[0].Texto != "1 / 1" || puestas[0].Campos != nil {
			t.Fatalf("puestas: %+v", puestas)
		}
		// Dos comparten la letra: quitar una no se la lleva.
		dos := conCapaDeAntes(t, contenido+strings.Replace(capa, "Footer", "Header", 1))
		dos = sinCapas(t, dos, func(c CapaPuesta) bool { return c.Clase == "pie" })
		if p := dos.CapasPuestas(); len(p) != 1 || p[0].Clase != "encabezado" || p[0].Texto != "1 / 1" {
			t.Errorf("sin el pie quedan %+v", p)
		}
		d = sinCapas(t, d, func(CapaPuesta) bool { return true })
		p, _ := d.Pagina(0)
		c, _ := d.contenidoDePagina(p)
		if string(bytes.TrimSpace(c)) != "BT /F1 12 Tf 20 100 Td (cuerpo) Tj ET" || bytes.Contains(d.buf, []byte("SytueCapa")) {
			t.Errorf("queda: %q", c)
		}
	}
}

// Los ajustes repiten el texto de la capa: al censurar o limpiar los metadatos no viajan. La
// capa se sigue pudiendo quitar.
func TestLosAjustesDeLaCapaNoViajanAlCensurar(t *testing.T) {
	t.Parallel()
	d := conCapa(t, libroDePrueba(t, "uno", "es"), "encabezado", map[string]string{"texto": "Secreto"})
	censurado, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 150, X2: 200, Y2: 200}})
	if err != nil {
		t.Fatal(err)
	}
	limpio, err := SanearMetadatosPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	for nombre, out := range map[string][]byte{"censurar": censurado, "limpiar": limpio} {
		if !bytes.Contains(d.buf, []byte("Secreto</Center>")) || bytes.Contains(out, []byte("Secreto</Center>")) || bytes.Contains(out, []byte("PieceInfo")) {
			t.Errorf("%s: los ajustes de la capa siguen en el fichero", nombre)
		}
		n := reabrir(t, out)
		if textoDeHoja(t, n, 1) != textoDeHoja(t, d, 1) {
			t.Errorf("%s: la página 2 dice %q", nombre, textoDeHoja(t, n, 1))
		}
		n = sinCapas(t, n, func(c CapaPuesta) bool { return c.Clase == "encabezado" && c.Campos == nil })
		if s := textoDeHoja(t, n, 1); s != "uno pagina 2" {
			t.Errorf("%s y quitar: %q", nombre, s)
		}
	}
}

func TestQuitarCapasPideLoQueHay(t *testing.T) {
	t.Parallel()
	d := conCapa(t, libroDePrueba(t, "uno", "es"), "pie", map[string]string{"texto": "Pie"})
	var malo *InputError
	for _, capas := range []string{"", " , ", "no-existe", d.CapasPuestas()[0].ID + ",otra"} {
		if _, err := ApplyLayerOperation("quitar-capas", d, map[string]string{"capas": capas}, nil); !errors.As(err, &malo) {
			t.Errorf("%q: %v", capas, err)
		}
	}
	if _, err := ApplyLayerOperation("pie", d, map[string]string{"texto": "x", "sustituye": "no"}, nil); !errors.As(err, &malo) {
		t.Errorf("sustituir lo que no está: %v", err)
	}
	if !IsLayerOperation("quitar-capas") || !slices.Contains(LayerFields, "sustituye") || !slices.Contains(LayerFields, "capas") {
		t.Error("la operación no llega por /pdf/pages")
	}
}

// Aplanar dos veces: lo que dejó la primera sigue en su sitio.
func TestAplanarOtraVezNoPisaLoAplanado(t *testing.T) {
	t.Parallel()
	d := libroDePrueba(t, "uno", "es")
	for _, letra := range []string{"Primera", "Segunda"} {
		y := 20.0
		if letra == "Segunda" {
			y = 60
		}
		out, err := AnadirAnotacionesPDF(d, []Anotacion{{Pagina: 0, Tipo: AnotTextoLibre, Rect: [4]float64{10, y, 150, y + 30}, Texto: letra}})
		if err != nil {
			t.Fatal(err)
		}
		if out, err = AplanarAnotacionesPDF(reabrir(t, out)); err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, out)
	}
	if s := textoDeHoja(t, d, 0); strings.Count(s, "Primera") != 1 || strings.Count(s, "Segunda") != 1 {
		t.Errorf("aplanados: %q", s)
	}
}

// Una página que deja un q o una cadena sin cerrar no se lleva lo que se le añade: ni lo
// mueve con su «cm», ni se lo traga. Y su contenido se sigue viendo igual.
func TestLoAnadidoNoDependeDeComoAcabaLaPagina(t *testing.T) {
	t.Parallel()
	hoja := func(contenido string) *PDFDoc {
		return reabrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
			`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
		}))
	}
	const dibujo = "0.9 g 20 100 60 40 re f\n"
	numero := func(d *PDFDoc) (float64, float64) {
		frags, err := d.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range frags {
			if strings.Contains(f.Texto, "Zx000001") {
				return f.X, f.Y
			}
		}
		return -1, -1
	}
	x, y := numero(conCapa(t, hoja(dibujo), "bates", map[string]string{"texto": "Zx"}))
	if x < 0 {
		t.Fatal("la numeración no sale ni en una página normal")
	}
	for nombre, contenido := range map[string]string{
		"q sin cerrar":     "2 0 0 2 0 0 cm q\n" + dibujo,
		"dos q sin cerrar": "q 2 0 0 2 0 0 cm q 1 0 0 1 9 9 cm\n" + dibujo,
		"Q de más":         "Q 2 0 0 2 0 0 cm Q\n" + dibujo,
		"cadena abierta":   dibujo + "BT /F1 12 Tf (sin cerrar",
		"lista abierta":    dibujo + "BT /F1 12 Tf [(sin) 3 (cerrar)",
	} {
		original := hoja(contenido)
		d := conCapa(t, original, "bates", map[string]string{"texto": "Zx"})
		if a, b := numero(d); a != x || b != y {
			t.Errorf("%s: la numeración sale en %g, %g; quería %g, %g", nombre, a, b, x, y)
		}
		puestas := d.CapasPuestas()
		if len(puestas) != 1 || puestas[0].Texto != "Zx000001" {
			t.Fatalf("%s: puestas: %+v", nombre, puestas)
		}
		marca := map[string]string{"texto": "BORRADOR"}
		d = conCapa(t, d, "marca-agua", marca)
		// Quitar la de dentro no deja a la otra con el estado que la página dejó abierto.
		sola := sinCapas(t, d, func(c CapaPuesta) bool { return c.Clase == "bates" })
		if !bytes.Equal(pngDeLaVista(t, sola, 0), pngDeLaVista(t, conCapa(t, original, "marca-agua", marca), 0)) {
			t.Errorf("%s: sin la numeración, la marca de agua no está donde estaría sola", nombre)
		}
		d = sinCapas(t, d, func(CapaPuesta) bool { return true })
		if !bytes.Equal(pngDeLaVista(t, d, 0), pngDeLaVista(t, original, 0)) {
			t.Errorf("%s: la página ya no se ve igual", nombre)
		}
		p, err := d.Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		if queda, err := d.contenidoDePagina(p); err != nil || strings.HasSuffix(nombre, "sin cerrar") && string(bytes.TrimSpace(queda)) != strings.TrimSpace(contenido) {
			t.Errorf("%s: el contenido queda %q (%v)", nombre, queda, err)
		}
	}
}
