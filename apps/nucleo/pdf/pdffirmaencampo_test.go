// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"
)

// formularioParaFirmar es un contrato con su importe y los campos de firma que
// pone quien lo redacta, vacíos, cada uno con lo suyo:
//
//   - Cliente: campo y widget juntos (como los hace Acrobat), bloquea «importe» al
//     firmarse y solo admite dos motivos.
//   - Testigo: el widget va aparte, como hijo del campo.
//   - Oculto: sin recuadro.
//   - Girado: /MK /R 90.
//   - Notario: pide certificar con /P 2 y prefiere adbe.pkcs7.detached.
//   - Sellado: exige sello de tiempo.
//   - Restringido: exige un certificado con no repudio.
//   - Bloqueado: de solo lectura.
func formularioParaFirmar(t *testing.T) []byte {
	t.Helper()
	contenido := "BT /F1 12 Tf 20 380 Td (Contrato) Tj ET"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 6 0 R 7 0 R 9 0 R 10 0 R 11 0 R 12 0 R 13 0 R 14 0 R] ` +
			`/DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Contents 4 0 R ` +
			`/Annots [5 0 R 6 0 R 8 0 R 9 0 R 10 0 R 11 0 R 12 0 R 13 0 R 14 0 R] >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (importe) /V (1000) /Rect [20 340 200 360] /DA (/Helv 10 Tf 0 g) >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Cliente) /Rect [20 250 220 310] /F 4 /P 3 0 R ` +
			`/Lock << /Type /SigFieldLock /Action /Include /Fields [(importe)] >> ` +
			`/SV << /Type /SV /Ff 8 /Reasons [(Conforme) (Con reservas)] >> >>`,
		`<< /FT /Sig /T (Testigo) /Kids [8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 7 0 R /Rect [240 250 380 310] /F 4 /P 3 0 R >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Oculto) /Rect [0 0 0 0] /F 4 /P 3 0 R >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Girado) /Rect [20 20 80 200] /F 4 /P 3 0 R /MK << /R 90 >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Notario) /Rect [240 20 380 80] /F 4 /P 3 0 R ` +
			`/SV << /Type /SV /MDP << /P 2 >> /SubFilter [/adbe.pkcs7.detached /ETSI.CAdES.detached] >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Sellado) /Rect [240 100 380 160] /F 4 /P 3 0 R ` +
			`/SV << /Type /SV /TimeStamp << /URL (https://tsa.example/) /Ff 1 >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Restringido) /Rect [100 100 200 160] /F 4 /P 3 0 R ` +
			`/SV << /Type /SV /Cert << /Type /SVCert /Ff 32 /KeyUsage [(X1XXXXXXX)] >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Bloqueado) /Ff 1 /Rect [100 180 200 230] /F 4 /P 3 0 R >>`,
	}
	return pdfMinimo(t, `<< /Size 15 /Root 1 0 R >>`, objs)
}

func firmarEnCampo(t *testing.T, datos []byte, campo string, cambiar func(*OpcionesFirma)) ([]byte, error) {
	t.Helper()
	doc, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	certPEM, clavePEM := identidadDePrueba(t)
	opts := OpcionesFirma{
		CertificadoPEM: certPEM, ClavePEM: clavePEM, Campo: campo,
		// Lo que diga la interfaz de la página y el recuadro no cuenta: mandan los
		// del campo.
		Pagina: 0, Rect: [4]float64{1, 1, 2, 2},
	}
	if cambiar != nil {
		cambiar(&opts)
	}
	return FirmarIncrementalPDF(doc, opts)
}

func campoLeido(t *testing.T, datos []byte, nombre string) CampoFormulario {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	for _, c := range d.CamposDelFormulario() {
		if c.Nombre == nombre {
			return c
		}
	}
	t.Fatalf("no está el campo %q", nombre)
	return CampoFormulario{}
}

func TestFirmarEnUnCampoDelFormulario(t *testing.T) {
	original := formularioParaFirmar(t)
	antes := campoLeido(t, original, "Cliente")
	if antes.Tipo != CampoFirma || antes.Firma == nil || antes.Firma.Firmado {
		t.Fatalf("el campo vacío se lee como %+v", antes)
	}
	if !slices.Equal(antes.Firma.Motivos, []string{"Conforme", "Con reservas"}) || !antes.Firma.MotivoFijo || !antes.Firma.Bloquea {
		t.Errorf("lo que pide el campo = %+v", *antes.Firma)
	}

	firmado, err := firmarEnCampo(t, original, "Cliente", nil)
	if err != nil {
		t.Fatalf("firmar en «Cliente»: %v", err)
	}
	if !bytes.HasPrefix(firmado, original) {
		t.Fatal("firmar en un campo tocó los bytes originales")
	}
	d, err := LeerPDF(firmado)
	if err != nil {
		t.Fatal(err)
	}
	firmas := d.VerificarFirmas(OpcionesVerificacion{})
	if len(firmas) != 1 || firmas[0].Campo != "Cliente" || !firmas[0].Integra || !firmas[0].CubreTodo {
		t.Fatalf("la firma no está en el campo o no valida: %+v", firmas)
	}
	// El motivo obligatorio sin elegir es el primero de los del formulario.
	if firmas[0].Motivo != "Conforme" {
		t.Errorf("motivo = %q, quería el primero de la lista", firmas[0].Motivo)
	}
	// Ni un campo más ni un widget más en la página.
	if n, m := len(d.CamposDelFormulario()), 9; n != m {
		t.Errorf("campos = %d, había %d: se creó uno nuevo", n, m)
	}
	pag, _ := d.Pagina(0)
	if anots, _ := d.resolver(pag.dict["Annots"]).(pdfArray); len(anots) != 9 {
		t.Errorf("la página tiene %d anotaciones, tenía 9", len(anots))
	}
	if c := campoLeido(t, firmado, "Cliente"); c.Firma == nil || !c.Firma.Firmado || c.Rect != antes.Rect {
		t.Errorf("después de firmar, el campo = %+v", c)
	}
	// La apariencia es del tamaño del campo, no del recuadro que llegó en Rect.
	ap := aparienciaDelWidget(t, d, "Cliente")
	if bbox, _ := (&lienzo{d: d}).rectangulo(ap.Dict["BBox"]); bbox != [4]float64{0, 0, 200, 60} {
		t.Errorf("BBox = %v, quería la del campo", bbox)
	}
	// El /Lock del campo viaja a la firma como FieldMDP.
	if !bytes.Contains(firmado, []byte("/FieldMDP")) || !bytes.Contains(firmado, []byte("(importe)")) {
		t.Error("la firma no lleva la transformación FieldMDP del /Lock")
	}

	// Un motivo que no es de la lista no se admite.
	if _, err := firmarEnCampo(t, original, "Cliente", func(o *OpcionesFirma) { o.Motivo = "Porque sí" }); !errors.Is(err, ErrSemillaDeFirma) {
		t.Errorf("un motivo fuera de la lista: %v, quería ErrSemillaDeFirma", err)
	}
}

// aparienciaDelWidget es la /AP /N del widget del campo de firma `nombre`.
func aparienciaDelWidget(t *testing.T, d *PDFDoc, nombre string) *pdfStream {
	t.Helper()
	_, dict, _ := d.campoPorNombre(nombre)
	w := dict
	if hijos, ok := d.resolver(dict["Kids"]).(pdfArray); ok && len(hijos) > 0 {
		w, _ = d.resolver(hijos[0]).(pdfDict)
	}
	ap, _ := d.resolver(w["AP"]).(pdfDict)
	n, ok := d.resolver(ap["N"]).(*pdfStream)
	if !ok {
		t.Fatalf("el widget de %q no tiene apariencia", nombre)
	}
	return n
}

// TestFirmarCamposEnCadena: el segundo firmante firma en el suyo, con el widget
// aparte, y la primera firma sigue íntegra y sin cambios que la toquen. El campo
// que la primera bloqueó ya no se rellena sin permiso, y si otra herramienta lo
// rellena, la firma lo nota.
func TestFirmarCamposEnCadena(t *testing.T) {
	primera, err := firmarEnCampo(t, formularioParaFirmar(t), "Cliente", nil)
	if err != nil {
		t.Fatal(err)
	}
	segunda, err := firmarEnCampo(t, primera, "Testigo", func(o *OpcionesFirma) { o.Nombre = "Luis Gil" })
	if err != nil {
		t.Fatalf("firmar en «Testigo»: %v", err)
	}
	d, err := LeerPDF(segunda)
	if err != nil {
		t.Fatal(err)
	}
	firmas := d.VerificarFirmas(OpcionesVerificacion{})
	if len(firmas) != 2 {
		t.Fatalf("firmas = %+v", firmas)
	}
	if f := firmas[0]; !f.Integra || f.Cambios.Alcance != AlcancePermitidos {
		t.Errorf("la primera, tras firmar en otro campo: integra=%v cambios=%+v motivos=%v", f.Integra, f.Cambios, f.Motivos)
	}
	if f := firmas[1]; f.Campo != "Testigo" || !f.Integra {
		t.Errorf("la segunda = %+v", f)
	}
	// La apariencia va en el widget hijo, y es de su tamaño.
	if bbox, _ := (&lienzo{d: d}).rectangulo(aparienciaDelWidget(t, d, "Testigo").Dict["BBox"]); bbox != [4]float64{0, 0, 140, 60} {
		t.Errorf("BBox del testigo = %v", bbox)
	}

	// «importe» lo bloqueó la firma del cliente: se lee de solo lectura, que antes
	// de firmar no era, y rellenarlo la invalidaría, así que no se hace sin
	// preguntar. Escribirle lo que ya tiene no es un cambio.
	if campoLeido(t, formularioParaFirmar(t), "importe").SoloLectura {
		t.Error("el /Lock de un campo de firma vacío ya bloquea")
	}
	if c := campoLeido(t, segunda, "importe"); !c.SoloLectura {
		t.Error("el campo que bloqueó la firma no se lee de solo lectura")
	}
	if _, err := RellenarFormularioPDF(d, map[string]string{"importe": "9000"}); !errors.Is(err, ErrInvalidaFirmas) ||
		!strings.Contains(err.Error(), `"Cliente"`) {
		t.Errorf("rellenar el campo bloqueado: %v, quería ErrInvalidaFirmas por «Cliente»", err)
	}
	mismo := map[string]string{"importe": "1000"}
	if _, err := RellenarFormularioPDF(d, mismo); errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("escribir el mismo valor: %v", err)
	}
	if mismo["importe"] != "1000" {
		t.Error("rellenar cambió el mapa de quien llama")
	}
	if d3, _ := LeerPDF(segunda); d3 != nil {
		d3.PermitirInvalidarFirmas()
		if _, err := RellenarFormularioPDF(d3, map[string]string{"importe": "9000"}); err != nil {
			t.Errorf("con permiso para invalidar las firmas: %v", err)
		}
	}
	// Si otra herramienta lo rellena de todos modos, la firma que lo bloqueó lo nota.
	porNombre := map[string]CampoFormulario{}
	for _, c := range d.CamposDelFormulario() {
		porNombre[c.Nombre] = c
	}
	relleno, err := anexarRelleno(d, &rellenador{d: d, loRellenado: loRellenado{valores: map[string]string{"importe": "9000"}}, porNombre: porNombre})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(relleno)
	if err != nil {
		t.Fatal(err)
	}
	firmas = d2.VerificarFirmas(OpcionesVerificacion{})
	if !slices.Contains(firmas[0].Motivos, MotivoCambios) {
		t.Errorf("rellenar un campo bloqueado no se nota en la firma que lo bloqueó: %v", firmas[0].Motivos)
	}
	if slices.Contains(firmas[1].Motivos, MotivoCambios) {
		t.Errorf("la del testigo no bloqueaba nada y sale con cambios: %v", firmas[1].Motivos)
	}
}

// TestElTotalQueBloqueoUnaFirmaNoSeRecalcula: rellenar las líneas de un impreso
// cuyo total ya firmó alguien no puede rehacer el total por su cuenta, que es
// invalidar esa firma sin que nadie lo haya pedido. Las líneas sí se rellenan y
// sus subtotales, que la firma no bloqueó, sí se rehacen.
func TestElTotalQueBloqueoUnaFirmaNoSeRecalcula(t *testing.T) {
	datos := formularioConTotales(t,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (Revisor) /Rect [20 20 200 80] /F 4 /P 3 0 R `+
			`/Lock << /Type /SigFieldLock /Action /Include /Fields [(total)] >> >>`)
	firmado, err := firmarEnCampo(t, datos, "Revisor", nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDF(firmado)
	if err != nil {
		t.Fatal(err)
	}
	if c := campoLeido(t, firmado, "total"); !c.SoloLectura || !c.Calculado {
		t.Fatalf("total: soloLectura=%v calculado=%v", c.SoloLectura, c.Calculado)
	}
	relleno, err := RellenarFormularioPDF(d, map[string]string{"uds1": "3", "precio1": "2"})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(relleno)
	if err != nil {
		t.Fatal(err)
	}
	if v := campoLeido(t, relleno, "total").Valor; v != "0" {
		t.Errorf("total = %q: se recalculó el campo que bloqueó la firma", v)
	}
	if v := campoLeido(t, relleno, "linea.1").Valor; v != "6" {
		t.Errorf("linea.1 = %q, quería 6", v)
	}
	firmas := d2.VerificarFirmas(OpcionesVerificacion{})
	if len(firmas) != 1 || slices.Contains(firmas[0].Motivos, MotivoCambios) || !firmas[0].Integra {
		t.Errorf("la firma tras rellenar lo que no bloqueó: %+v", firmas)
	}
}

// TestElDibujoDeUnCampoVacioNoSeCambiaSinFirmarlo: la regla que deja cambiar la
// apariencia de un campo de firma vacío es para firmarlo. Cambiarle el dibujo y
// nada más es tapar la página con lo que se quiera.
func TestElDibujoDeUnCampoVacioNoSeCambiaSinFirmarlo(t *testing.T) {
	firmado, err := firmarEnCampo(t, formularioParaFirmar(t), "Cliente", nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDF(firmado)
	if err != nil {
		t.Fatal(err)
	}
	dibujo := "0 0 1 rg 0 0 140 60 re f"
	n := d.maxObjeto() + 1
	nuevos := map[int]objetoSalida{
		n: {
			valor: pdfDict{"Type": pdfName("XObject"), "Subtype": pdfName("Form"), "BBox": pdfArray{0.0, 0.0, 140.0, 60.0}},
			flujo: []byte(dibujo), esFlujo: true,
		},
		8: {valor: pdfDict{
			"Type": pdfName("Annot"), "Subtype": pdfName("Widget"), "Parent": pdfRef{Num: 7},
			"Rect": pdfArray{240.0, 250.0, 380.0, 310.0}, "F": int64(4), "P": pdfRef{Num: 3},
			"AP": pdfDict{"N": pdfRef{Num: n}},
		}},
	}
	xref, err := offsetDelUltimoXref(firmado)
	if err != nil {
		t.Fatal(err)
	}
	raiz, _ := d.trailer["Root"].(pdfRef)
	tapado, err := escribirAnexo(d, nuevos, n+1, raiz, xref, nil)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(tapado)
	if err != nil {
		t.Fatal(err)
	}
	f := d2.VerificarFirmas(OpcionesVerificacion{})[0]
	if f.Cambios.Alcance != AlcanceOtros || !slices.Contains(f.Motivos, MotivoCambios) {
		t.Errorf("pintar un campo de firma vacío sin firmarlo pasa por permitido: %+v %v", f.Cambios, f.Motivos)
	}
}

func TestFirmarEnUnCampoOcultoOGirado(t *testing.T) {
	original := formularioParaFirmar(t)
	oculto, err := firmarEnCampo(t, original, "Oculto", func(o *OpcionesFirma) {
		o.Trazos = [][][2]float64{{{1, 1}, {2, 2}}}
	})
	if err != nil {
		t.Fatalf("firmar en «Oculto»: %v", err)
	}
	d, err := LeerPDF(oculto)
	if err != nil {
		t.Fatal(err)
	}
	if bbox, _ := (&lienzo{d: d}).rectangulo(aparienciaDelWidget(t, d, "Oculto").Dict["BBox"]); bbox != ([4]float64{}) {
		t.Errorf("un campo sin recuadro tiene una apariencia de %v", bbox)
	}
	if err := validarFirma(oculto); err != nil {
		t.Error(err)
	}

	girado, err := firmarEnCampo(t, original, "Girado", nil)
	if err != nil {
		t.Fatalf("firmar en «Girado»: %v", err)
	}
	d, err = LeerPDF(girado)
	if err != nil {
		t.Fatal(err)
	}
	ap := aparienciaDelWidget(t, d, "Girado")
	// 60 × 180 en la página, girado 90°: se dibuja en 180 × 60 y la matriz lo gira.
	if bbox, _ := (&lienzo{d: d}).rectangulo(ap.Dict["BBox"]); bbox != [4]float64{0, 0, 180, 60} {
		t.Errorf("BBox girada = %v", bbox)
	}
	m, _ := d.resolver(ap.Dict["Matrix"]).(pdfArray)
	vals := make([]float64, 0, len(m))
	for _, x := range m {
		vals = append(vals, comoReal(x))
	}
	if !slices.Equal(vals, []float64{0, 1, -1, 0, 60, 0}) {
		t.Errorf("Matrix = %v, quería un giro de 90° dentro del recuadro", vals)
	}
	if err := validarFirma(girado); err != nil {
		t.Error(err)
	}
}

func TestLoQuePideElCampoAlFirmar(t *testing.T) {
	original := formularioParaFirmar(t)

	// Notario: certifica con /P 2 y con el formato que prefiere el formulario.
	notario, err := firmarEnCampo(t, original, "Notario", nil)
	if err != nil {
		t.Fatalf("firmar en «Notario»: %v", err)
	}
	d, err := LeerPDF(notario)
	if err != nil {
		t.Fatal(err)
	}
	f := d.VerificarFirmas(OpcionesVerificacion{})[0]
	if f.Certificacion != 2 || f.Tipo != "pkcs7" || !f.Integra {
		t.Errorf("la del notario: certificación %d, tipo %q, íntegra %v; quería /P 2 y adbe.pkcs7.detached",
			f.Certificacion, f.Tipo, f.Integra)
	}
	if c := campoLeido(t, original, "Notario"); c.Firma == nil || c.Firma.Certifica != 2 {
		t.Errorf("la interfaz no sabe que el campo certifica: %+v", c.Firma)
	}
	// Certificar solo puede la primera firma.
	cliente, err := firmarEnCampo(t, original, "Cliente", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := firmarEnCampo(t, cliente, "Notario", nil); !errors.Is(err, ErrCertificarFirmado) {
		t.Errorf("certificar sobre un firmado: %v, quería ErrCertificarFirmado", err)
	}

	// Sellado: sin autoridad de sellado no se firma, y el paso de preparar lo dice.
	if _, err := firmarEnCampo(t, original, "Sellado", nil); !errors.Is(err, ErrSemillaDeFirma) {
		t.Errorf("sin sello en un campo que lo exige: %v", err)
	}
	// Con autoridad pero caída: fuera de ese campo se firma sin sello, como
	// siempre; dentro, no se firma.
	caida := func(o *OpcionesFirma) {
		o.Sello = func([]byte) ([]byte, error) { return nil, errors.New("autoridad caída") }
	}
	var incumplida *SemillaIncumplida
	if _, err := firmarEnCampo(t, original, "Sellado", caida); !errors.As(err, &incumplida) || incumplida.Que != SemillaSello {
		t.Errorf("autoridad caída en un campo que exige sello: %v", err)
	}
	if _, err := firmarEnCampo(t, original, "Cliente", caida); err != nil {
		t.Errorf("autoridad caída en un campo que no lo exige: %v", err)
	}
	doc, err := LeerPDF(original)
	if err != nil {
		t.Fatal(err)
	}
	cert, clave := certificadoYClaveDePrueba(t, x509.KeyUsageDigitalSignature)
	prep, err := PrepararFirmaPDF(doc, OpcionesFirma{Campo: "Sellado"}, []*x509.Certificate{cert})
	if err != nil || !prep.ExigeSello || !prep.Anexado {
		t.Fatalf("preparar en «Sellado»: exige sello %v, anexado %v, %v", prep != nil && prep.ExigeSello, prep != nil && prep.Anexado, err)
	}
	// Y completar sin sello —lo que se ofrece cuando la autoridad no contesta— se
	// niega antes de mirar la firma.
	if _, _, err := CompletarFirmaPDF(*prep, []*x509.Certificate{cert}, firmaDelResumen(t, clave, prep), nil); !errors.As(err, &incumplida) || incumplida.Que != SemillaSello {
		t.Errorf("completar sin sello lo que el campo pide sellado: %v", err)
	}

	// Restringido: el certificado de prueba no tiene no repudio.
	if _, err := firmarEnCampo(t, original, "Restringido", nil); !errors.Is(err, ErrSemillaDeFirma) {
		t.Errorf("un certificado sin el uso que exige el campo: %v", err)
	}
	if _, err := PrepararFirmaPDF(doc, OpcionesFirma{Campo: "Restringido"}, []*x509.Certificate{cert}); !errors.Is(err, ErrSemillaDeFirma) {
		t.Errorf("preparar con un certificado sin el uso que exige el campo: %v", err)
	}
	conNoRepudio, _ := certificadoYClaveDePrueba(t, x509.KeyUsageDigitalSignature|x509.KeyUsageContentCommitment)
	if _, err := PrepararFirmaPDF(doc, OpcionesFirma{Campo: "Restringido"}, []*x509.Certificate{conNoRepudio}); err != nil {
		t.Errorf("con el uso que pide, preparar falla: %v", err)
	}
}

func TestCamposEnLosQueNoSeFirma(t *testing.T) {
	original := formularioParaFirmar(t)
	firmado, err := firmarEnCampo(t, original, "Cliente", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		datos  []byte
		nombre string
	}{
		{original, "NoExiste"},
		{original, "importe"},   // de texto
		{original, "Bloqueado"}, // de solo lectura
		{original, "Testi"},     // un trozo de nombre no es el nombre
		{firmado, "Cliente"},    // ya firmado
	} {
		if _, err := firmarEnCampo(t, c.datos, c.nombre, nil); !errors.Is(err, ErrCampoDeFirma) {
			t.Errorf("%q: %v, quería ErrCampoDeFirma", c.nombre, err)
		}
	}
	// Reescribir el documento no conserva el campo: no se firma en él.
	doc, err := LeerPDF(original)
	if err != nil {
		t.Fatal(err)
	}
	certPEM, clavePEM := identidadDePrueba(t)
	if _, err := FirmarConCertificadoPDF(doc, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Campo: "Cliente"}); !errors.Is(err, ErrCampoDeFirma) {
		t.Errorf("firmar reescribiendo en un campo: %v, quería ErrCampoDeFirma", err)
	}
}

// certificadoYClaveDePrueba es un certificado autofirmado con los usos de clave
// que se pidan.
func certificadoYClaveDePrueba(t *testing.T, uso x509.KeyUsage) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: "Ana Pérez", Country: []string{"ES"}, Organization: []string{"Sytue"}},
		NotBefore:    time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage:              uso,
		Policies:              []x509.OID{oidDePrueba(t, 1)},
		BasicConstraintsValid: true, IsCA: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, &plantilla, &plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c, clave
}

func oidDePrueba(t *testing.T, n uint64) x509.OID {
	t.Helper()
	oid, err := x509.OIDFromInts([]uint64{1, 3, 6, 1, 4, 1, 99999, n})
	if err != nil {
		t.Fatal(err)
	}
	return oid
}

func TestCondicionesDelCertificado(t *testing.T) {
	ca, claveCA := certificadoYClaveDePrueba(t, x509.KeyUsageCertSign)
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "Luis Gil", Country: []string{"ES"}},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, Policies: []x509.OID{oidDePrueba(t, 2)},
	}, ca, &clave.PublicKey, claveCA)
	if err != nil {
		t.Fatal(err)
	}
	firmante, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	otraCA, _ := certificadoYClaveDePrueba(t, x509.KeyUsageCertSign)
	cadena := []*x509.Certificate{firmante, ca}

	for _, c := range []struct {
		que  string
		cert semillaCert
		vale bool
	}{
		{"emitido por la autoridad pedida", semillaCert{ff: svCertEmisor, emisores: []*x509.Certificate{ca}}, true},
		{"emitido por otra", semillaCert{ff: svCertEmisor, emisores: []*x509.Certificate{otraCA}}, false},
		{"sujeto pedido", semillaCert{ff: svCertSujeto, sujetos: []*x509.Certificate{firmante}}, true},
		{"otro sujeto", semillaCert{ff: svCertSujeto, sujetos: []*x509.Certificate{ca}}, false},
		{"política pedida", semillaCert{ff: svCertPolitica, politicas: []string{"1.3.6.1.4.1.99999.2"}}, true},
		{"otra política", semillaCert{ff: svCertPolitica, politicas: []string{"1.3.6.1.4.1.99999.1"}}, false},
		{"titular con CN y C", semillaCert{ff: svCertDN, dns: []map[string]string{{"CN": "luis gil", "C": "ES"}}}, true},
		{"titular con otro O", semillaCert{ff: svCertDN, dns: []map[string]string{{"CN": "Luis Gil", "O": "Sytue"}}}, false},
		{"titular por OID", semillaCert{ff: svCertDN, dns: []map[string]string{{"2.5.4.3": "Luis Gil"}}}, true},
		{"firma digital", semillaCert{ff: svCertUso, usos: []string{"1XXXXXXXX"}}, true},
		{"sin cifrado de clave", semillaCert{ff: svCertUso, usos: []string{"X00XXXXXX"}}, true},
		{"no repudio", semillaCert{ff: svCertUso, usos: []string{"X1XXXXXXX"}}, false},
		{"uno de dos usos", semillaCert{ff: svCertUso, usos: []string{"X1XXXXXXX", "1XXXXXXXX"}}, true},
		// Sin la bandera, lo que dice /Cert es una sugerencia para elegir certificado.
		{"emisor sin bandera", semillaCert{emisores: []*x509.Certificate{otraCA}}, true},
		{"ilegible", semillaCert{ff: svCertEmisor, ilegibles: true}, false},
	} {
		err := semillaFirma{cert: c.cert}.admiteCertificado(cadena)
		if (err == nil) != c.vale {
			t.Errorf("%s: %v", c.que, err)
		}
	}
}
