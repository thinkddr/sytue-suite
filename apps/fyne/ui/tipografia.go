// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// Las dos cosas que `canvas.Text` no sabe hacer y que la web da por supuestas en toda
// lista y todo párrafo: recortar con puntos suspensivos y partir en líneas.
//
// El `letter-spacing` es la tercera y NO está aquí: lo resuelve `Versal`, de
// `piezas.go`, que llegó con el cromo de navegación. Se importa.

import (
	"math"
	"slices"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/go-text/typesetting/segmenter"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// Repartir parte un texto en las líneas que caben en `cabe`, como hace el navegador
// con un párrafo: se corta por espacios y una palabra que no cabe sola ocupa su línea
// y se sale (`overflow-wrap` no está puesto en los párrafos de la suite salvo en los
// cuatro escalones de titular grande).
//
// Es codicioso, que es exactamente lo que hace el algoritmo de línea de CSS: no
// reparte el sobrante como haría un compositor de tipos.
func Repartir(texto string, e tema.Escalon, p Peso, cabe float32) []string {
	k := claveReparto{texto, e, p, cabe}
	repartos.Lock()
	l, ya := repartos.ultimos[k]
	if !ya {
		l, ya = repartos.antes[k]
	}
	repartos.Unlock()
	if !ya {
		l = partirEnLineas(texto, e, p, cabe)
	}
	if len(texto) <= textoMaximoReparto {
		repartos.Lock()
		if len(repartos.ultimos) >= topeRepartos {
			repartos.antes, repartos.ultimos = repartos.ultimos, nil
		}
		if repartos.ultimos == nil {
			repartos.ultimos = map[claveReparto][]string{}
		}
		repartos.ultimos[k] = l
		repartos.Unlock()
	}
	return slices.Clone(l) // quien llama recorta la última, o la junta con otra
}

// repartos son los últimos que se han hecho. Fyne pide la medida de todo lo que se ve en cada fotograma
// que pinta, y la de un párrafo es repartirlo: al desplazar una lista se medían otra vez todas sus filas.
// Van en dos tandas: al llenarse la nueva se tira la vieja, y lo que se sigue usando pasa de una a otra.
var repartos struct {
	sync.Mutex
	ultimos, antes map[claveReparto][]string
}

type claveReparto struct {
	texto   string
	escalon tema.Escalon
	peso    Peso
	cabe    float32
}

const (
	topeRepartos       = 1024
	textoMaximoReparto = 2048 // un texto más largo no se guarda: es el documento de alguien
)

func init() {
	sistema.AlSoltarMemoria(func() {
		repartos.Lock()
		defer repartos.Unlock()
		repartos.ultimos, repartos.antes = nil, nil
	})
}

func partirEnLineas(texto string, e tema.Escalon, p Peso, cabe float32) []string {
	palabras := strings.Fields(texto)
	if len(palabras) == 0 {
		return nil
	}
	// Un ancho que todavía no se sabe NO es un ancho de cero. Con `cabe <= 0` cada
	// palabra se pasaba de largo y salía una por línea: un párrafo de veinte palabras
	// se comía veinte renglones de pantalla, sin error y sin aviso. Lo que hace el
	// navegador con una caja sin restringir es no partir, y eso es lo que se devuelve;
	// el llamante repartirá de verdad cuando sepa cuánto cabe.
	if cabe <= 0 {
		return []string{strings.Join(palabras, " ")}
	}
	lineas := []string{palabras[0]}
	for _, w := range palabras[1:] {
		i := len(lineas) - 1
		cand := lineas[i] + " " + w
		if Medir(cand, e, p).Width <= cabe {
			lineas[i] = cand
			continue
		}
		lineas = append(lineas, w)
	}
	return lineas
}

// RepartirBonito es Repartir con el `text-wrap: pretty` de la web (`text-pretty`): si la última
// línea se queda en una sola palabra, baja otra con ella.
//
// ponytail: MEDIDO en Chrome con 638 textos del catálogo de Mail en diez idiomas, coincide en el
// 97 % a los 384 px de un estado vacío (el reparto codicioso, en el 82 %). En los que no, Chrome recompone además las líneas de
// encima, y el número de líneas es el mismo.
func RepartirBonito(texto string, e tema.Escalon, p Peso, cabe float32) []string {
	l := Repartir(texto, e, p, cabe)
	n := len(l)
	if n < 2 || strings.Contains(l[n-1], " ") {
		return l
	}
	i := strings.LastIndex(l[n-2], " ")
	if i < 0 || Medir(l[n-2][i+1:]+" "+l[n-1], e, p).Width > cabe {
		return l
	}
	l[n-2], l[n-1] = l[n-2][:i], l[n-2][i+1:]+" "+l[n-1]
	return l
}

// cortesGrafemas devuelve los límites en runas, incluido el inicio del texto.
func cortesGrafemas(texto []rune) []int {
	var seg, local segmenter.Segmenter
	seg.Init(texto)
	cortes := make([]int, 0, len(texto)+1)
	cortes = append(cortes, 0)
	for it := seg.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		fin := g.Offset + len(g.Text)
		// Tras dos pictogramas consecutivos, go-text 0.3.5 pierde el inicio
		// del segundo y puede cortar justo después del ZWJ (regla GB11).
		// Revisa solo ese fragmento con la siguiente runa. Un ZWJ entre
		// letras sí admite un corte y debe seguir admitiéndolo.
		if fin < len(texto) && texto[fin-1] == '\u200d' {
			local.Init(texto[g.Offset : fin+1])
			parte := local.GraphemeIterator()
			if parte.Next() && len(parte.Grapheme().Text) > len(g.Text) {
				continue
			}
		}
		cortes = append(cortes, fin)
	}
	return cortes
}

// partirPalabra completa el reparto normal solo si una palabra no cabe ni sola.
// El segmentador ya usado por el motor de texto conserva acentos y secuencias emoji.
func partirPalabra(texto string, e tema.Escalon, p Peso, cabe float32) []string {
	if Medir(texto, e, p).Width <= cabe {
		return []string{texto}
	}
	runas := []rune(texto)
	cortes := cortesGrafemas(runas)
	var lineas []string
	linea := ""
	for i, fin := range cortes[1:] {
		grafema := string(runas[cortes[i]:fin])
		candidato := linea + grafema
		if linea != "" && Medir(candidato, e, p).Width > cabe {
			lineas = append(lineas, linea)
			linea = grafema
		} else {
			linea = candidato
		}
	}
	if linea != "" {
		lineas = append(lineas, linea)
	}
	return lineas
}

// Truncar es el `truncate` de la web (`text-overflow: ellipsis`): recorta el texto
// con puntos suspensivos hasta que quepa en `cabe`, y devuelve lo que ocupa.
//
// Hay que escribirlo porque `canvas.Text` no trunca: quien lo hace en Fyne es
// `widget.Label`, y los widgets de serie están fuera por la regla 1 del paquete. La
// búsqueda es BINARIA sobre grafemas y no lineal porque cada tanteo es una llamada al
// conformador: un asunto de correo largo son decenas de llamadas por fila, y las
// filas son cinco mil.
//
// `completo` es el texto sin recortar, y hay que pasarlo siempre: una fila de
// `widget.List` se recicla, y truncar sobre lo ya truncado va comiéndose el texto
// una letra por reciclaje.
func Truncar(t *canvas.Text, completo string, e tema.Escalon, p Peso, cabe float32) float32 {
	return TruncarCara(t, completo, e, p.cara(), cabe)
}

// TruncarCara es Truncar con una cara que no es un PESO: la cursiva de `italic`, que
// en la web es un estilo y aquí es otro fichero de Figtree. Se mide con la misma cara
// con la que se pinta, por lo mismo que Medir.
func TruncarCara(t *canvas.Text, completo string, e tema.Escalon, cara fyne.Resource, cabe float32) float32 {
	var ancho float32
	t.Text, ancho = truncado(completo, e, cara, cabe, "…")
	return ancho
}

// Cortar es `text-overflow: clip`: deja las letras que quepan en `cabe`, SIN puntos
// suspensivos. Es para cajas tan estrechas que el «…» se come la mitad de lo que se
// ve —una píldora del mes en el teléfono, donde caben seis u ocho letras—: ahí se lee
// mejor el arranque de la palabra que el aviso de que hay más. Como Truncar, se le
// pasa siempre el texto `completo`.
func Cortar(t *canvas.Text, completo string, e tema.Escalon, p Peso, cabe float32) float32 {
	var ancho float32
	t.Text, ancho = truncado(completo, e, p.cara(), cabe, "")
	return ancho
}

// recorta es Truncar sin el `canvas.Text`: lo que cabe de `s` en `ancho`, con puntos
// suspensivos si ha habido que cortar. Es para quien no tiene un texto a mano —una
// línea de un párrafo, el dato de un menú—.
//
// Hasta el 2026-09-23 era OTRA búsqueda, lineal y con un borde distinto: con ancho
// cero devolvía el texto ENTERO, que se salía de su caja porque Fyne no recorta, donde
// el navegador no enseña nada.
func recorta(s string, e tema.Escalon, p Peso, ancho float32) string {
	r, _ := truncado(s, e, p.cara(), ancho, "…")
	return r
}

// recortaEnMedio es recorta con los puntos suspensivos EN MEDIO: conserva entero el
// final desde la última «@» —el dominio de una dirección— y recorta lo de antes, así que
// «daniel.delgador@outlook.com» se queda en «daniel.del…@outlook.com» y no en
// «daniel.delgador@outlook.co…», que no dice de qué proveedor es. Sin «@», o si el
// dominio solo ya no cabe con una letra delante, recorta por el final como siempre. Es
// la pareja de `labelEnd` de `SidebarItem` en la web.
func recortaEnMedio(s string, e tema.Escalon, p Peso, ancho float32) string {
	r, _ := truncado(s, e, p.cara(), ancho, "…")
	i := strings.LastIndex(s, "@")
	if r == s || i <= 0 {
		return r
	}
	cola := s[i:]
	_, wCola := truncado(cola, e, p.cara(), math.MaxFloat32, "")
	cabeza, _ := truncado(s[:i], e, p.cara(), ancho-wCola, "…")
	// Un punto o un guion pegado a los puntos suspensivos se lee «daniel.…»: fuera.
	cabeza = strings.TrimRight(strings.TrimSuffix(cabeza, "…"), ".-_+")
	if cabeza == "" {
		return r
	}
	return cabeza + "…" + cola
}

// truncado es la búsqueda de todos: el texto que cabe, con `fin` detrás si ha habido
// que cortar, y lo que ocupa.
func truncado(completo string, e tema.Escalon, cara fyne.Resource, cabe float32, fin string) (string, float32) {
	medir := func(s string) float32 {
		tam, _ := fyne.CurrentApp().Driver().RenderedTextSize(s, e.Tam, fyne.TextStyle{}, cara)
		return tam.Width
	}
	entero := medir(completo)
	if entero <= cabe {
		return completo, entero
	}
	if cabe <= 0 {
		return "", 0
	}
	runas := []rune(completo)
	// La búsqueda binaria solo puede cortar entre grafemas. En ASCII
	// los índices ya coinciden y no hace falta segmentar.
	bajo, alto := 0, len(runas)
	var cortes []int
	if len(runas) != len(completo) {
		cortes = cortesGrafemas(runas)
		alto = len(cortes) - 1
	}
	prefijo := func(i int) string {
		if cortes != nil {
			i = cortes[i]
		}
		return string(runas[:i]) + fin
	}
	ancho := float32(0)
	for bajo < alto {
		medio := (bajo + alto + 1) / 2
		cand := prefijo(medio)
		if w := medir(cand); w <= cabe {
			bajo, ancho = medio, w
			continue
		}
		alto = medio - 1
	}
	r := prefijo(bajo)
	if bajo == 0 {
		ancho = medir(r)
		if ancho > cabe {
			return "", 0
		}
	}
	return r, ancho
}

// Rotulo es un texto suelto que ocupa su CAJA DE LÍNEA de CSS, no la de la fuente.
//
// Se movió aquí desde `apps/mail` el 2026-09-22: Sytue Rooms necesitaba el mismo
// texto suelto en seis sitios y una segunda copia es exactamente lo que
// `docs/CONVENTIONS.md` §13.2 cuenta que acaba divergiendo.
//
// Existe porque un `canvas.Text` a pelo declara 14,70 de alto donde `text-base` ocupa
// 19,25, y cuando va dentro de algo que CENTRA a sus hijos —las acciones de
// `ui.CabeceraApp`, por ejemplo— esos 4,55 de diferencia mueven el texto medio píxel
// arriba respecto a la web. Con el rótulo, «17 sin leer» cae en y = 69,5, que es lo
// medido en producción.
//
// Con `Truncar` es un renglón que se ADAPTA al ancho que le dan (`truncate` de la web):
// no pide ancho propio y recorta con «…» lo que no cabe. Es el título y el vacío de la
// lista del día en el mes del teléfono de Calendar, dentro de un `Margen`.
type Rotulo struct {
	widget.BaseWidget
	Texto   string
	Escalon tema.Escalon
	Peso    Peso
	Token   string
	Truncar bool
}

var _ fyne.Widget = (*Rotulo)(nil)

// NuevoRotulo crea el texto con su escalón, su peso y su token de color.
func NuevoRotulo(texto string, e tema.Escalon, p Peso, token string) *Rotulo {
	r := &Rotulo{Texto: texto, Escalon: e, Peso: p, Token: token}
	r.ExtendBaseWidget(r)
	return r
}

// MedidaRotulo es el ancho del texto por la caja de línea. Es la única cuenta.
func MedidaRotulo(r *Rotulo) fyne.Size {
	return fyne.NewSize(Medir(r.Texto, r.Escalon, r.Peso).Width, r.Escalon.Linea)
}

// AccessibilityLabel es el propio texto.
func (r *Rotulo) AccessibilityLabel() string { return r.Texto }

// AccessibilityRole implementa fyne.Accessible.
func (r *Rotulo) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// CreateRenderer compone el único texto.
func (r *Rotulo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	t := Texto(r.Texto, r.Escalon, r.Peso, tema.Color(r.Token, v))
	return &rotuloRenderer{r: r, t: t}
}

type rotuloRenderer struct {
	r *Rotulo
	t *canvas.Text
}

func (x *rotuloRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{x.t} }
func (x *rotuloRenderer) Destroy()                     {}

// MinSize es la caja de línea; truncado, sin ancho propio (lo pone quien lo coloca).
func (x *rotuloRenderer) MinSize() fyne.Size {
	if x.r.Truncar {
		return fyne.NewSize(0, x.r.Escalon.Linea)
	}
	return MedidaRotulo(x.r)
}

func (x *rotuloRenderer) Layout(s fyne.Size) {
	if x.r.Truncar {
		Truncar(x.t, x.r.Texto, x.r.Escalon, x.r.Peso, s.Width)
	}
	ColocarTexto(x.t, x.r.Escalon, 0, 0)
}

func (x *rotuloRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.t.Text = x.r.Texto
	x.t.Color = tema.Color(x.r.Token, v)
	x.t.FontSource = x.r.Peso.Cara()
	x.Layout(x.r.Size()) // antes de pintar: truncado, el Layout cambia el texto
	x.t.Refresh()
}

// Lineas reparte el texto del bloque en las líneas que caben en `cabe`, respetando los
// saltos de línea del propio texto (los `<br>`).
func Lineas(texto string, e tema.Escalon, peso Peso, cabe float32) []string {
	var fuera []string
	for trozo := range strings.SplitSeq(texto, "\n") {
		if partes := Repartir(trozo, e, peso, cabe); len(partes) > 0 {
			fuera = append(fuera, partes...)
		} else {
			fuera = append(fuera, "")
		}
	}
	return fuera
}

// ajustarPalabras mantiene el reparto previo y parte solo las palabras
// que desbordan una línea completa, sin separar grafemas.
func ajustarPalabras(lineas []string, e tema.Escalon, p Peso, ancho float32) []string {
	if ancho <= 0 {
		return lineas
	}
	partidas := make([]string, 0, len(lineas))
	for _, linea := range lineas {
		partidas = append(partidas, partirPalabra(linea, e, p, ancho)...)
	}
	return partidas
}
