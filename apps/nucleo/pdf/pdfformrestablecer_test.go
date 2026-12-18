// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// formularioConDefectos: cada clase de campo con un /V distinto de su /DV, y un
// botón «Borrar» cuyo ResetForm nombra un grupo por su nombre y una casilla por
// referencia.
func formularioConDefectos(t *testing.T) []byte {
	t.Helper()
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 7 0 R 8 0 R 9 0 R 12 0 R 13 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Contents 4 0 R /Annots [6 0 R 7 0 R 8 0 R 10 0 R 11 0 R 12 0 R 13 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /T (cliente) /Kids [6 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /Parent 5 0 R /V (Luis) /DV (Ana) /Rect [10 350 200 370] /DA (/Helv 10 Tf 0 g) >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (notas) /V (apunte) /Rect [10 320 200 340] /DA (/Helv 10 Tf 0 g) >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /T (acepto) /V /Yes /DV /Off /AS /Yes /Rect [10 290 20 300] /AP << /N << /Yes 14 0 R /Off 14 0 R >> >> >>`,
		`<< /FT /Btn /Ff 32768 /T (talla) /Opt [(S) (M)] /V /1 /DV /0 /Kids [10 0 R 11 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /AS /Off /Rect [10 260 20 270] /AP << /N << /0 14 0 R /Off 14 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /AS /1 /Rect [30 260 40 270] /AP << /N << /1 14 0 R /Off 14 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Ch /T (sabores) /Ff 2097152 /Rect [10 180 200 240] /DA (/Helv 10 Tf 0 g) ` +
			`/Opt [(Fresa) (Chocolate, con leche)] /V [(Fresa)] /DV [(Chocolate, con leche) (Fresa)] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (borrar) /Rect [10 140 80 160] ` +
			`/A << /S /JavaScript /JS (app.alert\("Se borra"\)) /Next << /S /ResetForm /Fields [(cliente) 8 0 R] >> >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 10 10] /Length 0 >>\nstream\n\nendstream",
	}
	return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
}

func valoresDe(t *testing.T, d *PDFDoc, nombres ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, n := range nombres {
		out[n] = campoDe(t, d, n).Valor
	}
	return out
}

func TestLeerLosValoresPorDefecto(t *testing.T) {
	d := reabrir(t, formularioConDefectos(t))
	for nombre, quiero := range map[string]string{
		"cliente.nombre": "Ana", "notas": "", "acepto": "", "talla": "S",
		"sabores": "Chocolate, con leche\nFresa",
	} {
		if got := campoDe(t, d, nombre).PorDefecto; got != quiero {
			t.Errorf("%s por defecto = %q, quería %q", nombre, got, quiero)
		}
	}
	// El ResetForm va detrás de un aviso, encadenado por /Next.
	r := campoDe(t, d, "borrar").Restablece
	if r == nil || !reflect.DeepEqual(r.Campos, []string{"cliente", "acepto"}) || r.Excepto {
		t.Fatalf("la acción del botón se lee como %+v", r)
	}
}

func TestRestablecerElFormulario(t *testing.T) {
	nombres := []string{"cliente.nombre", "notas", "acepto", "talla", "sabores"}
	defectos := map[string]string{
		"cliente.nombre": "Ana", "notas": "", "acepto": "", "talla": "S", "sabores": "Chocolate, con leche\nFresa",
	}
	rellenos := map[string]string{
		"cliente.nombre": "Luis", "notas": "apunte", "acepto": "Yes", "talla": "M", "sabores": "Fresa",
	}
	doc := reabrir(t, formularioConDefectos(t))
	if got := valoresDe(t, doc, nombres...); !reflect.DeepEqual(got, rellenos) {
		t.Fatalf("el formulario de partida no es el esperado: %v", got)
	}
	mezcla := func(de map[string]string, claves ...string) map[string]string {
		out := map[string]string{}
		for k, v := range rellenos {
			out[k] = v
		}
		for _, k := range claves {
			out[k] = de[k]
		}
		return out
	}
	for _, c := range []struct {
		nombre string
		r      Restablecimiento
		quiero map[string]string
	}{
		{"todo", Restablecimiento{}, defectos},
		{"lo del botón", *campoDe(t, doc, "borrar").Restablece, mezcla(defectos, "cliente.nombre", "acepto")},
		{"todo menos un grupo", Restablecimiento{Campos: []string{"cliente"}, Excepto: true}, mezcla(defectos, "notas", "acepto", "talla", "sabores")},
	} {
		salida, err := RestablecerFormularioPDF(doc, c.r)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		d2 := reabrir(t, salida)
		if got := valoresDe(t, d2, nombres...); !reflect.DeepEqual(got, c.quiero) {
			t.Errorf("%s: quedó %v, quería %v", c.nombre, got, c.quiero)
		}
		// La casilla se ve apagada, no solo lo dice su /V.
		if c.quiero["acepto"] == "" {
			if as, _ := d2.resolver(objetoDeCampo(t, d2, "acepto")["AS"]).(pdfName); as != "Off" {
				t.Errorf("%s: la casilla sigue dibujada como %q", c.nombre, as)
			}
		}
	}
}

// Restablecer lo que ya está restablecido no escribe nada.
func TestRestablecerSinCambiosDevuelveElMismoFichero(t *testing.T) {
	limpio, err := RestablecerFormularioPDF(reabrir(t, formularioConDefectos(t)), Restablecimiento{})
	if err != nil {
		t.Fatal(err)
	}
	otra, err := RestablecerFormularioPDF(reabrir(t, limpio), Restablecimiento{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(limpio, otra) {
		t.Fatal("restablecer un formulario ya restablecido cambió el fichero")
	}
}

func TestOperacionRestablecer(t *testing.T) {
	doc := reabrir(t, formularioConDefectos(t))
	res, err := ApplyFormOperation(doc, FormOperationInput{Fields: map[string]string{
		"op": "restablecer", "restablecer": `{"campos":["notas"]}`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, res.Data)
	if got := valoresDe(t, d2, "notas", "cliente.nombre"); got["notas"] != "" || got["cliente.nombre"] != "Luis" {
		t.Fatalf("la operación restableció %v", got)
	}
	if _, err := ApplyFormOperation(doc, FormOperationInput{Fields: map[string]string{
		"op": "restablecer", "restablecer": `{"campo":["notas"]}`,
	}}); err == nil {
		t.Fatal("un JSON con una clave que no existe se aceptó")
	}
}

// En un XFA dinámico el valor por defecto es el <value> de la plantilla: es lo
// que se ve mientras los datos no digan otra cosa, y adonde vuelve al restablecer.
func TestRestablecerUnXFADinamico(t *testing.T) {
	plantilla := `<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/"><subform name="f" layout="tb">` +
		`<field name="ciudad"><ui><textEdit/></ui><value><text>Sevilla</text></value></field>` +
		`<field name="pais"><ui><choiceList/></ui><items><text>España</text><text>Italia</text></items>` +
		`<items save="1" presence="hidden"><text>ES</text><text>IT</text></items><value><text>ES</text></value></field>` +
		`<field name="nota"><ui><textEdit/></ui></field>` +
		`<field name="rico"><ui><textEdit/></ui><value><exData contentType="text/html"><body>x</body></exData></value></field>` +
		`</subform></template>`
	datos := `<xfa:datasets xmlns:xfa="http://www.xfa.org/schema/xfa-data/1.0/"><xfa:data><f>` +
		`<pais>IT</pais><nota>apunte</nota></f></xfa:data></xfa:datasets>`
	pre, post := flujoDe(`<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">`), flujoDe(`</xdp:xdp>`)
	d := xfaDinamico(t, `[(preamble) 5 0 R (template) 6 0 R (datasets) 7 0 R (postamble) 8 0 R]`,
		pre, flujoDe(plantilla), flujoDe(datos), post)
	// Sin dato, se ve el de la plantilla; con dato, el dato.
	for nombre, quiero := range map[string][2]string{
		"f.ciudad": {"Sevilla", "Sevilla"}, "f.pais": {"Italia", "España"}, "f.nota": {"apunte", ""}, "f.rico": {"", ""},
	} {
		if c := campoDe(t, d, nombre); c.Valor != quiero[0] || c.PorDefecto != quiero[1] {
			t.Errorf("%s = %q por defecto %q, quería %q y %q", nombre, c.Valor, c.PorDefecto, quiero[0], quiero[1])
		}
	}
	salida, err := RestablecerFormularioPDF(d, Restablecimiento{})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	if d2.FormularioXFA() != XFADinamico {
		t.Fatal("restablecer dejó de ser un XFA dinámico")
	}
	for nombre, quiero := range map[string]string{"f.ciudad": "Sevilla", "f.pais": "España", "f.nota": ""} {
		if c := campoDe(t, d2, nombre); c.Valor != quiero {
			t.Errorf("tras restablecer %s = %q, quería %q", nombre, c.Valor, quiero)
		}
	}
	p, _ := d2.paquetesXFA()
	if crudo := volcarXML(p.datos); !strings.Contains(crudo, "<pais>ES</pais>") {
		t.Errorf("en los datos se guarda el valor exportado, no el visible:\n%s", crudo)
	}
}
