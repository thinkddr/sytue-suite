// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Validación a LARGO PLAZO: lo que hace «LTV» a un PDF firmado (PAdES B-LT y
// B-LTA, ETSI EN 319 142-1 §5.4 y §5.5), ESCRITO aquí; leerlo es pdfrevocacion.go.
//
// Una firma se comprueba con la cadena de su certificado y con la revocación de
// cada eslabón. Si eso no va dentro del fichero, dentro de unos años no habrá
// dónde buscarlo: la CA habrá cambiado de URL o ya no existirá. Por eso:
//
//   - AnadirValidacionPDF anexa un /DSS (Document Security Store) con los
//     certificados, las CRL y las respuestas OCSP, y un /VRI por firma que dice
//     cuáles son suyos. Se FUSIONA con el que hubiera, sin duplicar nada.
//   - SellarDocumentoPDF anexa un sello de tiempo de DOCUMENTO (/DocTimeStamp,
//     /SubFilter /ETSI.RFC3161) que cubre todo lo anterior, /DSS incluido: es lo
//     que sube el documento a B-LTA y lo que, renovado antes de que caduque la
//     autoridad, lo mantiene verificable indefinidamente.
//
// Las dos cosas van ANEXADAS: no se toca un byte de lo firmado. Un /DSS no rompe
// una certificación /P 1 (§5.4: las restricciones de DocMDP no se aplican a él).
// Un sello de documento tampoco según ISO 32000-2, y el verificador de aquí lo
// admite; pero ISO 32000-1, la de PDF 1.7, no prevé esa excepción, y un validador
// que se quede en ella lo daría por cambio. Por eso aquí no se escribe: se niega.
//
// De dónde sale la revocación es cosa de quien llama: MaterialDeLasFirmas recoge
// lo que las propias firmas ya traen dentro, y lo que se consulte en línea se
// suma antes de anexar.
package pdf

import (
	"bytes"
	"crypto/sha1" //nolint:gosec // la clave del /VRI es SHA-1 por norma (EN 319 142-1 §5.4.2.2): un índice, no una protección
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"golang.org/x/crypto/ocsp"

	"git.sytue.eu/sytue/one/apps/nucleo/cms"
)

const (
	// maxMaterialLTV acota cuántos certificados, CRL y respuestas OCSP entran en
	// un /DSS, contados los que ya traía.
	maxMaterialLTV = 512
	// maxBytesLTV acota el total que se anexa.
	maxBytesLTV = 64 << 20
)

// ErrSinFirmas: añadir validación a largo plazo a un documento que no tiene
// ninguna firma no tiene a qué referirse.
var ErrSinFirmas = errors.New("pdf: el documento no tiene firmas")

// MaterialValidacion es lo que un validador necesita para comprobar las firmas
// sin red, todo en DER.
type MaterialValidacion struct {
	Certificados [][]byte
	CRLs         [][]byte
	OCSPs        [][]byte
}

// Vacio dice si no hay nada que anexar.
func (m MaterialValidacion) Vacio() bool {
	return len(m.Certificados) == 0 && len(m.CRLs) == 0 && len(m.OCSPs) == 0
}

// Sumar añade lo de otro material, sin repetir.
func (m MaterialValidacion) Sumar(otro MaterialValidacion) MaterialValidacion {
	return MaterialValidacion{
		Certificados: sinRepetir(m.Certificados, otro.Certificados),
		CRLs:         sinRepetir(m.CRLs, otro.CRLs),
		OCSPs:        sinRepetir(m.OCSPs, otro.OCSPs),
	}
}

func sinRepetir(listas ...[][]byte) [][]byte {
	vistos := map[[32]byte]bool{}
	var out [][]byte
	for _, l := range listas {
		for _, x := range l {
			h := sha256.Sum256(x)
			if len(x) == 0 || vistos[h] {
				continue
			}
			vistos[h] = true
			out = append(out, x)
		}
	}
	return out
}

// firmaParaLTV es una firma del documento con lo que se sabe de ella.
type firmaParaLTV struct {
	clave    pdfName // la del /VRI
	material MaterialValidacion
	// cadena son sus certificados, para saber qué CRL y qué OCSP son suyos.
	cadena []*x509.Certificate
}

// firmasParaLTV lee cada firma: su clave de /VRI y lo que trae dentro (la cadena,
// la de su sello de tiempo y su revocación incrustada). Una firma que no se deja
// leer sigue teniendo su clave; solo no aporta material.
func (d *PDFDoc) firmasParaLTV() []firmaParaLTV {
	campos := d.camposDeFirma()
	out := make([]firmaParaLTV, 0, len(campos))
	for i, c := range campos {
		if i >= maxFirmasVerificadas {
			break
		}
		r, err := d.rangoDeFirma(c)
		if err != nil {
			continue
		}
		f := firmaParaLTV{clave: claveVRI(c.sig, r.der)}
		contenido := make([]byte, 0, r.hueco0+r.fin-r.hueco1)
		contenido = append(append(contenido, d.buf[:r.hueco0]...), d.buf[r.hueco1:r.fin]...)
		var sig *cms.Signature
		switch tipoDeFirma(c.sig) {
		case "sello_documento", subFiltroPKCS7SHA1:
			sig, _, _ = cms.InspectEncapsulatedRecibida(r.der, oidTokenSello)
			if sig == nil {
				sig, _, _ = cms.InspectEncapsulatedRecibida(r.der, oidDatosCMS)
			}
		default:
			// PAdES, PKCS#7 y los /SubFilter ajenos que llevan un CMS separado
			// (verificarCMSAjeno). Lo que no lo es no se lee y no aporta nada.
			sig, _ = cms.InspectRecibida(r.der, contenido)
		}
		if sig != nil {
			f.anadir(sig)
			if len(sig.TimestampToken) > 0 {
				if tsa, _, err := cms.InspectEncapsulatedRecibida(sig.TimestampToken, oidTokenSello); err == nil {
					f.anadir(tsa)
				}
			}
		}
		out = append(out, f)
	}
	return out
}

func (f *firmaParaLTV) anadir(sig *cms.Signature) {
	for _, c := range sig.Certificates {
		f.material.Certificados = append(f.material.Certificados, c.Raw)
		f.cadena = append(f.cadena, c)
	}
	f.material.CRLs = append(f.material.CRLs, sig.CRLs...)
	f.material.OCSPs = append(f.material.OCSPs, sig.OCSPs...)
}

// claveVRI es el nombre de la entrada de una firma en el /VRI: el SHA-1, en
// hexadecimal y mayúsculas, de su /Contents (EN 319 142-1 §5.4.2.2). Para un sello
// de documento, del token sin el relleno de ceros del hueco: así lo calculan
// Acrobat e iText, y es como otros validadores la buscan.
func claveVRI(sig pdfDict, der []byte) pdfName {
	datos := []byte(nil)
	if contenido, ok := sig["Contents"].(pdfString); ok {
		datos = []byte(contenido)
	}
	if tipoDeFirma(sig) == "sello_documento" || len(datos) == 0 {
		var rv asn1.RawValue
		if _, err := asn1.Unmarshal(der, &rv); err == nil {
			datos = rv.FullBytes
		} else {
			datos = der
		}
	}
	h := sha1.Sum(datos) //nolint:gosec // ver el import
	return pdfName(strings.ToUpper(hex.EncodeToString(h[:])))
}

// MaterialDeLasFirmas recoge lo que las firmas del documento ya traen dentro:
// sus certificados (y los de sus sellos de tiempo) y su revocación incrustada.
// Pasarlo al /DSS lo deja donde cualquier validador lo busca, aunque no sepa
// mirar dentro del CMS.
func (d *PDFDoc) MaterialDeLasFirmas() MaterialValidacion {
	var m MaterialValidacion
	for _, f := range d.firmasParaLTV() {
		m = m.Sumar(f.material)
	}
	return m
}

// AnadirValidacionPDF anexa al documento firmado un /DSS con el material dado
// (más el que las firmas ya traen) y un /VRI por firma. Lo que el documento ya
// tenía en su /DSS se conserva.
func AnadirValidacionPDF(doc *PDFDoc, extra MaterialValidacion) ([]byte, error) {
	if err := admiteAnexo(doc, anexoValidacion); err != nil {
		return nil, err
	}
	firmas := doc.firmasParaLTV()
	if len(firmas) == 0 {
		return nil, ErrSinFirmas
	}
	raizRef, _ := doc.trailer["Root"].(pdfRef)
	raiz, ok := doc.resolver(raizRef).(pdfDict)
	if !ok || doc.generacion(raizRef.Num) != 0 {
		return nil, fmt.Errorf("%w: el catálogo no se puede reescribir anexando", ErrInvalidaFirmas)
	}
	xrefAnterior, err := offsetDelUltimoXref(doc.buf)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidaFirmas, err)
	}

	a := &anexoDSS{doc: doc, siguiente: doc.maxObjeto() + 1, nuevos: map[int]objetoSalida{}, indice: map[[32]byte]pdfRef{}}
	viejo, _ := doc.resolver(raiz["DSS"]).(pdfDict)
	a.heredar(viejo)

	todo := extra
	for _, f := range firmas {
		todo = todo.Sumar(f.material)
	}
	if err := a.guardar(todo); err != nil {
		return nil, err
	}
	vri := pdfDict{}
	if v, ok := doc.resolver(viejo["VRI"]).(pdfDict); ok {
		maps.Copy(vri, v)
	}
	for _, f := range firmas {
		vri[f.clave] = a.entradaVRI(f, todo, doc.resolver(vri[f.clave]))
	}

	dss := pdfDict{
		"Certs": a.lista["Certs"], "CRLs": a.lista["CRLs"], "OCSPs": a.lista["OCSPs"], "VRI": vri,
	}
	for k, v := range dss {
		if arr, ok := v.(pdfArray); ok && len(arr) == 0 {
			delete(dss, k)
		}
	}
	numDSS := a.reservar()
	a.nuevos[numDSS] = objetoSalida{valor: dss}
	catalogo := copiaLlana(raiz)
	catalogo["DSS"] = pdfRef{Num: numDSS}
	// PAdES B-LT pide declarar la extensión ESIC, nivel 1 (EN 319 142-1 §5.4.1).
	catalogo["Extensions"] = extensionesConESIC(doc, raiz)
	a.nuevos[raizRef.Num] = objetoSalida{valor: catalogo}
	return escribirAnexo(doc, a.nuevos, a.siguiente, raizRef, xrefAnterior, nil)
}

// extensionesConESIC añade /ESIC a las /Extensions del catálogo, sin perder las
// que hubiera.
func extensionesConESIC(doc *PDFDoc, raiz pdfDict) pdfDict {
	ext := pdfDict{}
	if viejas, ok := doc.resolver(raiz["Extensions"]).(pdfDict); ok {
		maps.Copy(ext, viejas)
	}
	if _, hay := ext["ESIC"]; !hay {
		ext["ESIC"] = pdfDict{"BaseVersion": pdfName("1.7"), "ExtensionLevel": int64(1)}
	}
	return ext
}

// anexoDSS lleva los flujos nuevos del /DSS y lo que ya había.
type anexoDSS struct {
	doc       *PDFDoc
	siguiente int
	nuevos    map[int]objetoSalida
	// indice: huella del contenido → su flujo, viejo o nuevo, para no repetir.
	indice map[[32]byte]pdfRef
	lista  map[pdfName]pdfArray
	bytes  int
	cuenta int
}

func (a *anexoDSS) reservar() int {
	n := a.siguiente
	a.siguiente++
	return n
}

// heredar recoge las listas del /DSS que ya había, indexadas por contenido.
func (a *anexoDSS) heredar(viejo pdfDict) {
	a.lista = map[pdfName]pdfArray{}
	for _, k := range []pdfName{"Certs", "CRLs", "OCSPs"} {
		arr, _ := a.doc.resolver(viejo[k]).(pdfArray)
		for _, x := range arr {
			ref, ok := x.(pdfRef)
			if !ok || a.cuenta >= maxMaterialLTV {
				continue
			}
			st, ok := a.doc.resolver(ref).(*pdfStream)
			if !ok {
				continue
			}
			if datos, err := a.doc.datosDeFlujo(st); err == nil && len(datos) <= maxBytesCRL {
				a.indice[sha256.Sum256(datos)] = ref
			}
			a.lista[k] = append(a.lista[k], ref)
			a.cuenta++
		}
	}
}

// guardar crea un flujo por cada pieza que no estuviera ya.
func (a *anexoDSS) guardar(m MaterialValidacion) error {
	for k, piezas := range map[pdfName][][]byte{"Certs": m.Certificados, "CRLs": m.CRLs, "OCSPs": m.OCSPs} {
		for _, datos := range piezas {
			if _, err := a.ref(k, datos); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *anexoDSS) ref(k pdfName, datos []byte) (pdfRef, error) {
	h := sha256.Sum256(datos)
	if r, hay := a.indice[h]; hay {
		return r, nil
	}
	if a.cuenta >= maxMaterialLTV || len(datos) > maxBytesCRL || a.bytes+len(datos) > maxBytesLTV {
		return pdfRef{}, fmt.Errorf("pdf: demasiado material de validación para un /DSS")
	}
	r := pdfRef{Num: a.reservar()}
	a.nuevos[r.Num] = objetoSalida{valor: pdfDict{}, flujo: datos, esFlujo: true}
	a.indice[h] = r
	a.lista[k] = append(a.lista[k], r)
	a.bytes += len(datos)
	a.cuenta++
	return r, nil
}

// entradaVRI es el /VRI de una firma: sus certificados y las CRL y OCSP que
// hablan de alguno de ellos. Lo que ya tuviera su entrada se conserva.
func (a *anexoDSS) entradaVRI(f firmaParaLTV, todo MaterialValidacion, viejo pdfObj) pdfDict {
	entrada := pdfDict{"TU": pdfString(fechaPDF(time.Now().UTC()))}
	anterior, _ := viejo.(pdfDict)
	juntar := func(clave pdfName, nuevas []pdfRef) {
		arr := append(pdfArray{}, arrayResuelto(a.doc, anterior[clave])...)
		vistos := map[pdfRef]bool{}
		for _, x := range arr {
			if r, ok := x.(pdfRef); ok {
				vistos[r] = true
			}
		}
		for _, r := range nuevas {
			if !vistos[r] {
				vistos[r] = true
				arr = append(arr, r)
			}
		}
		if len(arr) > 0 {
			entrada[clave] = arr
		}
	}
	var certs, crls, ocsps []pdfRef
	for _, c := range f.cadena {
		if r, hay := a.indice[sha256.Sum256(c.Raw)]; hay {
			certs = append(certs, r)
		}
	}
	for _, der := range todo.CRLs {
		if crlDeAlguno(der, f.cadena) {
			crls = append(crls, a.indice[sha256.Sum256(der)])
		}
	}
	for _, der := range todo.OCSPs {
		if ocspDeAlguno(der, f.cadena) {
			ocsps = append(ocsps, a.indice[sha256.Sum256(der)])
		}
	}
	juntar("Cert", certs)
	juntar("CRL", crls)
	juntar("OCSP", ocsps)
	return entrada
}

// crlDeAlguno: la CRL la emite quien emitió alguno de los certificados. Solo
// sirve para indexar; quién la firmó lo comprueba quien la use.
func crlDeAlguno(der []byte, cadena []*x509.Certificate) bool {
	crl, err := x509.ParseRevocationList(der)
	if err != nil {
		return false
	}
	for _, c := range cadena {
		if bytes.Equal(c.RawIssuer, crl.RawIssuer) {
			return true
		}
	}
	return false
}

// ocspDeAlguno: la respuesta habla de alguno de los certificados (mismo número de
// serie y mismo emisor por nombre).
func ocspDeAlguno(der []byte, cadena []*x509.Certificate) bool {
	sin, _ := ocspSinCertificados(der)
	r, err := ocsp.ParseResponse(sin, nil)
	if err != nil {
		return false
	}
	for _, c := range cadena {
		if c.SerialNumber.Cmp(r.SerialNumber) == 0 {
			return true
		}
	}
	return false
}

// SellarDocumentoPDF anexa un sello de tiempo de documento (PAdES B-LTA) que
// cubre todo el fichero, /DSS incluido. `sello` es la misma función que pide el
// sello de una firma (OpcionesFirma.Sello): aquí sella el resumen del documento.
func SellarDocumentoPDF(doc *PDFDoc, sello pedirSelloFn) ([]byte, error) {
	if sello == nil {
		return nil, ErrSelloNoConfigurado
	}
	for _, c := range doc.camposDeFirma() {
		if doc.permisoDocMDP(c) == 1 {
			return nil, fmt.Errorf("%w: una firma de certificación no admite ningún cambio", ErrInvalidaFirmas)
		}
	}
	h, err := huecoIncremental(doc, OpcionesFirma{selloDeDocumento: true, Fecha: time.Now().UTC()})
	if err != nil {
		return nil, err
	}
	token, err := sello(h.resumen())
	if err != nil {
		return nil, err
	}
	if err := comprobarToken(token, h.resumen(), nil); err != nil {
		return nil, err
	}
	return h.incrustar(token)
}

// soloValidacionTras dice si lo que se redefinió después de la versión firmada
// (k.antes) es solo lo que una certificación /P 1 deja añadir: /DSS y sellos de
// documento, que ISO 32000-2 (§12.8.2.2) y PAdES no cuentan como cambio, y los
// metadatos que todo escritor pone al día al guardar y no se pintan. Son el
// catálogo con otro /DSS, /Extensions, una /Version mayor o otro XMP; los
// propios /DSS, /VRI y XMP; el formulario y las páginas con un sello de documento
// más que no se ve (soloSellos); y la fecha y el productor del /Info, que iText
// pone al día al añadir el /DSS a un documento certificado con /P 1
// (fullCompressionModeLevel1.pdf, de sus pruebas). Los objetos nuevos no cuentan
// por sí solos: para que se vean, algo de lo de antes tiene que apuntarlos, y eso
// es lo que se mira. Un /NeedAppearances, que pyHanko también admite, no: le pide
// al lector que redibuje los campos, y un /V que no dice lo mismo que su dibujo
// cambiaría lo que se ve.
func (d *PDFDoc) soloValidacionTras(k comparador) bool {
	k.soloSellos = true
	for i, num := range d.objetosRedefinidosTras(k.antes) {
		if i >= maxObjetosComparados {
			return false
		}
		viejo, nuevo := k.antes.resolver(pdfRef{Num: num}), d.resolver(pdfRef{Num: num})
		if !igualesPDF(viejo, nuevo, 0) && !k.admiteP1(num, viejo, nuevo) {
			return false
		}
	}
	return true
}

// admiteP1 es la regla de soloValidacionTras para un objeto redefinido.
func (k comparador) admiteP1(num int, viejo, nuevo pdfObj) bool {
	switch {
	case num == k.raiz:
		return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{
			"DSS": cualquiera, "Extensions": cualquiera, "Version": k.versionNoBaja,
			"Metadata": k.metadatosXMP, "AcroForm": k.formularioConSellos,
		})
	case k.esInfo(num):
		return k.fechaDeInfo(viejo, nuevo)
	case k.esFormulario(num):
		return k.formularioConSellos(viejo, nuevo)
	}
	switch v := nuevo.(type) {
	case pdfArray:
		return k.soloAnadeFirmas(viejo, nuevo)
	case pdfDict:
		if tipo, _ := v["Type"].(pdfName); tipo == "Page" {
			return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{"Annots": k.soloAnadeFirmas})
		}
	}
	return k.datoQueNoSePinta(num, "DSS", "VRI", "Metadata")
}

// formularioConSellos: el /AcroForm solo gana sellos de documento que no se ven
// (con soloSellos) y, con ellos, sus /SigFlags.
func (k comparador) formularioConSellos(viejo, nuevo pdfObj) bool {
	if viejo == nil {
		viejo = pdfDict{}
	}
	return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{"Fields": k.soloAnadeFirmas, "SigFlags": cualquiera})
}
