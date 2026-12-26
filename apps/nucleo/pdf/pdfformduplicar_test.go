// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func duplicarCampos(t *testing.T, doc *PDFDoc, pedidos ...CampoDuplicado) *PDFDoc {
	t.Helper()
	out, err := DuplicarCamposPDF(doc, pedidos)
	if err != nil {
		t.Fatalf("DuplicarCamposPDF: %v", err)
	}
	return abrir(t, out)
}

func nombresDeCampos(d *PDFDoc) string {
	campos := d.CamposDelFormulario()
	out := make([]string, 0, len(campos))
	for _, c := range campos {
		out = append(out, c.Nombre)
	}
	return strings.Join(out, " ")
}

// Sale otro campo igual, con otro nombre, un poco más allá y que se rellena por su cuenta.
func TestDuplicarUnCampo(t *testing.T) {
	doc := formularioVariadoAbierto(t)
	antes := campoDe(t, doc, "nif")
	con := duplicarCampos(t, doc, CampoDuplicado{Nombre: "nif"}, CampoDuplicado{Nombre: "nif"}, CampoDuplicado{Nombre: "nif_2"})
	if quedan := nombresDeCampos(con); quedan != nombresDeCampos(doc)+" nif_2 nif_3 nif_4" {
		t.Errorf("quedan %s", quedan)
	}
	// También la copia que se acaba de hacer.
	if quedan := nombresDeCampos(duplicarCampos(t, doc, CampoDuplicado{Nombre: "nif"}, CampoDuplicado{Nombre: "nif_2"})); quedan != nombresDeCampos(doc)+" nif_2 nif_3" {
		t.Errorf("quedan %s", quedan)
	}
	otro := campoDe(t, con, "nif_2")
	r := antes.Sitios[0].Rect
	if len(otro.Sitios) != 1 || otro.Sitios[0].Rect != [4]float64{r[0] + 10, r[1] - 10, r[2] + 10, r[3] - 10} {
		t.Errorf("queda en %+v", otro.Sitios)
	}
	if otro.Valor != antes.Valor || otro.MaxLongitud != antes.MaxLongitud || otro.Tipo != antes.Tipo {
		t.Errorf("no es igual: %+v", otro)
	}
	out, err := RellenarFormularioPDF(con, map[string]string{"nif_2": "7"})
	if err != nil {
		t.Fatal(err)
	}
	if d := abrir(t, out); campoDe(t, d, "nif").Valor != antes.Valor || campoDe(t, d, "nif_2").Valor != "7" {
		t.Error("al rellenar la copia cambia el otro")
	}
}

func formularioVariadoAbierto(t *testing.T) *PDFDoc {
	t.Helper()
	return reabrir(t, formularioVariado(t, "", ""))
}

// Un grupo de opciones entero da otro grupo; una suelta, otra opción del mismo.
func TestDuplicarOpciones(t *testing.T) {
	doc := formularioDeSitios(t)
	i := slices.IndexFunc(doc.CamposDelFormulario(), func(c CampoFormulario) bool { return c.Tipo == CampoOpcion })
	grupo := doc.CamposDelFormulario()[i]
	valores := func(c CampoFormulario) string {
		out := make([]string, 0, len(c.Sitios))
		for _, s := range c.Sitios {
			out = append(out, s.Valor+"/"+s.Opcion)
		}
		return strings.Join(out, " ")
	}
	entero := duplicarCampos(t, doc, CampoDuplicado{Nombre: grupo.Nombre})
	if a, b := valores(campoDe(t, entero, grupo.Nombre+"_2")), valores(campoDe(t, entero, grupo.Nombre)); a != b || b != valores(grupo) {
		t.Errorf("el grupo es %q y era %q", a, b)
	}
	una := campoDe(t, duplicarCampos(t, doc, CampoDuplicado{Nombre: grupo.Nombre, Sitios: []int{0}}), grupo.Nombre)
	if len(una.Sitios) != len(grupo.Sitios)+1 || una.Valor != grupo.Valor {
		t.Fatalf("quedan %q", valores(una))
	}
	nueva := una.Sitios[slices.IndexFunc(una.Sitios, func(s SitioDeCampo) bool { return strings.HasSuffix(s.Valor, "_2") })]
	if nueva.Marcado || nueva.Valor != grupo.Sitios[0].Valor+"_2" {
		t.Errorf("la nueva es %+v", nueva)
	}
	// Con otra que ya se llama igual, el nombre es el siguiente al de las dos.
	if q := valores(campoDe(t, duplicarCampos(t, doc, CampoDuplicado{Nombre: "sexo", Sitios: []int{1}}), "sexo")); q != "M/ 1/F 2/F F_2/" {
		t.Errorf("quedan %q", q)
	}
	// También de un grupo escrito como campos sueltos. De una y de su copia a la vez salen dos
	// con nombres distintos.
	con := duplicarCampos(t, doc, CampoDuplicado{Nombre: "pago", Sitios: []int{0}})
	if q := valores(campoDe(t, con, "pago")); q != "Tarjeta/ Tarjeta_2/ Efectivo/" {
		t.Errorf("quedan %q", q)
	}
	con = duplicarCampos(t, con, CampoDuplicado{Nombre: "pago", Sitios: []int{0, 1}})
	out, err := RellenarFormularioPDF(con, map[string]string{"pago": "Tarjeta_4"})
	if err != nil {
		t.Fatal(err)
	}
	con = abrir(t, out)
	if q := campoDe(t, con, "pago"); valores(q) != "Tarjeta/ Tarjeta_2/ Tarjeta_3/ Tarjeta_4/ Efectivo/" || q.Valor != "Tarjeta_4" {
		t.Errorf("quedan %q, con %q", valores(q), q.Valor)
	}
}

// Con /Opt, los nombres van en una lista y los estados son su puesto en ella.
func TestDuplicarOpcionesConLista(t *testing.T) {
	radio := func(i, y int) string {
		return fmt.Sprintf(`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [20 %d 34 %d] /MK << /CA (l) >> /AS /%s /AP << /N << /%d 8 0 R /Off 8 0 R >> >> >>`,
			y, y+14, map[bool]string{true: "0", false: "Off"}[i == 0], i)
	}
	doc := reabrir(t, pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [6 0 R 7 0 R] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] >>`,
		`<< /FT /Btn /Ff 49152 /T (talla) /V /0 /Opt [(Peque\361a) (Grande)] /Kids [6 0 R 7 0 R] >>`,
		radio(0, 500), radio(1, 480),
		"<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length 0 >>\nstream\n\nendstream",
	}))
	ver := func(d *PDFDoc, nombre, quiero string) {
		t.Helper()
		sitios := campoDe(t, d, nombre).Sitios
		out := make([]string, 0, len(sitios))
		for _, s := range sitios {
			marca := ""
			if s.Marcado {
				marca = "*"
			}
			out = append(out, fmt.Sprintf("%d:%s%s%s", s.Pagina, s.Valor, s.Opcion, marca))
		}
		if got := strings.Join(out, " "); got != quiero {
			t.Errorf("%s es %s, quiero %s", nombre, got, quiero)
		}
	}
	ver(doc, "talla", "0:Pequeña* 0:Grande")
	ver(duplicarCampos(t, doc, CampoDuplicado{Nombre: "talla"}), "talla_2", "0:Pequeña* 0:Grande")
	una := duplicarCampos(t, doc, CampoDuplicado{Nombre: "talla", Sitios: []int{1}})
	ver(una, "talla", "0:Pequeña* 0:Grande 0:Grande_2")
	ver(duplicarCampos(t, una, CampoDuplicado{Nombre: "talla", Sitios: []int{1}}), "talla", "0:Pequeña* 0:Grande 0:Grande_2 0:Grande_3")
	// La de una marcada sale sin marcar, y su estado es su puesto.
	otra := duplicarCampos(t, doc, CampoDuplicado{Nombre: "talla", Sitios: []int{0}})
	ver(otra, "talla", "0:Pequeña* 0:Grande 0:Pequeña_2")
	w := otra.resolver(pdfRef{Num: campoDe(t, otra, "talla").Sitios[2].widget}).(pdfDict)
	if w["AS"] != pdfName("Off") || otra.estadoActivado(w) != "2" {
		t.Errorf("la nueva es %v", w)
	}
	out, err := RellenarFormularioPDF(una, map[string]string{"talla": "Grande_2"})
	if err != nil {
		t.Fatal(err)
	}
	ver(abrir(t, out), "talla", "0:Pequeña 0:Grande 0:Grande_2*")
	// Repetido en otra hoja, los dos que valen lo mismo van juntos.
	dos := duplicarCampos(t, doc, CampoDuplicado{Nombre: "talla", Paginas: []int{1}})
	if out, err = RellenarFormularioPDF(dos, map[string]string{"talla": "Grande"}); err != nil {
		t.Fatal(err)
	}
	marcados := ""
	for _, s := range campoDe(t, abrir(t, out), "talla").Sitios {
		marcados += fmt.Sprint(s.Pagina, s.Marcado, " ")
	}
	if marcados != "0 false 0 true 1 false 1 true " {
		t.Errorf("en las dos hojas queda %s", marcados)
	}
}

// El mismo campo en otra hoja: lo que se escribe en uno se ve en los dos.
func TestRepetirUnCampoEnOtraPagina(t *testing.T) {
	doc := reabrir(t, pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [6 0 R 7 0 R] /CO [6 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [6 0 R 7 0 R] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 400] /Rotate 90 >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (total) /TU (Total) /Ff 1 /MaxLen 9 /Rect [20 500 120 520] /StructParent 3 /NM (a) ` +
			`/AA << /C << /S /JavaScript /JS (AFSimple_Calculate\("SUM", new Array \("uno"\)\);) >> /E << /S /Named /N /Print >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (uno) /Rect [20 400 120 420] >>`,
	}))
	con := duplicarCampos(t, doc, CampoDuplicado{Nombre: "total", Paginas: []int{0, 1, 2}})
	c := campoDe(t, con, "total")
	if len(c.Sitios) != 3 || !c.Calculado || !c.SoloLectura || c.MaxLongitud != 9 || c.Etiqueta != "Total" || c.Cuenta == nil {
		t.Fatalf("queda %+v", c)
	}
	if c.Sitios[1].Pagina != 1 || c.Sitios[1].Rect != c.Sitios[0].Rect || c.Sitios[2].Pagina != 2 || c.Sitios[2].Giro != 90 {
		t.Errorf("está en %+v", c.Sitios)
	}
	// En la hoja girada se ve en el mismo sitio: arriba a la izquierda.
	de, en := con.paginas[0], con.paginas[2]
	if a, b := rectEn(aSuVista(de), c.Sitios[0].Rect), rectEn(aSuVista(en), c.Sitios[2].Rect); a[0] != b[0] || b[3]-b[1] != 20 {
		t.Errorf("se ve en %v y en %v", a, b)
	}
	campo := objetoDeCampo(t, con, "total")
	widget := con.resolver(arrayResuelto(con, campo["Kids"])[0]).(pdfDict)
	otro := con.resolver(arrayResuelto(con, campo["Kids"])[1]).(pdfDict)
	aa, _ := campo["AA"].(pdfDict)
	delSitio, _ := widget["AA"].(pdfDict)
	if campo["Rect"] != nil || widget["T"] != nil || widget["StructParent"] == nil || otro["StructParent"] != nil || otro["NM"] != nil ||
		aa["C"] == nil || aa["E"] != nil || delSitio["E"] == nil || delSitio["C"] != nil {
		t.Errorf("el campo es %v; su widget, %v, y el otro, %v", campo, widget, otro)
	}
	if n := numDeRef(otro["P"]); n != con.paginas[1].num {
		t.Errorf("el de la segunda página dice que es de la %d", n)
	}
	if n := numDeRef(arrayResuelto(con, con.paginas[0].dict["Annots"])[0]); n != 6 {
		t.Errorf("la página nombra ahora el %d", n)
	}
	out, err := RellenarFormularioPDF(con, map[string]string{"uno": "8"})
	if err != nil {
		t.Fatal(err)
	}
	d := abrir(t, out)
	for i := range 3 {
		if texto, _ := d.TextoPlano(i); !strings.Contains(texto, "8") {
			t.Errorf("en la página %d no se ve el total: %q", i+1, texto)
		}
	}
	// Uno con su aspecto ya puesto lo comparte, y en la hoja girada lleva el suyo.
	if out, err = RellenarFormularioPDF(doc, map[string]string{"uno": "8"}); err != nil {
		t.Fatal(err)
	}
	otra := duplicarCampos(t, abrir(t, out), CampoDuplicado{Nombre: "total", Paginas: []int{1, 2}})
	aspectos := make([]string, 0, 3)
	for _, k := range arrayResuelto(otra, objetoDeCampo(t, otra, "total")["Kids"]) {
		ap, _ := otra.resolver(otra.resolver(k).(pdfDict)["AP"]).(pdfDict)
		n, _ := otra.resolver(ap["N"]).(*pdfStream)
		aspectos = append(aspectos, fmt.Sprint(n.Dict["BBox"], n.Dict["Matrix"]))
	}
	if len(aspectos) != 3 || aspectos[0] != aspectos[1] || aspectos[0] == aspectos[2] {
		t.Errorf("los aspectos son %q", aspectos)
	}
	// Otra vez no lo pone dos veces en el mismo sitio.
	if d = duplicarCampos(t, d, CampoDuplicado{Nombre: "total", Sitios: []int{0}, Paginas: []int{1}}, CampoDuplicado{Nombre: "uno"}); len(campoDe(t, d, "total").Sitios) != 3 {
		t.Error("lo repite donde ya estaba")
	}
	// De uno que está en varias páginas, la copia es de los que se digan.
	if otro := campoDe(t, duplicarCampos(t, d, CampoDuplicado{Nombre: "total", Sitios: []int{1}}), "total_2"); len(otro.Sitios) != 1 || otro.Sitios[0].Pagina != 1 {
		t.Errorf("la copia está en %+v", otro.Sitios)
	}
	if out, err = DuplicarCamposPDF(d, []CampoDuplicado{{Nombre: "total", Paginas: []int{1}}}); err != nil || !bytes.Equal(out, d.buf) {
		t.Errorf("sin nada que hacer, %d octetos de más y %v", len(out)-len(d.buf), err)
	}
}

// Un campo de un grupo, y uno calculado, que sigue teniendo su turno.
func TestDuplicarEnUnGrupoYUnCalculado(t *testing.T) {
	doc := reabrir(t, pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [4 0 R 6 0 R] /CO [6 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 8 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /CropBox [0 0 130 600] /Annots [5 0 R 6 0 R 7 0 R] >>`,
		`<< /T (casa) /FT /Tx /Ff 2 /Kids [5 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /T (calle) /Parent 4 0 R /Rect [20 4 125 20] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (total) /V (3) /Rect [20 300 120 320] /AA << /C << /S /JavaScript /JS (AFSimple_Calculate\("SUM", new Array \("casa.metros"\)\);) >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /T (metros) /Parent 4 0 R /V (3) /Rect [20 -5 140 15] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] >>`,
	}))
	con := duplicarCampos(t, doc, CampoDuplicado{Nombre: "casa.calle"}, CampoDuplicado{Nombre: "total"}, CampoDuplicado{Nombre: "casa.metros"})
	calle := campoDe(t, con, "casa.calle_2")
	if !calle.Obligatorio || calle.Sitios[0].Rect != [4]float64{25, 0, 130, 16} {
		t.Errorf("queda %+v", calle)
	}
	if r := campoDe(t, con, "casa.metros_2").Sitios[0].Rect; r != campoDe(t, con, "casa.metros").Sitios[0].Rect {
		t.Errorf("la de uno que ya se sale de la hoja está en %v", r)
	}
	co := arrayResuelto(con, con.formulario()["CO"])
	if len(co) != 2 || numDeRef(co[0]) != 6 || !campoDe(t, con, "total_2").Calculado {
		t.Errorf("se calcula %v", co)
	}
	// Al repetirlos son dos objetos, y el grupo y el orden de cálculo nombran al del campo.
	con = duplicarCampos(t, doc, CampoDuplicado{Nombre: "casa.calle", Paginas: []int{1}}, CampoDuplicado{Nombre: "total", Paginas: []int{1}})
	if n := nombresDeCampos(con); n != "casa.calle casa.metros total" || len(campoDe(t, con, "casa.calle").Sitios) != 2 {
		t.Errorf("quedan %s", n)
	}
	co = arrayResuelto(con, con.formulario()["CO"])
	if w, _ := con.resolver(co[0]).(pdfDict); len(co) != 1 || w["T"] == nil {
		t.Errorf("se calcula %v, que es %v", co, w)
	}
}

// La copia de un campo firmado sale vacía: la firma es de aquel. Con el campo y el widget
// juntos y aparte.
func TestDuplicarUnaFirma(t *testing.T) {
	for _, nombre := range []string{"Girado", "Testigo"} {
		firmado, err := firmarEnCampo(t, formularioParaFirmar(t), nombre, nil)
		if err != nil {
			t.Fatal(err)
		}
		pide := CampoDuplicado{Nombre: nombre}
		if _, err := DuplicarCamposPDF(reabrir(t, firmado), []CampoDuplicado{pide}); !errors.Is(err, ErrInvalidaFirmas) {
			t.Errorf("%s, sin preguntar: %v", nombre, err)
		}
		doc := reabrir(t, firmado)
		doc.PermitirInvalidarFirmas()
		con := duplicarCampos(t, doc, pide)
		copia := objetoDeCampo(t, con, nombre+"_2")
		w := copia
		if kids := arrayResuelto(con, copia["Kids"]); len(kids) == 1 {
			w = con.resolver(kids[0]).(pdfDict)
		}
		if otra := campoDe(t, con, nombre+"_2"); otra.Firma.Firmado || copia["V"] != nil || w["Rect"] == nil || w["AP"] != nil {
			t.Errorf("la copia de %s sale firmada: %v", nombre, w)
		}
		if objetoDeCampo(t, con, nombre)["V"] == nil {
			t.Errorf("%s ya no está firmado", nombre)
		}
		pide.Paginas = []int{0}
		if _, err := DuplicarCamposPDF(doc, []CampoDuplicado{pide}); err == nil {
			t.Error("una firma no puede estar en dos sitios")
		}
	}
}

func TestDuplicarLoQueNoSePuede(t *testing.T) {
	doc := formularioVariadoAbierto(t)
	for _, x := range [][]CampoDuplicado{
		nil,
		{{Nombre: "no existe"}},
		{{Nombre: ""}},
		{{Nombre: "nif", Sitios: []int{1}}},
		{{Nombre: "nif", Sitios: []int{}}},
		{{Nombre: "nif", Sitios: []int{-1}}},
		{{Nombre: "nif", Paginas: []int{1}}},
		{{Nombre: "nif", Paginas: make([]int, maxCamposDuplicados+1)}},
	} {
		if _, err := DuplicarCamposPDF(doc, x); err == nil {
			t.Errorf("%+v tenía que fallar", x[:min(len(x), 1)])
		}
	}
}

// Por donde llegan las peticiones: cada operación hace lo suyo, y las que cambian los campos
// no rompen una firma sin preguntar.
func TestLasOperacionesDeCamposPreguntanAntesDeRomperUnaFirma(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	doc := formularioVariadoAbierto(t)
	firmado, err := FirmarIncrementalPDF(doc, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ op, campos, queda string }{
		{"crear", `[{"tipo":"texto","nombre":"nuevo","pagina":0,"rect":[20,20,240,45]}]`, "nuevo"},
		{"cambiar", `[{"nombre":"nif","nuevo_nombre":"dni"}]`, "dni"},
		{"ordenar", `[{"pagina":0,"modo":"filas"}]`, "nif"},
		{"duplicar", `[{"nombre":"nif"}]`, "nif_2"},
		{"aplanar", "", ""},
	} {
		entrada := FormOperationInput{Fields: map[string]string{"op": x.op, "campos": x.campos}}
		if _, err := ApplyFormOperation(reabrir(t, firmado), entrada); !errors.Is(err, ErrInvalidaFirmas) {
			t.Errorf("%s un documento firmado: %v", x.op, err)
		}
		r, err := ApplyFormOperation(formularioVariadoAbierto(t), entrada)
		if err != nil {
			t.Errorf("%s: %v", x.op, err)
			continue
		}
		if quedan := nombresDeCampos(abrir(t, r.Data)); !strings.Contains(quedan, x.queda) || x.op == "aplanar" && quedan != "" {
			t.Errorf("tras %s quedan %s", x.op, quedan)
		}
	}
}
