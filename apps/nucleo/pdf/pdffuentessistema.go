// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Fuentes del sistema por su nombre, para el PNG.
//
// Un PDF que no incrusta una fuente (Calibri, Verdana, Tahoma, Wingdings…)
// cuenta con que el lector tenga la que nombra, y Acrobat, Foxit y PDFium la
// buscan entre las del sistema. Aquí se pintaba siempre con Liberation: la
// anchura de cada glifo la manda el PDF, así que la línea cuadraba, pero el
// dibujo era otro, y los símbolos de Wingdings no salían.
//
// Se indexan una vez, por los nombres de su tabla `name`, las fuentes de las
// carpetas fijas del sistema: nunca una ruta que diga el PDF, y nada en wasm,
// que no tiene disco. Las catorce estándar se quedan con sus sustitutas
// métricas, que no cambian de una máquina a otra. Sin la fuente, Calibri y
// Cambria se pintan con Carlito y Caladea si están, que tienen sus anchuras.
//
// Una compuesta Identity sin incrustar ni /ToUnicode, como las que escribe
// Word, guarda números de glifo de la fuente de quien la hizo. Se pintan por
// número, como Acrobat, solo si la del sistema se llama igual, es TrueType y
// sus anchuras son las de /W: en otra versión del fichero esos números serían
// otras letras.

// directoriosFuentesSistema son las carpetas que se indexan, en orden de
// preferencia. Es una variable para los tests.
var directoriosFuentesSistema = directoriosFuentesDelSistema

// refCaraSistema dice dónde está una cara: el fichero y, en una colección,
// dónde empieza su directorio de tablas.
type refCaraSistema struct {
	ruta   string
	enTTC  bool
	offDir int64
	glyf   bool // contornos TrueType: sus números de glifo significan algo
}

// caraSistema es una cara ya abierta, con sus tablas crudas para resolver los
// códigos de una fuente simple como si viniera incrustada (§9.6.6.4).
type caraSistema struct {
	cara  *sfnt.Font
	crudo *tablasCrudasSfnt
	glyf  bool
}

var fuentesSistema struct {
	sync.Mutex
	indexado bool
	porClave map[string]refCaraSistema
	caras    map[refCaraSistema]*caraSistema // nil si no se pudo abrir
}

// Topes del índice: lo que se recorre del disco no lo decide el PDF, pero una
// carpeta de fuentes con miles de ficheros no debe parar la primera página.
const (
	maxFicherosIndice    = 4000
	profundidadIndice    = 6
	maxTablaNameIndice   = 1 << 20
	maxCarasPorColeccion = 64
)

// caraSistemaPara busca para una fuente sin programa utilizable la del
// sistema que nombra. exacta es false cuando es una sustituta métrica.
func caraSistemaPara(nombreBase string, negrita, italica bool) (c *caraSistema, exacta bool) {
	if runtime.GOOS == "js" || runtime.GOOS == "wasip1" {
		return nil, false
	}
	if esSubconjunto(nombreBase) {
		nombreBase = nombreBase[7:]
	}
	clave := claveNombreFuente(nombreBase)
	if clave == "" || esEstandar14(clave) {
		return nil, false
	}
	fuentesSistema.Lock()
	defer fuentesSistema.Unlock()
	if !fuentesSistema.indexado {
		fuentesSistema.porClave = indexarFuentesSistema()
		fuentesSistema.caras = map[refCaraSistema]*caraSistema{}
		fuentesSistema.indexado = true
	}
	for i, k := range clavesCandidatas(clave, negrita, italica) {
		ref, ok := fuentesSistema.porClave[k]
		if !ok {
			continue
		}
		cara, visto := fuentesSistema.caras[ref]
		if !visto {
			cara = abrirCaraSistema(ref)
			fuentesSistema.caras[ref] = cara
		}
		if cara != nil {
			return cara, i < 2
		}
	}
	return nil, false
}

// clavesCandidatas son los nombres que se prueban, por orden: el del PDF con
// el estilo que dicen /Flags o /FontWeight si el nombre no lo lleva; el del
// PDF tal cual; y las sustitutas métricas de Calibri y Cambria. Las dos
// primeras son la fuente que se pide.
func clavesCandidatas(clave string, negrita, italica bool) []string {
	estilo := ""
	if !strings.Contains(clave, "bold") && !strings.Contains(clave, "italic") && !strings.Contains(clave, "oblique") {
		switch {
		case negrita && italica:
			estilo = "bolditalic"
		case negrita:
			estilo = "bold"
		case italica:
			estilo = "italic"
		}
	}
	out := []string{clave + estilo, clave}
	for _, m := range [...]struct{ familia, sustituta string }{{"calibri", "carlito"}, {"cambria", "caladea"}} {
		if resto, ok := strings.CutPrefix(clave, m.familia); ok && soloRasgos(resto) {
			out = append(out, m.sustituta+resto+estilo, m.sustituta+resto)
		}
	}
	return out
}

// esEstandar14 reconoce las catorce fuentes estándar (§9.6.2.2) por su clave.
func esEstandar14(clave string) bool {
	switch clave {
	case "courier", "courierbold", "courieroblique", "courierboldoblique",
		"helvetica", "helveticabold", "helveticaoblique", "helveticaboldoblique",
		"timesroman", "timesbold", "timesitalic", "timesbolditalic",
		"symbol", "zapfdingbats":
		return true
	}
	return false
}

// esEstandarOAlias reconoce por su nombre una de las catorce estándar o los
// nombres con los que Windows las llama (Arial, Times New Roman, Courier New),
// con su estilo y el «MT» o «PS» de Monotype: «Helvetica,Bold», «Arial-BoldMT»
// o «TimesNewRomanPS-ItalicMT». Arial Narrow o Arial Black no lo son.
func esEstandarOAlias(nombreBase string) bool {
	switch claveSinEstilo(nombreBase) {
	case "helvetica", "arial", "times", "timesroman", "timesnewroman",
		"courier", "couriernew", "symbol", "zapfdingbats":
		return true
	}
	return false
}

// claveSinEstilo es claveNombreFuente sin el prefijo de subconjunto, el estilo ni el «MT» o «PS»
// de Monotype.
func claveSinEstilo(nombreBase string) string {
	if esSubconjunto(nombreBase) {
		nombreBase = nombreBase[7:]
	}
	clave := claveNombreFuente(nombreBase)
	for quitado := true; quitado; {
		quitado = false
		for _, sufijo := range [...]string{"mt", "ps", "regular", "bold", "italic", "oblique"} {
			if resto, ok := strings.CutSuffix(clave, sufijo); ok && resto != "" {
				clave, quitado = resto, true
			}
		}
	}
	return clave
}

// claveNombreFuente es el nombre en minúsculas y sin espacios, comas, guiones
// ni subrayados: «Arial,Bold», «Arial-Bold» y «Arial Bold» son la misma.
func claveNombreFuente(nombre string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', ',', '-', '_':
			return -1
		}
		return unicode.ToLower(r)
	}, nombre)
}

// abrirCaraSistema lee el fichero y abre la cara. Una con las tablas sin
// alinear, que `sfnt` rechaza, se reensambla como las incrustadas.
func abrirCaraSistema(ref refCaraSistema) *caraSistema {
	datos := ficheroDeFuente(ref.ruta)
	if datos == nil {
		return nil
	}
	if ref.enTTC {
		cara, ok := extraerCaraDeTTC(datos, int(ref.offDir))
		if !ok {
			return nil
		}
		datos = cara
	}
	cara, err := sfnt.Parse(datos)
	if err != nil {
		limpia, ok := normalizarSfnt(datos, "")
		if !ok {
			return nil
		}
		if cara, err = sfnt.Parse(limpia); err != nil {
			return nil
		}
		datos = limpia
	}
	return &caraSistema{cara: cara, crudo: leerTablasCrudasSfnt(datos), glyf: ref.glyf}
}

// indexarFuentesSistema recorre las carpetas y apunta cada cara por todos
// sus nombres. Gana la primera que se encuentra.
func indexarFuentesSistema() map[string]refCaraSistema {
	porClave := map[string]refCaraSistema{}
	vistos := 0
	for _, dir := range directoriosFuentesSistema() {
		raiz := strings.Count(filepath.Clean(dir), string(filepath.Separator))
		_ = filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
			if err != nil || d == nil {
				return nil //nolint:nilerr // una carpeta que no se puede leer se salta: no para el índice
			}
			if d.IsDir() {
				if strings.Count(ruta, string(filepath.Separator))-raiz >= profundidadIndice {
					return fs.SkipDir
				}
				return nil
			}
			switch strings.ToLower(filepath.Ext(ruta)) {
			case ".ttf", ".otf", ".ttc", ".otc":
			default:
				return nil
			}
			vistos++
			if vistos > maxFicherosIndice {
				return fs.SkipAll
			}
			for _, c := range carasDeFichero(ruta) {
				for _, k := range c.claves {
					if _, ya := porClave[k]; !ya {
						porClave[k] = c.ref
					}
				}
			}
			return nil
		})
	}
	return porClave
}

type caraIndexada struct {
	ref    refCaraSistema
	claves []string
}

// carasDeFichero lee de un fichero solo sus cabeceras y su tabla `name`, que
// es lo que hace falta para indexarlo: una fuente CJK pasa de diez megas.
func carasDeFichero(ruta string) []caraIndexada {
	f, err := os.Open(ruta) //nolint:gosec // carpetas fijas del sistema, no del PDF
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxFuenteSistema {
		return nil
	}
	tam := info.Size()
	leer := func(off, n int64) []byte {
		if n <= 0 || off < 0 || off+n > tam {
			return nil
		}
		b := make([]byte, n)
		if _, err := f.ReadAt(b, off); err != nil {
			return nil
		}
		return b
	}
	be := binary.BigEndian
	cab := leer(0, 12)
	if cab == nil {
		return nil
	}
	dirs, enTTC := []int64{0}, false
	if string(cab[:4]) == "ttcf" {
		n := int64(be.Uint32(cab[8:12]))
		offs := leer(12, 4*min(n, maxCarasPorColeccion))
		if offs == nil {
			return nil
		}
		dirs, enTTC = dirs[:0], true
		for i := 0; i+4 <= len(offs); i += 4 {
			dirs = append(dirs, int64(be.Uint32(offs[i:])))
		}
	}
	var out []caraIndexada
	for _, off := range dirs {
		if claves, glyf := clavesDeCara(leer, off); len(claves) > 0 {
			out = append(out, caraIndexada{refCaraSistema{ruta: ruta, enTTC: enTTC, offDir: off, glyf: glyf}, claves})
		}
	}
	return out
}

// clavesDeCara lee el directorio de tablas que empieza en off y, de él, los
// nombres de la cara y si tiene contornos TrueType.
func clavesDeCara(leer func(off, n int64) []byte, off int64) (claves []string, glyf bool) {
	be := binary.BigEndian
	dir := leer(off, 12)
	if dir == nil {
		return nil, false
	}
	if _, ok := versionSfntNormalizada(dir[:4]); !ok {
		return nil, false
	}
	recs := leer(off+12, 16*int64(be.Uint16(dir[4:6])))
	var name []byte
	for i := 0; i+16 <= len(recs); i += 16 {
		switch string(recs[i : i+4]) {
		case "glyf":
			glyf = true
		case "name":
			if lon := int64(be.Uint32(recs[i+12:])); lon <= maxTablaNameIndice {
				name = leer(int64(be.Uint32(recs[i+8:])), lon)
			}
		}
	}
	return clavesDeTablaName(name), glyf
}

// clavesDeTablaName son los nombres por los que se puede pedir una cara: el
// PostScript (6), el completo (4), familia y estilo (1 y 2, 16 y 17) y, si el
// estilo es el normal, la familia sola.
func clavesDeTablaName(tb []byte) []string {
	var familias, estilos, tipoFamilias, tipoEstilos []string
	claves := map[string]bool{}
	recorrerNombresSfnt(tb, func(id uint16, s string) {
		switch id {
		case 1:
			familias = append(familias, claveNombreFuente(s))
		case 2:
			estilos = append(estilos, claveNombreFuente(s))
		case 4, 6:
			claves[claveNombreFuente(s)] = true
		case 16:
			tipoFamilias = append(tipoFamilias, claveNombreFuente(s))
		case 17:
			tipoEstilos = append(tipoEstilos, claveNombreFuente(s))
		}
	})
	combinar := func(familias, estilos []string) {
		for _, fam := range familias {
			for _, est := range estilos {
				claves[fam+est] = true
				switch est {
				case "regular", "normal", "roman", "book":
					claves[fam] = true
				}
			}
		}
	}
	combinar(familias, estilos)
	combinar(tipoFamilias, tipoEstilos)
	delete(claves, "")
	return slices.Sorted(maps.Keys(claves))
}

// recorrerNombresSfnt da cada cadena de una tabla `name` con su número: las
// de Unicode y Windows en UTF-16, las de Macintosh tal cual.
func recorrerNombresSfnt(tb []byte, fn func(id uint16, s string)) {
	if len(tb) < 6 {
		return
	}
	be := binary.BigEndian
	cnt := int(be.Uint16(tb[2:4]))
	offStr := int(be.Uint16(tb[4:6]))
	for i := 0; i < cnt && 6+12*(i+1) <= len(tb); i++ {
		r := tb[6+12*i : 6+12*(i+1)]
		pid := be.Uint16(r[0:2])
		lon, off := int(be.Uint16(r[8:10])), int(be.Uint16(r[10:12]))
		if offStr+off+lon > len(tb) || lon <= 0 {
			continue
		}
		raw := tb[offStr+off : offStr+off+lon]
		if pid == 3 || pid == 0 {
			u := make([]uint16, lon/2)
			for j := range u {
				u[j] = be.Uint16(raw[2*j:])
			}
			fn(be.Uint16(r[6:8]), string(utf16.Decode(u)))
			continue
		}
		fn(be.Uint16(r[6:8]), string(raw))
	}
}

// anchosDeSistemaCoinciden dice si las anchuras de /W son las de los glifos
// del mismo número en la cara: que es la misma fuente y en el mismo orden.
func (f *fuentePDF) anchosDeSistemaCoinciden(cara *sfnt.Font) bool {
	upem := cara.UnitsPerEm()
	if upem == 0 {
		return false
	}
	var buf sfnt.Buffer
	muestras, iguales := 0, 0
	for _, cid := range slices.Sorted(maps.Keys(f.anchos)) {
		if muestras == 256 {
			break
		}
		gid, ok := f.gidDeCID(cid)
		if ok && gid == 0 {
			continue
		}
		muestras++
		if !ok || int(gid) >= cara.NumGlyphs() {
			continue
		}
		avance, err := cara.GlyphAdvance(&buf, sfnt.GlyphIndex(gid), fixed.Int26_6(upem)<<6, font.HintingNone)
		if err != nil {
			continue
		}
		ancho, esperado := float64(avance)/64*1000/float64(upem), f.anchos[cid]
		if math.Abs(ancho-esperado) <= max(1.5, esperado/100) {
			iguales++
		}
	}
	return muestras > 0 && iguales*10 >= muestras*9
}

// usarCaraSistema pone la del sistema como cara de una fuente sin programa
// utilizable. Las de tipo 3 no la necesitan: dibujan con sus flujos.
func (f *fuentePDF) usarCaraSistema() bool {
	if f.type3 != nil || f.sinSistema {
		return false
	}
	c, exacta := caraSistemaPara(f.nombreBase, f.negrita, f.italica)
	if c == nil {
		return false
	}
	f.cara, f.crudoSistema, f.reserva, f.delSistema = c.cara, c.crudo, true, true
	f.porGlifoSistema = f.dosBytes && exacta && c.glyf && f.cidTrueType &&
		f.cmap == nil && f.coleccion == "" && f.anchosDeSistemaCoinciden(c.cara)
	return true
}

// indiceDeGlifoSistema resuelve un código en la cara del sistema: por número
// de glifo si se ha comprobado que es la misma fuente; en una simple, con las
// reglas de una TrueType incrustada; y si no, por el carácter.
func (f *fuentePDF) indiceDeGlifoSistema(cara *sfnt.Font, buf *sfnt.Buffer, g glifo) (sfnt.GlyphIndex, bool) {
	if f.porGlifoSistema {
		return f.indiceGlifoCompuesto(cara, g.codigo)
	}
	orden := [2]rune{primeraRuna(g.texto)}
	if !f.dosBytes {
		if gid, ok := f.resolverGlifoSimple(f.crudoSistema, g); ok && gid != 0 && int(gid) < cara.NumGlyphs() {
			return sfnt.GlyphIndex(gid), true
		}
		orden = [2]rune{f.runaDeCodificacion(byte(g.codigo & 0xFF)), orden[0]}
	}
	for _, r := range orden {
		if r == 0 {
			continue
		}
		if x, err := cara.GlyphIndex(buf, r); err == nil && x != 0 {
			return x, true
		}
	}
	return 0, false
}

// directoriosFuentesDelSistema son las carpetas de fuentes de cada sistema,
// las del usuario después de las del sistema. En macOS, Office trae Calibri,
// Cambria y las demás dentro de cada aplicación.
func directoriosFuentesDelSistema() []string {
	casa, _ := os.UserHomeDir()
	enCasa := func(partes ...string) []string {
		if casa == "" {
			return nil
		}
		return []string{filepath.Join(append([]string{casa}, partes...)...)}
	}
	switch runtime.GOOS {
	case "windows":
		dir := filepath.Join(os.Getenv("WINDIR"), "Fonts")
		if os.Getenv("WINDIR") == "" {
			dir = `C:\Windows\Fonts`
		}
		var usuario []string
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			usuario = []string{filepath.Join(local, "Microsoft", "Windows", "Fonts")}
		}
		return slices.Concat([]string{dir}, usuario)
	case "darwin":
		return slices.Concat([]string{
			"/System/Library/Fonts",
			"/Library/Fonts",
		}, enCasa("Library", "Fonts"), []string{
			"/Applications/Microsoft Word.app/Contents/Resources/DFonts",
			"/Applications/Microsoft Excel.app/Contents/Resources/DFonts",
			"/Applications/Microsoft PowerPoint.app/Contents/Resources/DFonts",
		})
	case "ios":
		return []string{"/System/Library/Fonts"}
	case "android":
		return []string{"/system/fonts"}
	}
	return slices.Concat([]string{
		"/usr/share/fonts",
		"/usr/local/share/fonts",
	}, enCasa(".local", "share", "fonts"), enCasa(".fonts"))
}

// ficherosDeFuente guarda lo leído de cada ruta del sistema, para las letras
// CJK y para las que se piden por nombre.
var ficherosDeFuente struct {
	sync.Mutex
	datos map[string][]byte // nil si no se pudo leer
}

// maxFuenteSistema acota lo que se lee del disco: la Arial Unicode de macOS
// ronda los 23 MB y una Noto CJK con todos sus estilos, los 40.
const maxFuenteSistema = 64 << 20

// ficheroDeFuente lee una ruta de las carpetas fijas una sola vez por
// proceso, si existe y no es desmedida.
func ficheroDeFuente(ruta string) []byte {
	ficherosDeFuente.Lock()
	defer ficherosDeFuente.Unlock()
	if datos, ok := ficherosDeFuente.datos[ruta]; ok {
		return datos
	}
	var datos []byte
	if info, err := os.Stat(ruta); err == nil && info.Size() <= maxFuenteSistema {
		if leidos, err := os.ReadFile(ruta); err == nil { //nolint:gosec // rutas fijas del sistema, no del PDF
			datos = leidos
		}
	}
	if ficherosDeFuente.datos == nil {
		ficherosDeFuente.datos = map[string][]byte{}
	}
	ficherosDeFuente.datos[ruta] = datos
	return datos
}

// olvidarFicherosDeFuente vacía lo leído (para los tests).
func olvidarFicherosDeFuente() {
	ficherosDeFuente.Lock()
	ficherosDeFuente.datos = nil
	ficherosDeFuente.Unlock()
}
