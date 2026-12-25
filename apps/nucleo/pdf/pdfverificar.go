// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Verificar las firmas de un PDF RECIBIDO. Firmar ya se hacía (pdfsign.go); esto es
// la otra mitad, la que importa a quien recibe un contrato: ¿lo firmó quien dice,
// y es lo que firmó?
//
// QUÉ SE COMPRUEBA, firma a firma y por separado, porque cada cosa falla por su
// lado y la pantalla tiene que decir cuál:
//
//  1. ESTRUCTURA. El /ByteRange empieza en 0, deja fuera EXACTAMENTE la cadena
//     hexadecimal de la firma y nada más, y esa cadena es el /Contents del MISMO
//     diccionario, escrito en la parte firmada. Es lo que cierra los ataques
//     conocidos contra validadores de PDF (USF, SWA): una firma buena colocada
//     donde no toca.
//  2. INTEGRIDAD. El resumen de los dos tramos es el firmado y la firma cuadra con
//     el certificado (`platform/pkg/cms`, el mismo validador que la firma en dos
//     pasos y los sellos).
//  3. CAMBIOS POSTERIORES. Si detrás del tramo firmado hay revisiones
//     incrementales, se comparan objeto a objeto con la versión firmada: añadir
//     otra firma o datos de validación es lo normal en un contrato que firman
//     dos; cambiar una página, no.
//  4. SELLO DE TIEMPO. Que sella ESTA firma (su resumen) y de qué autoridad es.
//  5. CONFIANZA. La cadena del firmante hasta un ancla, a la hora del sello si lo
//     hay y es de confianza, y si no a la de ahora.
//
// CONTRA QUÉ ANCLAS. Solo las que el despliegue configura (SYTUE_DOCS_FIRMA_ANCLAS,
// y las del sello para las autoridades de sellado) y, si las activa, la lista de
// confianza de la UE y las raíces del sistema (pdfconfianza.go, ADR 0094). NUNCA en
// silencio: sin activarlas, el almacén del sistema no cuenta, porque no es la lista
// de la UE y decidiría la confianza con lo que trajera la imagen del contenedor
// (`cms.ErrSinAnclas`). Sin ninguna fuente, la confianza sale «sin_anclas» y la
// firma, como mucho, indeterminada: es verdad que el documento no ha cambiado y es
// verdad que no sabemos quién es el firmante.
//
// LA REVOCACIÓN se comprueba primero con lo que el fichero TRAE DENTRO (CRL y
// respuestas OCSP del /DSS y de la propia firma: es lo que hace «LTV» a un PDF,
// pdfrevocacion.go). Solo si eso no decide, y solo si quien despliega lo activa
// (OpcionesVerificacion.EnLinea), se pregunta al emisor: llama a cada autoridad —que
// no siempre es de la UE— y le dice qué certificado se mira (ADR 0093,
// pdfrevocacionenlinea.go). Sin datos y sin esa consulta no se sabe, y lo dice la
// pantalla.
//
// LAS FIRMAS ANTIGUAS (SHA-1, adbe.pkcs7.sha1, adbe.x509.rsa_sha1, claves RSA de
// menos de 1024 bits) se verifican, porque un contrato de 2012 sigue siendo de quien
// lo firmó, pero nunca salen «válidas»: salen indeterminadas con
// MotivoAlgoritmoDebil, porque SHA-1 ya no resiste a quien quiera fabricar dos
// documentos con el mismo resumen, ni una clave así a quien quiera factorizarla.
//
// ENTRADA NO CONFIABLE. El fichero viene de fuera, así que todo va acotado: cuántas
// firmas se verifican, cuántos campos se recorren y a qué profundidad, cuántos
// objetos se comparan. El tamaño del fichero lo acota ya el handler
// (`MaxImportBytes`), y la criptografía es la de la biblioteca estándar.
package pdf

import (
	"bytes"
	"cmp"
	"crypto"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // G505: solo para VERIFICAR firmas antiguas, que salen marcadas como débiles
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"maps"
	"math"
	"sort"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/cms"
	"git.sytue.eu/sytue/one/apps/nucleo/listaconfianza"
)

const (
	// maxFirmasVerificadas acota el trabajo de un fichero hostil: cada firma
	// resume hasta el fichero entero. Un contrato lleva dos o tres, pero un acta o
	// un convenio lleva decenas (51sigs.pdf, de las pruebas de DSS); lo que cuesta
	// de verdad, resumir y releer, lo acota además maxBytesVerificados.
	maxFirmasVerificadas = 128
	// maxBytesVerificados acota el trabajo TOTAL: cada firma vuelve a resumir y a
	// releer el fichero (hasta 100 MiB), así que 32 firmas sobre un fichero máximo
	// son 3 GiB de resumen y de lectura, no 32 firmas baratas. Se cobra el tamaño del
	// fichero por firma, que es el techo de lo que cuesta.
	// maxCamposRecorridos y profCampos acotan el árbol del formulario.
	maxCamposRecorridos = 10000
	profCampos          = 16
	// maxObjetosComparados acota la comparación con la versión firmada. Pasado el
	// tope, lo que quede se cuenta como cambio: prometer de menos es lo barato.
	maxObjetosComparados = 2000
)

// maxBytesVerificados es una variable solo para que la prueba pueda bajarla; en
// producción es una constante de hecho.
var maxBytesVerificados int64 = 1 << 30

// Veredictos de una firma, de peor a mejor.
const (
	VeredictoInvalida      = "invalida"      // estructura o criptografía rotas
	VeredictoModificada    = "modificada"    // íntegra, pero el documento cambió después
	VeredictoIndeterminada = "indeterminada" // íntegra; falta confianza, vigencia o sello
	VeredictoValida        = "valida"
)

// Motivos de un veredicto: códigos estables que la interfaz traduce.
const (
	MotivoRango            = "rango"         // /ByteRange o hueco que no son los de esta firma
	MotivoFormato          = "formato"       // firma ilegible o de un tipo que no se sabe comprobar
	MotivoIntegridad       = "integridad"    // el contenido no es el que se firmó
	MotivoCertificacion    = "certificacion" // cambios que la firma de certificación prohíbe
	MotivoCambios          = "cambios"       // cambios posteriores que no son firmas
	MotivoSinAnclas        = "sin_anclas"
	MotivoNoConfiable      = "no_confiable"
	MotivoCaducado         = "caducado" // certificado fuera de vigencia a la hora comprobada
	MotivoSelloInvalido    = "sello_invalido"
	MotivoSelloNoConfiable = "sello_no_confiable"
	MotivoLimite           = "limite" // más firmas de las que se verifican
	// MotivoSerieNegativa: el certificado lleva un número de serie negativo, que
	// RFC 5280 prohíbe. Decisión del 2026-10-16: se rechaza (firma inválida).
	MotivoSerieNegativa = "serie_negativa"
	// MotivoAlgoritmoDebil: la firma (o su sello) resume con SHA-1 o tiene una clave
	// RSA de menos de 1024 bits. Se comprueba y cuadra, pero no pasa de indeterminada.
	MotivoAlgoritmoDebil = "algoritmo_debil"
	// MotivoRevocado: los datos de revocación que el fichero trae dentro dicen que
	// el certificado estaba revocado a la hora de referencia.
	MotivoRevocado = "revocado"
	// MotivoFormularioRelleno es informativo: después de firmar solo se rellenaron
	// campos del formulario, que es lo que un formulario firmado espera. No cambia
	// el veredicto (igual que Acrobat, Foxit y pyHanko).
	MotivoFormularioRelleno = "formulario_relleno"
	// MotivoSinAtributos es informativo: la firma no lleva atributos firmados
	// (ni hora ni tipo de contenido firmados). Se verifica igual y no cambia el
	// veredicto (decisión del 2026-10-16).
	MotivoSinAtributos = "sin_atributos"
)

// Estados de confianza de un certificado.
const (
	ConfianzaConfiable   = "confiable"
	ConfianzaNoConfiable = "no_confiable"
	ConfianzaSinAnclas   = "sin_anclas"
)

// Alcance de lo que cambió después de firmar.
const (
	AlcanceNinguno    = "ninguno"    // la firma cubre el fichero entero
	AlcancePermitidos = "permitidos" // solo otras firmas, sellos o datos de validación
	// AlcanceFormulario: además de lo permitido, se rellenaron campos.
	AlcanceFormulario = "formulario"
	AlcanceOtros      = "otros"
)

// Estados de revocación, según los datos que el fichero trae dentro.
const (
	RevocacionVigente  = "vigente"  // una CRL u OCSP de su emisor dice que no estaba revocado
	RevocacionRevocado = "revocado" // dice que sí; la fecha va en RevocacionFecha
)

// OpcionesVerificacion dice contra qué se confía. Todo es opcional.
type OpcionesVerificacion struct {
	// Anclas son las raíces en las que se confía para los firmantes.
	Anclas *x509.CertPool
	// AnclasSello son las de las autoridades de sellado de tiempo.
	AnclasSello *x509.CertPool
	// Ahora es la hora de la verificación; cero = la del reloj.
	Ahora time.Time
	// EnLinea pregunta la revocación al emisor cuando el PDF no la trae
	// ([RevocacionEnLinea.Consulta]); nil = no se sale a la red (ADR 0093).
	EnLinea *ConsultaRevocacion

	// ListaUE es la copia verificada de la lista de confianza de la UE; nil, no se
	// consulta (lista apagada, o encendida pero sin copia todavía). RaicesSistema
	// confía también en el almacén del sistema, marcado como tal (pdfconfianza.go).
	ListaUE       *listaconfianza.Instantanea
	RaicesSistema bool
}

// CertificadoLeido es lo que la pantalla enseña de un certificado.
type CertificadoLeido struct {
	Sujeto       string `json:"sujeto"`
	Organizacion string `json:"organizacion,omitempty"`
	Emisor       string `json:"emisor"`
	Serie        string `json:"serie"`
	Desde        string `json:"desde"`
	Hasta        string `json:"hasta"`
	// Cualificado y DispositivoSeguro son lo que el certificado DECLARA de sí
	// mismo (NivelDelCertificado), no una consulta a la lista de confianza.
	Cualificado       bool `json:"cualificado,omitempty"`
	DispositivoSeguro bool `json:"dispositivo_seguro,omitempty"`
}

// SelloLeido es el sello de tiempo de una firma.
type SelloLeido struct {
	Fecha     string `json:"fecha,omitempty"`
	Autoridad string `json:"autoridad,omitempty"`
	// Integro: el token está bien firmado y sella el resumen de ESTA firma.
	Integro   bool   `json:"integro"`
	Confianza string `json:"confianza"`
	// Fuente es quién respalda a la autoridad, si es de confianza.
	Fuente *FuenteConfianza `json:"fuente,omitempty"`
}

// CambiosPosteriores es lo que pasó con el fichero después de esta firma.
type CambiosPosteriores struct {
	BytesFirmados int    `json:"bytes_firmados"`
	BytesTotales  int    `json:"bytes_totales"`
	Revisiones    int    `json:"revisiones"`
	Alcance       string `json:"alcance"`
	// Paginas son las que cambiaron (desde 1); Objetos, el resto de lo cambiado.
	Paginas []int `json:"paginas,omitempty"`
	Objetos int   `json:"objetos,omitempty"`
	// Campos son los del formulario que se rellenaron después (nombre completo).
	Campos []string `json:"campos,omitempty"`
	// Comentarios son las páginas (desde 1) donde se añadieron, cambiaron o
	// quitaron comentarios que una certificación /P 3 permite. No cambian el
	// veredicto, pero quien lee tiene que saber que están: lo que se ve ya no
	// es solo lo que se certificó.
	Comentarios []int `json:"comentarios,omitempty"`
	// soloValidacion: lo único añadido es información de validación (/DSS, /VRI
	// y sellos de documento que no se ven) y metadatos que no se pintan, lo que
	// admite una certificación /P 1 (soloValidacionTras, en pdfltv.go).
	soloValidacion bool
}

// FirmaVerificada es el informe de una firma.
type FirmaVerificada struct {
	FirmaLeida
	// Tipo: pades | pkcs7 | sello_documento, o el /SubFilter tal cual si no se
	// sabe comprobar.
	Tipo      string   `json:"tipo"`
	Veredicto string   `json:"veredicto"`
	Motivos   []string `json:"motivos,omitempty"`
	Integra   bool     `json:"integra"`
	// Firmante es quien firmó; en un sello de documento, la autoridad.
	Firmante  *CertificadoLeido  `json:"firmante,omitempty"`
	Cadena    []CertificadoLeido `json:"cadena,omitempty"`
	Confianza string             `json:"confianza"`
	// HoraReferencia es la hora a la que se juzgó la vigencia: la del sello si es
	// de confianza, la de la verificación si no.
	HoraReferencia string             `json:"hora_referencia,omitempty"`
	Sello          *SelloLeido        `json:"sello,omitempty"`
	Cambios        CambiosPosteriores `json:"cambios"`
	// Certificacion es el /P de una firma de certificación (DocMDP); 0 si no lo es.
	Certificacion int `json:"certificacion,omitempty"`
	// Revocacion es lo que dicen los datos de revocación incrustados sobre el
	// certificado del firmante; vacío si el fichero no trae ninguno que lo nombre.
	// RevocacionFecha es cuándo se revocó, o de cuándo es el dato que lo da por bueno.
	Revocacion      string `json:"revocacion,omitempty"`
	RevocacionFecha string `json:"revocacion_fecha,omitempty"`

	// --- Revocación: de dónde sale, y la consulta en línea (ADR 0093) ---

	// RevocacionOrigen es de dónde sale Revocacion: «incrustada» (el PDF) o
	// «en_linea» (preguntado al emisor, pdfrevocacionenlinea.go). RevocacionFuente,
	// «ocsp» o «crl». RevocacionMotivo, el de una baja (motivosDeBaja); vacío si no
	// lo dice.
	RevocacionOrigen string `json:"revocacion_origen,omitempty"`
	RevocacionFuente string `json:"revocacion_fuente,omitempty"`
	RevocacionMotivo string `json:"revocacion_motivo,omitempty"`
	// RevocacionNoComprobada es por qué la consulta en línea, activada, no decidió
	// (sin red, sin respuesta que valga…). No cambia el veredicto. Vacío si no se
	// intentó.
	RevocacionNoComprobada string `json:"revocacion_no_comprobada,omitempty"`
	// pendiente es para la consulta en línea; no sale en el informe.
	pendiente *pendienteRevocacion
	// FuenteConfianza es quién respalda la cadena, si es de confianza; Nivel es
	// [NivelCualificada] si la lista de la UE la respalda como cualificada.
	FuenteConfianza *FuenteConfianza `json:"fuente_confianza,omitempty"`
	Nivel           string           `json:"nivel,omitempty"`
}

func (f *FirmaVerificada) motivo(m string) { f.Motivos = append(f.Motivos, m) }

// cerrar decide el veredicto a partir de los motivos: manda el peor.
func (f *FirmaVerificada) cerrar() FirmaVerificada {
	f.Veredicto = VeredictoValida
	for _, m := range f.Motivos {
		switch m {
		case MotivoRango, MotivoFormato, MotivoIntegridad, MotivoCertificacion, MotivoSerieNegativa, MotivoRevocado:
			f.Veredicto = VeredictoInvalida
			return *f
		case MotivoSinAtributos, MotivoFormularioRelleno:
		case MotivoCambios:
			f.Veredicto = VeredictoModificada
		default:
			if f.Veredicto == VeredictoValida {
				f.Veredicto = VeredictoIndeterminada
			}
		}
	}
	return *f
}

// VerificarFirmas devuelve el informe de cada firma del documento.
func (d *PDFDoc) VerificarFirmas(opts OpcionesVerificacion) []FirmaVerificada {
	if opts.Ahora.IsZero() {
		opts.Ahora = time.Now()
	}
	campos := d.camposDeFirma()
	out := make([]FirmaVerificada, 0, len(campos))
	presupuesto := maxBytesVerificados
	for i, c := range campos {
		presupuesto -= int64(len(d.buf))
		if i >= maxFirmasVerificadas || presupuesto < 0 {
			f := FirmaVerificada{FirmaLeida: d.firmaLeida(c), Tipo: tipoDeFirma(c.sig), Confianza: ConfianzaSinAnclas}
			f.motivo(MotivoLimite)
			out = append(out, f.cerrar())
			continue
		}
		out = append(out, opts.EnLinea.completar(d.verificarFirma(c, opts)))
	}
	return out
}

// --- Los campos de firma ------------------------------------------------------

// campoDeFirma es un campo /FT /Sig con su /V ya resuelto.
type campoDeFirma struct {
	nombre string
	sig    pdfDict
	// num es el objeto donde está escrito el /V: el suyo si es indirecto, el del
	// campo si va dentro. Es lo que ata el hueco a ESTE diccionario.
	num int
	// lock es el /Lock del campo: qué campos quedan bloqueados al firmarlo.
	lock pdfDict
}

// camposDeFirma recorre el árbol del formulario, /Kids incluidos: un campo de
// firma puede colgar de otro, y el /FT se hereda.
func (d *PDFDoc) camposDeFirma() []campoDeFirma {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	forma, _ := d.resolver(raiz["AcroForm"]).(pdfDict)
	campos, _ := d.resolver(forma["Fields"]).(pdfArray)

	r := recorridoCampos{d: d, vistos: map[int]bool{}}
	r.recorrer(campos, "", "", 0)
	return r.out
}

// recorridoCampos lleva el estado de un recorrido acotado del formulario.
type recorridoCampos struct {
	d          *PDFDoc
	out        []campoDeFirma
	vistos     map[int]bool
	recorridos int
}

func (r *recorridoCampos) recorrer(arr pdfArray, padre string, ftHeredado pdfName, prof int) {
	for _, c := range arr {
		if prof > profCampos || r.recorridos >= maxCamposRecorridos {
			return
		}
		r.recorridos++
		num := 0
		if ref, ok := c.(pdfRef); ok {
			if r.vistos[ref.Num] {
				continue // un /Kids que vuelve atrás no puede colgar el proceso
			}
			r.vistos[ref.Num], num = true, ref.Num
		}
		cd, ok := r.d.resolver(c).(pdfDict)
		if !ok {
			continue
		}
		nombre := padre
		if t, ok := r.d.resolver(cd["T"]).(pdfString); ok {
			if nombre != "" {
				nombre += "."
			}
			nombre += decodificarTextoPDF(t)
		}
		ft := ftHeredado
		if f, ok := r.d.resolver(cd["FT"]).(pdfName); ok {
			ft = f
		}
		if ft == "Sig" {
			if sig, ok := r.d.resolver(cd["V"]).(pdfDict); ok {
				if ref, ok := cd["V"].(pdfRef); ok {
					num = ref.Num
				}
				lock, _ := r.d.resolver(cd["Lock"]).(pdfDict)
				r.out = append(r.out, campoDeFirma{nombre: nombre, sig: sig, num: num, lock: lock})
				continue
			}
		}
		if kids, ok := r.d.resolver(cd["Kids"]).(pdfArray); ok {
			r.recorrer(kids, nombre, ft, prof+1)
		}
	}
}

// firmaLeida es lo que la firma DECLARA, que es lo que ya enseñaba la barra.
func (d *PDFDoc) firmaLeida(c campoDeFirma) FirmaLeida {
	txt := func(k pdfName) string {
		s, _ := d.resolver(c.sig[k]).(pdfString)
		return decodificarTextoPDF(s)
	}
	return FirmaLeida{
		Nombre: txt("Name"), Motivo: txt("Reason"), Lugar: txt("Location"), Fecha: txt("M"),
		Campo: c.nombre, CubreTodo: d.rangoCubreTodo(c.sig),
	}
}

func tipoDeFirma(sig pdfDict) string {
	sub, _ := sig["SubFilter"].(pdfName)
	switch sub {
	case subFiltroPAdES:
		return "pades"
	case subFiltroPKCS7:
		return "pkcs7"
	case subFiltroSelloDocumento:
		return "sello_documento"
	}
	return string(sub)
}

// --- Una firma ----------------------------------------------------------------

func (d *PDFDoc) verificarFirma(c campoDeFirma, opts OpcionesVerificacion) FirmaVerificada {
	f := FirmaVerificada{FirmaLeida: d.firmaLeida(c), Tipo: tipoDeFirma(c.sig), Confianza: ConfianzaSinAnclas}
	f.Certificacion = d.permisoDocMDP(c)

	r, err := d.rangoDeFirma(c)
	if err != nil {
		f.motivo(MotivoRango)
		return f.cerrar()
	}
	f.Cambios = d.cambiosTras(r.fin, f.Certificacion)
	switch f.Cambios.Alcance {
	case AlcanceOtros:
		f.motivo(MotivoCambios)
	case AlcanceFormulario:
		// Rellenar es lo que un formulario firmado espera, salvo en los campos que
		// ESTA firma bloqueó (FieldMDP o el /Lock de su campo).
		if d.bloqueaAlguno(c, f.Cambios.Campos) {
			f.motivo(MotivoCambios)
		} else {
			f.motivo(MotivoFormularioRelleno)
		}
	}
	// /P 1 no admite nada después, ni siquiera otra firma: solo datos de
	// validación y sellos de documento (soloValidacionTras).
	if (f.Certificacion == 1 && f.Cambios.Alcance != AlcanceNinguno && !f.Cambios.soloValidacion) ||
		(f.Certificacion > 1 && f.Cambios.Alcance == AlcanceOtros) {
		f.motivo(MotivoCertificacion)
	}

	contenido := make([]byte, 0, r.hueco0+r.fin-r.hueco1)
	contenido = append(append(contenido, d.buf[:r.hueco0]...), d.buf[r.hueco1:r.fin]...)

	switch f.Tipo {
	case "pades", "pkcs7":
		d.verificarCMS(&f, r.der, contenido, opts)
	case "sello_documento":
		d.verificarSelloDeDocumento(&f, r.der, contenido, opts)
	case subFiltroPKCS7SHA1:
		d.verificarPKCS7SHA1(&f, r.der, contenido, opts)
	case subFiltroX509RSA:
		d.verificarX509RSA(&f, c, r.der, contenido, opts)
	default:
		d.verificarCMSAjeno(&f, r.der, contenido, opts)
	}
	return f.cerrar()
}

// verificarCMSAjeno es un /SubFilter que no es de la norma —PBAD.PAdES, el de la
// firma brasileña ICP-Brasil (AD-RB.pdf, de las pruebas de DSS)—, leído como lo leen
// DSS y pyHanko: un CMS separado sobre los dos tramos. Solo vale si cuadra; si no,
// no se sabe qué firmaba, y se dice «no se sabe comprobar», no «manipulada».
func (d *PDFDoc) verificarCMSAjeno(f *FirmaVerificada, der, contenido []byte, opts OpcionesVerificacion) {
	sig, err := cms.InspectRecibida(der, contenido)
	if err != nil {
		if m := motivoDeCMS(err); m != MotivoIntegridad {
			f.motivo(m)
		} else {
			f.motivo(MotivoFormato)
		}
		return
	}
	d.cerrarCMS(f, sig, opts)
}

// verificarCMS es la firma corriente: CMS desprendido sobre los dos tramos.
func (d *PDFDoc) verificarCMS(f *FirmaVerificada, der, contenido []byte, opts OpcionesVerificacion) {
	sig, err := cms.InspectRecibida(der, contenido)
	if err != nil {
		f.motivo(motivoDeCMS(err))
		return
	}
	d.cerrarCMS(f, sig, opts)
}

// cerrarCMS es lo común a toda firma CMS ya comprobada: atributos, sello, firmante.
func (d *PDFDoc) cerrarCMS(f *FirmaVerificada, sig *cms.Signature, opts OpcionesVerificacion) {
	f.Integra = true
	if sig.SinAtributosFirmados {
		f.motivo(MotivoSinAtributos)
	}
	debil := sig.Debil()

	hora := opts.Ahora
	if sig.TimestampToken != nil {
		var fecha time.Time
		var selloDebil bool
		f.Sello, fecha, selloDebil = selloDeFirma(sig.TimestampToken, sig.Value, opts)
		debil = debil || selloDebil
		switch {
		case !f.Sello.Integro:
			f.motivo(MotivoSelloInvalido)
		case f.Sello.Confianza != ConfianzaConfiable:
			f.motivo(MotivoSelloNoConfiable)
		default:
			// Solo un sello de confianza prueba la hora; con él, un certificado
			// caducado HOY sigue valiendo para lo que firmó cuando estaba vigente.
			hora = fecha
		}
	}
	if debil {
		f.motivo(MotivoAlgoritmoDebil)
	}
	d.juzgarFirmante(f, sig, hora, fuentesDeFirma(opts), []x509.ExtKeyUsage{x509.ExtKeyUsageAny})
}

// Los dos /SubFilter antiguos de la norma (ISO 32000-1 §12.8.3), que Acrobat dejó
// de emitir pero que llevan los PDF firmados hasta mediados de la década de 2010.
const (
	subFiltroPKCS7SHA1 = "adbe.pkcs7.sha1"
	subFiltroX509RSA   = "adbe.x509.rsa_sha1"
)

// subFiltroPKCS7 es el /SubFilter de la firma CMS de la norma, el anterior a
// PAdES. Es el que piden muchos formularios en su /SV.
const subFiltroPKCS7 = "adbe.pkcs7.detached"

// subFiltroSelloDocumento es el de un sello de tiempo de documento (/DocTimeStamp,
// PAdES B-LTA): el /Contents es un sello RFC 3161 del fichero, sin firmante.
const subFiltroSelloDocumento = "ETSI.RFC3161"

// oidDatosCMS es id-data (RFC 5652 §4): el tipo del contenido que un CMS lleva
// dentro, como el resumen de adbe.pkcs7.sha1.
var oidDatosCMS = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}

// verificarPKCS7SHA1 es /SubFilter /adbe.pkcs7.sha1: el CMS lleva DENTRO el SHA-1
// de los dos tramos y firma ese resumen. Siempre es débil: el vínculo con el
// documento es SHA-1 aunque la firma del CMS use otro resumen.
func (d *PDFDoc) verificarPKCS7SHA1(f *FirmaVerificada, der, contenido []byte, opts OpcionesVerificacion) {
	sig, dentro, err := cms.InspectEncapsulatedRecibida(der, oidDatosCMS)
	if err != nil {
		f.motivo(motivoDeCMS(err))
		return
	}
	resumen := sha1.Sum(contenido) //nolint:gosec // G401: ver la cabecera del fichero
	if !bytes.Equal(dentro, resumen[:]) {
		f.motivo(MotivoIntegridad)
		return
	}
	sig.ResumenDebil = true
	d.cerrarCMS(f, sig, opts)
}

// verificarX509RSA es /SubFilter /adbe.x509.rsa_sha1: el /Contents es la firma
// PKCS#1 a secas (dentro de un OCTET STRING) y los certificados van en /Cert. A
// pesar del nombre, Acrobat firmó así también con SHA-256 y superiores, así que se
// prueba cada resumen; SHA-1 y una clave de menos de 1024 bits se marcan como débiles.
func (d *PDFDoc) verificarX509RSA(f *FirmaVerificada, c campoDeFirma, der, contenido []byte, opts OpcionesVerificacion) {
	var firma []byte
	if _, err := asn1.Unmarshal(der, &firma); err != nil || len(firma) == 0 {
		f.motivo(MotivoFormato)
		return
	}
	certs := d.certificadosDeFirma(c.sig)
	if len(certs) == 0 {
		f.motivo(MotivoFormato)
		return
	}
	pub, ok := certs[0].PublicKey.(*rsa.PublicKey)
	if !ok {
		f.motivo(MotivoFormato)
		return
	}
	sig := &cms.Signature{Signer: certs[0], Certificates: certs, Value: firma, SinAtributosFirmados: true}
	for _, h := range []crypto.Hash{crypto.SHA256, crypto.SHA384, crypto.SHA512, crypto.SHA1} {
		r := h.New()
		r.Write(contenido)
		if corta, err := cms.VerifyPKCS1v15Recibida(pub, h, r.Sum(nil), firma); err == nil {
			sig.ResumenDebil, sig.ClaveCorta = h == crypto.SHA1, corta
			d.cerrarCMS(f, sig, opts)
			return
		}
	}
	f.motivo(MotivoIntegridad)
}

// certificadosDeFirma lee el /Cert de un diccionario de firma: una cadena con el
// certificado del firmante, o un array con él primero y su cadena detrás.
func (d *PDFDoc) certificadosDeFirma(sig pdfDict) []*x509.Certificate {
	var crudos []pdfString
	switch v := d.resolver(sig["Cert"]).(type) {
	case pdfString:
		crudos = append(crudos, v)
	case pdfArray:
		for _, x := range v {
			if s, ok := d.resolver(x).(pdfString); ok && len(crudos) < 16 {
				crudos = append(crudos, s)
			}
		}
	}
	var out []*x509.Certificate
	for _, cr := range crudos {
		cert, err := x509.ParseCertificate(cr)
		if err != nil {
			return nil
		}
		out = append(out, cert)
	}
	return out
}

// motivoDeCMS traduce el error de una firma que no se pudo comprobar.
func motivoDeCMS(err error) string {
	switch {
	case errors.Is(err, cms.ErrNoCorresponde):
		return MotivoIntegridad
	case errors.Is(err, cms.ErrSerieNegativa):
		return MotivoSerieNegativa
	}
	return MotivoFormato
}

// verificarSelloDeDocumento es /SubFilter /ETSI.RFC3161: el /Contents es un sello
// de tiempo cuyo TSTInfo sella el resumen de los dos tramos (PAdES B-LTA). No hay
// firmante humano: el «firmante» es la autoridad, y la hora es la del sello.
func (d *PDFDoc) verificarSelloDeDocumento(f *FirmaVerificada, der, contenido []byte, opts OpcionesVerificacion) {
	sig, tst, err := cms.InspectEncapsulatedRecibida(der, oidTokenSello)
	if err != nil {
		f.motivo(motivoDeCMS(err))
		return
	}
	var info infoDelSello
	if _, err := asn1.Unmarshal(tst, &info); err != nil {
		f.motivo(MotivoFormato)
		return
	}
	sella, debil := sellaEsto(info.HuellaMensaje, contenido)
	if !sella {
		f.motivo(MotivoIntegridad)
		return
	}
	if debil || sig.Debil() {
		f.motivo(MotivoAlgoritmoDebil)
	}
	f.Integra = true
	f.Sello = &SelloLeido{Fecha: info.Generado.UTC().Format(time.RFC3339), Autoridad: sig.Signer.Subject.CommonName, Integro: true}
	d.juzgarFirmante(f, sig, info.Generado, fuentesDeSello(opts),
		[]x509.ExtKeyUsage{x509.ExtKeyUsageTimeStamping})
	f.Sello.Confianza, f.Sello.Fuente = f.Confianza, f.FuenteConfianza
}

// juzgarFirmante rellena el firmante, su cadena, la confianza y la vigencia a la
// hora de referencia.
func (d *PDFDoc) juzgarFirmante(f *FirmaVerificada, sig *cms.Signature, hora time.Time,
	fs fuentes, usos []x509.ExtKeyUsage,
) {
	firmante := certificadoLeido(sig.Signer)
	f.Firmante = &firmante
	f.HoraReferencia = hora.UTC().Format(time.RFC3339)

	var cadena []*x509.Certificate
	var respaldo *listaconfianza.Respaldo
	f.Confianza, cadena, f.FuenteConfianza, respaldo = fs.juzgar(sig.Signer, sig.Certificates, hora, usos)
	if fs.uso == listaconfianza.Firma {
		f.Nivel = nivelDe(respaldo, sig.Signer)
	}
	for _, c := range cadena {
		f.Cadena = append(f.Cadena, certificadoLeido(c))
	}
	switch f.Confianza {
	case ConfianzaSinAnclas:
		f.motivo(MotivoSinAnclas)
	case ConfianzaNoConfiable:
		f.motivo(MotivoNoConfiable)
	}
	if hora.Before(sig.Signer.NotBefore) || hora.After(sig.Signer.NotAfter) {
		f.motivo(MotivoCaducado)
	}
	d.juzgarRevocacion(f, sig, cadena, hora)
}

// confianzaDe busca una cadena hasta alguna de las anclas. La VIGENCIA se juzga
// aparte (MotivoCaducado), así que la cadena se construye a una hora dentro de la
// vida del certificado: «es de una autoridad de confianza» y «estaba vigente» son
// dos preguntas, y fundirlas en un solo error escondería cuál falló.
//
// ponytail: la vigencia de los intermedios no se juzga por separado; un
// intermedio caducado a la hora de referencia sale como «no confiable». Si un caso
// real lo pide, se reporta cada eslabón.
func confianzaDe(c *x509.Certificate, embebidos []*x509.Certificate, anclas []*x509.CertPool,
	hora time.Time, usos []x509.ExtKeyUsage,
) (string, []*x509.Certificate) {
	if len(anclas) == 0 {
		return ConfianzaSinAnclas, encadenar(c, embebidos)
	}
	intermedios := x509.NewCertPool()
	for _, e := range embebidos {
		if !e.Equal(c) {
			intermedios.AddCert(e)
		}
	}
	switch {
	case hora.Before(c.NotBefore):
		hora = c.NotBefore
	case hora.After(c.NotAfter):
		hora = c.NotAfter
	}
	for _, raices := range anclas {
		cadenas, err := c.Verify(x509.VerifyOptions{
			Roots: raices, Intermediates: intermedios, CurrentTime: hora, KeyUsages: usos,
		})
		if err == nil && len(cadenas) > 0 {
			return ConfianzaConfiable, cadenas[0]
		}
	}
	return ConfianzaNoConfiable, encadenar(c, embebidos)
}

// encadenar ordena los certificados que trae la firma desde el firmante hacia
// arriba, para enseñarlos aunque no lleguen a ningún ancla.
func encadenar(c *x509.Certificate, embebidos []*x509.Certificate) []*x509.Certificate {
	cadena := []*x509.Certificate{c}
	for len(cadena) < 10 {
		ultimo := cadena[len(cadena)-1]
		if bytes.Equal(ultimo.RawIssuer, ultimo.RawSubject) {
			break // raíz autofirmada
		}
		var padre *x509.Certificate
		for _, e := range embebidos {
			if bytes.Equal(e.RawSubject, ultimo.RawIssuer) && !contieneCert(cadena, e) {
				padre = e
				break
			}
		}
		if padre == nil {
			break
		}
		cadena = append(cadena, padre)
	}
	return cadena
}

func contieneCert(cs []*x509.Certificate, c *x509.Certificate) bool {
	for _, x := range cs {
		if x.Equal(c) {
			return true
		}
	}
	return false
}

func anclasDe(pools ...*x509.CertPool) []*x509.CertPool {
	var out []*x509.CertPool
	for _, p := range pools {
		if p != nil {
			out = append(out, p)
		}
	}
	return out
}

func certificadoLeido(c *x509.Certificate) CertificadoLeido {
	cualificado, seguro := NivelDelCertificado(c)
	l := CertificadoLeido{
		Sujeto: c.Subject.CommonName, Emisor: c.Issuer.CommonName, Serie: c.SerialNumber.Text(16),
		Desde: c.NotBefore.UTC().Format(time.RFC3339), Hasta: c.NotAfter.UTC().Format(time.RFC3339),
		Cualificado: cualificado, DispositivoSeguro: seguro,
	}
	// Sin CN, el DN entero: un certificado de sello de empresa a veces solo trae
	// la organización, y una ficha en blanco no dice nada.
	if l.Sujeto == "" {
		l.Sujeto = c.Subject.String()
	}
	if l.Emisor == "" {
		l.Emisor = c.Issuer.String()
	}
	if len(c.Subject.Organization) > 0 {
		l.Organizacion = c.Subject.Organization[0]
	}
	return l
}

// selloDeFirma comprueba el sello que cuelga de una firma: que está bien firmado,
// que sella el resumen de `valor` —el valor de ESTA firma— y de quién es. Devuelve
// también la hora que atestigua.
//
// El tercer valor dice si el sello se apoya en SHA-1 (los de las firmas antiguas).
func selloDeFirma(token, valor []byte, opts OpcionesVerificacion) (*SelloLeido, time.Time, bool) {
	s := &SelloLeido{Confianza: ConfianzaSinAnclas}
	sig, tst, err := cms.InspectEncapsulatedRecibida(token, oidTokenSello)
	if err != nil {
		return s, time.Time{}, false
	}
	var info infoDelSello
	if _, err := asn1.Unmarshal(tst, &info); err != nil {
		return s, time.Time{}, false
	}
	sella, debil := sellaEsto(info.HuellaMensaje, valor)
	if !sella {
		return s, time.Time{}, false
	}
	debil = debil || sig.Debil()
	s.Integro = true
	s.Fecha = info.Generado.UTC().Format(time.RFC3339)
	s.Autoridad = sig.Signer.Subject.CommonName
	// La autoridad tiene que estar vigente CUANDO selló: aquí no se recorta la
	// hora, a diferencia del firmante, porque esa hora es la que el sello prueba.
	s.Confianza = ConfianzaSinAnclas
	if fs := fuentesDeSello(opts); fs.hay() {
		s.Confianza = ConfianzaNoConfiable
		if !info.Generado.Before(sig.Signer.NotBefore) && !info.Generado.After(sig.Signer.NotAfter) {
			s.Confianza, _, s.Fuente, _ = fs.juzgar(sig.Signer, sig.Certificates, info.Generado,
				[]x509.ExtKeyUsage{x509.ExtKeyUsageTimeStamping})
		}
	}
	return s, info.Generado, debil
}

var (
	oidSHA384 = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 2}
	oidSHA512 = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 3}
	// oidSHA1Sello solo se usa para LEER sellos antiguos.
	oidSHA1Sello = asn1.ObjectIdentifier{1, 3, 14, 3, 2, 26}
)

// sellaEsto dice si la huella de un TSTInfo es la de `datos`, y si es SHA-1: los
// sellos de las firmas antiguas lo son, y quien llama lo marca como débil.
func sellaEsto(h huellaDeMensaje, datos []byte) (sella, debil bool) {
	var alg crypto.Hash
	switch a := h.Algoritmo.Algorithm; {
	case a.Equal(oidSHA1Sello):
		alg, debil = crypto.SHA1, true
	case a.Equal(oidSHA256):
		alg = crypto.SHA256
	case a.Equal(oidSHA384):
		alg = crypto.SHA384
	case a.Equal(oidSHA512):
		alg = crypto.SHA512
	default:
		return false, false
	}
	s := alg.New()
	s.Write(datos)
	return bytes.Equal(s.Sum(nil), h.Huella), debil
}

// permisoDocMDP es el /P de una firma de certificación, o 0 si no lo es. Cuenta
// solo si el catálogo la nombra en /Perms /DocMDP: sin eso ningún lector la trata
// como certificadora, y decir lo contrario sería prometer un bloqueo que no hay.
func (d *PDFDoc) permisoDocMDP(c campoDeFirma) int {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	perms, _ := d.resolver(raiz["Perms"]).(pdfDict)
	if r, ok := perms["DocMDP"].(pdfRef); !ok || c.num == 0 || r.Num != c.num {
		return 0
	}
	sig := c.sig
	refs, _ := d.resolver(sig["Reference"]).(pdfArray)
	for _, r := range refs {
		rd, _ := d.resolver(r).(pdfDict)
		if m, _ := d.resolver(rd["TransformMethod"]).(pdfName); m != "DocMDP" {
			continue
		}
		params, _ := d.resolver(rd["TransformParams"]).(pdfDict)
		if p, ok := comoEntero(d.resolver(params["P"])); ok && p >= 1 && p <= 3 {
			return int(p)
		}
		return 2 // el valor por defecto de la norma (§12.8.2.2)
	}
	return 0
}

// --- El rango firmado ---------------------------------------------------------

// rangoFirma es lo firmado: [0, hueco0) y [hueco1, fin). En medio, la firma.
type rangoFirma struct {
	hueco0, hueco1, fin int
	der                 []byte // el CMS, sin el relleno de ceros
}

var errRango = errors.New("pdf: el /ByteRange no es el de esta firma")

// rangoDeFirma valida el /ByteRange contra el fichero y saca el CMS del hueco.
//
// Las tres comprobaciones de en medio son las que importan: que el hueco sea SOLO
// la cadena hexadecimal (si cupiera algo más, ese algo no estaría firmado), que el
// diccionario de la firma empiece en la parte firmada y contenga el hueco (si no,
// el /ByteRange que se lee no es el que se firmó), y que lo que hay en el hueco
// sea el /Contents de ese diccionario.
func (d *PDFDoc) rangoDeFirma(c campoDeFirma) (rangoFirma, error) {
	arr, ok := d.resolver(c.sig["ByteRange"]).(pdfArray)
	if !ok || len(arr) != 4 {
		return rangoFirma{}, errRango
	}
	var v [4]int64
	for i, o := range arr {
		n, ok := comoEntero(d.resolver(o))
		if !ok || n < 0 || n > int64(len(d.buf)) {
			return rangoFirma{}, errRango
		}
		v[i] = n
	}
	h0, h1, fin := int(v[1]), int(v[2]), int(v[2]+v[3])
	if v[0] != 0 || h0 < 1 || h1 < h0+2 || fin > len(d.buf) {
		return rangoFirma{}, errRango
	}
	crudo, ok := huecoHexadecimal(d.buf, h0, h1)
	if !ok || !d.diccionarioContieneElHueco(c, h0, crudo) {
		return rangoFirma{}, errRango
	}

	// El hueco va relleno de ceros hasta su tamaño: el CMS es el primer TLV. Si no
	// se lee, `der` queda vacío y lo dirá cms: ilegible.
	var tlv asn1.RawValue
	der := []byte(nil)
	if _, err := asn1.Unmarshal(crudo, &tlv); err == nil {
		der = tlv.FullBytes
	} else if len(crudo) > 1 && crudo[1] == 0x80 {
		// BER con longitud indefinida: no se sabe dónde acaba sin leerlo entero;
		// cms lo convierte a DER y descarta el relleno.
		der = crudo
	}
	return rangoFirma{h0, h1, fin, der}, nil
}

// huecoHexadecimal decodifica el hueco [h0, h1) de la firma, que tiene que ser
// SOLO la cadena hexadecimal: si cupiera algo más, ese algo no estaría firmado.
//
// Lo normal es que el hueco sea «<…>» entero. Algunos escritores dejan el «<» y el
// «>» dentro de lo firmado y fuera solo los dígitos (signed_verified.pdf, del corpus
// de pdf.js, que Firefox da por verificada y pyHanko por íntegra): vale igual,
// porque en el hueco sigue sin caber nada que no sea la firma.
func huecoHexadecimal(buf []byte, h0, h1 int) ([]byte, bool) {
	var digitos []byte
	switch {
	case buf[h0] == '<' && buf[h1-1] == '>':
		digitos = buf[h0+1 : h1-1]
	case buf[h0-1] == '<' && h1 < len(buf) && buf[h1] == '>':
		digitos = buf[h0:h1]
	default:
		return nil, false
	}
	crudo := make([]byte, len(digitos)/2)
	if _, err := hex.Decode(crudo, digitos); err != nil {
		return nil, false
	}
	return crudo, true
}

// diccionarioContieneElHueco ata el hueco a ESTE diccionario de firma: que el
// objeto empiece en la parte firmada y acabe después del hueco, y que lo que hay
// en el hueco sea su /Contents.
func (d *PDFDoc) diccionarioContieneElHueco(c campoDeFirma, h0 int, crudo []byte) bool {
	e, ok := d.xref[c.num]
	if c.num == 0 || !ok || e.enFlujo || e.offset < 0 || int(e.offset) >= h0 ||
		bytes.Contains(d.buf[e.offset:h0], []byte("endobj")) {
		return false
	}
	// El /Contents de una firma va en claro aunque el documento esté cifrado
	// (§7.6.2), y el lector lo deja como está (descifrarObjeto). Uno indirecto sí
	// pasa por el descifrado, y compararlo daría un falso negativo: ahí la
	// atadura la siguen dando las comprobaciones de arriba.
	if _, indirecto := c.sig["Contents"].(pdfRef); d.cripto == nil || !indirecto {
		if contenido, _ := d.resolver(c.sig["Contents"]).(pdfString); !bytes.Equal(contenido, crudo) {
			return false
		}
	}
	return true
}

// --- Lo que cambió después ----------------------------------------------------

// cambiosTras compara el fichero con la versión que acaba en `fin`, que es la
// que se firmó. `anotaciones` es el /P 3 de una firma de certificación (DocMDP),
// el único nivel que admite crear, modificar y borrar anotaciones (comentarios):
// ahí no son un cambio del documento, salvo las que tapan la página
// (comentarioAdmitido); en ninguna otra firma lo son.
//
// Se miran SOLO los objetos que ya estaban y se redefinieron después: uno nuevo
// no cambia nada mientras nadie lo enlace, y para enlazarlo hay que redefinir uno
// que ya estaba —la página, el catálogo—, que es el que se juzga.
func (d *PDFDoc) cambiosTras(fin, certificacion int) CambiosPosteriores {
	c := CambiosPosteriores{BytesFirmados: fin, BytesTotales: len(d.buf), Alcance: AlcanceNinguno}
	// Bytes delante de «%PDF-»: este lector los salta y la firma cuadra con lo
	// que queda, pero nadie los firmó, y quien lea el fichero desde el principio,
	// que es lo que dice /ByteRange, no da con lo firmado (pyHanko no lo abre).
	if d.delante > 0 {
		c.BytesTotales += d.delante
		c.Alcance, c.Objetos = AlcanceOtros, 1
		return c
	}
	// Se tolera el rabo de saltos que algunos escritores dejan tras %%EOF, como
	// en rangoCubreTodo; ahí no cabe un objeto.
	if fin >= len(d.buf)-8 {
		return c
	}
	// ponytail: cuenta los %%EOF del rabo; uno dentro de un flujo sin comprimir
	// sumaría de más. Es informativo: el alcance lo decide la comparación.
	c.Revisiones = bytes.Count(d.buf[fin:], []byte("%%EOF"))
	c.Alcance = AlcancePermitidos

	// Con la clave del documento: una revisión anterior de uno protegido pide la
	// misma, y sin ella todo lo anexado contaría como cambio.
	antes, err := d.releer(d.buf[:fin])
	raizNueva, _ := d.trailer["Root"].(pdfRef)
	if err != nil || c.Revisiones == 0 || d.colaSinIndice {
		// Bytes detrás de la firma que no forman una revisión que se pueda leer:
		// un lector que repare el fichero los vería, así que cuentan como cambio.
		// También con un %%EOF detrás, si hay objetos que ninguna tabla alcanza.
		c.Alcance, c.Objetos = AlcanceOtros, 1
		return c
	}
	dif := comparador{
		antes: antes, despues: d, raiz: raizNueva.Num,
		anotaciones: certificacion == 3, certificada: certificacion >= 2,
		relleno: map[string]bool{}, notas: map[int]bool{}, enlaces: &indiceEnlaces{},
	}
	// Un /Root con otro número es el catálogo entero reescrito: lo hace un sello de
	// documento de PAdES B-LTA para añadir el /DSS (pades-ocsp-sign-cert.pdf, de las
	// pruebas de DSS). Se juzga como si fuera el mismo objeto, con sus mismas reglas:
	// todo lo que no sean ellas —otra /OpenAction, otras /Pages— es un cambio.
	if raizVieja, _ := antes.trailer["Root"].(pdfRef); raizVieja.Num != raizNueva.Num &&
		!dif.permitido(raizNueva.Num, antes.resolver(raizVieja), d.resolver(raizNueva)) {
		c.Alcance, c.Objetos = AlcanceOtros, 1
		return c
	}
	paginaDe := d.paginasPorObjeto()
	paginas := map[int]bool{}
	comparados := 0
	for _, num := range d.objetosRedefinidosTras(antes) {
		comparados++
		if comparados > maxObjetosComparados {
			c.Objetos++
			continue
		}
		viejo, nuevo := antes.resolver(pdfRef{Num: num}), d.resolver(pdfRef{Num: num})
		if igualesPDF(viejo, nuevo, 0) || dif.permitido(num, viejo, nuevo) {
			continue
		}
		if p, ok := paginaDe[num]; ok {
			paginas[p+1] = true
		} else {
			c.Objetos++
		}
	}
	c.Objetos = max(c.Objetos, dif.propiedadesCambiadas())
	for p := range paginas {
		c.Paginas = append(c.Paginas, p)
	}
	sort.Ints(c.Paginas)
	switch {
	case len(c.Paginas) > 0 || c.Objetos > 0:
		c.Alcance = AlcanceOtros
	case len(dif.relleno) > 0:
		c.Alcance = AlcanceFormulario
	}
	for nombre := range dif.relleno {
		c.Campos = append(c.Campos, nombre)
	}
	// Con otros cambios el documento ya sale modificado, y los comentarios
	// dejan de ser la noticia.
	if c.Alcance != AlcanceOtros {
		c.Comentarios = paginasDeNotas(dif.notas, d, antes)
	}
	c.soloValidacion = c.Alcance == AlcancePermitidos && d.soloValidacionTras(dif)
	sort.Strings(c.Campos)
	return c
}

// objetosRedefinidosTras son los objetos de la versión firmada (`antes`) que ahora
// se leen de otra parte o ya no están, en orden. No basta con mirar lo escrito
// detrás de la firma: en el ataque de sombra «ocultar y sustituir», lo firmado ya
// traía una definición anterior que la firma tapaba, y una revisión que es solo
// una tabla vuelve a ella; y una tabla que marca libre un objeto, o que no lleva
// /Prev y no lo nombra, lo borra sin escribir nada. Un objeto dentro de un ObjStm
// reescrito no sale aquí, pero sí el ObjStm, que no es ningún cambio admitido.
// Los objetos nuevos no cuentan: no cambian nada mientras nadie los enlace, y
// para enlazarlos hay que redefinir uno que ya estaba.
func (d *PDFDoc) objetosRedefinidosTras(antes *PDFDoc) []int {
	var out []int
	for num, previa := range antes.xref {
		if e, sigue := d.xref[num]; !sigue || e != previa {
			out = append(out, num)
		}
	}
	sort.Ints(out)
	return out
}

// paginasPorObjeto: qué página es cada objeto de página y cada flujo de
// contenido, para decir «cambió la página 3» y no «cambió el objeto 41».
func (d *PDFDoc) paginasPorObjeto() map[int]int {
	out := map[int]int{}
	for i, p := range d.paginas {
		if p.num != 0 {
			out[p.num] = i
		}
		switch c := p.dict["Contents"].(type) {
		case pdfRef:
			out[c.Num] = i
		case pdfArray:
			for _, x := range c {
				if r, ok := x.(pdfRef); ok {
					out[r.Num] = i
				}
			}
		}
	}
	return out
}

// comparador juzga si un objeto redefinido después de firmar es de los cambios
// que trae firmar otra vez: el catálogo y el formulario con un campo más, la
// página con un widget de firma más, los metadatos de fecha y los datos de
// validación (/DSS). Es la lista que admite cualquier validador de PAdES; lo
// demás es un cambio del documento.
type comparador struct {
	antes, despues *PDFDoc
	raiz           int
	anotaciones    bool // DocMDP /P 3: las anotaciones se pueden crear, cambiar y borrar
	// certificada: DocMDP /P 2 o /P 3. Admiten firmar, pero no con un recuadro
	// nuevo que se vea (firmaQueTapa).
	certificada bool
	// soloSellos: lo que se mira tras /P 1 (soloValidacionTras). En las listas
	// solo puede aparecer un sello de documento que no se ve.
	soloSellos bool
	// relleno apunta los campos del formulario que cambiaron de valor.
	relleno map[string]bool
	// notas apunta las anotaciones que /P 3 dejó añadir, cambiar o quitar.
	notas map[int]bool
	// enlaces, de la versión firmada; ver aparienciaDeCampo.
	enlaces *indiceEnlaces
}

type reglaCambio func(viejo, nuevo pdfObj) bool

func cualquiera(_, _ pdfObj) bool { return true }

// esTexto: el valor nuevo es una cadena.
func esTexto(_, nuevo pdfObj) bool {
	_, ok := nuevo.(pdfString)
	return ok
}

func (k comparador) permitido(num int, viejo, nuevo pdfObj) bool {
	if num == k.raiz {
		return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{
			"AcroForm":   k.formularioConFirmas,
			"DSS":        cualquiera,
			"Extensions": cualquiera,
			// Firmar otra vez con una herramienta que sube la versión del fichero
			// (pyHanko pasa de 1.7 a 2.0) y le pone o actualiza el XMP: no cambia lo
			// que se ve. Son las dos claves del catálogo, además de las de arriba,
			// que admite la política por defecto de pyHanko.
			"Version":  k.versionNoBaja,
			"Metadata": k.metadatosXMP,
		})
	}
	var dict pdfDict
	switch v := nuevo.(type) {
	case pdfDict:
		dict = v
	case *pdfStream:
		dict = v.Dict
	case pdfArray:
		return k.soloAnadeFirmas(viejo, nuevo)
	}
	// Un comentario que ya estaba y se edita: solo con /P 3, solo si antes ya era
	// una anotación que no es un campo de formulario, y sin acabar en una de las
	// que tapan la página (comentarioAdmitido).
	if vd, ok := viejo.(pdfDict); ok && k.anotaciones && esAnotacionLibre(vd) && comentarioAdmitido(dict) {
		k.apuntarNota(num)
		return true
	}
	switch tipo, _ := dict["Type"].(pdfName); tipo {
	case "Page":
		return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{"Annots": k.soloAnadeFirmas})
	case "Pages":
		// iText 5.0 apunta su versión (/ITXT) en la raíz del árbol de páginas cada
		// vez que guarda, y una segunda firma hecha con él cambiaba la primera
		// (pkcs7_sha1.pdf, de las pruebas de DSS). No la lee ningún lector.
		return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{"ITXT": esTexto})
	}
	if k.esInfo(num) {
		return k.fechaDeInfo(viejo, nuevo)
	}
	if k.esFormulario(num) {
		return k.formularioConFirmas(viejo, nuevo)
	}
	// Lo último, porque es lo único que pide recorrer la versión firmada entera.
	return k.permitidoEnCampo(num, viejo, nuevo) || k.datoQueNoSePinta(num, "Metadata", "DSS", "VRI")
}

// esFormulario: el objeto es el /AcroForm del catálogo.
func (k comparador) esFormulario(num int) bool {
	forma, ok := k.catalogo()["AcroForm"].(pdfRef)
	return ok && forma.Num == num
}

// esInfo: el objeto es el diccionario /Info del trailer.
func (k comparador) esInfo(num int) bool {
	info, ok := k.despues.trailer["Info"].(pdfRef)
	return ok && info.Num == num
}

// fechaDeInfo: en el /Info solo cambian /ModDate y /Producer, que todo escritor
// pone al día cada vez que guarda. No se pintan. Lo demás puede cambiar de
// codificación, no de texto: Acrobat, al firmar otra vez, reescribe en
// PDFDocEncoding el autor y la aplicación que LibreOffice guardó en UTF-16
// (pdf14adobe.pdf, de las pruebas de firma de LibreOffice).
func (k comparador) fechaDeInfo(viejo, nuevo pdfObj) bool {
	reglas := map[pdfName]reglaCambio{"ModDate": cualquiera, "Producer": cualquiera}
	v, _ := k.antes.resolver(viejo).(pdfDict)
	for clave := range v {
		if reglas[clave] == nil {
			reglas[clave] = k.mismoTexto
		}
	}
	return k.soloCambia(viejo, nuevo, reglas)
}

// propiedadesCambiadas es 1 si el título, el autor, el asunto, las palabras clave o alguna de las
// personalizadas no son las que se firmaron. Se mira aparte de los objetos redefinidos porque un /Info nuevo cuelga del
// tráiler con otro número, y porque el XMP que un programa pone al día al guardar se admite
// entero (metadatosXMP). Pueden pasar del /Info al XMP o al revés; las fechas y los programas
// son de quien guarda: ABCpdf, al firmar otra vez, le pone un /Info al que no lo tenía
// (test_3624.pdf, de las pruebas de PyMuPDF).
func (k comparador) propiedadesCambiadas() int {
	viejo, _, err := k.antes.xmp()
	if err != nil {
		viejo = &paqueteXMP{}
	}
	nuevo, _, err := k.despues.xmp()
	if err != nil {
		nuevo = &paqueteXMP{}
	}
	a, d := k.antes.Huella(), k.despues.Huella()
	for nombre, dice := range map[xml.Name][2]string{
		xmpTitulo: {a.Titulo, d.Titulo}, xmpAutor: {a.Autor, d.Autor},
		xmpAsunto: {a.Asunto, d.Asunto}, xmpPalabras: {a.Palabras, d.Palabras},
	} {
		if !mismaPropiedad(dice[0], viejo.texto(nombre), dice[1], nuevo.texto(nombre)) {
			return 1
		}
	}
	// Las personalizadas, igual.
	viejas, nuevas := viejo.propias(), nuevo.propias()
	antes, ahora := k.antes.propiasDeInfo(), k.despues.propiasDeInfo()
	todas := maps.Clone(viejas)
	for _, m := range []map[string]string{nuevas, antes, ahora} {
		maps.Copy(todas, m)
	}
	for nombre := range todas {
		if !mismaPropiedad(cmp.Or(antes[nombre], viejas[nombre]), viejas[nombre], cmp.Or(ahora[nombre], nuevas[nombre]), nuevas[nombre]) {
			return 1
		}
	}
	return 0
}

// mismaPropiedad dice si lo que se lee ahora, y lo que diga ahora el XMP, es algo de lo que se
// firmó: podían no decir ya lo mismo.
func mismaPropiedad(antes, antesXMP, ahora, ahoraXMP string) bool {
	vale := func(s string) bool { return s == antes || s != "" && s == antesXMP }
	return vale(ahora) && (ahoraXMP == "" || vale(ahoraXMP))
}

// mismoTexto: las dos son cadenas de texto que dicen lo mismo.
func (k comparador) mismoTexto(viejo, nuevo pdfObj) bool {
	v, ok1 := k.antes.resolver(viejo).(pdfString)
	n, ok2 := k.despues.resolver(nuevo).(pdfString)
	return ok1 && ok2 && decodificarTextoPDF(v) == decodificarTextoPDF(n)
}

// permitidoEnCampo: lo que puede cambiar en un campo del formulario sin que sea
// tocar el documento: firmar uno de firma que estaba vacío, o rellenar uno.
func (k comparador) permitidoEnCampo(num int, viejo, nuevo pdfObj) bool {
	// Un campo de firma que estaba vacío y ahora está firmado: se le añade /V, y
	// la apariencia a él o a su widget si van separados.
	if vd, ok := viejo.(pdfDict); ok && k.firmaVaciaQueSeFirma(num, vd) {
		return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{"V": k.esFirma, "AP": cualquiera})
	}
	if nombre, ok := k.esRelleno(num, viejo, nuevo); ok {
		k.relleno[nombre] = true
		return true
	}
	return false
}

// firmaVaciaQueSeFirma: en la versión firmada, el objeto era un campo de firma sin
// firmar —o el widget de uno, que hereda el /FT de su padre—, y en la de ahora ese
// campo lleva una firma. Que se firme es lo que deja cambiar su apariencia: un
// campo vacío al que solo se le cambia el dibujo puede tapar la página con lo que
// quiera sin firmar nada.
func (k comparador) firmaVaciaQueSeFirma(num int, vd pdfDict) bool {
	for nodo, i := vd, 0; nodo != nil && i < profCampos; i++ {
		if nodo["V"] != nil {
			return false
		}
		if ft, _ := k.antes.resolver(nodo["FT"]).(pdfName); ft != "" {
			if ft != "Sig" {
				return false
			}
			ahora, _ := k.despues.resolver(pdfRef{Num: num}).(pdfDict)
			return ahora != nil && k.esFirma(nil, ahora["V"])
		}
		ref, ok := nodo["Parent"].(pdfRef)
		if !ok {
			return false
		}
		num = ref.Num
		nodo, _ = k.antes.resolver(ref).(pdfDict)
	}
	return false
}

// nombreXFA es con lo que se apunta en CambiosPosteriores.Campos el relleno de un
// formulario XFA: sus datos van en un solo flujo, sin nombres de campo.
const nombreXFA = "(XFA)"

// esRelleno dice si el objeto redefinido es un campo del formulario (o uno de sus
// widgets) al que solo se le cambió el VALOR y su dibujo, y devuelve su nombre
// completo. Es lo que hace cualquier lector al rellenar un formulario ya firmado:
// /V con lo escrito, /AP con cómo se ve, /AS en casillas y radios, /I en las
// listas, /RV en el texto enriquecido y /M con la fecha. Y lo que solo decide cómo
// se dibuja el valor —/DA, /Q, que se vea o no (/F)— o si se puede seguir
// tocando (bitsDeEstado): dan lo mismo que cambiar el /AP, que ya se admite, y
// los formularios con guion los cambian al rellenarlos. Es la lista de pyHanko.
// Ni el /Rect, ni el tipo, ni las acciones: un campo que cambia de sitio o de
// comportamiento no se ha rellenado, se ha cambiado.
func (k comparador) esRelleno(num int, viejo, nuevo pdfObj) (string, bool) {
	if st, ok := nuevo.(*pdfStream); ok {
		if _, era := viejo.(*pdfStream); !era || st == nil {
			return "", false
		}
		// Los datos de un formulario XFA híbrido: el flujo «datasets» del /XFA.
		if k.esDatosXFA(num) {
			return nombreXFA, true
		}
		return k.aparienciaDeCampo(num)
	}
	vd, ok := viejo.(pdfDict)
	if !ok {
		return "", false
	}
	nombre, ok := k.campoRellenable(vd)
	if !ok || !k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{
		"V": cualquiera, "AP": cualquiera, "AS": cualquiera, "I": cualquiera, "RV": cualquiera, "M": cualquiera,
		"DA": cualquiera, "Q": cualquiera, "F": cualquiera, "Ff": k.bitsDeEstado,
	}) {
		return "", false
	}
	return nombre, true
}

// bitsDeEstado: el /Ff solo cambia en solo lectura, obligatorio y no exportar
// (bits 1 a 3, ISO 32000-1 tabla 221), que es como queda un campo bloqueado
// tras firmar. Los demás cambian qué clase de campo es: una casilla que pasa a
// pulsador o un texto que pasa a contraseña.
func (k comparador) bitsDeEstado(viejo, nuevo pdfObj) bool {
	v, _ := comoEntero(k.antes.resolver(viejo))
	n, ok := comoEntero(k.despues.resolver(nuevo))
	return (ok || nuevo == nil) && (v^n)&^0b111 == 0
}

// campoRellenable es el nombre completo del campo al que pertenece un diccionario
// de la versión firmada (el campo o uno de sus widgets), si es de los que se
// rellenan: texto, botón o lista, con el tipo heredado de los padres. Una firma
// no se rellena.
func (k comparador) campoRellenable(vd pdfDict) (string, bool) {
	var ft pdfName
	nombre := ""
	for nodo, i := vd, 0; nodo != nil && i < profCampos; i++ {
		if ft == "" {
			ft, _ = k.antes.resolver(nodo["FT"]).(pdfName)
		}
		if t, ok := k.antes.resolver(nodo["T"]).(pdfString); ok {
			if nombre != "" {
				nombre = "." + nombre
			}
			nombre = decodificarTextoPDF(t) + nombre
		}
		nodo, _ = k.antes.resolver(nodo["Parent"]).(pdfDict)
	}
	return nombre, nombre != "" && (ft == "Tx" || ft == "Btn" || ft == "Ch")
}

// esDatosXFA: el objeto es el paquete «datasets» del /XFA del formulario que se
// firmó. Los demás paquetes (la plantilla, la configuración) no son datos.
func (k comparador) esDatosXFA(num int) bool {
	raiz, _ := k.antes.resolver(pdfRef{Num: k.raiz}).(pdfDict)
	forma, _ := k.antes.resolver(raiz["AcroForm"]).(pdfDict)
	xfa, _ := k.antes.resolver(forma["XFA"]).(pdfArray)
	for i := 0; i+1 < len(xfa); i += 2 {
		nombre, _ := k.antes.resolver(xfa[i]).(pdfString)
		if ref, ok := xfa[i+1].(pdfRef); ok && ref.Num == num && string(nombre) == "datasets" {
			return true
		}
	}
	return false
}

// bloqueaAlguno dice si ESTA firma bloqueó alguno de los campos rellenados
// después.
func (d *PDFDoc) bloqueaAlguno(c campoDeFirma, campos []string) bool {
	cerrojos := d.cerrojosDe(c)
	for _, campo := range campos {
		if cerrojos.bloquean(campo) {
			return true
		}
	}
	return false
}

// cerrojo es un diccionario de bloqueo ya leído: su /Action (All, Include o
// Exclude) y los nombres de sus /Fields.
type cerrojo struct {
	accion    pdfName
	nombrados map[string]bool
}

// cerrojos son los de una firma.
type cerrojos []cerrojo

// cerrojosDe son los bloqueos de una firma: su transformación FieldMDP
// (§12.8.2.4) y el /Lock de su campo (§12.7.4.5), que dicen lo mismo con las
// mismas claves.
func (d *PDFDoc) cerrojosDe(c campoDeFirma) cerrojos {
	dicts := []pdfDict{c.lock}
	refs, _ := d.resolver(c.sig["Reference"]).(pdfArray)
	for i, r := range refs {
		if i >= 8 {
			break
		}
		rd, _ := d.resolver(r).(pdfDict)
		if m, _ := d.resolver(rd["TransformMethod"]).(pdfName); m == "FieldMDP" {
			params, _ := d.resolver(rd["TransformParams"]).(pdfDict)
			dicts = append(dicts, params)
		}
	}
	var out cerrojos
	for _, dict := range dicts {
		if dict == nil {
			continue
		}
		accion, _ := d.resolver(dict["Action"]).(pdfName)
		c := cerrojo{accion: accion, nombrados: map[string]bool{}}
		lista, _ := d.resolver(dict["Fields"]).(pdfArray)
		for i, x := range lista {
			if s, ok := d.resolver(x).(pdfString); ok && i < maxCamposRecorridos {
				c.nombrados[decodificarTextoPDF(s)] = true
			}
		}
		out = append(out, c)
	}
	return out
}

// bloquean dice si alguno de los cerrojos bloquea el campo.
func (cs cerrojos) bloquean(campo string) bool {
	for _, c := range cs {
		// Nombrar un campo con hijos bloquea a todos los que cuelgan de él.
		nombrado := c.nombrados[campo]
		for i := 0; i < len(campo) && !nombrado; i++ {
			nombrado = campo[i] == '.' && c.nombrados[campo[:i]]
		}
		if c.accion == "All" || (c.accion == "Include" && nombrado) || (c.accion == "Exclude" && !nombrado) {
			return true
		}
	}
	return false
}

// bloqueosDeFirmas son los cerrojos de cada firma ya hecha del documento, por el
// nombre de su campo. Los de un campo de firma vacío aún no bloquean nada: lo
// hacen al firmarlo.
type bloqueosDeFirmas struct {
	firmas   []string
	cerrojos []cerrojos
}

func (d *PDFDoc) bloqueosDeFirmas() bloqueosDeFirmas {
	var b bloqueosDeFirmas
	for _, c := range d.camposDeFirma() {
		if cs := d.cerrojosDe(c); len(cs) > 0 {
			b.firmas = append(b.firmas, c.nombre)
			b.cerrojos = append(b.cerrojos, cs)
		}
	}
	return b
}

// quien es el campo de la firma que bloqueó el campo, o "" si ninguna lo hizo.
func (b bloqueosDeFirmas) quien(campo string) string {
	for i, cs := range b.cerrojos {
		if cs.bloquean(campo) {
			return b.firmas[i]
		}
	}
	return ""
}

func (k comparador) catalogo() pdfDict {
	c, _ := k.despues.resolver(pdfRef{Num: k.raiz}).(pdfDict)
	return c
}

// soloCambia: los dos diccionarios son iguales salvo en las claves con regla, y
// esas cumplen la suya.
func (k comparador) soloCambia(viejo, nuevo pdfObj, reglas map[pdfName]reglaCambio) bool {
	v, ok1 := k.antes.resolver(viejo).(pdfDict)
	n, ok2 := k.despues.resolver(nuevo).(pdfDict)
	if !ok1 || !ok2 {
		return false
	}
	for _, dic := range []pdfDict{v, n} {
		for clave := range dic {
			if igualesPDF(v[clave], n[clave], 0) {
				continue
			}
			if regla, ok := reglas[clave]; !ok || !regla(v[clave], n[clave]) {
				return false
			}
		}
	}
	return true
}

// formularioConFirmas: el /AcroForm solo gana campos de firma (y sus recursos).
func (k comparador) formularioConFirmas(viejo, nuevo pdfObj) bool {
	if viejo == nil {
		viejo = pdfDict{} // el primer campo del documento crea el formulario
	}
	return k.soloCambia(viejo, nuevo, map[pdfName]reglaCambio{
		"Fields": k.soloAnadeFirmas, "SigFlags": cualquiera, "DR": cualquiera, "DA": cualquiera,
		// Quien rellena pide a veces al lector que redibuje los campos: cambia cómo
		// se pinta el valor, no el valor.
		"NeedAppearances": cualquiera,
	})
}

// soloAnadeFirmas: el array nuevo conserva todo lo que había, y lo que añade son
// campos de firma YA firmados. Uno vacío no vale: su apariencia podría tapar la
// página con lo que quisiera sin firmar nada. Con /P 3 también valen las
// anotaciones que no son campos de formulario salvo las que tapan la página
// (comentarioAdmitido), y se pueden quitar.
func (k comparador) soloAnadeFirmas(viejo, nuevo pdfObj) bool {
	v, _ := k.antes.resolver(viejo).(pdfArray)
	n, ok := k.despues.resolver(nuevo).(pdfArray)
	if !ok || len(n)-len(v) > maxCamposRecorridos || (!k.anotaciones && len(n) < len(v)) {
		return false
	}
	quedan := map[int]bool{}
	for _, x := range n {
		if r, ok := x.(pdfRef); ok {
			quedan[r.Num] = true
		}
	}
	antes := map[int]bool{}
	for _, x := range v {
		r, ok := x.(pdfRef)
		if !ok {
			return false // algo directo que no se sabe seguir
		}
		if !quedan[r.Num] {
			// Se quitó algo: solo un comentario, y solo con /P 3.
			if d, _ := k.antes.resolver(x).(pdfDict); !k.anotaciones || !esAnotacionLibre(d) {
				return false
			}
			k.apuntarNota(r.Num)
			continue
		}
		antes[r.Num] = true
	}
	for _, x := range n {
		if r, ok := x.(pdfRef); ok && antes[r.Num] {
			continue
		}
		if !k.altaAdmitida(x) {
			return false
		}
	}
	return true
}

// altaAdmitida: lo que puede aparecer en la lista tras firmar. Una firma, sin un
// recuadro nuevo que tape la página si la firma juzgada certifica
// (firmaQueTapa); un campo de firma vacío que no se ve, que es como se deja
// preparado el sitio de la firma siguiente; o, con /P 3, un comentario admitido.
// Uno vacío que se ve, no: su dibujo podría tapar la página sin firmar nada.
// Tras /P 1, solo un sello de documento que no se ve.
func (k comparador) altaAdmitida(x pdfObj) bool {
	firma, esFirma := k.campoDeFirma(x)
	if k.soloSellos {
		sub, _ := k.despues.resolver(firma["SubFilter"]).(pdfName)
		return sub == subFiltroSelloDocumento && !k.firmaQueTapa(x)
	}
	if esFirma && ((firma != nil && !k.certificada) || !k.firmaQueTapa(x)) {
		return true
	}
	if d, _ := k.despues.resolver(x).(pdfDict); !k.anotaciones || !comentarioAdmitido(d) {
		return false
	}
	if r, ok := x.(pdfRef); ok {
		k.apuntarNota(r.Num)
	}
	return true
}

// firmaQueTapa: el widget de una firma nueva se ve en la página, porque tiene
// área y no está oculto. Tras una certificación /P 2 o /P 3 es el «Sneaky
// Signature Attack» (Rohlmann et al., IEEE S&P 2021): firmar está permitido, y el
// recuadro de una firma nueva, puesta donde se quiera y con cualquier
// certificado, dibuja lo que quiera encima de lo certificado. Lo admitido es
// firmar en un campo que ya estaba (firmaVaciaQueSeFirma), o sin recuadro.
// pyHanko, con su política por defecto, tampoco lo admite. Un widget oculto no
// se pinta, y quitarle /F después sería editarlo, que no se admite.
func (k comparador) firmaQueTapa(o pdfObj) bool {
	w, _ := k.despues.resolver(o).(pdfDict)
	if f, _ := comoEntero(k.despues.resolver(w["F"])); f&(2|32) != 0 { // Hidden, NoView
		return false
	}
	_, seVe := k.despues.rectDeAnotacion(w)
	return seVe
}

func (k comparador) apuntarNota(num int) {
	if k.notas != nil {
		k.notas[num] = true
	}
}

// paginasDeNotas: en qué páginas están las anotaciones apuntadas, desde 1. Una
// nueva o cambiada se busca en la versión de ahora; una quitada, en la firmada.
// /P 3 no deja cambiar las páginas, así que las dos numeran igual.
func paginasDeNotas(notas map[int]bool, versiones ...*PDFDoc) []int {
	if len(notas) == 0 {
		return nil
	}
	paginas := map[int]bool{}
	for _, v := range versiones {
		for i, p := range v.paginas {
			for _, x := range arrayResuelto(v, p.dict["Annots"]) {
				if r, ok := x.(pdfRef); ok && notas[r.Num] {
					paginas[i+1] = true
				}
			}
		}
	}
	out := make([]int, 0, len(paginas))
	for p := range paginas {
		out = append(out, p)
	}
	sort.Ints(out)
	return out
}

// comentarioAdmitido: lo que /P 3 deja añadir o editar. Es una anotación libre
// (esAnotacionLibre) que no es texto libre, sello ni censura. Esas tres pintan
// lo que quieran sobre la página, y quien comenta un documento certificado
// cambiaría con ellas lo que se lee sin que la certificación lo acuse. Es el
// «Evil Annotation Attack» (Rohlmann et al., IEEE S&P 2021), y su
// recomendación es prohibir justo esas tres. pyHanko va más allá y no admite
// ninguna anotación nueva tras /P 3. Aquí siguen valiendo las que marcan:
// notas, resaltados, formas y tinta.
//
// Quitar sí se puede, también estas: lo permite /P 3 (§12.8.2.2).
//
// Límite: la apariencia (/AP) de cualquier anotación puede dibujar lo que
// quiera, también la de una nota. Esto cierra los tres tipos cuyo uso
// corriente ya es poner contenido en la página.
func comentarioAdmitido(d pdfDict) bool {
	if !esAnotacionLibre(d) {
		return false
	}
	switch d["Subtype"] {
	case pdfName("FreeText"), pdfName("Stamp"), pdfName("Redact"):
		return false
	}
	return true
}

// esAnotacionLibre: una anotación (tiene /Subtype) que no es un widget. Los
// widgets son los campos de formulario y las firmas; esos no entran en el permiso
// de comentar.
func esAnotacionLibre(d pdfDict) bool {
	sub, ok := d["Subtype"].(pdfName)
	return ok && sub != "Widget" && d["FT"] == nil
}

// versionNoBaja: la /Version del catálogo solo sube (o aparece).
func (k comparador) versionNoBaja(viejo, nuevo pdfObj) bool {
	n, ok := nuevo.(pdfName)
	if !ok || len(n) != 3 || n[1] != '.' {
		return false
	}
	if viejo == nil {
		return true
	}
	v, ok := viejo.(pdfName)
	return ok && len(v) == 3 && n >= v
}

// metadatosXMP: el /Metadata nuevo es una referencia a un flujo XML, que es lo
// que es un XMP. No se mira lo que dice: no se pinta.
func (k comparador) metadatosXMP(viejo, nuevo pdfObj) bool {
	if viejo != nil {
		if _, ok := viejo.(pdfRef); !ok {
			return false
		}
	}
	ref, ok := nuevo.(pdfRef)
	if !ok {
		return false
	}
	flujo, ok := k.despues.resolver(ref).(*pdfStream)
	if !ok {
		return false
	}
	tipo, _ := flujo.Dict["Type"].(pdfName)
	sub, _ := flujo.Dict["Subtype"].(pdfName)
	return tipo == "Metadata" || sub == "XML"
}

// campoDeFirma: o es un widget o un campo /FT /Sig (heredado del padre). firma es
// su /V si está firmado, y nil si está vacío.
func (k comparador) campoDeFirma(o pdfObj) (firma pdfDict, es bool) {
	cd, _ := k.despues.resolver(o).(pdfDict)
	for i := 0; cd != nil && i < 8; i++ {
		if ft, _ := k.despues.resolver(cd["FT"]).(pdfName); ft == "Sig" {
			if !k.esFirma(nil, cd["V"]) {
				return nil, true
			}
			firma, _ = k.despues.resolver(cd["V"]).(pdfDict)
			return firma, true
		}
		cd, _ = k.despues.resolver(cd["Parent"]).(pdfDict)
	}
	return nil, false
}

func (k comparador) esFirma(_, nuevo pdfObj) bool {
	sig, ok := k.despues.resolver(nuevo).(pdfDict)
	return ok && sig["ByteRange"] != nil && sig["Contents"] != nil
}

// igualesPDF compara dos objetos como los lee el lector. Los números se comparan
// por valor —«612» y «612.0» son el mismo, y reescribir una página los cambia de
// uno a otro— y las referencias por número, sin seguirlas: si lo apuntado cambió,
// es otro objeto redefinido y se juzga por su lado.
func igualesPDF(a, b pdfObj, prof int) bool {
	if prof > 32 {
		return false
	}
	if na, ok := numeroPDF(a); ok {
		nb, ok := numeroPDF(b)
		return ok && na == nb
	}
	switch x := a.(type) {
	case pdfArray:
		y, ok := b.(pdfArray)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !igualesPDF(x[i], y[i], prof+1) {
				return false
			}
		}
		return true
	case pdfDict:
		y, ok := b.(pdfDict)
		return ok && diccionariosIguales(x, y, prof)
	case *pdfStream:
		y, ok := b.(*pdfStream)
		return ok && bytes.Equal(x.Raw, y.Raw) && diccionariosIguales(x.Dict, y.Dict, prof)
	}
	return igualesSimples(a, b)
}

// igualesSimples compara lo que no lleva dentro otros objetos.
func igualesSimples(a, b pdfObj) bool {
	switch x := a.(type) {
	case nil, pdfNull:
		switch b.(type) {
		case nil, pdfNull:
			return true
		}
		return false
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case pdfName:
		y, ok := b.(pdfName)
		return ok && x == y
	case pdfString:
		y, ok := b.(pdfString)
		return ok && bytes.Equal(x, y)
	case pdfRef:
		y, ok := b.(pdfRef)
		return ok && x.Num == y.Num
	}
	return false
}

func diccionariosIguales(x, y pdfDict, prof int) bool {
	if len(x) != len(y) {
		return false
	}
	for k, v := range x {
		if !igualesPDF(v, y[k], prof+1) {
			return false
		}
	}
	return true
}

func numeroPDF(o pdfObj) (float64, bool) {
	switch v := o.(type) {
	case int64:
		return float64(v), true
	case float64:
		if math.IsNaN(v) {
			return 0, false
		}
		return v, true
	}
	return 0, false
}
