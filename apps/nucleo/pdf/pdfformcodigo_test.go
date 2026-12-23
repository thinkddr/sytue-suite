// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// formularioConCodigos: el de prueba con un código de cada clase, creados con sus campos.
func formularioConCodigos(t *testing.T) *PDFDoc {
	t.Helper()
	out, err := AnadirCamposPDF(formularioDePrueba(t, map[string]string{"nombre": "Ana Pérez", "acepto": "Yes"}), []CampoNuevo{
		{Tipo: CampoTexto, Nombre: "nif", Rect: [4]float64{210, 80, 290, 96}, Valor: "12345678Z"},
		{Tipo: CampoTexto, Nombre: "qr", Rect: [4]float64{300, 20, 420, 140}, Codigo: &CodigoDeCampo{Clase: "qr", Nivel: 1, Campos: []string{"nombre", "nif", "acepto"}}},
		{Tipo: CampoTexto, Nombre: "banda", Rect: [4]float64{20, 200, 320, 280}, Codigo: &CodigoDeCampo{Clase: "pdf417", Nivel: 4, Campos: []string{"nif"}, SinNombres: true}},
		{Tipo: CampoTexto, Nombre: "fijo", Rect: [4]float64{440, 20, 500, 80}, Codigo: &CodigoDeCampo{Clase: "datamatrix", Texto: "Lote 7"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// dibujaElCodigo mira que lo que se ve del campo sea, trazo a trazo, el código de ese texto.
func dibujaElCodigo(t *testing.T, d *PDFDoc, nombre, texto string) {
	t.Helper()
	campo := campoDe(t, d, nombre)
	if campo.Valor != texto {
		t.Errorf("%s vale %q, quería %q", nombre, campo.Valor, texto)
	}
	for _, s := range campo.Sitios {
		w, _ := d.resolver(pdfRef{Num: s.widget}).(pdfDict)
		ancho, alto := s.Rect[2]-s.Rect[0], s.Rect[3]-s.Rect[1]
		if s.Giro%180 != 0 {
			ancho, alto = alto, ancho
		}
		var b strings.Builder
		campo.Codigo.dibujar(&b, texto, ancho, alto)
		if visto := aparienciaDe(t, d, w); b.Len() < 100 || !strings.Contains(visto, b.String()) || strings.Contains(visto, "Tj") {
			t.Errorf("%s no dibuja el código de %q", nombre, texto)
		}
	}
}

func aparienciaDe(t *testing.T, d *PDFDoc, w pdfDict) string {
	t.Helper()
	ap, _ := d.resolver(w["AP"]).(pdfDict)
	n, _ := d.resolver(ap["N"]).(*pdfStream)
	if n == nil {
		t.Fatal("sin apariencia")
	}
	datos, err := d.datosDeFlujo(n)
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

// El código nace dibujado y sigue a los campos de los que sale: se rellenen aquí, en un
// firmado o en otro lector.
func TestElCodigoSigueASusCampos(t *testing.T) {
	d := formularioConCodigos(t)
	dibujaElCodigo(t, d, "qr", "nombre\tnif\tacepto\nAna Pérez\t12345678Z\tYes")
	dibujaElCodigo(t, d, "banda", "12345678Z")
	dibujaElCodigo(t, d, "fijo", "Lote 7")
	if c := campoDe(t, d, "qr"); !c.SoloLectura || !c.Calculado || c.Cuenta != nil || !slices.Equal(c.Codigo.Campos, []string{"nombre", "nif", "acepto"}) || c.Codigo.Nivel != 1 || c.Codigo.SinNombres {
		t.Errorf("el QR se lee como %+v, %+v", c, c.Codigo)
	}
	if c := campoDe(t, d, "fijo"); c.Codigo.Texto != "Lote 7" || c.Codigo.Clase != "datamatrix" || c.Calculado {
		t.Errorf("el fijo se lee como %+v", c.Codigo)
	}

	rellenar := func(d *PDFDoc) {
		t.Helper()
		out, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Eva\tdos\nlíneas", "acepto": ""})
		if err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, out)
		dibujaElCodigo(t, d, "qr", "nombre\tnif\tacepto\nEva dos líneas\t12345678Z\t")
		dibujaElCodigo(t, d, "banda", "12345678Z")
		dibujaElCodigo(t, d, "fijo", "Lote 7")
	}
	rellenar(d)
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	rellenar(reabrir(t, firmado))

	// Al restablecer el formulario, el de texto fijo se queda.
	out, err := RestablecerFormularioPDF(d, Restablecimiento{})
	if err != nil {
		t.Fatal(err)
	}
	dibujaElCodigo(t, reabrir(t, out), "fijo", "Lote 7")
}

func TestCambiarUnCodigo(t *testing.T) {
	d := formularioConCodigos(t)
	pmd := func(d *PDFDoc, nombre string) pdfDict {
		w, _ := d.resolver(pdfRef{Num: campoDe(t, d, nombre).Sitios[0].widget}).(pdfDict)
		return d.pmdDe(w)
	}
	if p := pmd(d, "qr"); p["Symbology"] != pdfName("QRCode") || fmt.Sprint(p["ECC"], p["XSymWidth"], p["Resolution"], p["Type"], p["Version"]) != "1 12 300PaperMetaData1" {
		t.Errorf("/PMD = %v", p)
	}

	// De clase y de nivel; de lo que lleva; y con otro nombre un campo suyo.
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "qr", Codigo: &CodigoDeCampo{Clase: "pdf417", Nivel: 5, Campos: []string{"nif"}}})
	dibujaElCodigo(t, d, "qr", "nif\n12345678Z")
	if p := pmd(d, "qr"); p["Symbology"] != pdfName("PDF417") || fmt.Sprint(p["ECC"]) != "5" || p["nCodeWordCol"] == nil {
		t.Errorf("/PMD = %v", p)
	}
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "nif", NuevoNombre: new("dni")})
	dibujaElCodigo(t, d, "qr", "dni\n12345678Z")

	// Más grande, y girado.
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "fijo", Rect: &[4]float64{440, 20, 560, 140}})
	dibujaElCodigo(t, d, "fijo", "Lote 7")
	if p := pmd(d, "fijo"); fmt.Sprintf("%.3f %v", p["Width"], p["XSymWidth"]) != "1.667 31" {
		t.Errorf("/PMD = %v", p)
	}

	// Una copia es otro código igual; y sin el campo del que salía, sale de los que queden.
	out, err := DuplicarCamposPDF(d, []CampoDuplicado{{Nombre: "qr"}})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	dibujaElCodigo(t, d, "qr_2", "dni\n12345678Z")
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "qr", Codigo: &CodigoDeCampo{Clase: "qr", Campos: []string{"dni", "nombre"}}})
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "dni", Borrar: true})
	dibujaElCodigo(t, d, "qr", "nombre\nAna Pérez")

	// Y se aplana como lo que es: un dibujo.
	out, err = AplanarFormularioPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(reabrir(t, out).CamposDelFormulario()); n != 0 {
		t.Errorf("aplanado quedan %d campos", n)
	}
}

// En una página girada, el código también va derecho y llena su hueco.
func TestUnCodigoEnUnaPaginaGirada(t *testing.T) {
	d := docDePrueba(t, "x")
	d.paginas[0].Rotacion = 90
	campos := []CampoNuevo{{Tipo: CampoTexto, Nombre: "c", Rect: [4]float64{20, 20, 80, 320}, Codigo: &CodigoDeCampo{Clase: "pdf417", Nivel: 2, Texto: "de lado"}}}
	out, err := AnadirCamposPDF(d, campos)
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	dibujaElCodigo(t, d, "c", "de lado")
	if s := campoDe(t, d, "c").Sitios[0]; s.Giro != 90 {
		t.Errorf("giro = %d", s.Giro)
	}
}

func TestCodigosQueNoValen(t *testing.T) {
	d := formularioConCodigos(t)
	for _, c := range []struct {
		campo  string
		codigo CodigoDeCampo
	}{
		{"nif", CodigoDeCampo{Clase: "aztec"}},
		{"acepto", CodigoDeCampo{Clase: "qr"}},
		{"nif", CodigoDeCampo{Clase: "qr", Nivel: 4}},
		{"nif", CodigoDeCampo{Clase: "datamatrix", Nivel: 1}},
		{"nif", CodigoDeCampo{Clase: "qr", Campos: []string{"no está"}}},
		{"qr", CodigoDeCampo{Clase: "qr", Campos: []string{"nif", "qr"}}},
	} {
		if _, err := CambiarCamposPDF(d, []CampoCambiado{{Nombre: c.campo, Codigo: &c.codigo}}); err == nil {
			t.Errorf("%s con %+v tenía que fallar", c.campo, c.codigo)
		}
	}
	if _, err := CambiarCamposPDF(d, []CampoCambiado{{Nombre: "qr", Codigo: &CodigoDeCampo{Clase: "qr", Campos: []string{"qr"}}}}); !errors.Is(err, ErrCuentaEnCirculo) {
		t.Errorf("un código de sí mismo: %v", err)
	}
}

// Lo que no cabe no se dibuja a medias, y se dice; y lo que sale diminuto, también.
func TestElCodigoQueNoCabe(t *testing.T) {
	d := formularioConCodigos(t)
	avisos := func(d *PDFDoc) map[string]string {
		r, err := ApplyFormOperation(d, FormOperationInput{Fields: map[string]string{"op": "leer"}})
		if err != nil {
			t.Fatal(err)
		}
		var leido struct{ Campos []CampoFormulario }
		if err = json.Unmarshal(r.Data, &leido); err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, c := range leido.Campos {
			if c.Codigo != nil {
				out[c.Nombre] = c.Codigo.Aviso
			}
		}
		for _, c := range Summary(d, time.Second)["campos"].([]CampoFormulario) {
			if c.Codigo != nil && c.Codigo.Aviso != out[c.Nombre] {
				t.Errorf("el resumen dice de %s %q, y leer %q", c.Nombre, c.Codigo.Aviso, out[c.Nombre])
			}
		}
		return out
	}
	if got := fmt.Sprint(avisos(d)); got != "map[banda: fijo: qr:]" {
		t.Errorf("avisos = %s", got)
	}
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "fijo", Codigo: &CodigoDeCampo{Clase: "qr", Texto: strings.Repeat("x", 600)}},
		CampoCambiado{Nombre: "banda", Codigo: &CodigoDeCampo{Clase: "datamatrix", Texto: strings.Repeat("x", 2000)}})
	if got := fmt.Sprint(avisos(d)); got != "map[banda:no-cabe fijo:pequeno qr:]" {
		t.Errorf("avisos = %s", got)
	}
	w, _ := d.resolver(pdfRef{Num: campoDe(t, d, "banda").Sitios[0].widget}).(pdfDict)
	if visto := aparienciaDe(t, d, w); strings.Contains(visto, "Tj") || strings.Count(visto, " re\n") > 1 {
		t.Errorf("dibuja algo: %.200s", visto)
	}
}

// Un código de otro programa lleva su propio guion: se le puede cambiar el aspecto sin tocarlo.
func TestElCodigoDeOtroPrograma(t *testing.T) {
	d := formularioConCodigos(t)
	campo := campoDe(t, d, "qr")
	dict, _ := d.resolver(pdfRef{Num: campo.objeto}).(pdfDict)
	aa, _ := d.resolver(dict["AA"]).(pdfDict)
	const suyo = `event.value = otraFuncion("nombre");`
	aa["C"] = accionJS(suyo)
	d = reabrir(t, reescritoDe(t, d))
	c := campoDe(t, d, "qr")
	if !c.Codigo.Ajeno || c.Codigo.Texto != campo.Valor {
		t.Fatalf("se lee como %+v", c.Codigo)
	}
	cambio := *c.Codigo
	cambio.Clase, cambio.Nivel = "datamatrix", 0
	d = cambiarCampos(t, d, CampoCambiado{Nombre: "qr", Codigo: &cambio})
	if c := campoDe(t, d, "qr"); c.calculo != suyo || c.Valor != campo.Valor || c.Codigo.Clase != "datamatrix" {
		t.Errorf("queda %q, %q y %+v", c.calculo, c.Valor, c.Codigo)
	}
}

// La corrección que trae el PDF puede no existir: vale la más alta de su código.
func TestElNivelDeUnPMDAjeno(t *testing.T) {
	for _, c := range []struct{ trae, quiero int64 }{{9, 3}, {-1, 0}, {2, 2}} {
		if q, ok := codigoDePMD(pdfDict{"Symbology": pdfName("QRCode"), "ECC": c.trae}); !ok || int64(q.Nivel) != c.quiero {
			t.Errorf("/ECC %d se lee como %+v", c.trae, q)
		}
	}
}

func reescritoDe(t *testing.T, d *PDFDoc) []byte {
	t.Helper()
	otro, err := d.reescrito()
	if err != nil {
		t.Fatal(err)
	}
	return otro.buf
}

// Los nombres van en el guion entre comillas y vuelven como eran.
func TestElGuionDeUnCodigo(t *testing.T) {
	campos := []string{`con "comillas" \ y `, "año.mes", "Off", "日本"}
	for _, sin := range []bool{false, true} {
		q := CodigoDeCampo{Clase: "qr", Campos: campos, SinNombres: sin}
		got, sinNombres, ok := camposDelCodigo(conNombreEnGuion(q.guion(), "Off", "On"))
		if !ok || sinNombres != sin || !slices.Equal(got, []string{campos[0], campos[1], "On", campos[3]}) {
			t.Errorf("sin nombres %v: %q %v %v", sin, got, sinNombres, ok)
		}
	}
	if _, ok := textoDelCodigo(`AFSimple_Calculate("SUM", new Array ("a"));`, nil); ok {
		t.Error("una suma no es un código")
	}
}
