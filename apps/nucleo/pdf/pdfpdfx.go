// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// PDF/X-4 (ISO 15930-7): la copia que se manda a la imprenta. Dice para qué impresión está
// preparada, por dónde se corta cada hoja y qué perfil lleva el color de pantalla, que la
// imprenta convierte; y se queda sin lo que una imprenta no imprime: comentarios, enlaces,
// acciones y marcadores.
//
// Se niega si una fuente no va dentro, como el PDF/A: lo declararía sin cumplirlo. No hay aquí
// un validador certificado de PDF/X.

// Los perfiles son los de colord, de dominio público (datos/LICENCIA-perfiles-icc.txt), y el
// de sRGB, el que genera Little CMS.
//
//go:embed datos/srgb.icc datos/fogra39.icc.gz datos/fogra47.icc.gz datos/ifra26.icc.gz
var perfilesDeImprenta embed.FS

// condicionDeImprenta es una impresión normalizada: con qué papel y qué tinta.
type condicionDeImprenta struct {
	clave string
	// registrada es su nombre en el registro del ICC, y norma, lo que describe.
	registrada, norma string
	// tinta es la que aguanta, en tanto por ciento.
	tinta float64
}

var condicionesDeImprenta = []condicionDeImprenta{
	{clave: "fogra39", registrada: "FOGRA39", norma: "Offset printing on coated paper (ISO 12647-2:2004)", tinta: 330},
	{clave: "fogra47", registrada: "FOGRA47", norma: "Offset printing on uncoated paper (ISO 12647-2:2004)", tinta: 300},
	{clave: "ifra26", registrada: "IFRA26", norma: "Coldset newspaper printing (ISO 12647-3:2005)", tinta: 240},
}

const (
	registroDeCondiciones = "http://www.color.org"
	versionPDFX           = "PDF/X-4"

	// maxPerfil acota el que se da: los más grandes, de alta resolución, no llegan.
	maxPerfil = 6 << 20
	// orillaDeMarcas es lo que se añade alrededor de la sangre para las marcas, en puntos.
	orillaDeMarcas = 24
	largoDeMarca   = 15
	maxSangre      = 50
)

// OpcionesDePDFX dice cómo se prepara la copia.
type OpcionesDePDFX struct {
	// Condicion es para qué impresión: «fogra39», «fogra47» o «ifra26». Vacía, la que ya
	// declara el documento, y si no declara ninguna, la primera.
	Condicion string
	// Perfil es el ICC de quien lo va a imprimir, y manda sobre Condicion.
	Perfil []byte
	// Titulo es el de la copia. Vacío, el del documento, y si no tiene, Nombre: el del fichero.
	Titulo, Nombre string
	// Sangre es lo que se imprime más allá del corte, en milímetros.
	Sangre float64
	// Marcas dibuja las de corte y de registro, y una tira de color, fuera de la sangre.
	Marcas bool
	// Ver son las anotaciones que se imprimen; las demás no van.
	Ver   QueSeImprime
	Fecha time.Time
}

const errSinFuentes = "These fonts are not inside the file, so it cannot be prepared for printing: %s."

var (
	errPerfilDeImprenta = &OperationFailure{
		Status: 422, Code: "pdf_print_profile",
		Message: "The ICC profile must be the one of a printing press, in CMYK.",
	}
	errImprentaCifrada = &OperationFailure{
		Status: 422, Code: "pdf_print_protected",
		Message: "Remove the protection first: a press cannot open a protected document.",
	}
)

var rePDFX = expresion.Perezosa(`GTS_PDFXVersion\s*(?:=\s*["']|>)\s*(PDF/X-\d[^<"']{0,20})`)

// DeclaraPDFX es la versión de PDF/X que el documento dice cumplir («PDF/X-4»), o "".
func (d *PDFDoc) DeclaraPDFX() string {
	info, _ := d.resolver(d.trailer["Info"]).(pdfDict)
	for _, k := range []pdfName{"GTS_PDFXConformance", "GTS_PDFXVersion"} {
		if s := textoDeObjeto(d, info[k]); strings.HasPrefix(s, "PDF/X-") {
			return s
		}
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if st, ok := d.resolver(raiz["Metadata"]).(*pdfStream); ok {
		if xmp, err := d.datosDeFlujo(st); err == nil {
			if m := rePDFX.FindSubmatch(xmp); m != nil {
				return strings.TrimSpace(string(m[1]))
			}
		}
	}
	return ""
}

// intencionDeImprenta es la que dice para qué impresión está preparado, o nil.
func (d *PDFDoc) intencionDeImprenta() pdfDict {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	lista, _ := d.resolver(raiz["OutputIntents"]).(pdfArray)
	for _, o := range lista {
		if it, _ := d.resolver(o).(pdfDict); d.resolver(it["S"]) == pdfName("GTS_PDFX") {
			return it
		}
	}
	return nil
}

// esPerfilDePrensa dice si un ICC es de impresora y en cuatricromía.
func esPerfilDePrensa(b []byte) bool {
	return len(b) >= 132 && string(b[36:40]) == "acsp" && string(b[12:16]) == "prtr" && string(b[16:20]) == "CMYK" && leerPerfilICC(b, 4) != nil
}

// descripcionICC es el nombre que lleva dentro un perfil.
func descripcionICC(b []byte) string {
	t := etiquetaICC(b, "desc")
	if len(t) < 12 {
		return ""
	}
	var s string
	switch n := int(enteroICC(t, 8)); string(t[:4]) {
	case "desc":
		if n > 0 && 12+n <= len(t) {
			s = string(t[12 : 12+n])
		}
	case "mluc":
		if len(t) >= 28 && n > 0 {
			largo, desde := int(enteroICC(t, 20)), int(enteroICC(t, 24))
			if desde >= 0 && largo >= 0 && desde <= len(t) && largo <= len(t)-desde {
				s = decodificarTextoPDF(pdfString("\xfe\xff" + string(t[desde:desde+largo])))
			}
		}
	}
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < ' ' || r == '\uFFFD' {
			return -1
		}
		return r
	}, s))
}

func enteroICC(b []byte, i int) uint32 {
	return uint32(b[i])<<24 | uint32(b[i+1])<<16 | uint32(b[i+2])<<8 | uint32(b[i+3])
}

func perfilDeCondicion(clave string) ([]byte, error) {
	b, err := perfilesDeImprenta.ReadFile("datos/" + clave + ".icc.gz")
	if err != nil {
		return nil, err
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(z, maxPerfil))
}

// numeroHasta lee un número suelto de un formulario; vacío, el cero.
func numeroHasta(fields map[string]string, campo string, tope float64) (float64, error) {
	s := strings.TrimSpace(fields[campo])
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || v < 0 || v > tope {
		return 0, inputError(fmt.Sprintf("%q must be a number from 0 to %g.", campo, tope))
	}
	return v, nil
}

// revisarImprentaDesdeCampos hace la comprobación con los límites que se den: «ppp»,
// «ppplinea», «sangre» y «margen» en milímetros, y «tinta» en tanto por ciento, o la que
// aguanta la «condicion» elegida.
func revisarImprentaDesdeCampos(doc *PDFDoc, fields map[string]string) (InformeDeImprenta, error) {
	var o OpcionesDeImprenta
	for _, c := range []struct {
		campo string
		en    *float64
		tope  float64
	}{{"ppp", &o.PPP, 10000}, {"ppplinea", &o.PPPLinea, 10000}, {"sangre", &o.Sangre, maxSangre}, {"margen", &o.Margen, maxSangre}, {"tinta", &o.Tinta, 400}} {
		v, err := numeroHasta(fields, c.campo, c.tope)
		if err != nil {
			return InformeDeImprenta{}, err
		}
		*c.en = v
	}
	if clave := strings.TrimSpace(fields["condicion"]); clave != "" && o.Tinta == 0 {
		c, err := condicionDe(clave)
		if err != nil {
			return InformeDeImprenta{}, err
		}
		o.Tinta = c.tinta
	}
	return RevisarImprentaPDF(doc, o), nil
}

// prepararImprentaDesdeCampos hace la copia para la imprenta: «condicion», o «perfil» con un
// ICC en base64, «titulo», «nombre», «sangre» en milímetros, «marcas» ("1") y
// «anotaciones» (QueSeImprime).
func prepararImprentaDesdeCampos(doc *PDFDoc, fields map[string]string) ([]byte, error) {
	o := OpcionesDePDFX{
		Condicion: strings.TrimSpace(fields["condicion"]),
		Titulo:    fields["titulo"], Nombre: fields["nombre"], Marcas: fields["marcas"] == "1",
	}
	var err error
	if s := fields["perfil"]; s != "" {
		if o.Perfil, err = base64.StdEncoding.DecodeString(s); err != nil || len(o.Perfil) == 0 {
			return nil, errPerfilDeImprenta
		}
	}
	if o.Sangre, err = numeroHasta(fields, "sangre", maxSangre); err != nil {
		return nil, err
	}
	if o.Ver, err = leerQueSeImprime(fields["anotaciones"]); err != nil {
		return nil, err
	}
	return PrepararImprentaPDF(doc, o)
}

func condicionDe(clave string) (condicionDeImprenta, error) {
	i := slices.IndexFunc(condicionesDeImprenta, func(c condicionDeImprenta) bool { return c.clave == clave })
	if i < 0 {
		return condicionDeImprenta{}, inputError(fmt.Sprintf("%q is not a known printing condition.", clave))
	}
	return condicionesDeImprenta[i], nil
}

// PrepararImprentaPDF escribe la copia en PDF/X-4.
func PrepararImprentaPDF(doc *PDFDoc, o OpcionesDePDFX) ([]byte, error) {
	if doc.EstaCifrado() {
		return nil, errImprentaCifrada
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: preparing the document for printing rewrites it", ErrInvalidaFirmas)
	}
	if len(o.Perfil) > 0 && (len(o.Perfil) > maxPerfil || !esPerfilDePrensa(o.Perfil)) {
		return nil, errPerfilDeImprenta
	}
	if o.Condicion != "" {
		if _, err := condicionDe(o.Condicion); err != nil {
			return nil, err
		}
	}
	o.Sangre = acotarA(o.Sangre, 0, maxSangre)
	if o.Fecha.IsZero() {
		o.Fecha = time.Now()
	}
	plano, err := aplanarLoQueSeImprime(doc, o.Ver)
	if err != nil {
		return nil, err
	}
	if err := listoParaImprenta(plano); err != nil {
		return nil, err
	}
	e := NuevoEnsambladorPDF()
	e.letras = nuevasLetrasQueFaltan()
	e.sinCatalogo, e.sinMarcasDeCapa, e.filtrosDeArchivo, e.version = true, true, true, "1.6"
	for i := range plano.NumPaginas() {
		if err := e.anadirPagina(plano, i, 0, opcionesPagina{annots: pdfArray{}}); err != nil {
			return nil, err
		}
		e.paraCortar(o)
	}
	intencion, err := e.intencionDePDFX(doc, o)
	if err != nil {
		return nil, err
	}
	titulo := o.queTitulo(doc)
	xmp := xmpPDFX(titulo, doc.huellaDeBytes(), o.Fecha)
	if q := doc.quedan(); q.Productor != "" {
		// Lo corregido en Propiedades también va a la imprenta; el título pedido aquí manda.
		q.Titulo = titulo
		if xmp, err = q.enXMP(xmp); err != nil {
			return nil, err
		}
		e.propiedades = q
	}
	raiz, _ := doc.resolver(doc.trailer["Root"]).(pdfDict)
	e.extrasCatalogo = pdfDict{
		"OutputIntents": pdfArray{intencion},
		"Metadata":      e.flujoXMP(xmp),
	}
	praiz, _ := plano.resolver(plano.trailer["Root"]).(pdfDict)
	if capas := e.capasDeArchivo(plano, praiz["OCProperties"]); capas != nil {
		e.extrasCatalogo["OCProperties"] = capas
	}
	for _, k := range []pdfName{"Lang", "PageLabels"} {
		if v, hay := raiz[k]; hay {
			e.extrasCatalogo[k] = e.copiarValor(doc, v)
		}
	}
	e.conColorDeImprenta()
	return e.Bytes()
}

// queTitulo es el de la copia, que la norma no deja vacío.
func (o OpcionesDePDFX) queTitulo(doc *PDFDoc) string {
	nombre := UploadedDocumentName(o.Nombre)
	// Solo esa: la de «Contrato 1.2» no lo es.
	if ext := path.Ext(nombre); strings.EqualFold(ext, ".pdf") {
		nombre = strings.TrimSuffix(nombre, ext)
	}
	return cmp.Or(recortarMetadato(o.Titulo), recortarMetadato(doc.huellaEntera().Titulo), recortarMetadato(nombre), "PDF")
}

// listoParaImprenta falla si le falta alguna fuente que no se puede completar o hay algo que no se puede leer.
func listoParaImprenta(d *PDFDoc) error {
	informe := RevisarImprentaPDF(d, OpcionesDeImprenta{Tinta: 400})
	for _, p := range informe.Problemas {
		switch p.Codigo {
		case imprentaSinFuente:
			var nombres []string
			for _, s := range p.Sitios {
				nombres = append(nombres, s.Detalle)
			}
			return &OperationFailure{
				Status: 422, Code: "pdf_print_fonts",
				Message: fmt.Sprintf(errSinFuentes, strings.Join(nombres, ", ")), Params: map[string]string{"fuentes": strings.Join(nombres, ", ")},
			}
		case imprentaIlegible:
			return &OperationFailure{Status: 422, Code: "pdf_print_unreadable", Message: "A page has content that cannot be read."}
		}
	}
	return nil
}

// huellaDeBytes identifica el fichero.
func (d *PDFDoc) huellaDeBytes() [sha256.Size]byte { return sha256.Sum256(d.buf) }

// intencionDePDFX escribe para qué impresión es.
func (e *PDFEnsamblador) intencionDePDFX(doc *PDFDoc, o OpcionesDePDFX) (pdfObj, error) {
	perfil := o.Perfil
	out := pdfDict{"Type": pdfName("OutputIntent"), "S": pdfName("GTS_PDFX")}
	if len(perfil) == 0 && o.Condicion == "" {
		suya := doc.intencionDeImprenta()
		if st, ok := doc.resolver(suya["DestOutputProfile"]).(*pdfStream); ok {
			if b, err := doc.datosDeFlujo(st); err == nil && esPerfilDePrensa(b) {
				for _, k := range []pdfName{"OutputConditionIdentifier", "OutputCondition", "RegistryName", "Info"} {
					if s := textoDeObjeto(doc, suya[k]); s != "" {
						out[k] = cadenaUTF16(s)
					}
				}
				perfil = b
			}
		}
	}
	if len(perfil) == 0 {
		c, err := condicionDe(cmp.Or(o.Condicion, condicionesDeImprenta[0].clave))
		if err != nil {
			return nil, err
		}
		b, err := perfilDeCondicion(c.clave)
		if err != nil {
			return nil, err
		}
		perfil = b
		out["OutputConditionIdentifier"], out["RegistryName"] = pdfString(c.registrada), pdfString(registroDeCondiciones)
		out["OutputCondition"], out["Info"] = pdfString(c.norma), pdfString(c.norma)
	}
	nombre := cmp.Or(descripcionICC(perfil), "Custom")
	if out["OutputConditionIdentifier"] == nil {
		out["OutputConditionIdentifier"] = pdfString("Custom")
	}
	if out["Info"] == nil {
		out["Info"] = cadenaUTF16(nombre)
	}
	out["DestOutputProfile"] = e.flujoICC(perfil, 4)
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: out}
	return pdfRef{Num: num}, nil
}

func (e *PDFEnsamblador) flujoICC(perfil []byte, n int64) pdfRef {
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: pdfDict{"N": n, "Filter": pdfName("FlateDecode")}, flujo: comprimirFlateAlMaximo(perfil), esFlujo: true}
	return pdfRef{Num: num}
}

// --- La hoja -----------------------------------------------------------------------

// noVaALaImprenta son las entradas de una página que solo valen en pantalla.
var noVaALaImprenta = []pdfName{"AA", "B", "Dur", "Trans", "Thumb", "PieceInfo", "Tabs", "StructParents", "ArtBox", "PZ", "SeparationInfo"}

// paraCortar deja la última página con su corte y su sangre dichos, y las marcas si se piden.
func (e *PDFEnsamblador) paraCortar(o OpcionesDePDFX) {
	pp := e.ultimaPendiente()
	for _, k := range noVaALaImprenta {
		delete(pp.dict, k)
	}
	e.aplicarCajasYMarcas(pp, o.Marcas, o.Sangre)
}

// aplicarCajasYMarcas fija /TrimBox y /BleedBox en pp y, si marcas es cierto, amplía /MediaBox,
// recorta el contenido a la sangre y dibuja marcas de corte, sangrado, registro y color.
func (e *PDFEnsamblador) aplicarCajasYMarcas(pp *paginaPendiente, marcas bool, sangradoMM float64) {
	corte, _ := pp.origen.cajaDeCorte(pp.p)
	unidad := cmp.Or(max(comoReal(pp.origen.resolver(pp.p.dict["UserUnit"])), 0), 1)
	mas := sangradoMM * puntosPorMilimetro / unidad
	sangre := [4]float64{corte[0] - mas, corte[1] - mas, corte[2] + mas, corte[3] + mas}
	if b, ok := pp.origen.cajaDe(pp.p.dict["BleedBox"]); ok && mas == 0 {
		sangre = cajaQueJunta(corte, cajaComun(b, pp.p.media))
	}
	if marcas {
		orilla := orillaDeMarcas / unidad
		papel := [4]float64{sangre[0] - orilla, sangre[1] - orilla, sangre[2] + orilla, sangre[3] + orilla}
		pp.dict["MediaBox"] = arrayDeCaja(papel)
		delete(pp.dict, "CropBox")
		// Lo que hubiera más allá de la sangre no se veía, y ahora caería entre las marcas.
		e.prepararContenido(pp, fmt.Sprintf("%s re W n\n", enRe(sangre)))
		e.ponerMarcasDeImprenta(pp, corte, sangre, unidad)
	} else {
		sangre = cajaComun(sangre, pp.p.media)
	}
	pp.dict["TrimBox"], pp.dict["BleedBox"] = arrayDeCaja(corte), arrayDeCaja(sangre)
	e.reserializarPendiente(pp)
}

func arrayDeCaja(c [4]float64) pdfArray {
	out := make(pdfArray, 4)
	for i, v := range c {
		out[i] = math.Round(v*1000) / 1000
	}
	return out
}

func enRe(c [4]float64) string {
	return fmt.Sprintf("%.3f %.3f %.3f %.3f", c[0], c[1], c[2]-c[0], c[3]-c[1])
}

// ponerMarcasDeImprenta dibuja en la orilla las líneas de corte, las de sangrado (si la sangre
// pasa del corte), las cruces de registro, que van en todas las planchas, y una tira con cada tinta.
func (e *PDFEnsamblador) ponerMarcasDeImprenta(pp *paginaPendiente, corte, sangre [4]float64, unidad float64) {
	u := func(v float64) float64 { return v / unidad }
	var b strings.Builder
	fmt.Fprintf(&b, "/SytueRegistro CS 1 SCN %.3f w\n", u(0.25))
	raya := func(x0, y0, x1, y1 float64) { fmt.Fprintf(&b, "%.3f %.3f m %.3f %.3f l S\n", x0, y0, x1, y1) }
	lejos, largo, largoSangre := u(3), u(largoDeMarca), u(10)
	for _, x := range []float64{corte[0], corte[2]} {
		raya(x, sangre[1]-lejos, x, sangre[1]-lejos-largo)
		raya(x, sangre[3]+lejos, x, sangre[3]+lejos+largo)
	}
	for _, y := range []float64{corte[1], corte[3]} {
		raya(sangre[0]-lejos, y, sangre[0]-lejos-largo, y)
		raya(sangre[2]+lejos, y, sangre[2]+lejos+largo, y)
	}
	// Marcas de sangrado en las esquinas de /BleedBox cuando la sangre sobresale del corte.
	if corte[0]-sangre[0] > 0.1 {
		raya(sangre[0], sangre[1]-lejos, sangre[0], sangre[1]-lejos-largoSangre)
		raya(sangre[0], sangre[3]+lejos, sangre[0], sangre[3]+lejos+largoSangre)
	}
	if sangre[2]-corte[2] > 0.1 {
		raya(sangre[2], sangre[1]-lejos, sangre[2], sangre[1]-lejos-largoSangre)
		raya(sangre[2], sangre[3]+lejos, sangre[2], sangre[3]+lejos+largoSangre)
	}
	if corte[1]-sangre[1] > 0.1 {
		raya(sangre[0]-lejos, sangre[1], sangre[0]-lejos-largoSangre, sangre[1])
		raya(sangre[2]+lejos, sangre[1], sangre[2]+lejos+largoSangre, sangre[1])
	}
	if sangre[3]-corte[3] > 0.1 {
		raya(sangre[0]-lejos, sangre[3], sangre[0]-lejos-largoSangre, sangre[3])
		raya(sangre[2]+lejos, sangre[3], sangre[2]+lejos+largoSangre, sangre[3])
	}
	cx, cy, medio, r := (corte[0]+corte[2])/2, (corte[1]+corte[3])/2, u(orillaDeMarcas/2), u(4)
	for _, c := range [][2]float64{{cx, sangre[1] - medio}, {cx, sangre[3] + medio}, {sangre[0] - medio, cy}, {sangre[2] + medio, cy}} {
		raya(c[0]-1.8*r, c[1], c[0]+1.8*r, c[1])
		raya(c[0], c[1]-1.8*r, c[0], c[1]+1.8*r)
		const k = 0.5523
		fmt.Fprintf(&b, "%.3f %.3f m", c[0]+r, c[1])
		for _, q := range [][6]float64{{1, k, k, 1, 0, 1}, {-k, 1, -1, k, -1, 0}, {-1, -k, -k, -1, 0, -1}, {k, -1, 1, -k, 1, 0}} {
			fmt.Fprintf(&b, " %.3f %.3f %.3f %.3f %.3f %.3f c", c[0]+r*q[0], c[1]+r*q[1], c[0]+r*q[2], c[1]+r*q[3], c[0]+r*q[4], c[1]+r*q[5])
		}
		b.WriteString(" S\n")
	}
	lado := u(9)
	if x := corte[0] + u(18); x+float64(len(tiraDeColor))*lado < cx-u(18) {
		for _, tinta := range tiraDeColor {
			fmt.Fprintf(&b, "%s k %.3f %.3f %.3f %.3f re f\n", tinta, x, sangre[3]+u(8), lado, lado)
			x += lado
		}
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(b.String()), esFlujo: true}
	e.anadirAlContenido(pp, pdfRef{Num: num}, false)
	pp.dict["Resources"] = e.recursosCon(pp, map[pdfName]pdfDict{"ColorSpace": {"SytueRegistro": pdfArray{
		pdfName("Separation"), pdfName(todasLasTintas), pdfName("DeviceCMYK"),
		pdfDict{"FunctionType": int64(2), "Domain": pdfArray{int64(0), int64(1)}, "C0": pdfArray{int64(0), int64(0), int64(0), int64(0)}, "C1": pdfArray{int64(1), int64(1), int64(1), int64(1)}, "N": int64(1)},
	}}})
}

// tiraDeColor son sus parches: cada tinta, las mezclas de dos y el negro a medias.
var tiraDeColor = []string{"1 0 0 0", "0 1 0 0", "0 0 1 0", "0 0 0 1", "1 1 0 0", "0 1 1 0", "1 0 1 0", "0 0 0 0.75", "0 0 0 0.5", "0 0 0 0.25"}

// --- El color ----------------------------------------------------------------------

// conColorDeImprenta deja el color de lo que se escribe como lo pide PDF/X-4: lo que está en
// DeviceRGB lleva el perfil sRGB, que es como se ve, y nada trae instrucciones para una
// máquina concreta (curvas de transferencia, tramas, imágenes alternativas).
func (e *PDFEnsamblador) conColorDeImprenta() {
	pantalla := e.colorPorDefecto("DefaultRGB", 3, perfilDePantalla())
	for i := range e.cuerpos {
		dict, ok := e.cuerpos[i].valor.(pdfDict)
		if !ok {
			continue
		}
		delete(dict, "OPI")
		if dict["Subtype"] == pdfName("Image") {
			delete(dict, "Alternates")
			continue
		}
		if grupo, ok := e.deSalida(dict["Group"]).(pdfDict); ok && e.deSalida(grupo["CS"]) == pdfName("DeviceRGB") {
			grupo["CS"] = pantalla
		}
		rec, _ := e.deSalida(dict["Resources"]).(pdfDict)
		gss, _ := e.deSalida(rec["ExtGState"]).(pdfDict)
		for _, v := range gss {
			if gs, ok := e.deSalida(v).(pdfDict); ok {
				for _, k := range []pdfName{"TR", "TR2", "HT", "HTP"} {
					delete(gs, k)
				}
			}
		}
	}
}

// colorPorDefecto dice en cada /Resources qué color es el de dispositivo que toque, si no lo
// dice ya.
func (e *PDFEnsamblador) colorPorDefecto(clave pdfName, n int64, perfil []byte) pdfArray {
	espacio := pdfArray{pdfName("ICCBased"), e.flujoICC(perfil, n)}
	for i := range e.cuerpos {
		dict, _ := e.cuerpos[i].valor.(pdfDict)
		if dict["Resources"] == nil {
			continue // los suyos son los de quien lo usa
		}
		if cs := e.dictQueSeCambia(e.dictQueSeCambia(dict, "Resources"), "ColorSpace"); cs[clave] == nil {
			cs[clave] = espacio
		}
	}
	return espacio
}

// dictQueSeCambia es el diccionario de esa entrada, ya copiado, para cambiarlo donde está.
func (e *PDFEnsamblador) dictQueSeCambia(en pdfDict, k pdfName) pdfDict {
	if d, ok := e.deSalida(en[k]).(pdfDict); ok {
		return d
	}
	d := pdfDict{}
	en[k] = d
	return d
}

// xmpPDFX son los metadatos que pide la norma: qué versión se cumple, el título, las fechas,
// quién es el documento y que no lleva reventado hecho.
func xmpPDFX(titulo string, huella [sha256.Size]byte, fecha time.Time) string {
	id := huella[:16]
	id[6], id[8] = id[6]&0x0f|0x80, id[8]&0x3f|0x80 // un UUID de versión 8: lo que diga quien lo hace
	h := hex.EncodeToString(id)
	uuid := "uuid:" + h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
	cuando := fecha.UTC().Format(time.RFC3339)
	return strings.Join([]string{
		"<?xpacket begin=\"\uFEFF\" id=\"W5M0MpCehiHzreSzNTczkc9d\"?>",
		`<x:xmpmeta xmlns:x="adobe:ns:meta/">`,
		`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">`,
		`<rdf:Description rdf:about="" xmlns:pdfxid="http://www.npes.org/pdfx/ns/id/">`,
		`<pdfxid:GTS_PDFXVersion>` + versionPDFX + `</pdfxid:GTS_PDFXVersion>`,
		`</rdf:Description>`,
		`<rdf:Description rdf:about="" xmlns:pdf="http://ns.adobe.com/pdf/1.3/">`,
		`<pdf:Trapped>False</pdf:Trapped>`,
		`</rdf:Description>`,
		`<rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/">`,
		`<xmp:CreateDate>` + cuando + `</xmp:CreateDate>`,
		`<xmp:ModifyDate>` + cuando + `</xmp:ModifyDate>`,
		`<xmp:MetadataDate>` + cuando + `</xmp:MetadataDate>`,
		`</rdf:Description>`,
		`<rdf:Description rdf:about="" xmlns:xmpMM="http://ns.adobe.com/xap/1.0/mm/">`,
		`<xmpMM:DocumentID>` + uuid + `</xmpMM:DocumentID>`,
		`<xmpMM:VersionID>1</xmpMM:VersionID>`,
		`<xmpMM:RenditionClass>default</xmpMM:RenditionClass>`,
		`</rdf:Description>`,
		`<rdf:Description rdf:about="" xmlns:dc="http://purl.org/dc/elements/1.1/">`,
		`<dc:title><rdf:Alt><rdf:li xml:lang="x-default">` + escaparXML(titulo) + `</rdf:li></rdf:Alt></dc:title>`,
		`</rdf:Description>`,
		`</rdf:RDF>`,
		`</x:xmpmeta>`,
		strings.Repeat(strings.Repeat(" ", 99)+"\n", 4) + `<?xpacket end="w"?>`,
	}, "\n")
}
