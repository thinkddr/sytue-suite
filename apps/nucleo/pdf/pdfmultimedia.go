// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Vídeo, sonido y 3D dentro de una página: anotaciones `/Screen` con una acción
// `/Rendition` (§13.2), `/RichMedia` (§13.7), `/Movie` (§13.4), `/Sound` (§13.3) y `/3D`.
//
// El motor dice qué hay y saca los bytes. Aquí no se reproduce nada, no se pide
// ninguna dirección y no se abre ningún fichero de fuera: de lo que no va dentro del
// documento se dice eso y cómo se llama. Y qué es cada fichero lo dicen sus bytes, no
// el `/CT` ni el `/Subtype`, que los escribe quien hizo el documento.
package pdf

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// ClaseDeMedio es para qué sirve un fichero de una página.
type ClaseDeMedio string

const (
	MedioVideo ClaseDeMedio = "video"
	MedioAudio ClaseDeMedio = "audio"
	Medio3D    ClaseDeMedio = "3d"
	MedioFlash ClaseDeMedio = "flash"
)

// Multimedia es un fichero que una página enseña en un recuadro suyo.
type Multimedia struct {
	// ID es «página.lugar en /Annots», con un número más si el recuadro lleva varios
	// ficheros. Vale mientras el documento no cambie.
	ID     string     `json:"id"`
	Pagina int        `json:"pagina"`
	Rect   [4]float64 `json:"rect"`
	// Clase va vacía si no es nada conocido. Si el fichero no va dentro, es la que dice
	// el documento: no hay bytes que mirar.
	Clase ClaseDeMedio `json:"clase,omitempty"`
	// Tipo es el MIME que dicen los bytes.
	Tipo string `json:"tipo,omitempty"`
	// Nombre sirve para guardarlo, siempre con la extensión de lo que es: un vídeo que se
	// llame «factura.bat» no se guarda así.
	Nombre string `json:"nombre"`
	// Texto es lo que el documento dice de él a quien no lo ve.
	Texto       string `json:"texto,omitempty"`
	TamanoBytes int    `json:"tamano_bytes,omitempty"`
	// Fuera: no va dentro del documento.
	Fuera bool `json:"fuera,omitempty"`
	// Fijo: no se mueve ni se quita; lo pone un enlace o un botón, o no es un objeto suelto.
	Fijo bool `json:"fijo,omitempty"`
	// Reproducible: es de los que un navegador suele saber reproducir.
	Reproducible bool `json:"reproducible,omitempty"`
}

const (
	// maxMediosPorRecuadro acota las alternativas de una rendición y lo que lleva un
	// RichMedia, y maxProfundidadMedio, lo hondo que se anidan.
	maxMediosPorRecuadro = 32
	maxProfundidadMedio  = 8
	// cabezaDeMedio son los bytes, aún comprimidos, con los que se mira qué es.
	cabezaDeMedio = 2 << 10
)

// medio es uno con el flujo del que sale, nulo si no va dentro. Un `/Sound` son muestras
// sueltas: sus bytes no dicen qué es.
type medio struct {
	Multimedia
	st       *pdfStream
	muestras bool
	// recuadro y ficha son los objetos de la anotación que se mueve y se quita y de su
	// `/Filespec`; cero, si no los hay.
	recuadro, ficha int
}

// MultimediaDelDocumento lista los ficheros de los recuadros de todas las páginas.
func (d *PDFDoc) MultimediaDelDocumento() []Multimedia {
	var out []Multimedia
	d.recorrerMultimedia(func(m medio) bool {
		out = append(out, m.Multimedia)
		return len(out) < maxAdjuntos
	})
	return out
}

// ExtraerMultimedia devuelve los bytes de uno de los que da la lista, y su nombre. Un
// `/Sound` sale con la cabecera de un WAV.
func (d *PDFDoc) ExtraerMultimedia(id string) ([]byte, string, error) {
	var este medio
	d.recorrerMultimedia(func(m medio) bool {
		if m.ID == id {
			este = m
		}
		return este.ID == ""
	})
	if este.st == nil {
		return nil, "", fmt.Errorf("pdf: el documento no lleva dentro el fichero %q", id)
	}
	datos, err := d.datosDeFlujo(este.st)
	if err != nil {
		return nil, "", err
	}
	if este.muestras {
		if forma, ok := d.formaDeMuestras(este.st.Dict); ok { // si no, tal cual: guardarlo sí se puede
			datos, err = forma.aWav(datos)
		}
	}
	return datos, este.Nombre, err
}

func (d *PDFDoc) recorrerMultimedia(f func(medio) bool) {
	l := &lienzo{d: d, ocgApagados: d.ocgApagados()}
	for i := range d.paginas {
		// Un botón de «reproducir» y la pantalla a la que manda son el mismo vídeo.
		type sitio struct {
			rect [4]float64
			num  int
		}
		vistos := map[sitio]bool{}
		anots, _ := d.resolver(d.paginas[i].dict["Annots"]).(pdfArray)
		for k, a := range anots {
			ad, ok := d.resolver(a).(pdfDict)
			if !ok || l.anotacionOculta(ad) {
				continue
			}
			for j, m := range d.mediosDe(ad) {
				s := sitio{m.Rect, -1}
				if m.st != nil {
					s.num = m.st.Num
				}
				if vistos[s] {
					continue
				}
				vistos[s] = true
				if m.recuadro == 0 {
					m.recuadro = d.recuadroPropio(a)
				}
				m.Fijo = m.recuadro == 0
				m.Pagina, m.ID = i, fmt.Sprintf("%d.%d", i, k)
				if j > 0 {
					m.ID += "." + strconv.Itoa(j)
				}
				if !f(m) {
					return
				}
			}
		}
	}
}

// mediosDe son los ficheros de una anotación, con lo que son. De los que llevan varios
// —las alternativas de una rendición— se da solo el mejor; de un RichMedia, todos los que
// son vídeo o sonido, que ahí puede haber una lista, y si no hay ninguno, el que enseña.
func (d *PDFDoc) mediosDe(ad pdfDict) []medio {
	rect, ok := d.rectDeAnotacion(ad)
	var ms []medio
	varios := false
	switch sub, _ := d.resolver(ad["Subtype"]).(pdfName); sub {
	case "RichMedia":
		ms, varios = d.deRichMedia(ad), true
	case "Movie":
		peli, _ := d.resolver(ad["Movie"]).(pdfDict)
		ms = d.delFichero(nil, peli["F"], MedioVideo, "")
	case "Sound":
		ms = d.delSonido(ad["Sound"])
	case "3D":
		ms = d.delModelo(ad["3DD"])
	default:
		ms = d.deLasAcciones(ad, &rect, &ok)
	}
	if !ok || len(ms) == 0 {
		return nil
	}
	for i := range ms {
		d.mirar(&ms[i])
		ms[i].Rect = rect
		ms[i].Texto = cmp.Or(ms[i].Texto, textoDelTitulo(d.resolver(ad["Contents"])))
		if ms[i].Texto == ms[i].Nombre {
			ms[i].Texto = ""
		}
	}
	slices.SortStableFunc(ms, func(a, b medio) int { return cmp.Compare(b.vale(), a.vale()) })
	n := 1
	for varios && n < len(ms) && ms[n].vale() >= valeSonarOVerse {
		n++
	}
	return ms[:n]
}

const valeSonarOVerse = 2

// vale ordena las alternativas: la que se reproduce, la que es vídeo o sonido, la que va
// dentro.
func (m *medio) vale() int {
	switch {
	case m.Reproducible:
		return 3
	case m.st != nil && (m.Clase == MedioVideo || m.Clase == MedioAudio):
		return valeSonarOVerse
	case m.st != nil:
		return 1
	}
	return 0
}

// deRichMedia da lo que enseña (`/Instances`) y luego lo demás que lleva: cuando el vídeo
// lo pone un reproductor en Flash, la instancia es el reproductor.
func (d *PDFDoc) deRichMedia(ad pdfDict) []medio {
	cont, _ := d.resolver(ad["RichMediaContent"]).(pdfDict)
	var fichas []pdfObj
	confs, _ := d.resolver(cont["Configurations"]).(pdfArray)
	for _, c := range confs[:min(len(confs), maxMediosPorRecuadro)] {
		conf, _ := d.resolver(c).(pdfDict)
		insts, _ := d.resolver(conf["Instances"]).(pdfArray)
		for _, i := range insts[:min(len(insts), maxMediosPorRecuadro)] {
			inst, _ := d.resolver(i).(pdfDict)
			fichas = append(fichas, inst["Asset"])
		}
	}
	if arbol, _ := d.resolver(cont["Assets"]).(pdfDict); arbol != nil {
		hojas, _ := d.hojasDelArbolDeNombres(arbol, 0)
		for _, h := range hojas {
			fichas = append(fichas, h.valor)
		}
	}
	var ms []medio
	for _, ficha := range fichas {
		if len(ms) >= maxMediosPorRecuadro {
			break
		}
		ms = d.delFichero(ms, ficha, "", "")
	}
	return ms
}

// delSonido es un `/Sound`: el flujo con las muestras.
func (d *PDFDoc) delSonido(o pdfObj) []medio {
	st, ok := d.resolver(o).(*pdfStream)
	if !ok {
		return nil
	}
	if st.Dict["F"] != nil { // las muestras van en otro fichero
		return []medio{{Multimedia: Multimedia{Clase: MedioAudio, Fuera: true, Nombre: d.nombreDeFuera(st.Dict["F"])}}}
	}
	return []medio{{st: st, muestras: true}}
}

// delModelo es el `/3DD` de un 3D: su flujo, o una ficha compartida que lo tiene.
func (d *PDFDoc) delModelo(o pdfObj) []medio {
	o = d.resolver(o)
	if ficha, ok := o.(pdfDict); ok {
		o = d.resolver(ficha["3DD"])
	}
	if st, ok := o.(*pdfStream); ok {
		return []medio{{st: st}}
	}
	return nil
}

// deLasAcciones busca una acción que ponga un vídeo o un sonido. La de un botón dice en qué
// pantalla: el sitio es el de ella.
func (d *PDFDoc) deLasAcciones(ad pdfDict, rect *[4]float64, ok *bool) []medio {
	for _, acc := range d.accionesDe(ad) {
		var ms []medio
		switch s, _ := d.resolver(acc["S"]).(pdfName); s {
		case "Rendition":
			ms = d.deRendicion(nil, acc["R"], 0)
			if pantalla, _ := d.resolver(acc["AN"]).(pdfDict); pantalla != nil && len(ms) > 0 {
				if r, vale := d.rectDeAnotacion(pantalla); vale {
					*rect, *ok = r, true
					for i := range ms {
						ms[i].recuadro = d.recuadroPropio(acc["AN"])
					}
				}
			}
		case "Sound":
			ms = d.delSonido(acc["Sound"])
		}
		if len(ms) > 0 {
			return ms
		}
	}
	return nil
}

// recuadroPropio es el objeto de una anotación que no es más que un vídeo o un sonido. El de
// un enlace o un botón de formulario es otra cosa, que ni se mueve ni se quita por él.
func (d *PDFDoc) recuadroPropio(a pdfObj) int {
	ad, _ := d.resolver(a).(pdfDict)
	switch sub, _ := d.resolver(ad["Subtype"]).(pdfName); sub {
	case "Screen", "RichMedia", "Movie", "Sound", "3D":
		ref, _ := a.(pdfRef)
		return ref.Num
	}
	return 0
}

// accionesDe son las de pulsar la anotación y las de sus otros momentos (al abrirse la
// página, al pasar por encima), con las que encadena cada una.
func (d *PDFDoc) accionesDe(ad pdfDict) []pdfDict {
	otras, _ := d.resolver(ad["AA"]).(pdfDict)
	return d.encadenadas(ad["A"], otras["PV"], otras["PO"], otras["U"], otras["D"], otras["E"], otras["Fo"])
}

// encadenadas son esas acciones y las que lanza cada una detrás (/Next).
func (d *PDFDoc) encadenadas(acciones ...pdfObj) []pdfDict {
	var out []pdfDict
	var anadir func(o pdfObj, prof int)
	anadir = func(o pdfObj, prof int) {
		if prof > maxProfundidadMedio || len(out) >= maxMediosPorRecuadro {
			return
		}
		switch v := d.resolver(o).(type) {
		case pdfDict:
			out = append(out, v)
			anadir(v["Next"], prof+1)
		case pdfArray:
			for _, e := range v[:min(len(v), maxMediosPorRecuadro)] {
				anadir(e, prof+1)
			}
		}
	}
	for _, a := range acciones {
		anadir(a, 0)
	}
	return out
}

// deRendicion da los medios de una `/MR`, o los de todas las alternativas de una `/SR`.
func (d *PDFDoc) deRendicion(ms []medio, o pdfObj, prof int) []medio {
	r, _ := d.resolver(o).(pdfDict)
	if r == nil || prof > maxProfundidadMedio || len(ms) >= maxMediosPorRecuadro {
		return ms
	}
	if s, _ := d.resolver(r["S"]).(pdfName); s == "SR" {
		alternativas, _ := d.resolver(r["R"]).(pdfArray)
		for _, a := range alternativas {
			ms = d.deRendicion(ms, a, prof+1)
		}
		return ms
	}
	clip, _ := d.resolver(r["C"]).(pdfDict)
	for range maxProfundidadMedio { // un `/MCS` es un trozo de otro
		if s, _ := d.resolver(clip["S"]).(pdfName); s != "MCS" {
			break
		}
		clip, _ = d.resolver(clip["D"]).(pdfDict)
	}
	clase := ClaseDeMedio("")
	if ct, _ := d.resolver(clip["CT"]).(pdfString); strings.HasPrefix(string(ct), "video/") {
		clase = MedioVideo
	} else if strings.HasPrefix(string(ct), "audio/") {
		clase = MedioAudio
	}
	return d.delFichero(ms, clip["D"], clase, d.alternativo(clip["Alt"]))
}

// alternativo es el primer texto de un `/Alt` por idiomas: [idioma texto idioma texto…].
func (d *PDFDoc) alternativo(o pdfObj) string {
	pares, _ := d.resolver(o).(pdfArray)
	for i := 1; i < len(pares); i += 2 {
		if t := textoDelTitulo(d.resolver(pares[i])); t != "" {
			return t
		}
	}
	return ""
}

// delFichero añade el de un `/Filespec`. `clase` es la que declara el documento, y solo se
// usa si no va dentro.
func (d *PDFDoc) delFichero(ms []medio, ficha pdfObj, clase ClaseDeMedio, texto string) []medio {
	m := medio{Multimedia: Multimedia{Texto: texto}}
	if ref, ok := ficha.(pdfRef); ok {
		m.ficha = ref.Num
	}
	spec, _ := d.resolver(ficha).(pdfDict)
	if ef, _ := d.resolver(spec["EF"]).(pdfDict); ef != nil {
		m.st, _ = d.flujoDelAdjunto(ef)
		m.Nombre = nombreDeAdjuntoSeguro(d.nombreDelFilespec(spec))
	}
	if m.st == nil {
		if m.Nombre = d.nombreDeFuera(ficha); m.Nombre == "" {
			return ms
		}
		m.Clase, m.Fuera = clase, true
	}
	return append(ms, m)
}

// nombreDeFuera es cómo se llama un fichero que no va dentro: el último tramo de su ruta o
// de su dirección, para decirlo y nada más.
func (d *PDFDoc) nombreDeFuera(ficha pdfObj) string {
	o := d.resolver(ficha)
	if spec, ok := o.(pdfDict); ok {
		return nombreDeAdjuntoSeguro(d.nombreDelFilespec(spec))
	}
	return nombreDeAdjuntoSeguro(textoDelTitulo(o))
}

// mirar pone lo que dicen los bytes.
func (d *PDFDoc) mirar(m *medio) {
	if m.st == nil {
		return
	}
	// Con el principio basta: descomprimir un vídeo entero para saber qué es se pagaría
	// cada vez que se abre el documento.
	principio := *m.st
	principio.Raw = m.st.Raw[:min(len(m.st.Raw), cabezaDeMedio)]
	cabeza, _ := d.datosDeFlujo(&principio)
	f := formatoDe(cabeza)
	if m.muestras {
		// Unas muestras pueden empezar como cualquier cosa. Solo se cree a un WAV entero,
		// que los hay.
		if m.muestras = f.tipo != wav.tipo; m.muestras {
			f = formato{}
			if _, ok := d.formaDeMuestras(m.st.Dict); ok {
				f = wav
			}
		}
	}
	m.Clase, m.Tipo, m.Reproducible = f.clase, f.tipo, f.navegador
	m.Nombre = f.conExtension(m.Nombre)
	m.TamanoBytes = len(m.st.Raw)
	params, _ := d.resolver(m.st.Dict["Params"]).(pdfDict)
	for _, o := range []pdfObj{m.st.Dict["DL"], params["Size"]} {
		if n, ok := comoInt(d.resolver(o)); ok && n > 0 {
			m.TamanoBytes = n
		}
	}
}

// formato es lo que se sabe de un fichero por cómo empieza.
type formato struct {
	clase ClaseDeMedio
	tipo  string
	// exts son las extensiones que le van; la primera, la que se le pone.
	exts      []string
	navegador bool
}

var wav = formato{MedioAudio, "audio/wav", []string{".wav", ".wave"}, true}

// conExtension da un nombre con el que se puede guardar y abrir como lo que es.
func (f formato) conExtension(nombre string) string {
	if nombre == "" || strings.Contains(nombre, "embedded file") { // lo que escribe Acrobat si no lo sabe
		nombre = cmp.Or(string(f.clase), "media")
	}
	if len(f.exts) == 0 {
		return nombre
	}
	if i := strings.LastIndexByte(nombre, '.'); i > 0 && slices.Contains(f.exts, strings.ToLower(nombre[i:])) {
		return nombre
	}
	return nombre + f.exts[0]
}

// firmasDeFormato son los que se reconocen por unos bytes fijos en un sitio fijo; en los
// ficheros por trozos (RIFF, FORM), con los del principio.
var firmasDeFormato = []struct {
	principio string
	en        int
	firma     string
	formato
}{
	{"RIFF", 8, "WAVE", wav},
	{"RIFF", 8, "AVI ", formato{MedioVideo, "video/x-msvideo", []string{".avi"}, false}},
	{"FORM", 8, "AIFF", aiff},
	{"FORM", 8, "AIFC", aiff},
	{"", 0, "ID3", mp3},
	{"", 0, "fLaC", formato{MedioAudio, "audio/flac", []string{".flac"}, true}},
	{"", 0, "MThd", formato{MedioAudio, "audio/midi", []string{".mid", ".midi"}, false}},
	{"", 0, ".snd", formato{MedioAudio, "audio/basic", []string{".au", ".snd"}, false}},
	{"", 0, "#!AMR", formato{MedioAudio, "audio/amr", []string{".amr"}, false}},
	{"", 0, "FLV\x01", formato{MedioVideo, "video/x-flv", []string{".flv"}, false}},
	{"", 0, "\x30\x26\xB2\x75\x8E\x66\xCF\x11", formato{MedioVideo, "video/x-ms-asf", []string{".wmv", ".wma", ".asf"}, false}},
	{"", 0, "\x00\x00\x01\xBA", mpeg},
	{"", 0, "\x00\x00\x01\xB3", mpeg},
	{"", 0, "FWS", swf},
	{"", 0, "CWS", swf},
	{"", 0, "ZWS", swf},
	{"", 0, "U3D\x00", formato{Medio3D, "model/u3d", []string{".u3d"}, false}},
	{"", 0, "PRC", formato{Medio3D, "model/prc", []string{".prc"}, false}},
	// Un QuickTime de antes de que existiera `ftyp`.
	{"", 4, "moov", mov},
	{"", 4, "mdat", mov},
	{"", 4, "wide", mov},
	{"", 4, "pnot", mov},
}

var (
	mp3  = formato{MedioAudio, "audio/mpeg", []string{".mp3", ".mp2"}, true}
	mpeg = formato{MedioVideo, "video/mpeg", []string{".mpg", ".mpeg", ".vob"}, false}
	swf  = formato{MedioFlash, "application/x-shockwave-flash", []string{".swf"}, false}
	aiff = formato{MedioAudio, "audio/aiff", []string{".aif", ".aiff", ".aifc"}, false}
	mov  = formato{MedioVideo, "video/quicktime", []string{".mov", ".qt"}, true}
)

// formatoDe reconoce un fichero por cómo empieza; el formato vacío es «no se sabe».
func formatoDe(b []byte) formato {
	hay := func(en int, s string) bool { return len(b) >= en && bytes.HasPrefix(b[en:], []byte(s)) }
	for _, f := range firmasDeFormato {
		if hay(0, f.principio) && hay(f.en, f.firma) {
			return f.formato
		}
	}
	switch {
	case hay(4, "ftyp") && len(b) >= 12:
		return formatoISO(string(b[8:12]))
	case hay(0, "\x1A\x45\xDF\xA3"):
		if bytes.Contains(b[:min(len(b), 80)], []byte("webm")) {
			return formato{MedioVideo, "video/webm", []string{".webm"}, true}
		}
		return formato{MedioVideo, "video/x-matroska", []string{".mkv", ".mka"}, false}
	case hay(0, "OggS"):
		if bytes.Contains(b[:min(len(b), 80)], []byte("theora")) {
			return formato{MedioVideo, "video/ogg", []string{".ogv", ".ogg"}, false}
		}
		return formato{MedioAudio, "audio/ogg", []string{".ogg", ".oga", ".opus"}, true}
	case hay(0, "G") && hay(188, "G") && hay(376, "G"):
		return formato{MedioVideo, "video/mp2t", []string{".ts", ".mts", ".m2ts"}, false}
	case len(b) >= 4 && b[0] == 0xFF && b[1]&0xE0 == 0xE0:
		return formatoDeTrama(b[1], b[2])
	}
	return formato{}
}

// formatoISO es el de un `ftyp` según su marca. Las de imagen (HEIC, AVIF) no son vídeo.
func formatoISO(marca string) formato {
	switch {
	case marca == "qt  ":
		return mov
	case marca == "M4A ", marca == "M4B ":
		return formato{MedioAudio, "audio/mp4", []string{".m4a", ".m4b", ".mp4"}, true}
	case strings.HasPrefix(marca, "3g"):
		return formato{MedioVideo, "video/3gpp", []string{".3gp", ".3g2"}, false}
	case slices.Contains([]string{"heic", "heix", "heif", "mif1", "msf1", "avif", "avis", "jp2 ", "jpx "}, marca):
		return formato{}
	}
	return formato{MedioVideo, "video/mp4", []string{".mp4", ".m4v", ".f4v"}, true}
}

// formatoDeTrama reconoce un sonido MPEG sin etiquetas por la cabecera de su primera trama:
// capas II y III, o AAC. Los valores que la norma reserva dicen que no lo es.
func formatoDeTrama(b1, b2 byte) formato {
	version, capa := b1>>3&3, b1>>1&3
	switch {
	case b1&0xF6 == 0xF0 && b2>>2&0xF < 13:
		return formato{MedioAudio, "audio/aac", []string{".aac"}, true}
	case version != 1 && (capa == 1 || capa == 2) && b2>>4 != 0 && b2>>4 != 15 && b2>>2&3 != 3:
		return mp3
	}
	return formato{}
}

// muestras es cómo están escritas las de un `/Sound` (tabla 305).
type muestras struct {
	ritmo, canales, bytes uint32
	codigo                pdfName
}

// formaDeMuestras dice que no si no se sabe pasarlas a WAV: van comprimidas (`/CO`) o miden
// algo que no son bytes enteros.
func (d *PDFDoc) formaDeMuestras(dict pdfDict) (muestras, bool) {
	entero := func(clave pdfName, otro, tope uint32) uint32 {
		o := d.resolver(dict[clave])
		if o == nil {
			return otro
		}
		n, _ := comoEntero(o)
		if n < 0 || n > math.MaxUint32 || uint32(n) > tope {
			return 0
		}
		return uint32(n)
	}
	bits := entero("B", 8, 32)
	m := muestras{ritmo: entero("R", 0, 768_000), canales: entero("C", 1, 8), bytes: bits / 8, codigo: "Raw"}
	if e, _ := d.resolver(dict["E"]).(pdfName); e != "" {
		m.codigo = e
	}
	conocido := m.codigo == "Raw" || m.codigo == "Signed" || m.enLey() && bits == 8
	return m, conocido && d.resolver(dict["CO"]) == nil && bits%8 == 0 && m.ritmo*m.canales*m.bytes > 0
}

// enLey: con las leyes de compresión de la telefonía (G.711), un byte por muestra.
func (m muestras) enLey() bool { return m.codigo == "muLaw" || m.codigo == "ALaw" }

// aWav les pone la cabecera de un WAV. En el PDF van con el byte alto delante, y en un WAV,
// detrás; y las de un byte son sin signo en los WAV y las demás con él.
func (m muestras) aWav(datos []byte) ([]byte, error) {
	sale := m.bytes
	if m.enLey() {
		sale = 2
	}
	marco := m.canales * sale
	datos = datos[:len(datos)-len(datos)%int(m.canales*m.bytes)]
	largo := int64(len(datos)) / int64(m.bytes) * int64(sale)
	if largo > maxFlujoInflado {
		return nil, errFlujoDemasiadoGrande
	}
	le := binary.LittleEndian
	out := make([]byte, 0, 44+largo)
	out = le.AppendUint32(append(out, "RIFF"...), uint32(36+largo)) //nolint:gosec // G115: acotado arriba
	out = le.AppendUint32(append(out, "WAVEfmt "...), 16)
	for _, v := range []uint32{1 | m.canales<<16, m.ritmo, m.ritmo * marco, marco | 8*sale<<16} { // 1: PCM
		out = le.AppendUint32(out, v)
	}
	out = le.AppendUint32(append(out, "data"...), uint32(largo)) //nolint:gosec // G115: acotado arriba
	switch m.codigo {
	case "muLaw":
		for _, b := range datos {
			out = le.AppendUint16(out, uint16(deMuLaw(b))) //nolint:gosec // G115: el mismo patrón de bits
		}
		return out, nil
	case "ALaw":
		for _, b := range datos {
			out = le.AppendUint16(out, uint16(deALaw(b))) //nolint:gosec // G115: el mismo patrón de bits
		}
		return out, nil
	}
	n := int(m.bytes)
	cambiaSigno := (m.codigo == "Raw") == (n > 1)
	for i := 0; i < len(datos); i += n {
		for k := n - 1; k >= 0; k-- {
			b := datos[i+k]
			if k == 0 && cambiaSigno {
				b ^= 0x80
			}
			out = append(out, b)
		}
	}
	return out, nil
}

// deMuLaw y deALaw abren un byte de esas leyes a dieciséis bits.
func deMuLaw(b byte) int16 {
	b = ^b
	v := (int16(b&0x0F)<<3+0x84)<<(b>>4&7) - 0x84
	if b&0x80 != 0 {
		return -v
	}
	return v
}

func deALaw(b byte) int16 {
	b ^= 0x55
	v := int16(b&0x0F)<<4 + 8
	if exp := b >> 4 & 7; exp > 0 {
		v = (v + 0x100) << (exp - 1)
	}
	if b&0x80 != 0 {
		return v
	}
	return -v
}
