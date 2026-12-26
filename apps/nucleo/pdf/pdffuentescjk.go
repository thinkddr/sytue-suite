// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"golang.org/x/image/font/sfnt"
)

// Letras CJK del sistema para el PNG.
//
// Un PDF japonés, chino o coreano que no incrusta la fuente (Ryumin-Light,
// MS-Mincho, STSong-Light…) cuenta con que el lector ponga una. El SVG lo
// resuelve el navegador con las suyas; el PNG, que es lo que ve la app de
// escritorio, solo tenía Figtree y Liberation, sin un ideograma, y la página
// salía en blanco. Foxit trae sus paquetes de fuentes CJK; aquí se usan las
// que ya tiene el sistema, como hacen Poppler y PDFium: no hay una libre que
// quepa en el binario (Noto CJK pasa de 15 MB por estilo).
//
// Las rutas son fijas, nunca las decide el PDF, y no se buscan en wasm, que no
// tiene disco. Se lee cada fichero la primera vez que hace falta un glifo que
// no está en las de reserva, y solo para texto CJK.

// rutasFuentesCJK da los ficheros candidatos para una colección de Adobe
// ("" si no se sabe), en orden de preferencia. Es una variable para los tests.
var rutasFuentesCJK = rutasFuentesCJKDelSistema

var fuentesCJK struct {
	sync.Mutex
	caras map[string]*letraCJK // por ruta y colección; nil si no hay
}

// letraCJK es una letra CJK del sistema y sus formas verticales, que son las
// que pide una CMap -V (pdfgsubvert.go).
type letraCJK struct {
	cara       *sfnt.Font
	verticales map[sfnt.GlyphIndex]sfnt.GlyphIndex
}

// carasCJK son las letras del sistema con las que probar un carácter CJK de
// una fuente de esa colección, la preferida primero.
func carasCJK(coleccion string) []*letraCJK {
	if runtime.GOOS == "js" || runtime.GOOS == "wasip1" {
		return nil
	}
	fuentesCJK.Lock()
	defer fuentesCJK.Unlock()
	if fuentesCJK.caras == nil {
		fuentesCJK.caras = map[string]*letraCJK{}
	}
	var out []*letraCJK
	for _, ruta := range rutasFuentesCJK(coleccion) {
		clave := ruta + "\x00" + coleccion
		cara, visto := fuentesCJK.caras[clave]
		if !visto {
			cara = caraCJK(ficheroDeFuente(ruta), filepath.Ext(ruta), coleccion)
			fuentesCJK.caras[clave] = cara
		}
		if cara != nil && !slices.Contains(out, cara) {
			out = append(out, cara)
			if len(out) == 2 {
				break
			}
		}
	}
	return out
}

// caraCJK abre la letra y, si es una colección (.ttc), escoge la cara cuyo
// nombre dice su región: JP, SC, TC o KR. Una cara con las tablas sin alinear
// a cuatro bytes, que `sfnt` rechaza (la WenQuanYi Zen Hei de Debian), se
// reensambla como las incrustadas. Las formas verticales se leen de la GSUB
// original, que tiene los mismos glifos.
func caraCJK(datos []byte, extension, coleccion string) *letraCJK {
	if datos == nil {
		return nil
	}
	if !strings.EqualFold(extension, ".ttc") {
		cara, err := sfnt.Parse(datos)
		if err != nil {
			cara = nil
			if limpia, ok := normalizarSfnt(datos, ""); ok {
				cara, _ = sfnt.Parse(limpia)
			}
		}
		if cara == nil {
			return nil
		}
		return &letraCJK{cara: cara, verticales: formasVerticales(tablaSfntEn(datos, 0, "GSUB"))}
	}
	if len(datos) < 16 || string(datos[:4]) != "ttcf" {
		return nil
	}
	caras := int(binary.BigEndian.Uint32(datos[8:12]))
	if caras <= 0 || caras > 256 || 12+4*caras > len(datos) {
		return nil
	}
	pista := map[string]string{
		"Adobe-Japan1": "jp", "Adobe-GB1": "sc", "Adobe-CNS1": "tc", "Adobe-Korea1": "kr",
	}[coleccion]
	elegida := 0
	for i := 0; i < caras && pista != ""; i++ {
		if nombreDeCaraTTCDice(datos, int(binary.BigEndian.Uint32(datos[12+4*i:])), pista) {
			elegida = i
			break
		}
	}
	offDir := int(binary.BigEndian.Uint32(datos[12+4*elegida:]))
	verticales := func() map[sfnt.GlyphIndex]sfnt.GlyphIndex {
		return formasVerticales(tablaSfntEn(datos, offDir, "GSUB"))
	}
	if col, err := sfnt.ParseCollection(datos); err == nil {
		if cara, err := col.Font(elegida); err == nil {
			return &letraCJK{cara: cara, verticales: verticales()}
		}
	}
	if cara, ok := extraerCaraDeTTC(datos, offDir); ok {
		if f, err := sfnt.Parse(cara); err == nil {
			return &letraCJK{cara: f, verticales: verticales()}
		}
	}
	return nil
}

// nombreDeCaraTTCDice mira si la familia de la cara de una colección que
// empieza en offDir lleva `pista`, copiando solo su tabla `name`.
func nombreDeCaraTTCDice(ttc []byte, offDir int, pista string) bool {
	if offDir < 12 || offDir+12 > len(ttc) {
		return false
	}
	be := binary.BigEndian
	n := int(be.Uint16(ttc[offDir+4:]))
	for i := 0; i < n && offDir+12+16*(i+1) <= len(ttc); i++ {
		rec := ttc[offDir+12+16*i:]
		if string(rec[:4]) != "name" {
			continue
		}
		off, lon := uint64(be.Uint32(rec[8:12])), uint64(be.Uint32(rec[12:16]))
		if off+lon > uint64(len(ttc)) {
			return false
		}
		sola := ensamblarSfnt(0x00010000, []entradaTablaSfnt{{tag: "name", datos: ttc[off : off+lon]}})
		return coincideNombreSfnt(sola, pista)
	}
	return false
}

// esRunaCJK dice si vale la pena buscar el carácter en una letra CJK: kana,
// hangul, ideogramas, su puntuación y las formas de ancho completo.
func esRunaCJK(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x11FF, // jamo
		r >= 0x2E80 && r <= 0x9FFF, // radicales, puntuación, kana, ideogramas
		r >= 0xA960 && r <= 0xA97F,
		r >= 0xAC00 && r <= 0xD7FF, // hangul
		r >= 0xF900 && r <= 0xFAFF, // ideogramas de compatibilidad
		r >= 0xFE30 && r <= 0xFE4F, // formas verticales
		r >= 0xFF00 && r <= 0xFFEF, // ancho completo y medio
		r >= 0x20000 && r <= 0x3FFFF:
		return true
	}
	return false
}

// coleccionParaCJK es la colección con la que escoger la letra de un carácter:
// la de la fuente o, si no la dice, la que delata el propio carácter o el
// nombre de la fuente.
func coleccionParaCJK(f *fuentePDF, r rune) string {
	if f.coleccion != "" {
		return f.coleccion
	}
	switch {
	case r >= 0x3040 && r <= 0x30FF:
		return "Adobe-Japan1"
	case r >= 0xAC00 && r <= 0xD7AF, r >= 0x1100 && r <= 0x11FF:
		return "Adobe-Korea1"
	}
	n := strings.ToLower(f.nombreBase)
	// Las más concretas primero: HYGoThic es coreana aunque diga «gothic»,
	// SimHei es china aunque diga «mhei», y MHei, HeiseiMin y HeiseiKakuGo no
	// son de la China continental aunque digan «hei».
	for _, p := range []struct{ pista, coleccion string }{
		{"hygothic", "Adobe-Korea1"},
		{"myeongjo", "Adobe-Korea1"},
		{"batang", "Adobe-Korea1"},
		{"gulim", "Adobe-Korea1"},
		{"dotum", "Adobe-Korea1"},
		{"malgun", "Adobe-Korea1"},
		{"simsun", "Adobe-GB1"},
		{"simhei", "Adobe-GB1"},
		{"yahei", "Adobe-GB1"},
		{"msung", "Adobe-CNS1"},
		{"mhei", "Adobe-CNS1"},
		{"ming", "Adobe-CNS1"},
		{"kai", "Adobe-CNS1"},
		{"heisei", "Adobe-Japan1"},
		{"kozmin", "Adobe-Japan1"},
		{"kozgo", "Adobe-Japan1"},
		{"ryumin", "Adobe-Japan1"},
		{"mincho", "Adobe-Japan1"},
		{"gothic", "Adobe-Japan1"},
		{"meiryo", "Adobe-Japan1"},
		{"song", "Adobe-GB1"},
		{"hei", "Adobe-GB1"},
	} {
		if strings.Contains(n, p.pista) {
			return p.coleccion
		}
	}
	return ""
}

// rutasFuentesCJKDelSistema son los ficheros que traen de serie macOS,
// Windows y las distribuciones de Linux más comunes: primero los de la
// región de la colección y después los que sirven para cualquiera.
func rutasFuentesCJKDelSistema(coleccion string) []string {
	var porColeccion map[string][]string
	var comunes []string
	switch runtime.GOOS {
	case "darwin", "ios":
		porColeccion = map[string][]string{
			"Adobe-Japan1": {"/System/Library/Fonts/ヒラギノ角ゴシック W3.ttc", "/System/Library/Fonts/Hiragino Sans W3.ttc"},
			"Adobe-GB1":    {"/System/Library/Fonts/Hiragino Sans GB.ttc", "/System/Library/Fonts/STHeiti Light.ttc"},
			"Adobe-CNS1":   {"/System/Library/Fonts/STHeiti Light.ttc", "/System/Library/Fonts/PingFang.ttc"},
			"Adobe-Korea1": {"/System/Library/Fonts/AppleSDGothicNeo.ttc"},
		}
		comunes = []string{
			"/System/Library/Fonts/PingFang.ttc",
			"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
			"/Library/Fonts/Arial Unicode.ttf",
		}
	case "windows":
		dir := filepath.Join(os.Getenv("WINDIR"), "Fonts")
		if os.Getenv("WINDIR") == "" {
			dir = `C:\Windows\Fonts`
		}
		en := func(nombres ...string) []string {
			out := make([]string, len(nombres))
			for i, n := range nombres {
				out[i] = filepath.Join(dir, n)
			}
			return out
		}
		porColeccion = map[string][]string{
			"Adobe-Japan1": en("msgothic.ttc", "YuGothM.ttc", "meiryo.ttc", "msmincho.ttc"),
			"Adobe-GB1":    en("msyh.ttc", "simsun.ttc", "simhei.ttf"),
			"Adobe-CNS1":   en("msjh.ttc", "mingliu.ttc"),
			"Adobe-Korea1": en("malgun.ttf", "gulim.ttc", "batang.ttc"),
		}
		comunes = en("msyh.ttc", "msgothic.ttc", "malgun.ttf")
	default:
		noto := []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Regular.ttc",
		}
		porColeccion = map[string][]string{
			"Adobe-Japan1": slices.Concat(noto, []string{
				"/usr/share/fonts/opentype/ipafont-gothic/ipag.ttf",
				"/usr/share/fonts/truetype/fonts-japanese-gothic.ttf",
			}),
			"Adobe-GB1": slices.Concat(noto, []string{
				"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
				"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
			}),
			"Adobe-CNS1": slices.Concat(noto, []string{
				"/usr/share/fonts/truetype/arphic/uming.ttc",
				"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
			}),
			"Adobe-Korea1": slices.Concat(noto, []string{"/usr/share/fonts/truetype/nanum/NanumGothic.ttf"}),
		}
		comunes = slices.Concat(noto, []string{
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
			"/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
			"/usr/share/fonts/opentype/ipafont-gothic/ipag.ttf",
		})
	}
	return slices.Concat(porColeccion[coleccion], comunes)
}
