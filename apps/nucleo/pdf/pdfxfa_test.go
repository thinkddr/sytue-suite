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

const plantillaXFA = `<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/">
<?formServer defaultPDFRenderFormat acrobat10.0dynamic?>
<subform name="form1" layout="tb">
  <pageSet><pageArea name="P1"><field name="noEsUnCampoDeDatos"/></pageArea></pageSet>
  <subform>
    <field name="nombre" access="open"><ui><textEdit/></ui><assist><toolTip>Nombre y apellidos</toolTip></assist>
      <validate nullTest="error"/><value><text maxChars="40"/></value></field>
    <draw name="rotulo"><value><text>Datos</text></value></draw>
  </subform>
  <subform name="direccion">
    <field name="via"><ui><textEdit multiLine="1"/></ui></field>
    <field name="pais"><ui><choiceList/></ui>
      <items><text>Italia</text><text>Francia</text></items>
      <items save="1" presence="hidden"><text>IT</text><text>FR</text></items></field>
  </subform>
  <subform name="linea"><field name="importe"><ui><numericEdit/></ui></field></subform>
  <subform name="linea"><field name="importe"><ui><numericEdit/></ui></field></subform>
  <field name="acepto"><ui><checkButton/></ui><items><text>S</text><text>N</text></items></field>
  <exclGroup name="pago">
    <field name="a"><ui><checkButton shape="round"/></ui><items><text>tarjeta</text></items><caption><value><text>Con tarjeta</text></value></caption></field>
    <field name="b"><ui><checkButton shape="round"/></ui><items><text>efectivo</text></items></field>
  </exclGroup>
  <field name="enviar"><ui><button/></ui></field>
  <field name="soloEnPantalla"><bind match="none"/><ui><textEdit/></ui></field>
  <field name="conEnlace"><bind match="dataRef" ref="$.direccion.cp"/><ui><textEdit/></ui></field>
  <field name="bloqueado" access="readOnly"><ui><textEdit/></ui></field>
</subform>
</template>`

const datosXFA = `<xfa:datasets xmlns:xfa="http://www.xfa.org/schema/xfa-data/1.0/"><xfa:data><form1><!--c-->` +
	`<nombre>Ana &amp; Luis</nombre><direccion><pais>FR</pais><cp>41001</cp></direccion>` +
	`<linea><importe>1</importe></linea><linea><importe>2</importe></linea><acepto>S</acepto><pago>efectivo</pago>` +
	`<ajeno xmlns:o="urn:otro" o:attr="x">no se toca</ajeno></form1></xfa:data></xfa:datasets>`

func flujoDe(s string) string {
	return fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(s), s)
}

// xfaDinamico arma un PDF cuyo formulario es solo XFA: una página de «espere» y
// los paquetes. `xfa` es el valor de /XFA y `extra`, los objetos desde el 5.
func xfaDinamico(t *testing.T, xfa string, extra ...string) *PDFDoc {
	t.Helper()
	objs := append([]string{
		`<< /Type /Catalog /Pages 2 0 R /NeedsRendering true /AcroForm << /Fields [] /XFA ` + xfa + ` >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}, extra...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

func enPaquetes(t *testing.T, conDatos bool) *PDFDoc {
	t.Helper()
	pre, post := flujoDe(`<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">`), flujoDe(`</xdp:xdp>`)
	if conDatos {
		return xfaDinamico(t, `[(preamble) 5 0 R (template) 6 0 R (datasets) 7 0 R (postamble) 8 0 R]`,
			pre, flujoDe(plantillaXFA), flujoDe(datosXFA), post)
	}
	return xfaDinamico(t, `[(preamble) 5 0 R (template) 6 0 R (postamble) 7 0 R]`, pre, flujoDe(plantillaXFA), post)
}

// Un XFA dinámico se LEE: sus campos son los de la plantilla y sus valores, los
// del paquete de datos. Antes el formulario salía vacío.
func TestXFADinamicoSeLee(t *testing.T) {
	d := enPaquetes(t, true)
	campos := d.CamposDelFormulario()
	nombres := make([]string, 0, len(campos))
	for _, c := range campos {
		nombres = append(nombres, c.Nombre+"="+c.Valor)
	}
	quiero := []string{
		"form1.nombre=Ana & Luis", "form1.direccion.via=", "form1.direccion.pais=Francia",
		"form1.linea.importe=1", "form1.linea[1].importe=2", "form1.acepto=S", "form1.pago=efectivo",
		"form1.direccion.cp=41001", "form1.bloqueado=",
	}
	if !slices.Equal(nombres, quiero) {
		t.Fatalf("campos:\n %v\nquería:\n %v", nombres, quiero)
	}
	c := campoDe(t, d, "form1.nombre")
	if c.Etiqueta != "Nombre y apellidos" || !c.Obligatorio || c.MaxLongitud != 40 || c.Tipo != CampoTexto {
		t.Errorf("nombre = %+v", c)
	}
	if c := campoDe(t, d, "form1.direccion.pais"); c.Tipo != CampoDesplegable || !slices.Equal(c.Opciones, []string{"Italia", "Francia"}) {
		t.Errorf("pais = %+v", c)
	}
	if c := campoDe(t, d, "form1.pago"); c.Tipo != CampoOpcion || !slices.Equal(c.Opciones, []string{"Con tarjeta", "efectivo"}) {
		t.Errorf("pago = %+v", c)
	}
	if c := campoDe(t, d, "form1.direccion.via"); !c.VariasLineas {
		t.Error("via no sale como de varias líneas")
	}
	if c := campoDe(t, d, "form1.bloqueado"); !c.SoloLectura {
		t.Error("bloqueado no sale como de solo lectura")
	}
}

// Rellenar escribe en el paquete de datos lo que se GUARDA (el valor exportado,
// el de la casilla), deja lo demás como estaba —con sus espacios de nombres— y
// el documento sigue siendo el mismo XFA dinámico.
func TestXFADinamicoSeRellena(t *testing.T) {
	salida, err := RellenarFormularioPDF(enPaquetes(t, true), map[string]string{
		"form1.nombre": "Ñu <1>", "form1.direccion.pais": "Italia", "form1.linea[1].importe": "7,5",
		"form1.acepto": "", "form1.pago": "Con tarjeta", "form1.direccion.via": "Calle A\n2.º",
	})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	if d2.FormularioXFA() != XFADinamico {
		t.Fatalf("ya no es un XFA dinámico: %q", d2.FormularioXFA())
	}
	for nombre, quiero := range map[string]string{
		"form1.nombre": "Ñu <1>", "form1.direccion.pais": "Italia", "form1.linea.importe": "1", "form1.linea[1].importe": "7,5",
		"form1.acepto": "", "form1.pago": "Con tarjeta", "form1.direccion.via": "Calle A\n2.º", "form1.direccion.cp": "41001",
	} {
		if c := campoDe(t, d2, nombre); c.Valor != quiero {
			t.Errorf("%s = %q, quería %q", nombre, c.Valor, quiero)
		}
	}
	p, ok := d2.paquetesXFA()
	if !ok || p.datos == nil {
		t.Fatal("la salida no trae sus paquetes")
	}
	crudo := volcarXML(p.datos)
	for _, trozo := range []string{
		`<xfa:datasets xmlns:xfa="http://www.xfa.org/schema/xfa-data/1.0/">`, `<pais>IT</pais>`, `<acepto>N</acepto>`,
		`<pago>tarjeta</pago>`, `<nombre>Ñu &lt;1&gt;</nombre>`, `<ajeno xmlns:o="urn:otro" o:attr="x">no se toca</ajeno>`, `<!--c-->`,
	} {
		if !strings.Contains(crudo, trozo) {
			t.Errorf("en los datos falta %s:\n%s", trozo, crudo)
		}
	}
	if _, err := RellenarFormularioPDF(enPaquetes(t, true), map[string]string{"form1.soloEnPantalla": "x"}); err == nil {
		t.Error("un campo que no guarda dato no se puede rellenar")
	}
}

// Sin paquete de datos (un impreso en blanco recién diseñado) se crea, y va
// delante del cierre del XDP, que es donde lo espera un lector.
func TestXFADinamicoSinDatosLosEstrena(t *testing.T) {
	d := enPaquetes(t, false)
	if c := campoDe(t, d, "form1.nombre"); c.Valor != "" {
		t.Fatalf("nombre = %q", c.Valor)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"form1.linea[1].importe": "9"})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	if c := campoDe(t, d2, "form1.linea[1].importe"); c.Valor != "9" {
		t.Errorf("importe = %q", c.Valor)
	}
	lista, _ := d2.resolver(d2.formulario()["XFA"]).(pdfArray)
	var orden []string
	for i := 0; i+1 < len(lista); i += 2 {
		s, _ := d2.resolver(lista[i]).(pdfString)
		orden = append(orden, string(s))
	}
	if !slices.Equal(orden, []string{"preamble", "template", "datasets", "postamble"}) {
		t.Errorf("paquetes = %v", orden)
	}
}

// El /XFA también puede ser un único flujo con el XDP entero.
func TestXFADinamicoEnUnSoloFlujo(t *testing.T) {
	xdp := `<?xml version="1.0" encoding="UTF-8"?><xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">` + plantillaXFA + datosXFA + `</xdp:xdp>`
	d := xfaDinamico(t, `5 0 R`, flujoDe(xdp))
	if c := campoDe(t, d, "form1.direccion.pais"); c.Valor != "Francia" {
		t.Fatalf("pais = %q", c.Valor)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"form1.direccion.pais": "Italia"})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	if c := campoDe(t, d2, "form1.direccion.pais"); c.Valor != "Italia" {
		t.Errorf("pais = %q", c.Valor)
	}
	if len(d2.CamposDelFormulario()) != len(d.CamposDelFormulario()) {
		t.Error("la plantilla no ha sobrevivido a la reescritura del XDP")
	}
}

// Una plantilla que no se entiende sigue diciendo que es un XFA dinámico, y un
// XML desmedido no se intenta.
func TestXFADinamicoQueNoSeEntiende(t *testing.T) {
	d := xfaDinamico(t, `[(template) 5 0 R]`, flujoDe(`<template><subform name="f"><draw name="x"/></subform></template>`))
	if len(d.CamposDelFormulario()) != 0 {
		t.Error("una plantilla sin campos no tiene campos")
	}
	if _, err := rellenarXFA(d, map[string]string{"f.x": "1"}); !errors.Is(err, ErrXFADinamico) {
		t.Errorf("err = %v", err)
	}
	hondo := strings.Repeat("<a>", maxFondoXFA+5)
	if _, err := leerXML([]byte(hondo)); err == nil {
		t.Error("un XML más hondo que el tope tiene que rechazarse")
	}
}

func volcarXML(n *nodoXML) string {
	var b bytes.Buffer
	n.escribir(&b)
	return b.String()
}
