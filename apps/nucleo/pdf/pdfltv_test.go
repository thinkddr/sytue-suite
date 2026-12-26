// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"
)

// firmadoParaLTV: un documento firmado por un firmante de una CA que sabe emitir
// CRL, con sello de tiempo, y lo necesario para verificarlo.
func firmadoParaLTV(t *testing.T) (pdf []byte, e escenario, crl func(...*big.Int) []byte) {
	t.Helper()
	e = nuevoEscenario(t)
	e.firmantes = autoridadConCRL(t, "CA de firmantes de prueba")
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	pdf = firmarPara(t, docDePrueba(t, "contrato"), id, e.sello(t, time.Now()))
	crl = func(revocados ...*big.Int) []byte {
		return escenarioLegado{}.crl(t, e.firmantes, revocados...)
	}
	return pdf, e, crl
}

func TestAnadirValidacionDejaLaRevocacionDentro(t *testing.T) {
	pdf, e, crl := firmadoParaLTV(t)
	if f := unaFirma(t, verificar(t, pdf, e.opciones(time.Now()))); f.Revocacion != "" {
		t.Fatalf("antes de añadir LTV la revocación tendría que estar sin decidir: %q", f.Revocacion)
	}
	doc, err := LeerPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	con, err := AnadirValidacionPDF(doc, MaterialValidacion{CRLs: [][]byte{crl(big.NewInt(424242))}})
	if err != nil {
		t.Fatalf("AnadirValidacionPDF: %v", err)
	}
	if !bytes.HasPrefix(con, pdf) {
		t.Fatal("se reescribió el documento firmado; tenía que anexarse")
	}
	f := unaFirma(t, verificar(t, con, e.opciones(time.Now())))
	if f.Veredicto != VeredictoValida || f.Revocacion != RevocacionVigente {
		t.Fatalf("tras añadir LTV: veredicto=%s motivos=%v revocacion=%q", f.Veredicto, f.Motivos, f.Revocacion)
	}

	d2, err := LeerPDF(con)
	if err != nil {
		t.Fatal(err)
	}
	raiz, _ := d2.resolver(d2.trailer["Root"]).(pdfDict)
	dss, _ := d2.resolver(raiz["DSS"]).(pdfDict)
	vri, _ := d2.resolver(dss["VRI"]).(pdfDict)
	if len(vri) != 1 {
		t.Fatalf("/VRI = %v; quería una entrada por firma", vri)
	}
	for clave, v := range vri {
		if len(clave) != 40 || strings.ToUpper(string(clave)) != string(clave) {
			t.Errorf("la clave del /VRI tiene que ser un SHA-1 en hexadecimal y mayúsculas: %q", clave)
		}
		entrada, _ := d2.resolver(v).(pdfDict)
		if len(arrayResuelto(d2, entrada["Cert"])) < 2 || len(arrayResuelto(d2, entrada["CRL"])) != 1 {
			t.Errorf("la entrada del /VRI no lleva su cadena y su CRL: %v", entrada)
		}
	}
	// Los certificados de la firma y los del sello van en /Certs: firmante, CA,
	// TSA y la CA de la TSA.
	if n := len(arrayResuelto(d2, dss["Certs"])); n < 4 {
		t.Errorf("/Certs = %d; quería la cadena de la firma y la del sello", n)
	}
	ext, _ := d2.resolver(raiz["Extensions"]).(pdfDict)
	if _, ok := ext["ESIC"]; !ok {
		t.Error("falta la extensión /ESIC que declara PAdES B-LT")
	}

	// Un segundo /DSS se FUSIONA con el primero: lo mismo no se repite y una
	// revocación nueva se suma.
	con2, err := AnadirValidacionPDF(d2, MaterialValidacion{CRLs: arrayDeFlujos(t, d2, dss["CRLs"])})
	if err != nil {
		t.Fatal(err)
	}
	d3, err := LeerPDF(con2)
	if err != nil {
		t.Fatal(err)
	}
	raiz3, _ := d3.resolver(d3.trailer["Root"]).(pdfDict)
	dss3, _ := d3.resolver(raiz3["DSS"]).(pdfDict)
	if a, b := len(arrayResuelto(d2, dss["CRLs"])), len(arrayResuelto(d3, dss3["CRLs"])); a != b {
		t.Errorf("fusionar duplicó las CRL: %d → %d", a, b)
	}
}

// Una revocación anexada como LTV que dice «revocado» se tiene en cuenta: añadir
// LTV no es una forma de blanquear una firma.
func TestAnadirValidacionConLaFirmaRevocada(t *testing.T) {
	pdf, e, crl := firmadoParaLTV(t)
	doc, _ := LeerPDF(pdf)
	var serie *big.Int
	for _, c := range doc.firmasParaLTV()[0].cadena {
		if c.Subject.CommonName == "Ana" {
			serie = c.SerialNumber
		}
	}
	con, err := AnadirValidacionPDF(doc, MaterialValidacion{CRLs: [][]byte{crl(serie)}})
	if err != nil {
		t.Fatal(err)
	}
	g := unaFirma(t, verificar(t, con, e.opciones(time.Now())))
	if g.Revocacion != RevocacionRevocado || !slices.Contains(g.Motivos, MotivoRevocado) && g.Veredicto == VeredictoValida {
		t.Fatalf("revocacion=%q veredicto=%s motivos=%v", g.Revocacion, g.Veredicto, g.Motivos)
	}
}

func arrayDeFlujos(t *testing.T, d *PDFDoc, o pdfObj) [][]byte {
	t.Helper()
	arr := arrayResuelto(d, o)
	out := make([][]byte, 0, len(arr))
	for _, x := range arr {
		st, _ := d.resolver(x).(*pdfStream)
		datos, err := d.datosDeFlujo(st)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, datos)
	}
	return out
}

func TestAnadirValidacionSinFirmas(t *testing.T) {
	if _, err := AnadirValidacionPDF(docDePrueba(t, "nada"), MaterialValidacion{}); !errors.Is(err, ErrSinFirmas) {
		t.Fatalf("err = %v; quería ErrSinFirmas", err)
	}
}

// El sello de documento cubre todo, /DSS incluido, y verifica como tal sin tocar
// la firma de antes.
func TestSellarDocumentoDespuesDelDSS(t *testing.T) {
	pdf, e, crl := firmadoParaLTV(t)
	doc, _ := LeerPDF(pdf)
	con, err := AnadirValidacionPDF(doc, MaterialValidacion{CRLs: [][]byte{crl()}})
	if err != nil {
		t.Fatal(err)
	}
	d2, _ := LeerPDF(con)
	sellado, err := SellarDocumentoPDF(d2, e.sello(t, time.Now()))
	if err != nil {
		t.Fatalf("SellarDocumentoPDF: %v", err)
	}
	if !bytes.HasPrefix(sellado, con) {
		t.Fatal("el sello de documento reescribió el fichero")
	}
	fs := verificar(t, sellado, e.opciones(time.Now()))
	if len(fs) != 2 {
		t.Fatalf("firmas = %d, quería la firma y el sello de documento", len(fs))
	}
	if fs[0].Veredicto != VeredictoValida {
		t.Errorf("la firma de antes dejó de valer: %s %v", fs[0].Veredicto, fs[0].Motivos)
	}
	if fs[1].Tipo != "sello_documento" || !fs[1].Integra || fs[1].Sello == nil {
		t.Errorf("el sello de documento no verifica: tipo=%s integra=%v %v", fs[1].Tipo, fs[1].Integra, fs[1].Motivos)
	}

	// Un sello que no sella el documento se rechaza ANTES de escribirlo.
	otro := func([]byte) ([]byte, error) { return selloDePrueba(t, e.tsa, make([]byte, 32), time.Now()), nil }
	if _, err := SellarDocumentoPDF(d2, otro); !errors.Is(err, ErrSelloRechazado) {
		t.Errorf("un token de otra huella: err = %v; quería ErrSelloRechazado", err)
	}
	if _, err := SellarDocumentoPDF(d2, nil); !errors.Is(err, ErrSelloNoConfigurado) {
		t.Errorf("sin autoridad: err = %v; quería ErrSelloNoConfigurado", err)
	}
}

// Tras una certificación /P 1 el /DSS cabe (EN 319 142-1 §5.4) y no la rompe; el
// sello de documento, no.
func TestLTVTrasUnaCertificacion(t *testing.T) {
	e := nuevoEscenario(t)
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	pdf := firmarPara(t, docDePrueba(t, "contrato"), id, e.sello(t, time.Now()), func(o *OpcionesFirma) { o.Bloquear = true })
	doc, _ := LeerPDF(pdf)
	con, err := AnadirValidacionPDF(doc, MaterialValidacion{})
	if err != nil {
		t.Fatalf("un /DSS tras /P 1: %v", err)
	}
	if f := unaFirma(t, verificar(t, con, e.opciones(time.Now()))); f.Veredicto != VeredictoValida {
		t.Errorf("el /DSS rompió la certificación: %s %v", f.Veredicto, f.Motivos)
	}
	// La exención es para el /DSS, los sellos de documento y lo que no se pinta
	// (TestTrasCertificarP1SeAdmitenSellosDeDocumento): una fuente reescrita como
	// si fuera un XMP sigue rompiendo la certificación aunque vaya junto a un /DSS.
	d2 := reabrir(t, con)
	otro := 0
	for num := range d2.xref {
		if dict, ok := d2.resolver(pdfRef{Num: num}).(pdfDict); ok && dict["Type"] == pdfName("Font") {
			otro = num
		}
	}
	if otro == 0 {
		t.Fatal("el documento de prueba no tiene fuente que redefinir")
	}
	tocado := anexarRevision(t, con, otro, "<< /Type /Metadata >>")
	if f := unaFirma(t, verificar(t, tocado, e.opciones(time.Now()))); !slices.Contains(f.Motivos, MotivoCertificacion) {
		t.Errorf("un cambio que no es de validación tras /P 1 no se acusa: %s %v", f.Veredicto, f.Motivos)
	}
	if _, err := SellarDocumentoPDF(doc, e.sello(t, time.Now())); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("un sello de documento tras /P 1: err = %v; quería ErrInvalidaFirmas", err)
	}
}

// Quien añade el /DSS tras una certificación /P 1 suele poner al día de paso la
// fecha y el productor del /Info, como en cualquier guardado: iText lo hace
// (fullCompressionModeLevel1.pdf, de sus pruebas), y pyHanko lo da por bueno.
// Otra clave del /Info, no, salvo que cambie solo de codificación: Acrobat pasa a
// PDFDocEncoding lo que LibreOffice escribió en UTF-16 (pdf14adobe.pdf).
//
// VISTO EN ROJO: con fechaDeInfo sin la regla mismoTexto, «el mismo autor en
// PDFDocEncoding» sale con el motivo de la certificación.
func TestLTVTrasUnaCertificacionConInfo(t *testing.T) {
	e := nuevoEscenario(t)
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	base := docDePrueba(t, "contrato")
	tam, _ := comoEntero(base.trailer["Size"])
	n := int(tam)
	enTrailer := fmt.Sprintf("/Info %d 0 R", n)
	conInfo, err := LeerPDF(anexarRevision(t, base.buf, n,
		"<< /Producer (Sytue) /ModDate (D:20260101000000Z) /Author <FEFF0041006E0061> >>", enTrailer))
	if err != nil {
		t.Fatal(err)
	}
	pdf := firmarPara(t, conInfo, id, e.sello(t, time.Now()), func(o *OpcionesFirma) { o.Bloquear = true })
	doc, _ := LeerPDF(pdf)
	con, err := AnadirValidacionPDF(doc, MaterialValidacion{})
	if err != nil {
		t.Fatalf("un /DSS tras /P 1: %v", err)
	}
	for _, c := range []struct {
		nombre, info string
		vale         bool
	}{
		{"otra fecha y otro productor", "<< /Producer (Otro) /ModDate (D:20270101000000Z) /Author <FEFF0041006E0061> >>", true},
		{"el mismo autor en PDFDocEncoding", "<< /Producer (Sytue) /ModDate (D:20260101000000Z) /Author (Ana) >>", true},
		{"otro autor", "<< /Producer (Sytue) /ModDate (D:20260101000000Z) /Author (Eva) >>", false},
		{"sin autor", "<< /Producer (Sytue) /ModDate (D:20260101000000Z) >>", false},
		{"otro título", "<< /Producer (Sytue) /ModDate (D:20260101000000Z) /Author <FEFF0041006E0061> /Title (Otro) >>", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			f := unaFirma(t, verificar(t, anexarRevision(t, con, n, c.info, enTrailer), e.opciones(time.Now())))
			if c.vale != (f.Veredicto == VeredictoValida) || c.vale == slices.Contains(f.Motivos, MotivoCertificacion) {
				t.Errorf("%s %v", f.Veredicto, f.Motivos)
			}
		})
	}
}
