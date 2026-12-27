// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// formularioConOcultos tiene dos campos que se ven, uno que no, una casilla en dos sitios y el
// botón que los cambia.
func formularioConOcultos(t *testing.T) []byte {
	t.Helper()
	const da = ` /DA (/Helv 10 Tf 0 g) >>`
	return formularioDe(t,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /V (Ana) /Rect [10 500 200 520] /F 4`+da,
		`<< /FT /Tx /T (pareja) /Kids [7 0 R 8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /T (nombre) /V (Luis) /Rect [10 460 200 480] /F 6`+da,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /T (nif) /V (1234) /Rect [10 420 200 440]`+da,
		`<< /FT /Btn /T (vale) /Kids [10 0 R 11 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /Rect [10 380 24 394] /F 4 >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /Rect [40 380 54 394] /F 38 >>`, // ni enseñándolo se ve
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (b) /Rect [10 300 80 320] /F 2 /MK << /CA (Vale) >> /A << /S /Named /N /Print >> >>`)
}

// Un campo oculto dice dónde está, para enseñarlo ahí, pero no entre los sitios que se pulsan.
func TestLosSitiosOcultosVanAparte(t *testing.T) {
	d := reabrir(t, formularioConOcultos(t))
	c := campoDe(t, d, "pareja.nombre")
	if len(c.Sitios) != 0 || !reflect.DeepEqual(c.Ocultos, []SitioDeCampo{{Orden: 2, Rect: [4]float64{10, 460, 200, 480}, Tamano: 10, Fuente: "Helvetica", widget: 7}}) {
		t.Errorf("oculto = %+v", c)
	}
	if c := campoDe(t, d, "vale"); len(c.Sitios) != 1 || len(c.Ocultos) != 0 {
		t.Errorf("con NoView no se vería: %+v", c)
	}
	if c := campoDe(t, d, "b"); len(c.Ocultos) != 1 || *c.Ocultos[0].Rotulo != "Vale" || c.Ocultos[0].Accion.Hace != "imprimir" {
		t.Errorf("botón oculto = %+v", c)
	}
	// Dos que se llaman igual son un campo con más sitios.
	const suelto = `<< /Type /Annot /Subtype /Widget /FT /Tx /T (x) /Rect [10 500 200 520] /F 2 >>`
	if c := campoDe(t, reabrir(t, formularioDe(t, suelto, suelto)), "x"); len(c.Ocultos) != 2 {
		t.Errorf("repetido = %+v", c)
	}
}

// Ocultar y enseñar se guarda con el relleno: cambia solo ese bit de /F, en todos los sitios.
func TestOcultarYEnsenarCampos(t *testing.T) {
	banderas := func(d *PDFDoc, nombre string) (out []int64) {
		for _, num := range d.widgetsDe(campoDe(t, d, nombre)) {
			w, _ := d.resolver(pdfRef{Num: num}).(pdfDict)
			f, _ := comoEntero(d.resolver(w["F"]))
			out = append(out, f)
		}
		return out
	}
	rellenar := func(d *PDFDoc, valores, ocultar string) (*PDFDoc, error) {
		out, err := ApplyFormOperation(d, FormOperationInput{Fields: map[string]string{"op": "rellenar", "valores": valores, "ocultar": ocultar}})
		if err != nil {
			return nil, err
		}
		return reabrir(t, out.Data), nil
	}
	d, err := rellenar(reabrir(t, formularioConOcultos(t)), `{"nombre":"Eva"}`, `{"nombre":true,"pareja.nombre":false,"vale":true,"pareja.nif":false}`)
	if err != nil {
		t.Fatal(err)
	}
	for nombre, quiero := range map[string][]int64{"nombre": {6}, "pareja.nombre": {4}, "vale": {6, 38}, "pareja.nif": {0}, "b": {2}} {
		if got := banderas(d, nombre); !reflect.DeepEqual(got, quiero) {
			t.Errorf("/F de %s = %v, quiero %v", nombre, got, quiero)
		}
	}
	if c := campoDe(t, d, "nombre"); c.Valor != "Eva" || seLeeEnLaHoja(t, d, "Eva") || !seLeeEnLaHoja(t, d, "Luis") || !seLeeEnLaHoja(t, d, "1234") {
		t.Errorf("la hoja no enseña lo que toca: %+v", c)
	}
	// Sin valores que cambiar, y de vuelta.
	if d, err = rellenar(d, `{}`, `{"nombre":false}`); err != nil {
		t.Fatal(err)
	}
	if got := banderas(d, "nombre"); !reflect.DeepEqual(got, []int64{4}) || !seLeeEnLaHoja(t, d, "Eva") {
		t.Errorf("al volver a enseñarlo, /F = %v", got)
	}
	for valores, ocultar := range map[string]string{`{}`: `{"nadie":true}`, `{"nombre":"Eva"}`: `{"nombre":"si"}`, ` {}`: ``, `{} `: `{}`} {
		if _, err := rellenar(d, valores, ocultar); err == nil {
			t.Errorf("%s con %s tenía que fallar", valores, ocultar)
		}
	}
}

// En un documento firmado, ocultar un campo es rellenarlo; no si la firma lo bloqueó, ni si el
// campo es de firma: eso se pregunta antes.
func TestOcultarCamposDeUnDocumentoFirmado(t *testing.T) {
	firmado := firmadoConFormulario(t)
	salida, err := rellenarTodo(reabrir(t, firmado), loRellenado{ocultos: map[string]bool{"nombre": true}})
	if err != nil {
		t.Fatal(err)
	}
	conservaLaFirma(t, "ocultar", firmado, salida)
	d := reabrir(t, salida)
	if f := d.VerificarFirmas(OpcionesVerificacion{})[0]; f.Cambios.Alcance != AlcanceFormulario || !reflect.DeepEqual(f.Cambios.Campos, []string{"nombre"}) {
		t.Errorf("cambios = %+v, motivos %v", f.Cambios, f.Motivos)
	}
	if c := campoDe(t, d, "nombre"); len(c.Sitios) != 0 || len(c.Ocultos) == 0 {
		t.Errorf("nombre = %+v", c)
	}

	conCerrojo, err := firmarEnCampo(t, formularioParaFirmar(t), "Cliente", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range []string{"importe", "Testigo", "Cliente"} {
		d := reabrir(t, conCerrojo)
		if _, err := rellenarTodo(d, loRellenado{ocultos: map[string]bool{nombre: true}}); !errors.Is(err, ErrInvalidaFirmas) || !strings.Contains(err.Error(), nombre) {
			t.Errorf("%s: %v", nombre, err)
		}
		d.PermitirInvalidarFirmas()
		if _, err := rellenarTodo(d, loRellenado{ocultos: map[string]bool{nombre: true}}); err != nil {
			t.Errorf("%s, con permiso: %v", nombre, err)
		}
	}
	if _, err := rellenarTodo(reabrir(t, formularioParaFirmar(t)), loRellenado{ocultos: map[string]bool{"Cliente": true}}); err != nil {
		t.Errorf("sin ninguna firma: %v", err)
	}
}

// Un PDF/A no puede llevar campos ocultos: deja de decir que lo es.
func TestOcultarUnCampoQuitaLaMarcaPDFA(t *testing.T) {
	d := pdfADePrueba(t, "2", "B", 0, false)
	base, err := AnadirCamposPDF(d, []CampoNuevo{{Pagina: 0, Nombre: "nombre", Tipo: CampoTexto, Rect: [4]float64{10, 10, 150, 35}}})
	if err != nil {
		t.Fatal(err)
	}
	salida, err := rellenarTodo(reabrir(t, base), loRellenado{ocultos: map[string]bool{"nombre": true}})
	if got := releerPDFA(t, salida, err); got != "" {
		t.Errorf("declara %q", got)
	}
}

// Los botones que nombran un campo lo siguen al cambiarle el nombre.
func TestElBotonQueOcultaSigueAlCampoRenombrado(t *testing.T) {
	d := reabrir(t, formularioConOcultos(t))
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "vale", NuevoNombre: ptr("acepto")},
		CampoCambiado{Nombre: "b", Accion: &AccionDeBoton{Hace: "ocultar", Muestra: []string{"pareja"}, Oculta: []string{"acepto", "nombre"}}},
		CampoCambiado{Nombre: "nombre", NuevoNombre: ptr("quién")})
	if a := campoDe(t, d, "b").Ocultos[0].Accion; !reflect.DeepEqual(*a, AccionDeBoton{Hace: "ocultar", Muestra: []string{"pareja.nif", "pareja.nombre"}, Oculta: []string{"acepto", "quién"}}) {
		t.Errorf("acción = %+v", a)
	}
}

// Muchos botones que ocultan los mismos campos caben en poco fichero y no en la memoria.
func TestLosNombresDeLosBotonesTienenTope(t *testing.T) {
	d := &lectorDeCampos{PDFDoc: reabrir(t, formularioConOcultos(t))}
	hide := pdfDict{"S": pdfName("Hide"), "T": pdfArray{pdfString("g"), pdfString("g")}}
	for quedan, quiero := range map[int]int{6: 4, 5: 0} {
		if n, ok := d.losDeHide(hide, map[string][]string{"g": {"g.a", "g.b"}}, &quedan); len(n) != quiero || ok != (quiero > 0) {
			t.Errorf("con %d: %v %v", quedan, n, ok)
		}
	}
}
