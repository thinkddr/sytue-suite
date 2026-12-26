// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

// Lo que se puede añadir después de firmar sin que sea un cambio del documento.
// Salió de comparar el verificador con pyHanko sobre revisiones generadas
// (architecture.md#pdf-revisiones-admitidas).

// sellarSinComprobar anexa un sello de documento sin mirar las certificaciones,
// que SellarDocumentoPDF sí mira: es lo que haría otra herramienta.
func sellarSinComprobar(t *testing.T, e escenario, pdf []byte, rect [4]float64) []byte {
	t.Helper()
	d := reabrir(t, pdf)
	d.PermitirInvalidarFirmas()
	h, err := huecoIncremental(d, OpcionesFirma{selloDeDocumento: true, Fecha: time.Now().UTC(), Rect: rect})
	if err != nil {
		t.Fatal(err)
	}
	token, err := e.sello(t, time.Now())(h.resumen())
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.incrustar(token)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// conFormulario devuelve, para anexar, el catálogo o el /AcroForm (el que lo
// lleve) con `cambiar` aplicado al formulario.
func conFormulario(t *testing.T, d *PDFDoc, cambiar func(pdfDict)) map[int]string {
	t.Helper()
	raiz, _ := d.trailer["Root"].(pdfRef)
	cat, _ := d.resolver(raiz).(pdfDict)
	if ref, ok := cat["AcroForm"].(pdfRef); ok {
		af, _ := d.resolver(ref).(pdfDict)
		af = copiaLlana(af)
		cambiar(af)
		return map[int]string{ref.Num: string(serializarSinCifrar(objetoSalida{valor: af}))}
	}
	af, _ := d.resolver(cat["AcroForm"]).(pdfDict)
	af = copiaLlana(af)
	cambiar(af)
	cat = copiaLlana(cat)
	cat["AcroForm"] = af
	return map[int]string{raiz.Num: string(serializarSinCifrar(objetoSalida{valor: cat}))}
}

// conCampoDeFirmaVacio anexa un campo de firma sin firmar en la primera página.
func conCampoDeFirmaVacio(t *testing.T, pdf []byte, rect string) []byte {
	t.Helper()
	d := reabrir(t, pdf)
	tam, _ := comoEntero(d.trailer["Size"])
	nuevo := int(tam)
	pag := d.paginas[0]
	objs := conFormulario(t, d, func(af pdfDict) {
		af["Fields"] = append(arrayResuelto(d, af["Fields"]), pdfRef{Num: nuevo})
	})
	pagina := copiaLlana(pag.dict)
	pagina["Annots"] = append(arrayResuelto(d, pag.dict["Annots"]), pdfRef{Num: nuevo})
	objs[pag.num] = string(serializarSinCifrar(objetoSalida{valor: pagina}))
	objs[nuevo] = fmt.Sprintf("<< /Type /Annot /Subtype /Widget /FT /Sig /T (Siguiente) /F 4 /Rect %s /P %d 0 R >>", rect, pag.num)
	return anexarObjetos(t, pdf, objs)
}

// Una certificación /P 1 admite después el /DSS y los sellos de documento, que
// ISO 32000-2 (§12.8.2.2) y PAdES no cuentan como cambio, y lo que no se pinta:
// otro XMP y una /Version mayor. pyHanko admite lo mismo. No admite un sello con
// recuadro, que dibuja en la página, ni un /NeedAppearances, que hace redibujar
// los campos (pyHanko sí). CertiPDF, al escribir, sigue sin sellar tras /P 1.
//
// VISTO EN ROJO: sin `soloSellos` en altaAdmitida, el sello con recuadro sale
// admitido; sin la regla de /Version, «XMP y versión» rompe la certificación.
func TestTrasCertificarP1SeAdmitenSellosDeDocumento(t *testing.T) {
	e := nuevoEscenario(t)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	cert := firmarPara(t, docDePrueba(t, "contrato"), ana, nil, func(o *OpcionesFirma) { o.Bloquear = true })
	if _, err := SellarDocumentoPDF(reabrir(t, cert), e.sello(t, time.Now())); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("sellar tras /P 1: err = %v; quería ErrInvalidaFirmas", err)
	}
	d := reabrir(t, cert)
	raiz, _ := d.trailer["Root"].(pdfRef)
	tam, _ := comoEntero(d.trailer["Size"])
	xmp := "<x:xmpmeta xmlns:x=\"adobe:ns:meta/\"/>"
	catalogo, _ := d.resolver(raiz).(pdfDict)
	conXMP := copiaLlana(catalogo)
	conXMP["Version"], conXMP["Metadata"] = pdfName("2.0"), pdfRef{Num: int(tam)}
	conDSS, err := AnadirValidacionPDF(reabrir(t, cert), MaterialValidacion{})
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		nombre string
		pdf    []byte
		vale   bool
	}{
		{"sello de documento", sellarSinComprobar(t, e, cert, [4]float64{}), true},
		{"DSS y sello de documento", sellarSinComprobar(t, e, conDSS, [4]float64{}), true},
		{"sello con recuadro", sellarSinComprobar(t, e, cert, [4]float64{80, 200, 300, 260}), false},
		{"XMP y versión", anexarObjetos(t, cert, map[int]string{
			raiz.Num: string(serializarSinCifrar(objetoSalida{valor: conXMP})),
			int(tam): fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(xmp), xmp),
		}), true},
		{"NeedAppearances", anexarObjetos(t, cert, conFormulario(t, d, func(af pdfDict) { af["NeedAppearances"] = true })), false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			fs := verificar(t, c.pdf, e.opciones(time.Now()))
			f := fs[0]
			if c.vale != (f.Veredicto == VeredictoValida) || c.vale == slices.Contains(f.Motivos, MotivoCertificacion) {
				t.Errorf("certificación %s %v", f.Veredicto, f.Motivos)
			}
			if s := fs[len(fs)-1]; len(fs) > 1 && (s.Tipo != "sello_documento" || s.Veredicto != VeredictoValida) {
				t.Errorf("el sello: %s %s %v", s.Tipo, s.Veredicto, s.Motivos)
			}
		})
	}
}

// Un campo de firma vacío añadido después prepara el sitio de la firma
// siguiente. Si no se ve, no cambia nada, y se admite tras una firma corriente y
// tras /P 2 o /P 3, como en pyHanko. Si se ve, su dibujo podría tapar la página
// sin firmar nada: es un cambio (pyHanko lo admite tras una firma corriente). Y
// tras /P 1 no se admite ninguno, aunque pyHanko sí: la norma no lo exime.
//
// VISTO EN ROJO: sin la rama del campo vacío en altaAdmitida, el invisible sale
// como cambio; con ella sin `!k.firmaQueTapa(x)`, el visible sale admitido.
func TestCampoDeFirmaVacioQueNoSeVe(t *testing.T) {
	e := nuevoEscenario(t)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	for _, p := range []int{0, 1, 2, 3} {
		cert := firmarPara(t, docDePrueba(t, "contrato"), ana, nil, func(o *OpcionesFirma) { o.Bloquear, o.permisos = p > 0, p })
		for _, c := range []struct {
			nombre, rect string
			vale         bool
		}{
			{"invisible", "[0 0 0 0]", p != 1},
			{"visible", "[80 200 300 260]", false},
		} {
			t.Run(fmt.Sprintf("P%d/%s", p, c.nombre), func(t *testing.T) {
				f := unaFirma(t, verificar(t, conCampoDeFirmaVacio(t, cert, c.rect), e.opciones(time.Now())))
				if c.vale != (f.Veredicto == VeredictoValida) {
					t.Errorf("%s %v, alcance %s", f.Veredicto, f.Motivos, f.Cambios.Alcance)
				}
			})
		}
	}
}

// Al rellenar un formulario firmado se puede cambiar, además del valor y su
// dibujo, lo que solo decide cómo se dibuja (/DA, /Q, /F) y los bits de estado de
// /Ff: solo lectura, obligatorio, no exportar, que es como queda un campo
// bloqueado. Es lo que admite pyHanko. Los bits que cambian la clase del campo,
// /MK o las acciones, no.
//
// VISTO EN ROJO: sin "DA", "Q", "F" y "Ff" en esRelleno, las cinco primeras salen
// como cambio; con "Ff": cualquiera, «varias líneas» sale admitido.
func TestRellenoQueSoloCambiaComoSeDibuja(t *testing.T) {
	e := nuevoEscenario(t)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	conCampo, err := AnadirCamposPDF(docDePrueba(t, "contrato"), []CampoNuevo{
		{Tipo: CampoTexto, Nombre: "nombre", Rect: [4]float64{80, 300, 280, 324}, Valor: "Ana"},
	})
	if err != nil {
		t.Fatal(err)
	}
	firmado := firmarPara(t, reabrir(t, conCampo), ana, nil)
	d := reabrir(t, firmado)
	campo := 0
	for num := range d.xref {
		if dict, ok := d.resolver(pdfRef{Num: num}).(pdfDict); ok && dict["FT"] == pdfName("Tx") {
			campo = num
		}
	}
	if campo == 0 {
		t.Fatal("no está el campo")
	}
	original, _ := d.resolver(pdfRef{Num: campo}).(pdfDict)
	for _, c := range []struct {
		nombre string
		clave  pdfName
		valor  pdfObj
		vale   bool
	}{
		{"otro /DA", "DA", pdfString("/Helv 20 Tf 1 0 0 rg"), true},
		{"otro /Q", "Q", int64(1), true},
		{"oculto", "F", int64(6), true},
		{"solo lectura", "Ff", int64(1), true},
		{"solo lectura y obligatorio", "Ff", int64(3), true},
		{"varias líneas", "Ff", int64(4096), false},
		{"otro /MK", "MK", pdfDict{"BG": pdfArray{int64(1), int64(0), int64(0)}}, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			nuevo := copiaLlana(original)
			nuevo[c.clave] = c.valor
			f := unaFirma(t, verificar(t, anexarRevision(t, firmado, campo, string(serializarSinCifrar(objetoSalida{valor: nuevo}))),
				e.opciones(time.Now())))
			if c.vale != !slices.Contains(f.Motivos, MotivoCambios) || c.vale != slices.Contains(f.Motivos, MotivoFormularioRelleno) {
				t.Errorf("%s %v", f.Veredicto, f.Motivos)
			}
		})
	}
}
