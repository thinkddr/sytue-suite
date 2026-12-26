// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// guionesDe son los de pulsaciones, formato y cálculo de un campo.
func guionesDe(t *testing.T, d *PDFDoc, nombre string) [3]string {
	t.Helper()
	c := campoDe(t, d, nombre)
	return [3]string{c.pulsacion, c.guionFormato, c.calculo}
}

// Cada formato se escribe como lo escribe Acrobat, se reconoce al volver a abrir, y lo que
// ya había escrito se ve con él.
func TestPonerUnFormato(t *testing.T) {
	base := rellenarVariado(t, map[string]string{"importe": "-1234.5"})
	for _, x := range []struct {
		f       FormatoPuesto
		k, v, s string
	}{
		{
			FormatoPuesto{Clase: "numero", Decimales: 2, Separadores: 2, Negativos: 2, Moneda: " €"},
			`AFNumber_Keystroke(2, 2, 2, 0, " €", false);`, `AFNumber_Format(2, 2, 2, 0, " €", false);`, "(1.234,50 €)",
		},
		{
			FormatoPuesto{Clase: "numero", Moneda: "$", MonedaDelante: true},
			`AFNumber_Keystroke(0, 0, 0, 0, "$", true);`, `AFNumber_Format(0, 0, 0, 0, "$", true);`, "-$1,235",
		},
		{
			FormatoPuesto{Clase: "porcentaje", Decimales: 1, Separadores: 3},
			`AFPercent_Keystroke(1, 3);`, `AFPercent_Format(1, 3);`, "-123450,0%",
		},
		{
			FormatoPuesto{Clase: "fecha", Patron: `d "de" mmmm`},
			`AFDate_KeystrokeEx("d \"de\" mmmm");`, `AFDate_FormatEx("d \"de\" mmmm");`, "",
		},
		{FormatoPuesto{Clase: "hora", Patron: "h:MM tt"}, `AFTime_Keystroke(1);`, `AFTime_Format(1);`, ""},
		{FormatoPuesto{Clase: "especial", Patron: "999-99-9999"}, `AFSpecial_Keystroke(3);`, `AFSpecial_Format(3);`, ""},
		{FormatoPuesto{Clase: "especial", Patron: "99999999A"}, `AFSpecial_KeystrokeEx("99999999A");`, "", ""},
	} {
		doc := cambiarCampos(t, base, CampoCambiado{Nombre: "importe", Formato: &x.f})
		if got := guionesDe(t, doc, "importe"); got != [3]string{x.k, x.v, ""} {
			t.Errorf("%+v escribe %q", x.f, got)
		}
		c := campoDe(t, doc, "importe")
		if c.FormatoPuesto == nil || *c.FormatoPuesto != x.f || c.Valor != "-1234.5" {
			t.Errorf("%+v se lee %+v, con %q", x.f, c.FormatoPuesto, c.Valor)
		}
		if x.s != "" && !seLeeEnLaHoja(t, doc, x.s) {
			t.Errorf("%+v no dibuja %q", x.f, x.s)
		}
		sin := cambiarCampos(t, doc, CampoCambiado{Nombre: "importe", Formato: &FormatoPuesto{}})
		if aa := objetoDeCampo(t, sin, "importe")["AA"]; aa != nil || campoDe(t, sin, "importe").FormatoPuesto != nil {
			t.Errorf("al quitar %+v queda %v", x.f, aa)
		}
	}
	for _, f := range []FormatoPuesto{
		{Clase: "propio"},
		{Clase: "raro"},
		{Clase: "numero", Decimales: 11},
		{Clase: "numero", Separadores: 5},
		{Clase: "numero", Moneda: "a\nb"},
		{Clase: "numero", Moneda: strings.Repeat("€", maxMascara+1)},
		{Clase: "fecha"},
		{Clase: "fecha", Patron: "--"},
		{Clase: "hora", Patron: "HHMM"},
		{Clase: "especial", Patron: "---"},
	} {
		if _, err := CambiarCamposPDF(base, []CampoCambiado{{Nombre: "importe", Formato: &f}}); err == nil {
			t.Errorf("%+v tenía que fallar", f)
		}
	}
	if _, err := CambiarCamposPDF(base, []CampoCambiado{{Nombre: "pais", Formato: &FormatoPuesto{Clase: "numero"}}}); err == nil {
		t.Error("una lista no lleva formato de texto")
	}
}

// seLeeEnLaHoja dice si la primera página enseña ese texto.
func seLeeEnLaHoja(t *testing.T, d *PDFDoc, texto string) bool {
	t.Helper()
	hoja, err := d.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Contains(strings.Split(hoja, "\n"), texto)
}

// Lo que no es de los nuestros se dice, y cambiar otra cosa del campo no lo pisa.
func TestUnFormatoPropioSeRespeta(t *testing.T) {
	doc := reabrir(t, formularioConReglas(t))
	for nombre, clase := range map[string]string{
		"fecha": "fecha", "importe": "numero", "nif": "especial", "raro": "propio", "hora": "hora", "previo": "numero",
	} {
		if f := campoDe(t, doc, nombre).FormatoPuesto; f == nil || f.Clase != clase {
			t.Errorf("%s = %+v, quería %s", nombre, f, clase)
		}
	}
	// Solo lleva validación: no es un formato, y ponerle uno no se la quita.
	if f := campoDe(t, doc, "edad").FormatoPuesto; f != nil {
		t.Errorf("edad = %+v", f)
	}
	antes := guionesDe(t, doc, "raro")
	doc = cambiarCampos(
		t, doc,
		CampoCambiado{Nombre: "raro", Etiqueta: ptr("otra")},
		CampoCambiado{Nombre: "edad", Formato: &FormatoPuesto{Clase: "numero"}},
	)
	if got := guionesDe(t, doc, "raro"); got != antes {
		t.Errorf("cambiar la etiqueta cambió el guion: %q", got)
	}
	if c := campoDe(t, doc, "edad"); c.FormatoPuesto == nil || c.Formato.Minimo == nil || *c.Formato.Minimo != 18 {
		t.Errorf("edad = %+v", c.Formato)
	}
}

// Se reconoce solo lo que se sabe volver a escribir entero.
func TestReconocerUnFormato(t *testing.T) {
	for _, x := range []struct{ k, f, clase string }{
		{"", "", ""},
		{"", "AFNumber_Format(2, 0, 0, 0, \"\", true);", "numero"},
		{"AFNumber_Keystroke(2, 0, 0, 0, \"\", true);", "", "numero"},
		{"event.rc = false;", "AFNumber_Format(2, 0, 0, 0, \"\", true);", "propio"},
		{"AFNumber_Keystroke(2, 0, 0, 0, \"\", true);", "AFTime_Format(0);", "propio"},
		{"AFNumber_Keystroke(2, 0, 0, 0, \"\", true);", "event.value = 1;", "propio"},
		{"", "AFNumber_Format(2, 0);", "propio"},
		{"", "AFNumber_Format(2, 0, 0, 0, \"\", true, 1);", "propio"},
		{"", "AFPercent_Format(2, 0, true);", "porcentaje"},
		{"", "AFPercent_Format(2, 0, true, 1);", "propio"},
		{"", "AFSpecial_Format(1, 2);", "propio"},
		{"", "AFSpecial_Format(9);", "propio"},
	} {
		clase := ""
		if f := formatoPuesto(x.k, x.f); f != nil {
			clase = f.Clase
		}
		if clase != x.clase {
			t.Errorf("%q y %q son %q, quiero %q", x.k, x.f, clase, x.clase)
		}
	}
}

func TestCrearUnCampoConFormato(t *testing.T) {
	campo := CampoNuevo{
		Tipo: CampoTexto, Nombre: "precio", Rect: [4]float64{20, 20, 200, 40}, Valor: "1234.5",
		Formato: &FormatoPuesto{Clase: "numero", Decimales: 2, Separadores: 2},
	}
	out, err := AnadirCamposPDF(reabrir(t, formularioVariado(t, "", "")), []CampoNuevo{campo})
	if err != nil {
		t.Fatal(err)
	}
	doc := abrir(t, out)
	if f := campoDe(t, doc, "precio").FormatoPuesto; f == nil || *f != *campo.Formato {
		t.Errorf("formato = %+v", f)
	}
	if !seLeeEnLaHoja(t, doc, "1.234,50") {
		t.Error("lo escrito no se dibuja con su formato")
	}
	campo.Formato = &FormatoPuesto{Clase: "fecha"}
	if _, err := AnadirCamposPDF(doc, []CampoNuevo{campo}); err == nil {
		t.Error("un formato sin patrón tenía que fallar")
	}
}

// calculadosEnOrden son los campos del /CO, por su nombre.
func calculadosEnOrden(d *PDFDoc) string {
	orden := arrayResuelto(d, d.formulario()["CO"])
	out := make([]string, 0, len(orden))
	for _, o := range orden {
		out = append(out, d.nombreDeReferencia(o))
	}
	return strings.Join(out, " ")
}

// La cuenta se escribe como la de Acrobat, se ve hecha al momento y la hace el relleno.
func TestPonerUnaCuenta(t *testing.T) {
	doc := rellenarVariado(t, map[string]string{"nif": "3", "estrecho": "4"})
	for op, quiere := range map[string][2]string{
		"suma": {"SUM", "7"}, "producto": {"PRD", "12"}, "media": {"AVG", "3.5"}, "minimo": {"MIN", "3"}, "maximo": {"MAX", "4"},
	} {
		q := CuentaDeCampo{Operacion: op, Campos: []string{"nif", "estrecho"}}
		con := cambiarCampos(t, doc, CampoCambiado{Nombre: "importe", Cuenta: &q})
		c := campoDe(t, con, "importe")
		if guion := `AFSimple_Calculate("` + quiere[0] + `", new Array ("nif", "estrecho"));`; c.calculo != guion {
			t.Errorf("%s escribe %q", op, c.calculo)
		}
		if !reflect.DeepEqual(c.Cuenta, &q) || !c.Calculado || c.Valor != quiere[1] {
			t.Errorf("%s = %+v, con %q", op, c.Cuenta, c.Valor)
		}
		if !seLeeEnLaHoja(t, con, quiere[1]) {
			t.Errorf("%s no se dibuja", op)
		}
		if got := calculadosEnOrden(con); got != "importe" {
			t.Errorf("/CO = %q", got)
		}
		sin := cambiarCampos(t, con, CampoCambiado{Nombre: "importe", Cuenta: &CuentaDeCampo{}})
		if c := campoDe(t, sin, "importe"); c.Cuenta != nil || c.Calculado || sin.formulario()["CO"] != nil {
			t.Errorf("sin la cuenta: %+v y /CO %v", c.Cuenta, sin.formulario()["CO"])
		}
	}
	suma := CuentaDeCampo{Operacion: "suma", Campos: []string{"nif", "estrecho"}}
	con := cambiarCampos(t, doc, CampoCambiado{Nombre: "importe", Cuenta: &suma})
	out, err := RellenarFormularioPDF(con, map[string]string{"nif": "10"})
	if err != nil {
		t.Fatal(err)
	}
	if v := campoDe(t, abrir(t, out), "importe").Valor; v != "14" {
		t.Errorf("tras rellenar, %q", v)
	}
	for _, q := range []CuentaDeCampo{
		{Operacion: "suma"},
		{Operacion: "resta", Campos: []string{"nif"}},
		{Operacion: "propio", Campos: []string{"nif"}},
		{Operacion: "suma", Campos: []string{"no está"}},
	} {
		if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "importe", Cuenta: &q}}); err == nil {
			t.Errorf("%+v tenía que fallar", q)
		}
	}
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "pais", Cuenta: &suma}}); err == nil {
		t.Error("una lista no se calcula")
	}
}

// Un total que usa otro va detrás de él en el /CO, aunque se pusiera antes; y una cuenta que
// acabaría usándose a sí misma no se pone.
func TestElOrdenDeLasCuentas(t *testing.T) {
	doc := reabrir(t, formularioConTotales(t, `<< /Type /Annot /Subtype /Widget /FT /Tx /T (dos) /Rect [20 20 80 40] >>`))
	if got := calculadosEnOrden(doc); got != "linea.1 linea.2 total iva" {
		t.Fatalf("/CO de partida = %q", got)
	}
	// «dos» usa el total y va detrás; luego «uds1» usa «dos», y todo lo que sale de él, detrás.
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "dos", Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{"linea.2", "iva"}}})
	if got := calculadosEnOrden(doc); got != "linea.1 linea.2 total iva dos" {
		t.Errorf("/CO = %q", got)
	}
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "precio1", Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{"uds2"}}})
	if got := calculadosEnOrden(doc); got != "precio1 linea.1 linea.2 total iva dos" {
		t.Errorf("/CO = %q", got)
	}
	for nombre, usa := range map[string]string{"dos": "dos", "precio1": "total", "linea.1": "linea"} {
		_, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: nombre, Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{usa}}}})
		if !errors.Is(err, ErrCuentaEnCirculo) {
			t.Errorf("%s con %s: %v", nombre, usa, err)
		}
	}
}

// Borrar un sumando lo quita de la cuenta y el total se pone al día; sin ninguno, no hay cuenta.
// «nif2» no es de «nif»: que use una cuenta hecha con él no es un círculo.
func TestUnNombreQueEmpiezaIgual(t *testing.T) {
	doc := cambiarCampos(
		t, rellenarVariado(t, map[string]string{"nif": "3"}),
		CampoCambiado{Nombre: "notas", NuevoNombre: ptr("nif2")},
		CampoCambiado{Nombre: "importe", Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{"nif"}}},
		CampoCambiado{Nombre: "nif2", Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{"importe"}}},
	)
	if v := campoDe(t, doc, "nif2").Valor; v != "3" {
		t.Errorf("nif2 = %q", v)
	}
}

// Los totales que dependen de una cuenta que cambia se escriben y se dibujan al momento.
func TestLosTotalesSeDibujan(t *testing.T) {
	suma := func(nombre, de string) CampoCambiado {
		return CampoCambiado{Nombre: nombre, Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{de}}}
	}
	doc := rellenarVariado(t, map[string]string{"nif": "31", "estrecho": "57"})
	doc = cambiarCampos(t, doc, suma("importe", "nif"), suma("notas", "importe"))
	doc.objs[numDeRef(pdfRef{Num: campoDe(t, doc, "notas").objeto})].(pdfDict)["RV"] = pdfString("<p>31</p>")
	antes := apDe(t, doc, "notas", 0)
	doc = cambiarCampos(t, doc, suma("importe", "estrecho"))
	if c := campoDe(t, doc, "notas"); c.Valor != "57" || objetoDeCampo(t, doc, "notas")["RV"] != nil {
		t.Errorf("notas = %q", c.Valor)
	}
	if reflect.DeepEqual(apDe(t, doc, "notas", 0), antes) {
		t.Error("no se dibuja")
	}
}

// Quitar uno de un grupo que suma otro, con cualquier guion, cambia el total.
func TestBorrarUnoDelGrupoQueSeSuma(t *testing.T) {
	doc := reabrir(t, pdfMinimo(t, `<< /Size 99 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [5 0 R 8 0 R] /CO [8 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Annots [6 0 R 7 0 R 8 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /T (g) /Kids [6 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /FT /Tx /T (a) /V (3) /Rect [10 140 80 160] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /FT /Tx /T (b) /V (4) /Rect [10 100 80 120] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (total) /V (7) /Rect [10 60 80 80] ` +
			`/AA << /C << /S /JavaScript /JS (AFSimple_Calculate\("SUM", new Array\("g"\)\);) >> >> >>`,
	}))
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "g.a", Borrar: true})
	if v := campoDe(t, doc, "total").Valor; v != "4" {
		t.Errorf("total = %q", v)
	}
}

func TestBorrarUnSumando(t *testing.T) {
	doc := rellenarVariado(t, map[string]string{"nif": "3", "estrecho": "4"})
	doc = cambiarCampos(
		t, doc,
		CampoCambiado{Nombre: "importe", Cuenta: &CuentaDeCampo{Operacion: "suma", Campos: []string{"nif", "estrecho"}}},
		CampoCambiado{Nombre: "nif", Borrar: true},
	)
	if c := campoDe(t, doc, "importe"); c.Valor != "4" || !slices.Equal(c.Cuenta.Campos, []string{"estrecho"}) {
		t.Errorf("importe = %q, con %+v", c.Valor, c.Cuenta)
	}
	doc = cambiarCampos(t, doc, CampoCambiado{Nombre: "estrecho", NuevoNombre: ptr("ancho")}, CampoCambiado{Nombre: "ancho", Borrar: true})
	if c := campoDe(t, doc, "importe"); c.Cuenta != nil || c.Calculado {
		t.Errorf("sin sumandos: %+v", c.Cuenta)
	}
}
