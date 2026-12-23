// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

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
var nombresDeAjuste = []string{AjusteAncho: "ancho", AjustePagina: "pagina", AjusteLibre: "libre"}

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
	topeDeSellos = 12
	largoDeSello = 60
)

// guardarSello pone el sello nuevo delante de los que ya había.
func guardarSello(lista []string, nuevo string) []string {
	letras := []rune(strings.Join(strings.Fields(nuevo), " "))
	texto := string(letras[:min(len(letras), largoDeSello)])
	if texto == "" {
		return slices.Clone(lista)
	}
	resto := slices.DeleteFunc(slices.Clone(lista), func(s string) bool { return s == texto })
	out := append([]string{texto}, resto...)
	return out[:min(len(out), topeDeSellos)]
}

func textoDeSello(partes ...string) string {
	return strings.Join(slices.DeleteFunc(partes, func(s string) bool { return s == "" }), " · ")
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

// margenesDe es lo que hay que quitar por cada lado para quedarse con `zona`:
// «izq,abajo,der,arriba».
func margenesDe(caja, zona [4]float64) string {
	lados := []float64{zona[0] - caja[0], zona[1] - caja[1], caja[2] - zona[2], caja[3] - zona[3]}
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
