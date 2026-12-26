// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func cambiarCampos(t *testing.T, doc *PDFDoc, cambios ...CampoCambiado) *PDFDoc {
	t.Helper()
	out, err := CambiarCamposPDF(doc, cambios)
	if err != nil {
		t.Fatalf("CambiarCamposPDF: %v", err)
	}
	return abrir(t, out)
}

func hayCampo(d *PDFDoc, nombre string) bool {
	_, ok := campoPorNombre(d.CamposDelFormulario(), nombre)
	return ok
}

// apDe es lo que apunta el dibujo de un widget, para saber si es otro.
func apDe(t *testing.T, d *PDFDoc, nombre string, sitio int) pdfObj {
	t.Helper()
	w, _ := d.resolver(pdfRef{Num: campoDe(t, d, nombre).Sitios[sitio].widget}).(pdfDict)
	return w["AP"]
}

// Mover solo cambia el sitio: el dibujo es el que tenía. Estirar lo redibuja a su medida.
func TestMoverYEstirarUnCampo(t *testing.T) {
	doc := rellenarVariado(t, map[string]string{"importe": "12,50"})
	antes := apDe(t, doc, "importe", 0)
	movido := cambiarCampos(t, doc, CampoCambiado{Nombre: "importe", Rect: &[4]float64{40, 300, 240, 320}})
	c := campoDe(t, movido, "importe")
	if c.Sitios[0].Rect != [4]float64{40, 300, 240, 320} || c.Valor != "12,50" {
		t.Errorf("movido = %+v", c)
	}
	if ap := apDe(t, movido, "importe", 0); !reflect.DeepEqual(ap, antes) {
		t.Errorf("mover cambió el dibujo: %v → %v", antes, ap)
	}
	if !bytes.HasPrefix(movido.buf, doc.buf) {
		t.Error("mover un campo tiene que anexarse")
	}

	alto := cambiarCampos(t, movido, CampoCambiado{Nombre: "importe", Rect: &[4]float64{40, 300, 140, 340}})
	dict, dibujo := dibujoDe(t, alto, objetoDeCampo(t, alto, "importe"))
	if bbox := fmt.Sprint(dict["BBox"]); bbox != "[0 0 100 40]" {
		t.Errorf("BBox = %s", bbox)
	}
	if !strings.Contains(dibujo, "Tj") {
		t.Errorf("lo escrito no está en el dibujo: %s", dibujo)
	}
}

func TestMoverUnoDeLosSitios(t *testing.T) {
	uno := 1
	doc := cambiarCampos(t, formularioDeSitios(t), CampoCambiado{Nombre: "nombre", Sitio: &uno, Rect: &[4]float64{50, 50, 250, 90}})
	s := campoDe(t, doc, "nombre").Sitios
	if s[0].Rect != [4]float64{20, 500, 120, 520} || s[1].Rect != [4]float64{50, 50, 250, 90} || s[1].Pagina != 1 {
		t.Errorf("sitios = %+v", s)
	}
}

// Lo que ponía un campo borrado no se queda en el fichero, ni él en la hoja o en los cálculos.
func TestBorrarUnCampo(t *testing.T) {
	doc := cambiarCampos(t, formularioDeSitios(t), CampoCambiado{Nombre: "calle", Borrar: true})
	if hayCampo(doc, "calle") || bytes.Contains(doc.buf, []byte("vieja")) {
		t.Error("el campo borrado sigue en el fichero")
	}
	for i := range 2 {
		for _, a := range arrayResuelto(doc, doc.paginas[i].dict["Annots"]) {
			w, _ := doc.resolver(a).(pdfDict)
			if w == nil || rectDe(w) == [4]float64{20, 450, 120, 470} {
				t.Errorf("página %d: %v sigue en /Annots", i, a)
			}
		}
	}
	quedan := campoDe(t, doc, "nombre")
	if len(quedan.Sitios) != 2 {
		t.Errorf("los demás campos: %+v", quedan)
	}

	totales := cambiarCampos(t, reabrir(t, formularioConTotales(t)), CampoCambiado{Nombre: "linea.1", Borrar: true})
	if co := arrayResuelto(totales, totales.formulario()["CO"]); len(co) != 3 {
		t.Errorf("/CO = %v", co)
	}
	if !hayCampo(totales, "linea.2") {
		t.Error("borrar un campo de un grupo se llevó al otro")
	}
	totales = cambiarCampos(t, totales, CampoCambiado{Nombre: "linea.2", Borrar: true})
	for _, r := range totales.raicesDeCampos() {
		if d, _ := totales.resolver(r).(pdfDict); len(d) == 0 || decodificarTextoPDF(d["T"].(pdfString)) == "linea" {
			t.Errorf("el grupo se queda sin campos y sigue ahí: %v", d)
		}
	}
}

func rectDe(w pdfDict) (r [4]float64) {
	a, _ := w["Rect"].(pdfArray)
	for i := range min(4, len(a)) {
		r[i], _ = numeroPDF(a[i])
	}
	return r
}

func TestBorrarUnaDeLasOpciones(t *testing.T) {
	cero, uno, dos := 0, 1, 2
	// Con /Opt: la lista pierde la suya, y las demás siguen valiendo lo que valían.
	doc := cambiarCampos(t, reabrir(t, formularioVariado(t, "", "")), CampoCambiado{Nombre: "sexo", Sitio: &cero, Borrar: true})
	c := campoDe(t, doc, "sexo")
	if got := strings.Join(c.optCrudo, " "); len(c.Sitios) != 3 || got != "Mujer Hombre Mujer" {
		t.Errorf("sexo: %d sitios y %q", len(c.Sitios), got)
	}
	// Sin /Opt, y borrando la elegida.
	pago := reabrir(t, formularioVariado(t, "", ""))
	out, err := RellenarFormularioPDF(pago, map[string]string{"pago": "Efectivo"})
	if err != nil {
		t.Fatal(err)
	}
	doc = cambiarCampos(t, abrir(t, out), CampoCambiado{Nombre: "pago", Sitio: &uno, Borrar: true})
	if c := campoDe(t, doc, "pago"); len(c.Sitios) != 1 || c.Valor != "" || strings.Join(c.Opciones, " ") != "Tarjeta" {
		t.Errorf("pago = %+v", c)
	}
	// Borrar el último sitio es borrar el campo.
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "pago", Sitio: &cero, Borrar: true})
	if hayCampo(doc, "pago") {
		t.Error("el campo sin sitios sigue ahí")
	}
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "nif", Sitio: &dos, Borrar: true}}); err == nil {
		t.Error("borrar un sitio que no existe tiene que fallar")
	}
}

// El nombre nuevo llega a los cálculos que lo usan: el total que lo suma sigue sumándolo.
func TestRenombrarUnCampo(t *testing.T) {
	nombre := func(s string) *string { return &s }
	doc := reabrir(t, formularioConTotales(t,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (suma) /Rect [20 20 80 40] /AA << /C << /S /JavaScript /JS (AFSimple_Calculate\("SUM", new Array \("uds1", "uds2"\)\);) >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (vaciar) /Rect [90 20 120 40] /A << /S /ResetForm /Fields [(uds1) (uds2) 6 0 R] >> >>`))
	if campoDe(t, doc, "uds1").objeto != 6 {
		t.Fatal("el botón no apunta al campo que se renombra")
	}
	doc = cambiarCampos(t, doc,
		CampoCambiado{Nombre: "uds1", NuevoNombre: nombre("Unidades (1)")},
		CampoCambiado{Nombre: "linea.1", NuevoNombre: nombre("linea.primera")})
	out, err := RellenarFormularioPDF(doc, map[string]string{"Unidades (1)": "3", "precio1": "10", "uds2": "4", "precio2": "6"})
	if err != nil {
		t.Fatal(err)
	}
	lleno := abrir(t, out)
	for campo, quiero := range map[string]string{"linea.primera": "30", "linea.2": "20", "suma": "7"} {
		if v := campoDe(t, lleno, campo).Valor; v != quiero {
			t.Errorf("%s = %q, quiero %q", campo, v, quiero)
		}
	}
	if v := campoDe(t, lleno, "total").Valor; !strings.HasPrefix(v, "50") {
		t.Errorf("total = %q", v)
	}
	b := campoDe(t, lleno, "vaciar")
	w, _ := lleno.resolver(pdfRef{Num: b.objeto}).(pdfDict)
	accion, _ := lleno.resolver(w["A"]).(pdfDict)
	var vacia []string
	for _, o := range arrayResuelto(lleno, accion["Fields"]) {
		s, ok := o.(pdfString)
		if !ok {
			// El que va por su objeto sigue siendo una referencia a él.
			vacia = append(vacia, fmt.Sprint(numDeRef(o) == campoDe(t, lleno, "Unidades (1)").objeto))
			continue
		}
		vacia = append(vacia, decodificarTextoPDF(s))
	}
	if got := strings.Join(vacia, ", "); got != "Unidades (1), uds2, true" {
		t.Errorf("ResetForm = %s", got)
	}
}

// Salir de un grupo es llevarse lo que heredaba de él.
func TestRenombrarFueraDelGrupo(t *testing.T) {
	doc := abrir(t, pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 0 Tf 0 g) /Fields [4 0 R 7 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [5 0 R 6 0 R 7 0 R] >>`,
		`<< /FT /Tx /T (cliente) /MaxLen 12 /Q 1 /Kids [5 0 R 6 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /T (nombre) /Parent 4 0 R /Rect [20 500 120 520] /V (Ana) >>`,
		`<< /Type /Annot /Subtype /Widget /T (calle) /Parent 4 0 R /Rect [20 400 120 420] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (otro) /Rect [20 300 120 320] >>`,
	}))
	fuera := "titular"
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "cliente.nombre", NuevoNombre: &fuera})
	c := campoDe(t, doc, "titular")
	if c.MaxLongitud != 12 || c.Alineacion != 1 || c.Valor != "Ana" || len(c.Sitios) != 1 {
		t.Errorf("titular = %+v", c)
	}
	if !hayCampo(doc, "cliente.calle") || hayCampo(doc, "cliente.nombre") {
		t.Error("el grupo no quedó como debía")
	}
	for _, nuevo := range []string{"otro", "cliente", "otro.x"} {
		_, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "titular", NuevoNombre: &nuevo}})
		if !errors.Is(err, ErrNombreDeCampo) {
			t.Errorf("nombre %q: %v", nuevo, err)
		}
	}
	vacio := " "
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "titular", NuevoNombre: &vacio}}); err == nil {
		t.Error("un campo sin nombre")
	}
	hijo := "titular.legal"
	if doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "titular", NuevoNombre: &hijo}); !hayCampo(doc, hijo) {
		t.Error("alargar su propio nombre sí se puede")
	}
}

func TestPropiedadesDeUnCampo(t *testing.T) {
	si, no := true, false
	uno, seis, doce := 1, 6, 12.0
	rojo, verde, nada, ayuda := "#ff0000", "#00ff00", "", "Lo que se paga"
	doc := rellenarVariado(t, map[string]string{"importe": "12,50", "nif": "12345678Z"})
	doc = cambiarCampos(t, doc, CampoCambiado{
		Nombre: "importe", Etiqueta: &ayuda, Obligatorio: &si, SoloLectura: &si, MaxLongitud: &seis,
		Alineacion: &uno, Tamano: &doce, Color: &rojo, Fondo: &verde, Borde: &rojo,
	})
	c := campoDe(t, doc, "importe")
	s := c.Sitios[0]
	if c.Etiqueta != ayuda || !c.Obligatorio || !c.SoloLectura || c.MaxLongitud != 6 || c.Alineacion != 1 ||
		s.Tamano != 12 || s.Color != rojo || s.Fondo != verde || s.Borde != rojo {
		t.Errorf("importe = %+v", c)
	}
	_, dibujo := dibujoDe(t, doc, objetoDeCampo(t, doc, "importe"))
	for _, trozo := range []string{"0 1 0 rg", "1 0 0 RG", " 12 Tf", "1 0 0 rg"} {
		if !strings.Contains(dibujo, trozo) {
			t.Errorf("el dibujo no tiene %q:\n%s", trozo, dibujo)
		}
	}
	cero := 0
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "importe", Etiqueta: &nada, SoloLectura: &no, MaxLongitud: &cero, Fondo: &nada, Borde: &nada})
	c = campoDe(t, doc, "importe")
	if c.Etiqueta != "" || c.SoloLectura || !c.Obligatorio || c.MaxLongitud != 0 || c.Sitios[0].Fondo != "" || c.Sitios[0].Borde != "" {
		t.Errorf("importe = %+v", c)
	}

	if objetoDeCampo(t, doc, "importe")["MaxLen"] != nil {
		t.Error("sin tope, no puede quedar uno de cero letras")
	}

	// El peine: sin tope no hay casillas que contar, y con varias líneas deja de serlo.
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "importe", Peine: &si}}); err == nil {
		t.Error("un peine sin tope")
	}
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "nif", MaxLongitud: &seis}}); !errors.Is(err, ErrLargoDeCampo) {
		t.Errorf("tope más corto que lo escrito: %v", err)
	}
	diez := 10
	peine := cambiarCampos(t, doc, CampoCambiado{Nombre: "nif", MaxLongitud: &diez, Borde: &rojo})
	if _, dibujo := dibujoDe(t, peine, objetoDeCampo(t, peine, "nif")); strings.Count(dibujo, " l ") != 9 {
		t.Errorf("el peine de diez lleva nueve divisiones:\n%s", dibujo)
	}
	if c := campoDe(t, cambiarCampos(t, doc, CampoCambiado{Nombre: "nif", VariasLineas: &si}), "nif"); c.Peine || !c.VariasLineas {
		t.Errorf("nif = %+v", c)
	}
	antes := apDe(t, doc, "nif", 0)
	if ap := apDe(t, cambiarCampos(t, doc, CampoCambiado{Nombre: "nif", MaxLongitud: &diez}), "nif", 0); reflect.DeepEqual(ap, antes) {
		t.Error("con otro tope las casillas son otras, y no se han dibujado")
	}
	for nombre, x := range map[string]struct {
		cambio CampoCambiado
		ff     int64
	}{
		"varias líneas": {CampoCambiado{VariasLineas: &si}, ffVariasLineas},
		"contraseña":    {CampoCambiado{Contrasena: &si}, ffContrasena},
		"peine":         {CampoCambiado{Peine: &si}, ffPeine},
	} {
		// Desde cada una de las otras dos: ninguna va con otra.
		for _, desde := range []CampoCambiado{{Peine: &si}, {Contrasena: &si}, {VariasLineas: &si}} {
			desde.Nombre, x.cambio.Nombre = "nif", "nif"
			if ff := objetoDeCampo(t, cambiarCampos(t, doc, desde, x.cambio), "nif")["Ff"]; ff != x.ff {
				t.Errorf("%s: /Ff %v, quiero %d", nombre, ff, x.ff)
			}
		}
	}
	if c := campoDe(t, cambiarCampos(t, doc, CampoCambiado{Nombre: "nif", MaxLongitud: &cero}), "nif"); c.Peine {
		t.Error("sin tope no puede seguir siendo un peine")
	}
	for nombre, x := range map[string]CampoCambiado{
		"alineación":        {Nombre: "nif", Alineacion: &diez},
		"tamaño":            {Nombre: "nif", Tamano: ptr(-1.0)},
		"color":             {Nombre: "nif", Color: ptr("rojo")},
		"fondo":             {Nombre: "nif", Fondo: ptr("#12345")},
		"peine en la lista": {Nombre: "idiomas", Peine: &si},
		"tope en la lista":  {Nombre: "idiomas", MaxLongitud: &seis},
		"editable":          {Nombre: "idiomas", Editable: &si},
		"varias opciones":   {Nombre: "pais", Multiple: &si},
		"campo que no hay":  {Nombre: "nadie", Obligatorio: &si},
		"sin sitio":         {Nombre: "nif", Rect: &[4]float64{10, 10, 10, 20}},
	} {
		if _, err := CambiarCamposPDF(doc, []CampoCambiado{x}); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if _, err := CambiarCamposPDF(doc, nil); err == nil {
		t.Error("ningún cambio")
	}
}

func ptr[T any](v T) *T { return &v }

// Lo que se pone en el campo manda: un sitio que decía otra cosa deja de decirla.
func TestLaPropiedadLlegaATodosLosSitios(t *testing.T) {
	doc := cambiarCampos(t, formularioDeSitios(t), CampoCambiado{Nombre: "nombre", Alineacion: ptr(1), Color: ptr("#00ff00")})
	for i, s := range campoDe(t, doc, "nombre").Sitios {
		w, _ := doc.resolver(pdfRef{Num: s.widget}).(pdfDict)
		if q, _ := doc.resolver((&lienzo{d: doc}).atributosDeCampo(w)["Q"]).(int64); q != 1 || s.Color != "#00ff00" {
			t.Errorf("sitio %d: /Q %d, color %s", i, q, s.Color)
		}
	}
	if s := campoDe(t, doc, "nombre").Sitios; s[0].Tamano != 9 || s[1].Tamano != 12 {
		t.Errorf("cambiar el color cambió el tamaño: %+v", s)
	}
}

func TestOpcionesDeUnaLista(t *testing.T) {
	doc := rellenarVariado(t, map[string]string{"pais": "Italia", "idiomas": "Frances\nItaliano"})
	doc = cambiarCampos(t, doc,
		CampoCambiado{Nombre: "pais", Opciones: &[]string{"Portugal", " Italia ", "Grecia", "Portugal", ""}},
		CampoCambiado{Nombre: "idiomas", Opciones: &[]string{"Italiano", "Griego"}})
	c := campoDe(t, doc, "pais")
	if got := strings.Join(c.Opciones, " "); got != "Portugal Italia Grecia" || c.exporta["Portugal"] != "PT" || c.Valor != "Italia" {
		t.Errorf("pais = %q, %v, %q", got, c.exporta, c.Valor)
	}
	if v := campoDe(t, doc, "idiomas").Valor; v != "Italiano" {
		t.Errorf("idiomas = %q", v)
	}
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "pais", Opciones: &[]string{"Grecia"}})
	if c := campoDe(t, doc, "pais"); c.Valor != "" {
		t.Errorf("sigue elegido uno que ya no está: %q", c.Valor)
	}
	// Desde dónde se ve la lista y qué sale al vaciarla son de las opciones de antes.
	viejas := abrir(t, pdfMinimo(t, `<< /Size 5 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [4 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Ch /T (a) /Rect [20 500 120 520] /Opt [(uno) (dos) (tres)] /TI 2 /DV (tres) >>`,
	}))
	if w := objetoDeCampo(t, cambiarCampos(t, viejas, CampoCambiado{Nombre: "a", Opciones: &[]string{"uno"}}), "a"); w["TI"] != nil || w["DV"] != nil {
		t.Errorf("queda /TI %v y /DV %v", w["TI"], w["DV"])
	}
	if w := objetoDeCampo(t, cambiarCampos(t, viejas, CampoCambiado{Nombre: "a", Opciones: &[]string{"tres"}}), "a"); w["DV"] == nil {
		t.Error("se pierde el valor de partida que sigue en la lista")
	}
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "nif", Opciones: &[]string{"a"}}}); err == nil {
		t.Error("un campo de texto no tiene opciones")
	}
}

func TestLoQueValeUnaOpcion(t *testing.T) {
	uno := 1
	doc := rellenarVariado(t, map[string]string{"pago": "Efectivo", "sexo": "Mujer"})
	doc = cambiarCampos(t, doc,
		CampoCambiado{Nombre: "pago", Sitio: &uno, Opcion: ptr("Al contado")},
		CampoCambiado{Nombre: "sexo", Sitio: &uno, Opcion: ptr("F")})
	if c := campoDe(t, doc, "pago"); c.Valor != "Al contado" || strings.Join(c.Opciones, ",") != "Tarjeta,Al contado" || !c.Sitios[1].Marcado {
		t.Errorf("pago = %+v", c)
	}
	if c := campoDe(t, doc, "sexo"); strings.Join(c.optCrudo, " ") != "Hombre F Hombre Mujer" {
		t.Errorf("sexo = %v", c.optCrudo)
	}
	out, err := RellenarFormularioPDF(doc, map[string]string{"pago": "Tarjeta"})
	if err != nil || campoDe(t, abrir(t, out), "pago").Valor != "Tarjeta" {
		t.Errorf("rellenar tras el cambio: %v", err)
	}
	// Dos sitios con el mismo dibujo en un objeto aparte: cambia el de uno.
	comun := abrir(t, pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [5 0 R 6 0 R] >>`,
		`<< /FT /Btn /Ff 49152 /T (talla) /Kids [5 0 R 6 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /Rect [20 20 34 34] /AS /Off /AP 7 0 R >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /Rect [40 20 54 34] /AS /Off /AP 7 0 R >>`,
		`<< /N 9 0 R >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length 0 >>\nstream\n\nendstream",
		`<< /M 8 0 R /Off 8 0 R >>`,
	}))
	comun = cambiarCampos(t, comun, CampoCambiado{Nombre: "talla", Sitio: &uno, Opcion: ptr("L")})
	for i, quiero := range [][]pdfName{{"M", "Off"}, {"L", "Off"}} {
		ap, _ := comun.resolver(apDe(t, comun, "talla", i)).(pdfDict)
		n, _ := comun.resolver(ap["N"]).(pdfDict)
		if estados := slices.Sorted(maps.Keys(n)); !slices.Equal(estados, quiero) {
			t.Errorf("sitio %d: estados %v", i, estados)
		}
	}
	for _, mala := range []string{"", "Off"} {
		if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "pago", Opcion: &mala}}); err == nil {
			t.Errorf("opción %q", mala)
		}
	}
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "nif", Opcion: ptr("x")}}); err == nil {
		t.Error("un campo de texto no vale una opción")
	}
}

// La casilla con recuadro propio se redibuja a su medida, marcada y sin marcar; la que solo
// trae un dibujo se queda con él, y la norma lo estira.
func TestEstirarUnaCasilla(t *testing.T) {
	doc := docDePrueba(t, "uno")
	out, err := AnadirCamposPDF(doc, []CampoNuevo{{Nombre: "acepto", Tipo: CampoCasilla, Rect: [4]float64{20, 20, 34, 34}, Valor: "si"}})
	if err != nil {
		t.Fatal(err)
	}
	doc = cambiarCampos(t, abrir(t, out), CampoCambiado{Nombre: "acepto", Rect: &[4]float64{20, 20, 60, 50}, Borde: ptr("#ff0000")})
	w := objetoDeCampo(t, doc, "acepto")
	ap, _ := doc.resolver(w["AP"]).(pdfDict)
	estados, _ := doc.resolver(ap["N"]).(pdfDict)
	if len(estados) != 2 || w["AS"] != pdfName("Yes") {
		t.Fatalf("estados = %v, /AS %v", estados, w["AS"])
	}
	for estado := range estados {
		f, _ := doc.resolver(estados[estado]).(*pdfStream)
		b, _ := doc.datosDeFlujo(f)
		if fmt.Sprint(f.Dict["BBox"]) != "[0 0 40 30]" || !strings.Contains(string(b), "1 0 0 R") {
			t.Errorf("%s: %v %s", estado, f.Dict["BBox"], b)
		}
	}
	variado := reabrir(t, formularioVariado(t, "", ""))
	antes := apDe(t, variado, "sexo", 0)
	variado = cambiarCampos(t, variado, CampoCambiado{Nombre: "sexo", Rect: &[4]float64{20, 450, 60, 480}})
	if ap := apDe(t, variado, "sexo", 0); !reflect.DeepEqual(ap, antes) {
		t.Errorf("se redibujó una casilla sin recuadro: %v", ap)
	}
}

// Con el recuadro en otro objeto, también se redibuja con él.
func TestElRecuadroEnOtroObjeto(t *testing.T) {
	doc := abrir(t, pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [4 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (a) /Rect [20 500 120 520] /MK 5 0 R /BS 6 0 R >>`,
		`<< /BG 7 0 R /BC [0 0 1] >>`, `<< /W 3 /S /S >>`, `[1 1 0]`,
	}))
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "a", Rect: &[4]float64{20, 500, 220, 520}})
	_, dibujo := dibujoDe(t, doc, objetoDeCampo(t, doc, "a"))
	for _, trozo := range []string{"1 1 0 rg", "0 0 1 RG", "3 w"} {
		if !strings.Contains(dibujo, trozo) {
			t.Errorf("falta %q:\n%s", trozo, dibujo)
		}
	}
}

func TestCrearUnGrupoDeOpciones(t *testing.T) {
	opcion := func(x float64, valor, v string) CampoNuevo {
		return CampoNuevo{Nombre: "talla", Tipo: CampoOpcion, Rect: [4]float64{x, 100, x + 14, 114}, Opcion: valor, Valor: v, Etiqueta: "La talla"}
	}
	out, err := AnadirCamposPDF(docDePrueba(t, "uno"), []CampoNuevo{opcion(20, "S", ""), opcion(60, "", "si"), opcion(100, "S", "")})
	if err != nil {
		t.Fatal(err)
	}
	doc := abrir(t, out)
	c := campoDe(t, doc, "talla")
	if len(doc.CamposDelFormulario()) != 1 || strings.Join(c.Opciones, " ") != "S 2 3" || c.Valor != "2" || c.Etiqueta != "La talla" {
		t.Fatalf("talla = %+v", c)
	}
	// Otra más, a un grupo que ya estaba; y a uno con los valores en /Opt.
	out, err = AnadirCamposPDF(doc, []CampoNuevo{opcion(140, "XL", "")})
	if err != nil {
		t.Fatal(err)
	}
	doc = abrir(t, out)
	if c := campoDe(t, doc, "talla"); len(doc.CamposDelFormulario()) != 1 || strings.Join(c.Opciones, " ") != "S 2 3 XL" || c.Valor != "2" {
		t.Fatalf("talla = %+v", c)
	}
	variado := reabrir(t, formularioVariado(t, "", ""))
	out, err = AnadirCamposPDF(variado, []CampoNuevo{{Nombre: "sexo", Tipo: CampoOpcion, Rect: [4]float64{100, 450, 114, 464}, Opcion: "Otro"}})
	if err != nil {
		t.Fatal(err)
	}
	if out, err = RellenarFormularioPDF(abrir(t, out), map[string]string{"sexo": "Otro"}); err != nil {
		t.Fatal(err)
	}
	c = campoDe(t, abrir(t, out), "sexo")
	if marcados := slices.DeleteFunc(slices.Clone(c.Sitios), func(s SitioDeCampo) bool { return !s.Marcado }); c.Valor != "Otro" || len(marcados) != 1 {
		t.Errorf("sexo = %+v", c)
	}
	// Con el nombre de un campo que no es un grupo, otro nombre.
	out, err = AnadirCamposPDF(variado, []CampoNuevo{
		{Nombre: "nif", Tipo: CampoOpcion, Rect: [4]float64{100, 450, 114, 464}},
		{Nombre: "nif", Tipo: CampoOpcion, Rect: [4]float64{120, 450, 134, 464}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc := abrir(t, out); campoDe(t, doc, "nif").Tipo != CampoTexto || len(campoDe(t, doc, "nif_2").Sitios) != 2 {
		t.Errorf("campos = %+v", doc.CamposDelFormulario())
	}
}

func TestCambiarCamposDeUnFirmado(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(reabrir(t, formularioVariado(t, "", "")), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	cambio := []CampoCambiado{{Nombre: "nif", Rect: &[4]float64{20, 20, 120, 40}}}
	if _, err := CambiarCamposPDF(reabrir(t, firmado), cambio); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("sin confirmar: %v", err)
	}
	if _, err := OrdenarCamposPDF(reabrir(t, firmado), []OrdenDePagina{{Modo: "filas"}}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("el orden, sin confirmar: %v", err)
	}
	doc := reabrir(t, firmado)
	doc.PermitirInvalidarFirmas()
	if doc = cambiarCampos(t, doc, cambio...); campoDe(t, doc, "nif").Sitios[0].Rect != *cambio[0].Rect {
		t.Error("confirmado, no se movió")
	}
	// Sin campos de firma, el formulario no puede decir que está firmado.
	i := slices.IndexFunc(doc.CamposDelFormulario(), func(c CampoFormulario) bool { return c.Tipo == CampoFirma })
	if i < 0 {
		t.Fatal("no hay campo de firma")
	}
	doc.PermitirInvalidarFirmas()
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: doc.CamposDelFormulario()[i].Nombre, Borrar: true})
	if f, _ := doc.resolver(doc.formulario()["SigFlags"]).(int64); f != 0 || len(doc.camposDeFirma()) != 0 {
		t.Errorf("SigFlags = %d", f)
	}
}

// TestLoQueConservaSuDibujo: se redibuja solo lo que se puede dibujar igual de bien. Un botón
// con su imagen, una casilla que crece sin deformarse, un campo vacío sin recuadro y el
// hueco de una firma siguen como estaban.
func TestLoQueConservaSuDibujo(t *testing.T) {
	flujo := func(recursos, dibujo string) string {
		return fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 20 20] /Resources << %s >> /Length %d >>\nstream\n%s\nendstream", recursos, len(dibujo), dibujo)
	}
	nuevo := func() *PDFDoc {
		return abrir(t, pdfMinimo(t, `<< /Size 16 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [4 0 R 5 0 R 6 0 R 7 0 R 8 0 R 9 0 R] >> >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R 5 0 R 6 0 R 7 0 R 8 0 R 9 0 R] >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (foto) /Rect [20 20 40 40] /MK << /BC [0 0 1] /CA (Foto) >> /AP << /N 10 0 R >> >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (mudo) /Rect [60 20 80 40] /MK << /BC [0 0 1] >> /AP << /N 11 0 R >> >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Btn /T (casilla) /Rect [100 20 120 40] /MK << /BC [0 0 1] >> /AS /Off /AP << /N << /Yes 11 0 R /Off 11 0 R >> >> >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Tx /T (vacio) /Rect [140 20 160 40] /AP << /N 11 0 R >> >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Sig /T (firma) /Rect [180 20 200 40] /MK << /BC [0 0 1] >> /AP << /N 11 0 R >> >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (rotulo) /Rect [220 20 240 40] /MK << /BC [0 0 1] /CA (Enviar) >> /AP << /N 11 0 R >> >>`,
			flujo(`/XObject << /Im 12 0 R >>`, `/Im Do`),
			flujo(``, `0 0 20 20 re S`),
			"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\nA\nendstream",
		}))
	}
	for _, c := range []struct {
		campo string
		alto  float64
		mas   CampoCambiado
		igual bool
	}{
		{"foto", 30, CampoCambiado{}, true},
		{"foto", 30, CampoCambiado{Fondo: ptr("#ffff00")}, true},
		{"mudo", 30, CampoCambiado{}, true},
		{"mudo", 30, CampoCambiado{Fondo: ptr("#ffff00")}, false},
		{"rotulo", 30, CampoCambiado{}, false},
		{"casilla", 40, CampoCambiado{}, true},
		{"casilla", 30, CampoCambiado{}, false},
		{"casilla", 40, CampoCambiado{Borde: ptr("#ff0000")}, false},
		{"vacio", 30, CampoCambiado{}, true},
		{"vacio", 30, CampoCambiado{Fondo: ptr("#ffff00")}, false},
		{"firma", 30, CampoCambiado{}, true},
	} {
		doc := nuevo()
		antes, r := apDe(t, doc, c.campo, 0), campoDe(t, doc, c.campo).Sitios[0].Rect
		c.mas.Nombre, c.mas.Rect = c.campo, &[4]float64{r[0], r[1], r[0] + 40, r[1] + c.alto}
		doc = cambiarCampos(t, doc, c.mas)
		if ap := apDe(t, doc, c.campo, 0); reflect.DeepEqual(ap, antes) != c.igual {
			t.Errorf("%s a 40 × %g con %+v: %v → %v", c.campo, c.alto, c.mas, antes, ap)
		}
	}
	for nombre, x := range map[string]CampoCambiado{
		"alineación": {Alineacion: ptr(1)}, "tamaño": {Tamano: ptr(9.0)}, "color": {Color: ptr("#ff0000")},
		"fondo": {Fondo: ptr("#ff0000")}, "borde": {Borde: ptr("")},
	} {
		x.Nombre = "firma"
		if _, err := CambiarCamposPDF(nuevo(), []CampoCambiado{x}); err == nil {
			t.Errorf("la firma admite %s", nombre)
		}
	}
}

// Cada cambio parte de cómo dejaron el campo los de antes.
func TestVariosCambiosSeguidos(t *testing.T) {
	doc := cambiarCampos(t, reabrir(t, formularioVariado(t, "", "")),
		CampoCambiado{Nombre: "nif", NuevoNombre: ptr("documento")},
		CampoCambiado{Nombre: "documento", MaxLongitud: ptr(12), Obligatorio: ptr(true)})
	if c := campoDe(t, doc, "documento"); c.MaxLongitud != 12 || !c.Obligatorio || !c.Peine {
		t.Errorf("documento = %+v", c)
	}
}

// Lo que se vuelve a leer tras cada cambio es lo mismo que daría leerlo todo.
func TestLosCamposTrasCadaCambio(t *testing.T) {
	rect := [4]float64{150, 500, 190, 540}
	cambios := []CampoCambiado{
		{Nombre: "nombre", Sitio: ptr(1), Rect: &rect},
		{Nombre: "calle", NuevoNombre: ptr("via"), Etiqueta: ptr("La calle")},
		{Nombre: "via", Obligatorio: ptr(true), PorDefecto: ptr("Mayor")},
		{Nombre: "sexo", Sitio: ptr(0), Borrar: true},
		{Nombre: "sexo", Sitio: ptr(0), Opcion: ptr("X")},
		{Nombre: "pago", SoloLectura: ptr(true)},
		{Nombre: "suelto", Borrar: true},
		{Nombre: "nombre", Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{"via", "oculto"}}},
		{Nombre: "via", Borrar: true},
		{Nombre: "nombre", NuevoNombre: ptr("datos.nombre")},
		{Nombre: "datos.nombre", Fondo: ptr("#ffffff")},
		{Nombre: "acepto", NuevoNombre: ptr("datos.acepto")},
		{Nombre: "oculto", Borrar: true},
		{Nombre: "ciudad", Borrar: true},
	}
	siguenIguales(t, formularioDeSitios(t), cambios)

	// El que sale de su grupo se lee el último, y el que se queda hereda de él lo que es.
	siguenIguales(t, abrir(t, pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [5 0 R 6 0 R] >>`,
		`<< /FT /Tx /T (datos) /Kids [5 0 R 6 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /T (uno) /Rect [20 20 80 40] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /T (dos) /Rect [90 20 120 40] >>`,
	})), []CampoCambiado{
		{Nombre: "datos.dos", Obligatorio: ptr(true)},
		{Nombre: "datos.uno", NuevoNombre: ptr("uno")},
	})

	// Al irse el único hijo con nombre, el campo es el de arriba; y sin la firma se leen también
	// los que no están en el formulario.
	siguenIguales(t, abrir(t, pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R 5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R 6 0 R 7 0 R 8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (firma) /Rect [20 20 80 40] /V 9 0 R >>`,
		`<< /FT /Btn /T (casilla) /Kids [6 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [90 20 120 40] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /T (otra) /Rect [130 20 150 40] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (suelto) /Rect [160 20 200 40] >>`,
		`<< /Type /Sig /ByteRange [0 10 20 10] /Contents <00> >>`,
	})), []CampoCambiado{
		{Nombre: "casilla.otra", Borrar: true},
		{Nombre: "casilla", Obligatorio: ptr(true)},
		{Nombre: "firma", Borrar: true},
		{Nombre: "suelto", Obligatorio: ptr(true)},
	})
}

// siguenIguales comprueba que tras cada cambio losCampos da lo mismo que leerlos todos.
func siguenIguales(t *testing.T, doc *PDFDoc, cambios []CampoCambiado) {
	t.Helper()
	_, err := anexarCamposCambiados(doc, func(c *editorDeCampos) error {
		for i, x := range cambios {
			if err := c.cambiarTodos([]CampoCambiado{x}); err != nil {
				return fmt.Errorf("el cambio %d: %w", i, err)
			}
			hay, lector := c.losCampos(), c.lector
			if x.Borrar && x.Sitio == nil && slices.ContainsFunc(hay, func(f CampoFormulario) bool { return f.Nombre == x.Nombre }) {
				t.Errorf("tras el cambio %d sigue %q", i, x.Nombre)
			}
			c.lector = nil
			if quiero := c.losCampos(); !reflect.DeepEqual(hay, quiero) {
				t.Errorf("tras el cambio %d hay\n%+v\ny tenía que haber\n%+v", i, hay, quiero)
			}
			c.lector, c.leidos = lector, hay
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Cambiar muchos campos de un formulario grande no lo vuelve a leer entero cada vez.
func TestCambiarMuchosCamposALaVez(t *testing.T) {
	const cuantos = 300
	nuevos := make([]CampoNuevo, cuantos)
	for i := range nuevos {
		nuevos[i] = CampoNuevo{Tipo: CampoTexto, Nombre: fmt.Sprint("c", i), Rect: [4]float64{20, 30 + 2*float64(i), 90, 40 + 2*float64(i)}}
	}
	out, err := AnadirCamposPDF(hojaDeTexto(t, "", "", ""), nuevos)
	if err != nil {
		t.Fatal(err)
	}
	doc := reabrir(t, out)
	cuesta := func(n int, hacer func(i int) CampoCambiado) float64 {
		cambios := make([]CampoCambiado, n)
		for i := range cambios {
			cambios[i] = hacer(i)
		}
		return testing.AllocsPerRun(1, func() { cambiarCampos(t, doc, cambios...) })
	}
	for nombre, hacer := range map[string]func(i int) CampoCambiado{
		"obligatorio": func(i int) CampoCambiado {
			return CampoCambiado{Nombre: fmt.Sprint("c", i), Obligatorio: ptr(true)}
		},
		"por defecto": func(i int) CampoCambiado { return CampoCambiado{Nombre: fmt.Sprint("c", i), PorDefecto: ptr("")} },
		"borrar":      func(i int) CampoCambiado { return CampoCambiado{Nombre: fmt.Sprint("c", i), Borrar: true} },
	} {
		if uno, todos := cuesta(1, hacer), cuesta(200, hacer); todos > 4*uno {
			t.Errorf("%s: 200 cuestan %.0f, y uno, %.0f", nombre, todos, uno)
		}
	}
}

// Un botón puede apuntar al campo en vez de nombrarlo: ni el nombre se busca dentro del campo
// ni el campo acaba copiado en la acción.
func TestRenombrarElCampoDeUnaAccion(t *testing.T) {
	doc := cambiarCampos(t, abrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R 5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Annots [4 0 R 5 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (a) /TU (a) /Rect [20 20 80 40] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (vaciar) /Rect [90 20 120 40] /A << /S /ResetForm /Fields [4 0 R] >> >>`,
	})), CampoCambiado{Nombre: "a", NuevoNombre: ptr("b")})
	accion, _ := doc.resolver(objetoDeCampo(t, doc, "vaciar")["A"]).(pdfDict)
	if got := arrayResuelto(doc, accion["Fields"]); len(got) != 1 || numDeRef(got[0]) != campoDe(t, doc, "b").objeto {
		t.Errorf("/Fields = %v", got)
	}
	if e := campoDe(t, doc, "b").Etiqueta; e != "a" {
		t.Errorf("la ayuda no es el nombre: %q", e)
	}
}

func TestElNombreEnUnGuion(t *testing.T) {
	for guion, quiero := range map[string]string{
		`this.getField("a").value + this.getField('a').value`: `this.getField("b\"c\'d").value + this.getField('b\"c\'d').value`,
		`var a = "aa"`: `var a = "aa"`,
	} {
		if got := conNombreEnGuion(guion, "a", `b"c'd`); got != quiero {
			t.Errorf("%s → %s, quiero %s", guion, got, quiero)
		}
	}
}

// Un XFA que acompaña a los campos diría los de antes; uno dinámico es su plantilla.
func TestCambiarCamposConXFA(t *testing.T) {
	estatico := reabrir(t, formularioVariado(t, "", `/XFA [(datasets) 4 0 R]`))
	if cambiado := cambiarCampos(t, estatico, CampoCambiado{Nombre: "nif", Obligatorio: ptr(true)}); cambiado.formulario()["XFA"] != nil {
		t.Error("queda el XFA de antes")
	}
	cambio := []CampoCambiado{{Nombre: "form1.nombre", Obligatorio: ptr(true)}}
	if _, err := CambiarCamposPDF(enPaquetes(t, true), cambio); err == nil || !strings.Contains(err.Error(), "dynamic XFA") {
		t.Errorf("un campo de un XFA dinámico: %v", err)
	}
}
