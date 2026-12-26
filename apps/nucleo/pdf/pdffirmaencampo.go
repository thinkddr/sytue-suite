// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Firmar DENTRO de un campo de firma que ya trae el documento (§12.7.5.5).
//
// Un formulario que se manda a firmar suele llevar sus campos de firma vacíos,
// puestos por quien lo hizo: dónde va el recuadro, qué campos quedan bloqueados
// al firmar (/Lock) y qué se le pide a la firma (/SV, los «valores semilla»: los
// motivos admitidos, si tiene que certificar, de quién tiene que ser el
// certificado). Foxit y Acrobat firman ahí al pulsar el campo. Sin esto la firma
// salía en un campo nuevo y el del formulario seguía vacío, que es lo que ve quien
// lo recibe: «falta la firma».
//
// Solo por anexo (§7.5.6). Reescribir el documento reconstruye su formulario y el
// campo que se pidió dejaría de ser el mismo objeto; un documento que no se puede
// anexar se firma en un campo nuevo, como antes.
package pdf

import (
	"bytes"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

var (
	// ErrCampoDeFirma: el campo pedido no existe, no es de firma, ya está firmado
	// o no se puede escribir en él.
	ErrCampoDeFirma = errors.New("pdf: no se puede firmar en ese campo")
	// ErrSemillaDeFirma: la firma no cumple algo que el campo EXIGE (su /SV con la
	// bandera de obligatorio, o su /MDP). Lo que solo recomienda no se exige. El
	// error es un *SemillaIncumplida, que dice qué.
	ErrSemillaDeFirma = errors.New("pdf: la firma no cumple lo que exige el campo")
)

// Lo que exigía el campo y no se cumplió, para que la interfaz lo diga en su
// idioma: el certificado (de quién es, quién lo emitió, su uso), el sello de
// tiempo, el motivo, el tipo de firma (aprobación o certificación), o algo que
// aquí no se sabe hacer (otro formato de firma, otro resumen, la revocación
// dentro de la firma, una apariencia con nombre).
const (
	SemillaCertificado = "certificate"
	SemillaSello       = "timestamp"
	SemillaMotivo      = "reason"
	SemillaTipo        = "type"
	SemillaOtra        = "other"
)

// SemillaIncumplida es un ErrSemillaDeFirma con lo que faltó.
type SemillaIncumplida struct {
	Que     string
	Detalle string
}

func (e *SemillaIncumplida) Error() string { return ErrSemillaDeFirma.Error() + ": " + e.Detalle }
func (e *SemillaIncumplida) Unwrap() error { return ErrSemillaDeFirma }

func incumple(que, formato string, args ...any) error {
	return &SemillaIncumplida{Que: que, Detalle: fmt.Sprintf(formato, args...)}
}

// FirmaDelCampo es lo que la interfaz necesita saber de un campo de firma para
// ofrecer firmarlo como lo pidió quien hizo el formulario.
type FirmaDelCampo struct {
	Firmado bool `json:"firmado"`
	// Motivos son los que propone el formulario, en su orden. Con MotivoFijo solo
	// vale uno de ellos, o ninguno si la lista viene vacía (la norma lo dice con
	// un único «.»).
	Motivos    []string `json:"motivos,omitempty"`
	MotivoFijo bool     `json:"motivo_fijo,omitempty"`
	// Certifica, de 1 a 3, es el /P de la certificación que exige el campo; -1,
	// que exige una firma de aprobación. Cero si no dice nada.
	Certifica int `json:"certifica,omitempty"`
	// ExigeSello: sin sello de tiempo no se firma.
	ExigeSello bool `json:"exige_sello,omitempty"`
	// Bloquea: al firmar, otros campos del formulario dejan de poder cambiarse.
	Bloquea bool `json:"bloquea,omitempty"`
}

// campoParaFirmar es un campo de firma vacío, localizado y comprobado.
type campoParaFirmar struct {
	nombre string
	// num es el objeto del campo, que recibe el /V; widget, el del widget, que
	// recibe la apariencia. Son el mismo cuando campo y widget van juntos, que es
	// como los crean Acrobat y Word.
	num, widgetNum int
	dict, widget   pdfDict
	pagina         int // -1: el widget no está en ninguna página
	rect           [4]float64
	visible        bool
	giro           int // /MK /R: 0, 90, 180 o 270
	lock           pdfDict
	semilla        semillaFirma
}

// firmaDelCampo describe un campo de firma: si ya está firmado y, si no, lo que
// pide su /SV.
func (d *PDFDoc) firmaDelCampo(dict pdfDict) *FirmaDelCampo {
	info := &FirmaDelCampo{}
	if _, ok := d.resolver(dict["V"]).(pdfDict); ok {
		info.Firmado = true
		return info
	}
	s := d.leerSemilla(dict)
	info.Motivos, info.MotivoFijo = s.motivos, s.obligatorio(svMotivos) && s.motivos != nil
	if len(s.motivos) == 1 && s.motivos[0] == "." {
		info.Motivos = nil
	}
	switch {
	case s.mdp == 0:
		info.Certifica = -1
	case s.mdp > 0:
		info.Certifica = s.mdp
	}
	info.ExigeSello = s.sello
	_, info.Bloquea = d.resolver(dict["Lock"]).(pdfDict)
	return info
}

// campoParaFirmar localiza el campo de firma vacío con ese nombre completo.
func (d *PDFDoc) campoParaFirmar(nombre string) (campoParaFirmar, error) {
	ref, dict, efectivo := d.campoPorNombre(nombre)
	if dict == nil {
		return campoParaFirmar{}, fmt.Errorf("%w: no hay ningún campo «%s»", ErrCampoDeFirma, nombre)
	}
	if ft, _ := d.resolver(efectivo["FT"]).(pdfName); ft != "Sig" {
		return campoParaFirmar{}, fmt.Errorf("%w: «%s» no es un campo de firma", ErrCampoDeFirma, nombre)
	}
	if _, firmado := d.resolver(dict["V"]).(pdfDict); firmado {
		return campoParaFirmar{}, fmt.Errorf("%w: «%s» ya está firmado", ErrCampoDeFirma, nombre)
	}
	if d.banderas(efectivo)&1 != 0 {
		return campoParaFirmar{}, fmt.Errorf("%w: «%s» es de solo lectura", ErrCampoDeFirma, nombre)
	}
	c := campoParaFirmar{nombre: nombre, num: numDeRef(ref), dict: dict, widgetNum: numDeRef(ref), widget: dict, pagina: -1}
	if hijos, ok := d.resolver(dict["Kids"]).(pdfArray); ok && len(hijos) > 0 {
		w, _ := d.resolver(hijos[0]).(pdfDict)
		c.widget, c.widgetNum = w, numDeRef(hijos[0])
	}
	// El anexo reescribe los dos con la generación 0, así que tienen que ser
	// objetos propios y de esa generación (ver admiteIncremental).
	for _, n := range []int{c.num, c.widgetNum} {
		if n <= 0 || d.generacion(n) != 0 {
			return campoParaFirmar{}, fmt.Errorf("%w: «%s» no es un objeto que se pueda anexar", ErrCampoDeFirma, nombre)
		}
	}
	if c.widget == nil {
		return campoParaFirmar{}, fmt.Errorf("%w: «%s» no tiene widget", ErrCampoDeFirma, nombre)
	}
	if p, hay := d.indicePorWidget()[c.widgetNum]; hay {
		c.pagina = p
	}
	c.rect, _ = (&lienzo{d: d}).rectangulo(c.widget["Rect"])
	f, _ := comoEntero(d.resolver(c.widget["F"]))
	c.visible = c.pagina >= 0 && f&(2|32) == 0 && c.rect[2]-c.rect[0] > 1 && c.rect[3]-c.rect[1] > 1
	if mk, ok := d.resolver(c.widget["MK"]).(pdfDict); ok {
		if r, ok := comoEntero(d.resolver(mk["R"])); ok && r%90 == 0 {
			c.giro = int((r%360 + 360) % 360)
		}
	}
	c.lock, _ = d.resolver(dict["Lock"]).(pdfDict)
	c.semilla = d.leerSemilla(dict)
	return c, nil
}

// campoPorNombre recorre el formulario y devuelve el campo TERMINAL con ese
// nombre completo: su referencia, su diccionario y los atributos heredados (el
// /FT y el /Ff suelen venir del padre).
func (d *PDFDoc) campoPorNombre(nombre string) (pdfObj, pdfDict, pdfDict) {
	campos, _ := d.resolver(d.formulario()["Fields"]).(pdfArray)
	b := busquedaDeCampo{d: d, nombre: nombre, vistos: map[int]bool{}}
	return b.en(campos, "", pdfDict{}, 0)
}

// busquedaDeCampo es el recorrido de campoPorNombre, con sus topes: cada objeto una
// vez y no más de maxCamposRecorridos.
type busquedaDeCampo struct {
	d          *PDFDoc
	nombre     string
	vistos     map[int]bool
	recorridos int
}

func (b *busquedaDeCampo) en(arr pdfArray, padre string, heredado pdfDict, prof int) (pdfObj, pdfDict, pdfDict) {
	for _, x := range arr {
		if prof > profCampos || b.recorridos >= maxCamposRecorridos {
			return nil, nil, nil
		}
		b.recorridos++
		cd, ok := b.nuevo(x)
		if !ok {
			continue
		}
		completo := b.d.nombreCompleto(padre, cd)
		efectivo := conLoHeredado(heredado, cd)
		hijos, _ := b.d.resolver(cd["Kids"]).(pdfArray)
		switch {
		case b.d.hijosSonCampos(hijos):
			if !strings.HasPrefix(b.nombre, completo) {
				continue
			}
			if r, c, e := b.en(hijos, completo, efectivo, prof+1); c != nil {
				return r, c, e
			}
		case completo == b.nombre:
			return x, cd, efectivo
		}
	}
	return nil, nil, nil
}

// nuevo es el diccionario de `x`, si no se había visto ya.
func (b *busquedaDeCampo) nuevo(x pdfObj) (pdfDict, bool) {
	if r, ok := x.(pdfRef); ok {
		if b.vistos[r.Num] {
			return nil, false
		}
		b.vistos[r.Num] = true
	}
	cd, ok := b.d.resolver(x).(pdfDict)
	return cd, ok
}

// conCampo resuelve opts.Campo: la página y el recuadro pasan a ser los del campo,
// y lo que exige su /SV se aplica o se comprueba. Lo que depende del certificado
// lo mira admiteCertificado.
func (d *PDFDoc) conCampo(opts OpcionesFirma) (OpcionesFirma, error) {
	if opts.Campo == "" || opts.campo != nil {
		return opts, nil
	}
	if opts.selloDeDocumento {
		return opts, fmt.Errorf("%w: un sello de documento no va en un campo del formulario", ErrCampoDeFirma)
	}
	c, err := d.campoParaFirmar(opts.Campo)
	if err != nil {
		return opts, err
	}
	opts.campo = &c
	opts.Pagina, opts.Rect = max(c.pagina, 0), [4]float64{}
	if c.visible {
		opts.Rect = c.rect
	} else {
		opts.Trazos = nil
	}
	if err := c.semilla.aplicar(&opts); err != nil {
		return opts, err
	}
	return opts, nil
}

// firmaEnCampo es conCampo más lo que el campo exige del certificado, para los
// caminos que ya lo tienen.
func (d *PDFDoc) firmaEnCampo(opts OpcionesFirma, firmante []*x509.Certificate) (OpcionesFirma, error) {
	opts, err := d.conCampo(opts)
	if err != nil || opts.campo == nil {
		return opts, err
	}
	return opts, opts.campo.semilla.admiteCertificado(firmante)
}

// --- Los valores semilla (/SV, §12.7.5.5) ----------------------------------------

// Las banderas de /Ff en /SV: la entrada correspondiente es obligatoria.
const (
	svFiltro     = 1
	svSubFiltro  = 2
	svVersion    = 4
	svMotivos    = 8
	svRevocacion = 32
	svResumen    = 64
	svBloquear   = 128
	svApariencia = 256
)

// Y las de /Ff en /Cert.
const (
	svCertSujeto   = 1
	svCertEmisor   = 2
	svCertPolitica = 4
	svCertDN       = 8
	svCertUso      = 32
)

// semillaFirma es el /SV de un campo, leído.
type semillaFirma struct {
	ff         int64
	filtro     pdfName
	subFiltros []pdfName
	resumenes  []pdfName
	motivos    []string
	version    int64
	revocacion bool
	apariencia bool
	// bloquear es /LockDocument (PDF 2.0): «true», «false» o «auto».
	bloquear pdfName
	// mdp es el /P de /MDP: 0 aprobación, 1-3 certificación; -1 si no lo hay.
	mdp   int
	sello bool
	cert  semillaCert
}

type semillaCert struct {
	ff        int64
	sujetos   []*x509.Certificate
	emisores  []*x509.Certificate
	politicas []string
	dns       []map[string]string
	usos      []string
	ilegibles bool // algún certificado o DN no se pudo leer
}

func (s semillaFirma) obligatorio(bandera int64) bool { return s.ff&bandera != 0 }

// leerSemilla lee el /SV del campo; sin él, una semilla vacía que no pide nada.
func (d *PDFDoc) leerSemilla(campo pdfDict) semillaFirma {
	s := semillaFirma{mdp: -1}
	sv, ok := d.resolver(campo["SV"]).(pdfDict)
	if !ok {
		return s
	}
	s.ff, _ = comoEntero(d.resolver(sv["Ff"]))
	s.filtro, _ = d.resolver(sv["Filter"]).(pdfName)
	s.subFiltros = d.listaDeNombres(sv["SubFilter"])
	s.resumenes = d.listaDeNombres(sv["DigestMethod"])
	if arr, ok := d.resolver(sv["Reasons"]).(pdfArray); ok {
		s.motivos = []string{}
		for i, x := range arr {
			if t, ok := d.resolver(x).(pdfString); ok && i < 64 {
				s.motivos = append(s.motivos, decodificarTextoPDF(t))
			}
		}
	}
	s.version, _ = comoEntero(d.resolver(sv["V"]))
	s.revocacion, _ = d.resolver(sv["AddRevInfo"]).(bool)
	_, s.apariencia = d.resolver(sv["AppearanceFilter"]).(pdfString)
	switch v := d.resolver(sv["LockDocument"]).(type) {
	case pdfName:
		s.bloquear = v
	case bool:
		s.bloquear = pdfName(fmt.Sprint(v))
	}
	if mdp, ok := d.resolver(sv["MDP"]).(pdfDict); ok {
		if p, ok := comoEntero(d.resolver(mdp["P"])); ok && p >= 0 && p <= 3 {
			s.mdp = int(p)
		}
	}
	if ts, ok := d.resolver(sv["TimeStamp"]).(pdfDict); ok {
		f, _ := comoEntero(d.resolver(ts["Ff"]))
		s.sello = f&1 != 0
	}
	if cert, ok := d.resolver(sv["Cert"]).(pdfDict); ok {
		s.cert = d.leerSemillaCert(cert)
	}
	return s
}

func (d *PDFDoc) leerSemillaCert(cert pdfDict) semillaCert {
	c := semillaCert{}
	c.ff, _ = comoEntero(d.resolver(cert["Ff"]))
	var malos [3]bool
	c.sujetos, malos[0] = d.certificadosDeSemilla(cert["Subject"])
	c.emisores, malos[1] = d.certificadosDeSemilla(cert["Issuer"])
	c.dns, malos[2] = d.nombresDeSemilla(cert["SubjectDN"])
	c.ilegibles = malos[0] || malos[1] || malos[2]
	for _, t := range d.textosDeSemilla(cert["OID"]) {
		c.politicas = append(c.politicas, strings.TrimSpace(t))
	}
	c.usos = d.textosDeSemilla(cert["KeyUsage"])
	return c
}

// maxSemilla es cuántos elementos de cada lista de un /SV se leen.
const maxSemilla = 32

// textosDeSemilla son las cadenas de una lista del /SV.
func (d *PDFDoc) textosDeSemilla(o pdfObj) []string {
	arr, _ := d.resolver(o).(pdfArray)
	var out []string
	for _, x := range arr[:min(len(arr), maxSemilla)] {
		if t, ok := d.resolver(x).(pdfString); ok {
			out = append(out, string(t))
		}
	}
	return out
}

// certificadosDeSemilla son los certificados (DER) de una lista del /SV, y si alguno
// no se pudo leer: entonces la condición no se puede comprobar.
func (d *PDFDoc) certificadosDeSemilla(o pdfObj) (out []*x509.Certificate, ilegibles bool) {
	for _, der := range d.textosDeSemilla(o) {
		x, err := x509.ParseCertificate([]byte(der))
		if err != nil {
			ilegibles = true
			continue
		}
		out = append(out, x)
	}
	return out, ilegibles
}

// nombresDeSemilla son los /SubjectDN del /SV: cada uno, atributo → valor.
func (d *PDFDoc) nombresDeSemilla(o pdfObj) (out []map[string]string, ilegibles bool) {
	arr, _ := d.resolver(o).(pdfArray)
	for _, x := range arr[:min(len(arr), maxSemilla)] {
		dn, ok := d.resolver(x).(pdfDict)
		if !ok {
			continue
		}
		m := map[string]string{}
		for k, v := range dn {
			t, ok := d.resolver(v).(pdfString)
			if !ok {
				ilegibles = true
				continue
			}
			m[string(k)] = decodificarTextoPDF(t)
		}
		out = append(out, m)
	}
	return out, ilegibles
}

// aplicar ajusta las opciones a lo que pide el campo, o dice por qué no se puede.
//
//nolint:gocognit,gocyclo // una comprobación por entrada del /SV, en el orden de la norma
func (s semillaFirma) aplicar(opts *OpcionesFirma) error {
	if s.obligatorio(svFiltro) && s.filtro != "" && s.filtro != "Adobe.PPKLite" {
		return incumple(SemillaOtra, "pide el gestor de firma %s", s.filtro)
	}
	// /SubFilter va por orden de preferencia: el primero que se sepa escribir.
	if len(s.subFiltros) > 0 {
		i := slices.IndexFunc(s.subFiltros, func(n pdfName) bool {
			return n == subFiltroPAdES || n == subFiltroPKCS7
		})
		switch {
		case i >= 0:
			opts.subFiltro = s.subFiltros[i]
		case s.obligatorio(svSubFiltro):
			return incumple(SemillaOtra, "pide un formato de firma que no se sabe escribir (%s)", s.subFiltros[0])
		}
	}
	if s.obligatorio(svVersion) && s.version > 3 {
		return incumple(SemillaOtra, "pide una versión de los valores semilla posterior a PDF 2.0")
	}
	if s.obligatorio(svMotivos) && s.motivos != nil {
		switch {
		case len(s.motivos) == 1 && s.motivos[0] == ".":
			if opts.Motivo != "" {
				return incumple(SemillaMotivo, "no admite que la firma diga un motivo")
			}
		case opts.Motivo == "" && len(s.motivos) > 0:
			opts.Motivo = s.motivos[0]
		case !slices.Contains(s.motivos, opts.Motivo):
			return incumple(SemillaMotivo, "el motivo tiene que ser uno de los del formulario")
		}
	}
	if s.revocacion && s.obligatorio(svRevocacion) {
		return incumple(SemillaOtra, "pide incluir la revocación dentro de la firma")
	}
	if s.obligatorio(svResumen) && len(s.resumenes) > 0 && !slices.Contains(s.resumenes, "SHA256") {
		return incumple(SemillaOtra, "pide un resumen distinto de SHA-256 (%s)", s.resumenes[0])
	}
	if s.apariencia && s.obligatorio(svApariencia) {
		return incumple(SemillaOtra, "pide una apariencia con nombre que aquí no existe")
	}
	switch {
	case s.mdp == 0 && opts.Bloquear:
		return incumple(SemillaTipo, "el campo es para una firma de aprobación, no para certificar")
	case s.mdp > 0:
		opts.Bloquear, opts.permisos = true, s.mdp
	}
	if s.bloquear == "true" && !opts.Bloquear {
		opts.cerrojoTotal = true
	}
	if s.bloquear == "false" && s.obligatorio(svBloquear) && opts.Bloquear && max(opts.permisos, 1) == 1 {
		return incumple(SemillaTipo, "el campo no admite bloquear el documento")
	}
	return nil
}

// admiteCertificado comprueba las restricciones OBLIGATORIAS de /Cert. Las otras
// son un filtro para elegir certificado, no un requisito.
//
//nolint:gocognit // una comprobación por entrada de /Cert
func (s semillaFirma) admiteCertificado(cadena []*x509.Certificate) error {
	c := s.cert
	if len(cadena) == 0 || c.ff == 0 {
		return nil
	}
	if c.ilegibles {
		return incumple(SemillaCertificado, "sus condiciones sobre el certificado no se pueden leer")
	}
	firmante := cadena[0]
	if c.ff&svCertSujeto != 0 && len(c.sujetos) > 0 && !slices.ContainsFunc(c.sujetos, func(x *x509.Certificate) bool {
		return bytes.Equal(x.RawIssuer, firmante.RawIssuer) && x.SerialNumber.Cmp(firmante.SerialNumber) == 0
	}) {
		return incumple(SemillaCertificado, "solo lo pueden firmar unos certificados concretos")
	}
	if c.ff&svCertEmisor != 0 && len(c.emisores) > 0 && !emitidoPorAlguno(cadena, c.emisores) {
		return incumple(SemillaCertificado, "el certificado tiene que ser de una autoridad concreta")
	}
	if c.ff&svCertPolitica != 0 && len(c.politicas) > 0 && !tienePolitica(firmante, c.politicas) {
		return incumple(SemillaCertificado, "el certificado no tiene la política que pide")
	}
	if c.ff&svCertDN != 0 && len(c.dns) > 0 && !slices.ContainsFunc(c.dns, func(dn map[string]string) bool {
		return tieneAtributos(firmante, dn)
	}) {
		return incumple(SemillaCertificado, "el titular del certificado no es el que pide")
	}
	if c.ff&svCertUso != 0 && len(c.usos) > 0 && !slices.ContainsFunc(c.usos, func(u string) bool {
		return cumpleUso(firmante.KeyUsage, u)
	}) {
		return incumple(SemillaCertificado, "el certificado no tiene el uso de clave que pide")
	}
	return nil
}

// tienePolitica: el certificado declara alguna de las políticas. Se miran los dos
// campos de crypto/x509: Policies admite OID que no caben en un int.
func tienePolitica(c *x509.Certificate, politicas []string) bool {
	return slices.ContainsFunc(c.Policies, func(oid x509.OID) bool { return slices.Contains(politicas, oid.String()) }) ||
		slices.ContainsFunc(c.PolicyIdentifiers, func(oid asn1.ObjectIdentifier) bool { return slices.Contains(politicas, oid.String()) })
}

// emitidoPorAlguno: alguna autoridad de la cadena es una de las admitidas, o la
// firmó una de ellas (§12.7.5.5: «directa o indirectamente»).
func emitidoPorAlguno(cadena, emisores []*x509.Certificate) bool {
	for _, x := range cadena {
		for _, e := range emisores {
			if bytes.Equal(x.Raw, e.Raw) && x != cadena[0] {
				return true
			}
			if bytes.Equal(x.RawIssuer, e.RawSubject) && x.CheckSignatureFrom(e) == nil {
				return true
			}
		}
	}
	return false
}

// atributosDN traduce los nombres cortos de un /SubjectDN a su OID. Un nombre que
// no está aquí puede venir ya como OID con puntos.
var atributosDN = map[string]string{
	"CN": "2.5.4.3", "SN": "2.5.4.4", "SERIALNUMBER": "2.5.4.5", "C": "2.5.4.6",
	"L": "2.5.4.7", "ST": "2.5.4.8", "STREET": "2.5.4.9", "O": "2.5.4.10", "OU": "2.5.4.11",
	"T": "2.5.4.12", "TITLE": "2.5.4.12", "GIVENNAME": "2.5.4.42", "GN": "2.5.4.42",
	"ORGANIZATIONIDENTIFIER": "2.5.4.97", "E": "1.2.840.113549.1.9.1",
	"EMAIL": "1.2.840.113549.1.9.1", "EMAILADDRESS": "1.2.840.113549.1.9.1",
	"DC": "0.9.2342.19200300.100.1.25", "UID": "0.9.2342.19200300.100.1.1",
}

// tieneAtributos: el titular del certificado lleva todos los del diccionario.
func tieneAtributos(c *x509.Certificate, dn map[string]string) bool {
	for clave, valor := range dn {
		oid, ok := atributosDN[strings.ToUpper(clave)]
		if !ok {
			oid = clave
		}
		if !slices.ContainsFunc(c.Subject.Names, func(a pkix.AttributeTypeAndValue) bool {
			s, ok := a.Value.(string)
			return ok && a.Type.String() == oid && strings.EqualFold(strings.TrimSpace(s), strings.TrimSpace(valor))
		}) {
			return false
		}
	}
	return true
}

// cumpleUso compara el /KeyUsage del certificado con una cadena del /SV: nueve
// posiciones en el orden del RFC 5280 (firma digital, no repudio, cifrado de
// clave…), «1» tiene que estar, «0» no puede estar y «X» da igual.
func cumpleUso(uso x509.KeyUsage, patron string) bool {
	if len(patron) != 9 {
		return false
	}
	for i, ch := range patron {
		tiene := uso&(1<<i) != 0
		if (ch == '1' && !tiene) || (ch == '0' && tiene) {
			return false
		}
	}
	return true
}

// --- Escribir la firma en su campo ---------------------------------------------

// firmarEnSuCampo pone la firma en el /V del campo y su apariencia en el widget.
// La página no se toca: el widget ya está en su /Annots. Ni el /Rect ni nada más
// del campo cambian, que es lo que un validador admite tras una firma anterior.
func firmarEnSuCampo(opts OpcionesFirma, nuevos map[int]objetoSalida, numSig int, reservar func() int) {
	c := opts.campo
	numAp := reservar()
	if c.visible {
		nuevos[numAp] = aparienciaDerecha(opts, c.giro, escritorEnAnexo{nuevos, reservar})
	} else {
		nuevos[numAp] = aparienciaVacia()
	}
	campo := copiaLlana(c.dict)
	campo["V"] = pdfRef{Num: numSig}
	widget := campo
	if c.widgetNum != c.num {
		widget = copiaLlana(c.widget)
		nuevos[c.widgetNum] = objetoSalida{valor: widget}
	}
	widget["AP"] = pdfDict{"N": pdfRef{Num: numAp}}
	nuevos[c.num] = objetoSalida{valor: campo}
}

// aparienciaDerecha dibuja la firma derecha como se ve, en un campo girado (/MK
// /R) o en una página girada. La rúbrica, que llega en el recuadro de la página, se
// lleva a la caja derecha.
func aparienciaDerecha(opts OpcionesFirma, giro int, w pdffuente.Escritor) objetoSalida {
	if giro == 0 {
		return objetoAparienciaFirma(opts, w)
	}
	r := opts.Rect
	caja, m := cajaDerecha(r, giro)
	sx, sy := caja[2]/(r[2]-r[0]), caja[3]/(r[3]-r[1])
	trazos := make([][][2]float64, len(opts.Trazos))
	for i, tr := range opts.Trazos {
		trazos[i] = make([][2]float64, len(tr))
		for j, p := range tr {
			trazos[i][j] = [2]float64{(p[0] - r[0]) * sx, (p[1] - r[1]) * sy}
		}
	}
	opts.Rect, opts.Trazos = caja, trazos
	ap := objetoAparienciaFirma(opts, w)
	if d, ok := ap.valor.(pdfDict); ok {
		d["Matrix"] = m
	}
	return ap
}

// referenciaDeCerrojo es la transformación FieldMDP (§12.8.2.4) que lleva la
// firma de un campo con /Lock: así la ven también los lectores que miran la firma
// y no el campo, que es lo que hacen Acrobat y pyHanko. Con /LockDocument a true
// en su /SV, además, /P 1: nada puede cambiar después (PDF 2.0).
func referenciaDeCerrojo(opts OpcionesFirma, raiz pdfRef) pdfObj {
	if opts.campo == nil || (opts.campo.lock == nil && !opts.cerrojoTotal) {
		return nil
	}
	params := pdfDict{
		"Type": pdfName("TransformParams"), "V": pdfName("1.2"),
		"Action": pdfName("Include"), "Fields": pdfArray{},
	}
	if l := opts.campo.lock; l != nil {
		for _, k := range []pdfName{"Action", "Fields", "P"} {
			if v, hay := l[k]; hay {
				params[k] = v
			}
		}
	}
	if opts.cerrojoTotal {
		params["P"] = int64(1)
	}
	return pdfDict{
		"Type":            pdfName("SigRef"),
		"TransformMethod": pdfName("FieldMDP"),
		"TransformParams": params,
		// La norma 1.7 lo pide para FieldMDP: el objeto sobre el que se juzga, que
		// es el catálogo.
		"Data": raiz,
	}
}

// conSelloSiLoExige resuelve el campo y comprueba que el certificado y el sello
// son los que pide. Es lo que comparten los dos caminos de firmar con un .p12.
func conSelloSiLoExige(doc *PDFDoc, opts OpcionesFirma, cadena []*x509.Certificate) (OpcionesFirma, error) {
	opts, err := doc.firmaEnCampo(opts, cadena)
	if err != nil {
		return opts, err
	}
	if opts.campo == nil || !opts.campo.semilla.sello {
		return opts, nil
	}
	pedir := opts.Sello
	if pedir == nil {
		return opts, incumple(SemillaSello, "pide sello de tiempo y no hay autoridad de sellado elegida")
	}
	// Con un fichero de certificado, una autoridad caída deja la firma sin sello
	// (construirCMS); aquí no, porque el campo lo pide.
	opts.Sello = func(resumen []byte) ([]byte, error) {
		token, err := pedir(resumen)
		switch {
		case err != nil:
			return nil, incumple(SemillaSello, "pide sello de tiempo y la autoridad no lo ha dado: %v", err)
		case len(token) == 0:
			return nil, incumple(SemillaSello, "pide sello de tiempo y la autoridad no lo ha dado")
		}
		return token, nil
	}
	return opts, nil
}
