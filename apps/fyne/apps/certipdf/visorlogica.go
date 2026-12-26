// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"golang.org/x/text/unicode/norm"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Lo que CertiPDF calcula sin pantalla: páginas escritas a mano, el organizador, el rastro
// de por dónde se ha pasado, el sitio en que se dejó cada documento, los sellos y las
// frases de la lectura. Es lo mismo que `src/pdf/visor.ts` de la web, y las dos pasan los
// casos de testdata/visor.json.

// paginasEscritas es «1,3,5-8» en números desde 1, en el orden escrito; nil si algo no es
// una página que haya. Lo lee el motor, con su tope.
func paginasEscritas(texto string, total int) []int {
	indices, err := motor.ParsePageSelection(texto, total)
	if err != nil {
		return nil
	}
	for i := range indices {
		indices[i]++
	}
	return indices
}

// paginasPedidas son las de «1-20:pares», o todas si no dice cuáles; nil si no se entiende, y
// vacío si ninguna es así. Sin `hojas` no se sabe cuáles están apaisadas, y no se quita ninguna.
func paginasPedidas(texto string, total int, hojas []Pagina) []int {
	var apaisada func(int) bool
	if len(hojas) >= total {
		apaisada = func(i int) bool { return hojas[i].Ancho > hojas[i].Alto }
	}
	indices, err := motor.PaginasDe(texto, total, apaisada)
	if err != nil {
		if e, ok := errors.AsType[*motor.InputError](err); ok && e.Code == "pdf_pages_none" {
			return []int{}
		}
		return nil
	}
	for i := range indices {
		indices[i]++
	}
	return indices
}

// partesDePaginas es «1-20:pares» en dos: lo escrito a mano, y cuáles de ellas (vacío, todas).
func partesDePaginas(texto string) (escritas, cuales string) {
	escritas, cuales, _ = strings.Cut(texto, ":")
	return escritas, strings.TrimSpace(cuales)
}

// comoRangos son los números escritos como los lee paginasEscritas: lo seguido, en un rango.
func comoRangos(paginas []int) string {
	var out []string
	for i := 0; i < len(paginas); {
		j := i
		for j+1 < len(paginas) && paginas[j+1] == paginas[j]+1 {
			j++
		}
		out = append(out, rango(paginas[i], paginas[j]))
		i = j + 1
	}
	return strings.Join(out, ",")
}

func rango(desde, hasta int) string {
	if hasta > desde {
		return strconv.Itoa(desde) + "-" + strconv.Itoa(hasta)
	}
	return strconv.Itoa(desde)
}

// --- Dividir en varios ficheros ------------------------------------------------

// topeDeTrozos: cada trozo es un fichero que se guarda, y más de estos es un error al
// escribir.
const topeDeTrozos = 50

func conTopeDeTrozos(trozos []string) []string {
	if len(trozos) > topeDeTrozos {
		return nil
	}
	return trozos
}

// trozosCada es un trozo cada `n` páginas; nil si no puede ser.
func trozosCada(n, total int) []string {
	if n < 1 || (total+n-1)/n > topeDeTrozos {
		return nil
	}
	var out []string
	for desde := 1; desde <= total; desde += n {
		out = append(out, rango(desde, min(desde+n-1, total)))
	}
	return out
}

// trozosEscritos es lo que hay entre comas, cada cosa en su fichero.
func trozosEscritos(texto string, total int) []string {
	var out []string
	for x := range strings.SplitSeq(texto, ",") {
		if x = strings.TrimSpace(x); x == "" {
			continue
		}
		if paginasEscritas(x, total) == nil {
			return nil
		}
		out = append(out, x)
	}
	return conTopeDeTrozos(out)
}

// sufijoDeTrozo es con qué se distingue el fichero de cada trozo: su número, con ceros para
// que la carpeta los ordene, y su capítulo.
func sufijoDeTrozo(n, total int, titulo string) string {
	letras := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == ' ' || r == '-' {
			return r
		}
		return -1
	}, norm.NFC.String(titulo))
	s := []rune(fmt.Sprintf("%0*d ", len(strconv.Itoa(total)), n) + strings.Join(strings.Fields(letras), " "))
	return strings.TrimSpace(string(s[:min(len(s), 24)]))
}

// paginasPorHoja son las que sabe repartir el motor.
var paginasPorHoja = []int{2, 4, 6, 8, 9, 16}

// --- Marca de agua, numeración y encabezados -------------------------------------

// admiteFichero son las que se hacen también con una imagen o con la página de otro PDF.
func admiteFichero(op string) bool { return op == "marca-agua" || op == "fondo" }

// posicionesDeCapa es dónde puede ir cada una: un encabezado va arriba, un pie abajo y una
// marca, en diagonal. Lo que sale de un fichero va en el centro, y además donde se quiera.
func posicionesDeCapa(op string, conFichero bool) []string {
	arriba := []string{"superior-izquierda", "superior-centro", "superior-derecha"}
	abajo := []string{"inferior-izquierda", "inferior-centro", "inferior-derecha"}
	switch {
	case admiteFichero(op) && !conFichero:
		return nil
	case op == "encabezado":
		return arriba
	case op == "pie":
		return abajo
	}
	return slices.Concat(arriba, abajo)
}

// cuentaLaCapa son las que tienen primer número y cifras.
func cuentaLaCapa(op string) bool { return op == "numerar" || op == "bates" }

// tieneLaCapa dice si a esa capa se le puede decir ese campo: solo cuenta lo que numera, y un
// fichero no tiene letra, pero sí página, escala y giro.
func tieneLaCapa(op, campo string, conFichero bool) bool {
	switch campo {
	case "desde", "digitos":
		return cuentaLaCapa(op)
	case "hoja", "escala", "giro":
		return conFichero
	case "tamano":
		return !conFichero
	case "capa":
		return admiteFichero(op)
	}
	return true
}

// camposDeCapa es lo elegido que esa capa entiende: lo vacío no se manda y el motor pone lo
// suyo, y lo de otra capa se queda en el diálogo por si se vuelve a ella.
func camposDeCapa(op string, campos map[string]string, conFichero bool) map[string]string {
	out := map[string]string{}
	for k, v := range campos {
		if v = strings.TrimSpace(v); v == "" ||
			k == "posicion" && !slices.Contains(posicionesDeCapa(op, conFichero), v) ||
			!tieneLaCapa(op, k, conFichero) {
			continue
		}
		out[k] = v
	}
	return out
}

// --- El organizador --------------------------------------------------------------

// carta es una página en la cuadrícula; id la distingue de su copia. El giro se suma a la
// rotación que ya tenga.
type carta struct{ id, pagina, giro int }

func cartasDe(mostradas int) []carta {
	out := make([]carta, mostradas)
	for i := range out {
		out[i] = carta{id: i + 1, pagina: i + 1}
	}
	return out
}

type elegidas map[int]bool

func girarCartas(cartas []carta, cuales elegidas, grados int) []carta {
	out := slices.Clone(cartas)
	for i := range out {
		if cuales[out[i].id] {
			out[i].giro = (out[i].giro + grados + 360) % 360
		}
	}
	return out
}

func quitarCartas(cartas []carta, cuales elegidas) []carta {
	return slices.DeleteFunc(slices.Clone(cartas), func(c carta) bool { return cuales[c.id] })
}

// duplicarCartas pone cada copia detrás de la suya.
func duplicarCartas(cartas []carta, cuales elegidas) []carta {
	id := 0
	for _, c := range cartas {
		id = max(id, c.id)
	}
	var out []carta
	for _, c := range cartas {
		out = append(out, c)
		if cuales[c.id] {
			id++
			c.id = id
			out = append(out, c)
		}
	}
	return out
}

// moverCartas pone las elegidas, juntas y en su orden, delante de la que ahora está en
// `hasta`.
func moverCartas(cartas []carta, cuales elegidas, hasta int) []carta {
	hasta = min(max(hasta, 0), len(cartas))
	var antes, movidas, detras []carta
	for i, c := range cartas {
		switch {
		case cuales[c.id]:
			movidas = append(movidas, c)
		case i < hasta:
			antes = append(antes, c)
		default:
			detras = append(detras, c)
		}
	}
	return slices.Concat(antes, movidas, detras)
}

// invertirCartas pone las elegidas en orden inverso, cada una en el sitio de otra: si son dos, se
// intercambian.
func invertirCartas(cartas []carta, cuales elegidas) []carta {
	var sitios []int
	for i, c := range cartas {
		if cuales[c.id] {
			sitios = append(sitios, i)
		}
	}
	out := slices.Clone(cartas)
	for k, i := range sitios {
		out[i] = cartas[sitios[len(sitios)-1-k]]
	}
	return out
}

func cartasCambiadas(cartas []carta, mostradas int) bool {
	for i, c := range cartas {
		if c.pagina != i+1 || c.giro != 0 {
			return true
		}
	}
	return len(cartas) != mostradas
}

// camposDeCartas es lo que se pide al motor: extraer esas páginas, con un giro por página
// si hay alguno. Las que la cuadrícula no enseña van detrás, como estaban.
func camposDeCartas(cartas []carta, mostradas, total int) map[string]any {
	var paginas []int
	var giros []string
	girada := false
	for _, c := range cartas {
		paginas = append(paginas, c.pagina)
		giros = append(giros, strconv.Itoa(c.giro))
		girada = girada || c.giro != 0
	}
	for p := mostradas + 1; p <= total; p++ {
		paginas = append(paginas, p)
		giros = append(giros, "0")
	}
	campos := map[string]any{"op": "extraer", "paginas": comoRangos(paginas)}
	if girada {
		campos["grados"] = strings.Join(giros, ",")
	}
	return campos
}

// --- Volver a donde estabas --------------------------------------------------------

type rastro struct{ atras, adelante []int }

// saltar apunta un salto; pasar a la página de al lado no lo es: el rastro serían todas.
func (r rastro) saltar(desde, hacia int) rastro {
	if d := hacia - desde; d >= -1 && d <= 1 {
		return r
	}
	atras := append(slices.Clone(r.atras), desde)
	return rastro{atras: atras[max(0, len(atras)-50):]}
}

// seguir da un paso atrás o adelante desde `actual`: a qué página, y el rastro que queda.
func (r rastro) seguir(actual int, haciaAtras bool) (int, rastro, bool) {
	de, otro := r.adelante, r.atras
	if haciaAtras {
		de, otro = r.atras, r.adelante
	}
	if len(de) == 0 {
		return 0, r, false
	}
	n := len(de) - 1
	pagina, resto, otro := de[n], de[:n:n], append(slices.Clone(otro), actual)
	if haciaAtras {
		return pagina, rastro{atras: resto, adelante: otro}, true
	}
	return pagina, rastro{atras: otro, adelante: resto}, true
}

// --- Seguir donde se dejó ------------------------------------------------------------

// sitio es dónde se dejó un documento; el zoom solo cuenta con el ajuste libre.
type sitio struct {
	Documento string  `json:"documento"`
	Pagina    int     `json:"pagina"`
	Ajuste    string  `json:"ajuste"`
	Zoom      float64 `json:"zoom"`
	// Columna es si se leía en una columna, y Letra, el tamaño de la suya.
	Columna bool    `json:"columna,omitempty"`
	Letra   float64 `json:"letra,omitempty"`
}

const topeDeSitios = 100

// nombresDeAjuste son los [Ajuste] como se guardan, los mismos que en la web.
var nombresDeAjuste = []string{AjusteAncho: "ancho", AjustePagina: "pagina", AjusteContenido: "contenido", AjusteLibre: "libre"}

// recordarSitio pone el último delante. Por el principio y a lo ancho es como se abre: no
// se apunta.
func recordarSitio(lista []sitio, s sitio) []sitio {
	resto := slices.DeleteFunc(slices.Clone(lista), func(x sitio) bool { return x.Documento == s.Documento })
	if s.Pagina > 1 || s.Ajuste != nombresDeAjuste[AjusteAncho] || s.Columna {
		resto = append([]sitio{s}, resto...)
	}
	return resto[:min(len(resto), topeDeSitios)]
}

// leerSitios es lo guardado, si se deja leer: lo escribió esta app, pero quizá otra versión.
func leerSitios(guardado string) []sitio {
	var lista []sitio
	if json.Unmarshal([]byte(guardado), &lista) != nil {
		return nil
	}
	return slices.DeleteFunc(lista, func(s sitio) bool {
		return s.Documento == "" || s.Pagina < 1 || s.Zoom < zoomMinimo || s.Zoom > zoomMaximo ||
			!slices.Contains(nombresDeAjuste, s.Ajuste) || s.Columna && (s.Letra < letraMinima || s.Letra > letraMaxima)
	})
}

// velocidadesDeBajada es a cuánto baja sola la página, en píxeles por segundo.
var velocidadesDeBajada = []float32{12, 24, 40, 64, 100}

// --- Leer en voz alta ------------------------------------------------------------------

// frasesDe parte el texto en trozos que se dicen de una vez. Pausar es callar y seguir es
// repetir el trozo: la voz de un sistema no sabe pararse a medias.
func frasesDe(texto string) []string {
	var out []string
	var frase []rune
	for palabra := range strings.FieldsSeq(texto) {
		if len(frase) > 0 {
			frase = append(frase, ' ')
		}
		frase = append(frase, []rune(palabra)...)
		if len(frase) >= 240 || len(frase) >= 80 && strings.ContainsRune(".!?…:;", frase[len(frase)-1]) {
			out = append(out, string(frase))
			frase = nil
		}
	}
	if len(frase) > 0 {
		out = append(out, string(frase))
	}
	return out
}

var velocidadesDeVoz = []float64{0.75, 1, 1.25, 1.5, 2}

// --- Sellos -----------------------------------------------------------------------------

const (
	topeDeSellos      = 12
	largoDeSello      = 160
	renglonesPorSello = 5
	// Lo que ocupa como mucho la imagen de uno (`IMAGEN_DE_SELLO`).
	ladoDeSello       = 1200
	caracteresDeSello = 280 * 1024
)

// selloPropio es uno tal y como se guarda: con qué se pone y lo que se pregunta al ponerlo.
type selloPropio struct {
	Texto  string `json:"texto"` // lo que va entre corchetes se pregunta cada vez; en uno que es una imagen, su nombre
	Fecha  bool   `json:"fecha,omitzero"`
	Hora   bool   `json:"hora,omitzero"`
	Nombre bool   `json:"nombre,omitzero"`
	Imagen string `json:"imagen,omitzero"` // como `data:`, ya reducida
}

// mismo: uno con letras y otro que es una imagen pueden llamarse igual.
func (s selloPropio) mismo(otro selloPropio) bool {
	return s.Texto == otro.Texto && (s.Imagen == "") == (otro.Imagen == "")
}

var dataDeSello = regexp.MustCompile(`^data:image/(png|jpeg);base64,`)

// ficheroDe son los bytes de su imagen; nil, sin ella o si no se deja leer.
func (s selloPropio) ficheroDe() []byte {
	_, datos, _ := strings.Cut(s.Imagen, ",")
	b, _ := base64.StdEncoding.DecodeString(datos)
	return b
}

// sellosGuardados son los que se dejan leer; de antes eran solo su texto.
func sellosGuardados(guardado string) []selloPropio {
	var crudos []json.RawMessage
	_ = json.Unmarshal([]byte(guardado), &crudos)
	var lista []selloPropio
	for _, x := range crudos {
		var s selloPropio
		if json.Unmarshal(x, &s.Texto) != nil && json.Unmarshal(x, &s) != nil {
			continue
		}
		if s.Texto != "" && (s.Imagen == "" || dataDeSello.MatchString(s.Imagen)) {
			lista = append(lista, s)
		}
	}
	return lista
}

// renglonesDeSello es su texto sin renglones vacíos ni espacios de más.
func renglonesDeSello(texto string) string {
	var out []string
	for r := range strings.SplitSeq(texto, "\n") {
		if r = strings.Join(strings.Fields(r), " "); r != "" && len(out) < renglonesPorSello {
			out = append(out, r)
		}
	}
	letras := []rune(strings.Join(out, "\n"))
	return strings.TrimSpace(string(letras[:min(len(letras), largoDeSello)]))
}

// guardarSello pone el sello nuevo delante de los que ya había.
func guardarSello(lista []selloPropio, nuevo selloPropio) []selloPropio {
	nuevo.Texto = renglonesDeSello(nuevo.Texto)
	if nuevo.Texto == "" {
		return slices.Clone(lista)
	}
	resto := slices.DeleteFunc(slices.Clone(lista), nuevo.mismo)
	out := append([]selloPropio{nuevo}, resto...)
	return out[:min(len(out), topeDeSellos)]
}

var huecoDeSello = regexp.MustCompile(`\[([^\[\]\n]*[^\[\]\s][^\[\]\n]*)\]`)

// huecosDeSello es lo que pregunta un sello, una vez cada cosa: «N.º de entrada» en «Recibido
// [N.º de entrada]».
func huecosDeSello(texto string) []string {
	var out []string
	for _, m := range huecoDeSello.FindAllStringSubmatch(renglonesDeSello(texto), -1) {
		if h := strings.TrimSpace(m[1]); !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

// textoDeSello es lo que se escribe en el PDF: los huecos contestados y, debajo, el nombre y la
// fecha.
func textoDeSello(texto string, datos map[string]string, debajo ...string) string {
	texto = huecoDeSello.ReplaceAllStringFunc(renglonesDeSello(texto), func(hueco string) string {
		return cmp.Or(strings.Join(strings.Fields(datos[strings.TrimSpace(hueco[1:len(hueco)-1])]), " "), hueco)
	})
	vacio := func(s string) bool { return s == "" }
	debajo = slices.DeleteFunc(slices.Clone(debajo), vacio)
	return strings.Join(slices.DeleteFunc([]string{texto, strings.Join(debajo, " · ")}, vacio), "\n")
}

// --- Las imágenes de una página ---------------------------------------------------------------

// imagenDePagina es una foto de dentro del documento.
type imagenDePagina struct {
	tipo  string // png o jpeg
	datos string // en base64, como viene en el dibujo
}

var (
	etiquetaImagen = regexp.MustCompile(`<image\b[^>]*>`)
	datosDeImagen  = regexp.MustCompile(`href="data:image/(png|jpeg);base64,([A-Za-z0-9+/=]+)"`)
)

// imagenesDelSVG son las que lleva dentro el dibujo de una página, sin repetir. No cuenta la
// página que el motor manda pintada entera (data-mapa): eso no es una foto del documento.
func imagenesDelSVG(svg string) []imagenDePagina {
	var out []imagenDePagina
	for _, etiqueta := range etiquetaImagen.FindAllString(svg, -1) {
		if strings.Contains(etiqueta, "data-mapa=") {
			continue
		}
		m := datosDeImagen.FindStringSubmatch(etiqueta)
		if m == nil {
			continue
		}
		if i := (imagenDePagina{tipo: m[1], datos: m[2]}); !slices.Contains(out, i) {
			out = append(out, i)
		}
	}
	return out
}

// --- Recortar y buscar --------------------------------------------------------------------

// margenesDe es lo que hay que quitar por cada lado de la página, como se ve, para quedarse con
// `zona`: «izq,abajo,der,arriba».
func margenesDe(p Pagina, zona Rect) string {
	c := RectEnSVG(p, zona)
	lados := []float64{c.X, p.Alto - c.Y - c.Alto, p.Ancho - c.X - c.Ancho, c.Y}
	out := make([]string, len(lados))
	for i, x := range lados {
		out[i] = strconv.FormatFloat(math.Round(max(0, x)*10)/10, 'f', -1, 64)
	}
	return strings.Join(out, ",")
}

// primerHallazgo es el primero desde la página que se mira (la suya es desde 0), o el
// primero de todos.
func primerHallazgo(paginas []int, actual int) int {
	return max(0, slices.IndexFunc(paginas, func(p int) bool { return p+1 >= actual }))
}

// trozoDeVentana es un recuadro de ella, en sus píxeles.
type trozoDeVentana struct {
	en   fyne.Position
	mide fyne.Size
}

// recuadroEntre es el que hay entre dos puntos, sin salirse de la ventana.
func recuadroEntre(ventana fyne.Size, a, b fyne.Position) trozoDeVentana {
	dentro := func(q fyne.Position) (x, y float32) {
		return min(max(q.X, 0), ventana.Width), min(max(q.Y, 0), ventana.Height)
	}
	ax, ay := dentro(a)
	bx, by := dentro(b)
	return trozoDeVentana{fyne.NewPos(min(ax, bx), min(ay, by)), fyne.NewSize(max(ax, bx)-min(ax, bx), max(ay, by)-min(ay, by))}
}

// zoom es con el que llena la ventana, desde el que hay; si no se ha llegado a arrastrar, 0.
func (r trozoDeVentana) zoom(hay float64, ventana fyne.Size) float64 {
	if max(r.mide.Width, r.mide.Height) < 4 {
		return 0
	}
	cabe := min(float64(ventana.Width)/float64(r.mide.Width), float64(ventana.Height)/float64(r.mide.Height))
	return min(hay*cabe, zoomMaximo)
}
