// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Cabezas de verdad de los formatos que se ven dentro de un PDF.
const (
	cabezaMP4  = "\x00\x00\x00\x20ftypisom\x00\x00\x02\x00isomiso2avc1mp41"
	cabezaMOV  = "\x00\x00\x00\x20ftypqt  \x05\x03\x00\x00qt  "
	cabezaWebM = "\x1A\x45\xDF\xA3\x9F\x42\x86\x81\x01\x42\xF7\x81\x01\x42\xF2\x81\x04\x42\xF3\x81\x08\x42\x82\x84webm"
	cabezaMP3  = "ID3\x04\x00\x00\x00\x00\x00\x22TSSE"
	cabezaAVI  = "RIFF\x00\x91\x1C\x00AVI LIST"
	cabezaSWF  = "CWS\x0A\x10\x20\x30\x40"
	cabezaU3D  = "U3D\x00\x18\x00\x00\x00"
)

// flujoCrudo es un objeto con ese contenido y lo que se diga en su diccionario.
func flujoCrudo(dict, contenido string) string {
	return "<< " + dict + " /Length " + strconv.Itoa(len(contenido)) + " >>\nstream\n" + contenido + "\nendstream"
}

// docConRecuadros pone esas anotaciones en la página, con los objetos del 4 en adelante.
func docConRecuadros(t *testing.T, anots string, objs ...string) *PDFDoc {
	t.Helper()
	return docConPaginaYAdjuntos(t, "", "/Annots ["+anots+"]", objs...)
}

const recuadro = "/Type /Annot /Rect [10 10 90 60] "

func TestMultimediaDeCadaClase(t *testing.T) {
	rendicion := func(clip string) string {
		return "<< " + recuadro + "/Subtype /Screen /A << /S /Rendition /OP 0 /R << /S /MR /C << /S /MCD " + clip + " >> >> >> >>"
	}
	rich := func(assets, instancias string) string {
		return "<< " + recuadro + "/Subtype /RichMedia /RichMediaContent << /Assets << /Names [" + assets +
			"] >> /Configurations [<< /Instances [" + instancias + "] >>] >> >>"
	}
	ficha := func(nombre string, n int) string {
		return "<< /Type /Filespec /F (" + nombre + ") /EF << /F " + strconv.Itoa(n) + " 0 R >> >>"
	}
	casos := []struct {
		que, anots string
		objs       []string
		quiero     []Multimedia
	}{
		{
			"una rendición con su texto", rendicion("/CT (video/mp4) /Alt [(es) (C\xF3mo se monta)] /D " + ficha("demo.mp4", 4)),
			[]string{flujoAdjunto(cabezaMP4)},
			[]Multimedia{{Clase: MedioVideo, Tipo: "video/mp4", Nombre: "demo.mp4", Texto: "Cómo se monta", TamanoBytes: len(cabezaMP4), Reproducible: true}},
		},
		{
			"lo que declara el documento no cuenta: ni el tipo ni la extensión",
			rendicion("/CT (video/mp4) /D " + ficha("factura.bat", 4)),
			[]string{flujoAdjunto(cabezaMP3)},
			[]Multimedia{{Clase: MedioAudio, Tipo: "audio/mpeg", Nombre: "factura.bat.mp3", TamanoBytes: len(cabezaMP3), Reproducible: true}},
		},
		{
			"un programa que dice ser un vídeo", rendicion("/CT (video/mp4) /D " + ficha("demo.mp4", 4)),
			[]string{flujoAdjunto("MZ\x90\x00\x03\x00\x00\x00")},
			[]Multimedia{{Nombre: "demo.mp4", TamanoBytes: 8}},
		},
		{
			"el nombre que pone Acrobat cuando no lo sabe", rendicion("/D " + ficha("<embedded file>", 4)),
			[]string{flujoAdjunto(cabezaMOV)},
			[]Multimedia{{Clase: MedioVideo, Tipo: "video/quicktime", Nombre: "video.mov", TamanoBytes: len(cabezaMOV), Reproducible: true}},
		},
		{
			"uno que no va dentro", rendicion("/CT (video/avi) /D << /Type /Filespec /F (/HardDisk/Video/viaje.avi) >>"), nil,
			[]Multimedia{{Clase: MedioVideo, Nombre: "viaje.avi", Fuera: true}},
		},
		{
			"ni una dirección", rendicion("/CT (audio/mpeg) /D << /FS /URL /F (https://ejemplo.invalid/himno.mp3) >>"), nil,
			[]Multimedia{{Clase: MedioAudio, Nombre: "himno.mp3", Fuera: true}},
		},
		{
			"un trozo de otro vídeo", "<< " + recuadro + "/Subtype /Screen /A << /S /Rendition /R << /S /MR /C << /S /MCS /D << /S /MCD /D " +
				ficha("a.webm", 4) + " >> >> >> >> >>",
			[]string{flujoAdjunto(cabezaWebM)},
			[]Multimedia{{Clase: MedioVideo, Tipo: "video/webm", Nombre: "a.webm", TamanoBytes: len(cabezaWebM), Reproducible: true}},
		},
		{
			"de las alternativas, la que se puede reproducir", "<< " + recuadro + "/Subtype /Screen /A << /S /Rendition /R << /S /SR /R [" +
				"<< /S /MR /C << /S /MCD /D (fuera.mp4) >> >> " +
				"<< /S /MR /C << /S /MCD /D " + ficha("a.avi", 4) + " >> >> " +
				"<< /S /SR /R [<< /S /MR /C << /S /MCD /D " + ficha("a.webm", 5) + " >> >>] >>] >> >> >>",
			[]string{flujoAdjunto(cabezaAVI), flujoAdjunto(cabezaWebM)},
			[]Multimedia{{Clase: MedioVideo, Tipo: "video/webm", Nombre: "a.webm", TamanoBytes: len(cabezaWebM), Reproducible: true}},
		},
		{
			"al abrirse la página", "<< " + recuadro + "/Subtype /Screen /Contents (Himno) /AA << /PV << /S /JavaScript /JS (1) /Next [<< /S /Rendition /R << /S /MR /C << /S /MCD /D " +
				ficha("a.mp3", 4) + " >> >> >>] >> >> >>",
			[]string{flujoAdjunto(cabezaMP3)},
			[]Multimedia{{Clase: MedioAudio, Tipo: "audio/mpeg", Nombre: "a.mp3", Texto: "Himno", TamanoBytes: len(cabezaMP3), Reproducible: true}},
		},
		{
			"un vídeo con su reproductor en Flash",
			rich("(VPlayer.swf) "+ficha("VPlayer.swf", 4)+" (b.mp4) "+ficha("b.mp4", 5)+" (c.mp3) "+ficha("c.mp3", 6), "<< /Asset "+ficha("VPlayer.swf", 4)+" >>"),
			[]string{flujoAdjunto(cabezaSWF), flujoAdjunto(cabezaMP4), flujoAdjunto(cabezaMP3)},
			[]Multimedia{
				{Clase: MedioVideo, Tipo: "video/mp4", Nombre: "b.mp4", TamanoBytes: len(cabezaMP4), Reproducible: true},
				{ID: "0.0.1", Clase: MedioAudio, Tipo: "audio/mpeg", Nombre: "c.mp3", TamanoBytes: len(cabezaMP3), Reproducible: true},
			},
		},
		{
			"una animación en Flash", rich("(a.swf) "+ficha("a.swf", 4), "<< /Asset "+ficha("a.swf", 4)+" >>"),
			[]string{flujoAdjunto(cabezaSWF)},
			[]Multimedia{{Clase: MedioFlash, Tipo: "application/x-shockwave-flash", Nombre: "a.swf", TamanoBytes: len(cabezaSWF)}},
		},
		{
			"una película", "<< " + recuadro + "/Subtype /Movie /Movie << /F (ski.avi) >> >>", nil,
			[]Multimedia{{Clase: MedioVideo, Nombre: "ski.avi", Fuera: true}},
		},
		{
			"un modelo", "<< " + recuadro + "/Subtype /3D /3DD << /Type /3DRef /3DD 4 0 R >> >>",
			[]string{flujoCrudo("/Type /3D /Subtype /U3D", cabezaU3D)},
			[]Multimedia{{Clase: Medio3D, Tipo: "model/u3d", Nombre: "3d.u3d", TamanoBytes: len(cabezaU3D)}},
		},
		{
			"un sonido", "<< " + recuadro + "/Subtype /Sound /Sound 4 0 R >>",
			[]string{flujoCrudo("/Type /Sound /R 8000", "\xFF\xFB\x90\x00")}, // cuatro muestras, no un MP3
			[]Multimedia{{Clase: MedioAudio, Tipo: "audio/wav", Nombre: "audio.wav", TamanoBytes: 4, Reproducible: true}},
		},
		{
			"un enlace que suena", "<< " + recuadro + "/Subtype /Link /A << /S /Sound /Sound 4 0 R >> >>",
			[]string{flujoCrudo("/Type /Sound /R 8000 /F (otro.au)", "")},
			[]Multimedia{{Clase: MedioAudio, Nombre: "otro.au", Fuera: true}},
		},
		{
			"un sonido que no se sabe pasar a WAV", "<< " + recuadro + "/Subtype /Sound /Sound 4 0 R >>",
			[]string{flujoCrudo("/Type /Sound /R 8000 /CO /G723", "abcd")},
			[]Multimedia{{Nombre: "media", TamanoBytes: 4}},
		},
		{"el que está oculto", strings.Replace(rendicion("/D "+ficha("a.mp4", 4)), "/Type /Annot", "/F 2", 1), []string{flujoAdjunto(cabezaMP4)}, nil},
		{"los que no llevan nada", "<< " + recuadro + "/Subtype /Screen >> << " + recuadro + "/Subtype /RichMedia >> << " + recuadro +
			"/Subtype /Movie >> << " + recuadro + "/Subtype /Sound >> << " + recuadro + "/Subtype /3D >> << " + recuadro + "/Subtype /Link /A << /S /URI /URI (https://a.invalid) >> >>", nil, nil},
	}
	for _, c := range casos {
		t.Run(c.que, func(t *testing.T) {
			for i := range c.quiero {
				if c.quiero[i].ID == "" {
					c.quiero[i].ID = "0.0"
				}
				// Escritas dentro de la lista de la página: ninguna se mueve ni se quita.
				c.quiero[i].Rect, c.quiero[i].Fijo = [4]float64{10, 10, 90, 60}, true
			}
			if hay := docConRecuadros(t, c.anots, c.objs...).MultimediaDelDocumento(); !slices.Equal(hay, c.quiero) {
				t.Errorf("sale %+v\nquiero %+v", hay, c.quiero)
			}
		})
	}
}

// El botón de una pantalla no es otro vídeo; el de una que no tiene el suyo, va en ella.
func TestMultimediaDelBotonVaEnSuPantalla(t *testing.T) {
	boton := `<< /Type /Annot /Subtype /Widget /Rect [0 0 5 5] /A << /S /Rendition /OP 0 /AN 4 0 R /R 5 0 R >> >>`
	conSuAccion := "<< " + recuadro + "/Subtype /Screen /A << /S /Rendition /AN 4 0 R /R 5 0 R >> >>"
	sin := "<< " + recuadro + "/Subtype /Screen >>"
	rendicion := "<< /S /MR /C << /S /MCD /D << /F (a.mp4) /EF << /F 6 0 R >> >> >> >>"
	for pantalla, id := range map[string]string{conSuAccion: "0.0", sin: "0.1"} {
		hay := docConRecuadros(t, "4 0 R "+boton, pantalla, rendicion, flujoAdjunto(cabezaMP4)).MultimediaDelDocumento()
		if len(hay) != 1 || hay[0].Rect != [4]float64{10, 10, 90, 60} || hay[0].ID != id {
			t.Errorf("sale %+v; quiero uno, el %s, en la pantalla", hay, id)
		}
	}
}

// Lo que va en una capa apagada no se ofrece: la página no lo enseña.
func TestMultimediaDeUnaCapaApagada(t *testing.T) {
	for off, quiero := range map[string]int{"5 0 R": 0, "": 1} {
		d := docConPaginaYAdjuntos(t, "/OCProperties << /OCGs [5 0 R] /D << /OFF ["+off+"] >> >>",
			"/Annots [<< "+recuadro+"/Subtype /Sound /OC 5 0 R /Sound 4 0 R >>]",
			flujoCrudo("/Type /Sound /R 8000", "abcd"), "<< /Type /OCG /Name (Sonido) >>")
		if n := len(d.MultimediaDelDocumento()); n != quiero {
			t.Errorf("apagadas [%s]: salen %d, quiero %d", off, n, quiero)
		}
	}
}

// Un documento que se muerde la cola, o con miles de alternativas, se lee igual.
func TestMultimediaConBucles(t *testing.T) {
	docConRecuadros(t, "<< "+recuadro+"/Subtype /Screen /A 4 0 R >>",
		"<< /S /Rendition /R 5 0 R /Next [4 0 R 4 0 R 4 0 R] >>", "<< /S /SR /R [5 0 R 5 0 R 5 0 R 5 0 R] >>").MultimediaDelDocumento()
	docConRecuadros(t, "<< "+recuadro+"/Subtype /Screen /A << /S /Rendition /R << /S /MR /C 4 0 R >> >> >>",
		"<< /S /MCS /D 4 0 R >>").MultimediaDelDocumento()
	muchas := strings.Repeat("<< /S /MR /C << /D (a.mp4) >> >> ", 5000)
	d := docConRecuadros(t, strings.Repeat("<< "+recuadro+"/Subtype /Movie /Movie << /F 4 0 R >> >> ", 1)+
		"<< "+recuadro+"/Subtype /Screen /A << /S /Rendition /R << /S /SR /R ["+muchas+"] >> >> >>", "(b.avi)")
	if n := len(d.MultimediaDelDocumento()); n != 1 { // los dos de fuera ocupan el mismo sitio
		t.Errorf("salen %d", n)
	}
	unos := make([]string, 0, 300)
	for i := range 300 {
		unos = append(unos, "<< /Type /Annot /Rect [0 0 "+strconv.Itoa(i+1)+" 9] /Subtype /Movie /Movie << /F (a.avi) >> >>")
	}
	if n := len(docConRecuadros(t, strings.Join(unos, " ")).MultimediaDelDocumento()); n != maxAdjuntos {
		t.Errorf("salen %d; el tope es %d", n, maxAdjuntos)
	}
}

func TestFormatoDe(t *testing.T) {
	ts := bytes.Repeat(append([]byte("G"), make([]byte, 187)...), 3)
	for cabeza, tipo := range map[string]string{
		cabezaMP4: "video/mp4", cabezaMOV: "video/quicktime", cabezaWebM: "video/webm", cabezaMP3: "audio/mpeg",
		cabezaAVI: "video/x-msvideo", cabezaSWF: "application/x-shockwave-flash", cabezaU3D: "model/u3d",
		"RIFF\x24\x00\x00\x00WAVEfmt ":                                     "audio/wav",
		"RIFF\x24\x00\x00\x00WEBPVP8 ":                                     "",
		"\x00\x00\x00\x20ftypM4A \x00":                                     "audio/mp4",
		"\x00\x00\x00\x18ftyp3gp4\x00":                                     "video/3gpp",
		"\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic":                 "",
		"\x00\x00\x00\x08wide\x00\x10\x00\x00mdat":                         "video/quicktime",
		"\x1A\x45\xDF\xA3\x01\x42\x82\x88matroska":                         "video/x-matroska",
		"OggS\x00\x02" + strings.Repeat("\x00", 20) + "\x01\x1E\x01vorbis": "audio/ogg",
		"OggS\x00\x02" + strings.Repeat("\x00", 20) + "\x01\x2A\x80theora": "video/ogg",
		"\xFF\xFB\x90\x64\x00":                                             "audio/mpeg", // capa III, 128 kb/s
		"\xFF\xFD\x90\x64\x00":                                             "audio/mpeg", // capa II
		"\xFF\xF1\x50\x80\x00":                                             "audio/aac",
		"\xFF\xF1\x7C\x80\x00":                                             "", // un ritmo que la norma reserva
		"\xFF\xFB\xF0\x64\x00":                                             "",
		"\xFF\xFB\x9C\x64\x00":                                             "",
		"\xFF\xFB\x00\x64\x00":                                             "",
		"\xFF\xEB\x90\x64\x00":                                             "",
		"\xFF\xFE<\x00h\x00t\x00m\x00l\x00":                                "", // texto en UTF-16
		"\xFF\xD8\xFF\xE0\x00\x10JFIF":                                     "",
		"FORM\x00\x00\x10\x00AIFFCOMM":                                     "audio/aiff",
		"FORM\x00\x00\x10\x00ILBMBMHD":                                     "",
		"fLaC\x00\x00\x00\x22":                                             "audio/flac",
		"\x30\x26\xB2\x75\x8E\x66\xCF\x11\xA6\xD9":                         "video/x-ms-asf",
		"FLV\x01\x05":                                                      "video/x-flv",
		"\x00\x00\x01\xBA\x44":                                             "video/mpeg",
		string(ts):                                                         "video/mp2t",
		"Good morning":                                                     "", "xxxx\x00\x91\x1C\x00AVI LIST": "",
		"<html><script>alert(1)</script>": "",
		"MZ\x90\x00":                      "", "FF": "", "": "",
	} {
		if f := formatoDe([]byte(cabeza)); f.tipo != tipo {
			t.Errorf("%.20q: sale %q, quiero %q", cabeza, f.tipo, tipo)
		}
	}
}

func TestConExtension(t *testing.T) {
	mp4 := formatoDe([]byte(cabezaMP4))
	for nombre, quiero := range map[string]string{
		"a.mp4": "a.mp4", "a.M4V": "a.M4V", "a": "a.mp4", "a.mp4.exe": "a.mp4.exe.mp4", "": "video.mp4", ".mp4": ".mp4.mp4",
	} {
		if hay := mp4.conExtension(nombre); hay != quiero {
			t.Errorf("%q: sale %q, quiero %q", nombre, hay, quiero)
		}
	}
	if hay := (formato{}).conExtension("a.dat"); hay != "a.dat" {
		t.Errorf("sin saber qué es, sale %q", hay)
	}
}

// Las muestras salen como las quiere un WAV: el byte bajo delante y, si son de uno, sin signo.
func TestSonidoAWav(t *testing.T) {
	casos := []struct {
		que, dict, datos string
		canales, bits    uint16
		quiero           string
	}{
		{"ocho bits, los de por omisión", "/R 8000", "\x00\x80\xFF", 1, 8, "\x00\x80\xFF"},
		{"ocho con signo", "/R 8000 /E /Signed", "\x80\x00\x7F", 1, 8, "\x00\x80\xFF"},
		{"dieciséis con signo, dos canales", "/R 8000 /E /Signed /B 16 /C 2", "\x12\x34\x80\x00\x99", 2, 16, "\x34\x12\x00\x80"},
		{"dieciséis sin signo", "/R 8000 /B 16", "\x80\x00\xFF\xFF", 1, 16, "\x00\x00\xFF\x7F"},
		{"veinticuatro", "/R 8000 /E /Signed /B 24", "\x01\x02\x03", 1, 24, "\x03\x02\x01"},
		{"ley mu", "/R 8000 /E /muLaw", "\x00\x7F\x80\xFF\xC5", 1, 16, "\x84\x82\x00\x00\x7C\x7D\x00\x00\x1C\x06"},
		{"ley A", "/R 8000 /E /ALaw", "\x2A\xAA\xD5\x55\x80", 1, 16, "\x00\x82\x00\x7E\x08\x00\xF8\xFF\x80\x15"},
	}
	for _, c := range casos {
		t.Run(c.que, func(t *testing.T) {
			d := docConRecuadros(t, "<< "+recuadro+"/Subtype /Sound /Sound 4 0 R >>", flujoCrudo("/Type /Sound "+c.dict, c.datos))
			datos, nombre, err := ExtractAttachment(d, map[string]string{"multimedia": "0.0"})
			if err != nil || nombre != "audio.wav" || len(datos) < 44 {
				t.Fatalf("sale %q, %q, %v", datos, nombre, err)
			}
			le := binary.LittleEndian
			marco := c.canales * c.bits / 8
			cabecera := []uint32{
				le.Uint32(datos[4:]), le.Uint32(datos[16:]), uint32(le.Uint16(datos[20:])), uint32(le.Uint16(datos[22:])), le.Uint32(datos[24:]),
				le.Uint32(datos[28:]), uint32(le.Uint16(datos[32:])), uint32(le.Uint16(datos[34:])), le.Uint32(datos[40:]),
			}
			n := uint32(len(c.quiero)) //nolint:gosec // G115: unas pocas muestras
			quiero := []uint32{36 + n, 16, 1, uint32(c.canales), 8000, 8000 * uint32(marco), uint32(marco), uint32(c.bits), n}
			if !slices.Equal(cabecera, quiero) || string(datos[:4])+string(datos[8:16])+string(datos[36:40]) != "RIFFWAVEfmt data" {
				t.Errorf("cabecera %v, quiero %v", cabecera, quiero)
			}
			if string(datos[44:]) != c.quiero {
				t.Errorf("muestras % X, quiero % X", datos[44:], c.quiero)
			}
		})
	}
}

// Con lo que no da para un WAV —sin ritmo, sin canales, comprimido— se guarda como está.
func TestSonidoQueNoDaParaWav(t *testing.T) {
	for _, dict := range []string{"", "/R 8000 /C 0", "/R -1", "/R 8000 /C 9", "/R 8000 /B 0", "/R 8000 /E /Otra", "/R 8000 /CO /G723"} {
		d := docConRecuadros(t, "<< "+recuadro+"/Subtype /Sound /Sound 4 0 R >>", flujoCrudo("/Type /Sound "+dict, "abcd"))
		datos, nombre, err := d.ExtraerMultimedia("0.0")
		if err != nil || string(datos) != "abcd" || nombre != "media" {
			t.Errorf("%q: sale %q, %q, %v", dict, datos, nombre, err)
		}
	}
}

// El tamaño que se enseña es el que declara el documento, si declara uno.
func TestTamanoDeMultimedia(t *testing.T) {
	for dict, quiero := range map[string]int{"/Params << /Size 900 >>": 900, "/DL 700": 700, "/Params << /Size 0 >>": 4, "/DL -5": 4, "": 4} {
		d := docConRecuadros(t, "<< "+recuadro+"/Subtype /Sound /Sound 4 0 R >>", flujoCrudo(dict, "abcd"))
		if ms := d.MultimediaDelDocumento(); len(ms) != 1 || ms[0].TamanoBytes != quiero {
			t.Errorf("%q: sale %+v, quiero %d", dict, ms, quiero)
		}
	}
}

func TestExtraerMultimedia(t *testing.T) {
	entero := "RIFF\x24\x00\x00\x00WAVEfmt un WAV entero dentro de un /Sound"
	d := docConRecuadros(t, "<< "+recuadro+"/Subtype /Sound /Sound 4 0 R >> << "+recuadro+"/Subtype /Movie /Movie << /F (a.avi) >> >> << "+
		recuadro+"/Subtype /Sound /Sound 5 0 R >>",
		flujoCrudo("/Type /Sound /R 8000", entero), flujoCrudo("/Type /Sound /R 8000 /B 12", "tal cual"))
	for id, quiero := range map[string]string{"0.0": entero, "0.2": "tal cual"} {
		if datos, _, err := ExtractAttachment(d, map[string]string{"multimedia": id}); err != nil || string(datos) != quiero {
			t.Errorf("%s: sale %q, %v", id, datos, err)
		}
	}
	for _, id := range []string{"0.1", "0.3", "7.0", "../etc"} { // el de fuera no se busca
		var e *OperationFailure
		if _, _, err := ExtractAttachment(d, map[string]string{"multimedia": id}); !errors.As(err, &e) || e.Code != "not_found" {
			t.Errorf("%s: sale %v", id, err)
		}
	}
}
