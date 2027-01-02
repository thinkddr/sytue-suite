// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// EL FORMATO NATIVO DE NOTEPADS ES HTML. Este fichero es quien lo lee, quien lo vuelve
// a escribir y quien decide si esta vista puede GUARDAR la nota o solo enseñarla.
//
// # Las dos preguntas, que no son la misma
//
// Es el contrato de Diapos, y aquí discrepan en los dos sentidos:
//
//   - `Fiel()`: ¿lo que volvería a escribirse es lo mismo que había?
//   - `NoPintado()`: ¿qué trae que esta vista no sabe dibujar?
//
// Un `<p class="nota">` se pinta perfectamente y NO es fiel, porque esa clase no está en
// el modelo y se caería al reescribir; esa nota se abre en solo lectura aunque a la
// vista no se le note nada. Y al revés: lo que se conserva y no se sabe dibujar va al
// cartel (hoy no queda nada así: la tabla, que lo fue, se pinta entera).
//
// Y de Calcus se toma la consecuencia: **lo que no sea fiel no se puede escribir**, ni
// tecleando. Lo mira `Nota.Editable`.
//
// # Por qué reescribir y comparar, y por qué DESDE EL MODELO
//
// Porque es lo único comprobable: un lector que «entiende» un documento siempre cree
// que lo entiende, y lo que lo demuestra es volver a escribirlo y que salga igual.
//
// Y tiene que salir del MODELO y no del árbol original. Reescribir el árbol devuelve
// por definición lo que entró, así que `Fiel` habría salido en verde sobre cualquier
// nota —incluida una que esta vista no entiende— y no habría guardado nada. Al emitir
// desde el modelo, lo que no está modelado no sale, y la comparación lo caza.
//
// # El vocabulario, que no me lo invento
//
// Es EXACTAMENTE la allowlist de `services/notes/internal/domain/html.go`, que es la
// que el servicio aplica al guardar: lo que llegue aquí ya pasó por ella. De ahí salen
// las tres cosas que no se adivinan leyendo el editor de la web:
//
//  1. Todo `<a href>` sale del servicio con `target="_blank" rel="noopener noreferrer"`
//     puestos por él. Sin reproducirlos, NINGUNA nota con un enlace sería fiel.
//  2. Una tarea no es un `<li>`: es
//     `<div class="task-row"><input type="checkbox" checked> <span>…</span></div>`.
//  3. `class` solo puede valer `task-row` o `task-checkbox`, y `style` solo puede traer
//     `color`, `background-color`, `text-align` y `cursor:pointer`.
//
// Por eso `NoPintado` no habla de `<script>`: no existe en una nota guardada.
//
// # Las tablas, aplanadas
//
// Una tabla NO es un bloque: cada celda son sus bloques de siempre —un párrafo, una
// lista, una tarea— y cada uno lleva en `Celda` de qué tabla, fila y columna es. Así el
// cursor, la selección, escribir, las marcas y el deshacer funcionan dentro de una celda
// sin una línea más, y el maquetador pinta cada celda con la misma prosa que la nota. Lo
// que no es texto —las secciones, las filas, qué celda es de cabecera y los atributos de
// cada elemento— va en `Tabla`, que se comparte entre los bloques de una misma tabla y
// NO se cambia nunca en su sitio: las fotos de deshacer la comparten, así que añadir una
// fila es hacer una `Tabla` nueva. Los bloques de una tabla van SEGUIDOS y por filas, que
// es el orden en que se escriben.

// TipoBloque es qué clase de bloque es, que es lo que decide cómo se pinta.
type TipoBloque uint8

// Los bloques que esta vista dibuja, más `BloqueOpaco` para lo que no.
const (
	Parrafo  TipoBloque = iota
	Titulo              // h1…h6, con Nivel
	Cita                // blockquote
	Codigo              // pre
	Vineta              // li de un ul
	Numerada            // li de un ol
	Tarea               // div.task-row con su casilla
	Regla               // hr
	// BloqueOpaco se CONSERVA VERBATIM al reescribir y no se edita: hoy, una tabla
	// DENTRO de una celda. Se pinta con la misma rejilla que las demás (tabla.go).
	BloqueOpaco
)

// Tramo es un trozo de texto con sus marcas, que es lo que `canvas.Text` puede pintar
// de una vez: Fyne no tiene texto enriquecido, así que una línea son varios tramos.
type Tramo struct {
	Texto string
	// Marcas son las etiquetas de formato que envuelven el texto, en el orden en que
	// se abren y CON EL NOMBRE QUE TENÍAN.
	//
	// Es una lista y no seis booleanos por una razón medida contra el saneador del
	// servicio: `<b>` y `<strong>` pintan igual y NO son el mismo documento, y con
	// booleanos los dos volvían como `<strong>`. El caso `<p><b>a</b> <i>b</i></p>` de
	// `html_test.go` dejaba de ser fiel, o sea que toda nota escrita con `<b>` se
	// habría abierto en solo lectura. El orden importa por lo mismo: `<b><i>` y
	// `<i><b>` tampoco son el mismo documento.
	Marcas []string
	// EnSpan dice que el tramo venía envuelto en un `<span>`. Un span sin atributos no
	// cambia nada de cómo se PINTA y sí de cómo se ESCRIBE: el saneador lo deja pasar
	// y lo pone él mismo alrededor del texto de una tarea.
	EnSpan bool
	// Color y Fondo son el `color` y el `background-color` que el saneador permite,
	// en el hexadecimal en que venían.
	Color string
	Fondo string
	// Fuente y Tamano son el `font-family` y el `font-size` del span, tal como venían. Los
	// pone la barra de Sytue Mail; el servicio de notas no los deja pasar, así que en una
	// nota no aparecen.
	Fuente string
	Tamano string
	// Imagen son los atributos de un `<img>` —`src` incluido— tal como venían: el tramo
	// ES la imagen, sin texto, y cuenta como una letra, igual que un salto. Nil: es texto.
	// Solo las escribe Sytue Mail (`cid:` de una parte del mensaje, o `https:`); el
	// servicio de notas tampoco las deja pasar.
	Imagen []html.Attribute
	// Enlace es el `href`, y Externo dice que traía el `target`/`rel` que el servicio
	// añade a todos los enlaces guardados.
	Enlace  string
	Externo bool
	// Estado es el color de una etiqueta de estado, `<span data-estado="azul">TEXTO</span>`
	// (bloques_ricos.go); Fecha, el `datetime` (AAAA-MM-DD) de una fecha,
	// `<time datetime="2026-11-24">24 nov 2026</time>`. Vacíos: texto corriente.
	Estado string
	Fecha  string
	// Salto es un `<br/>` DENTRO del bloque. Es un tramo y no un bloque nuevo porque
	// `<p>a<br/>b</p>` y `<p>a</p><p>b</p>` no son el mismo documento, y partirlo en
	// dos dejaba sin poder editar cualquier nota con un salto suelto —que es lo que
	// escribe Mayús+Intro en el editor de la web—.
	Salto bool
	// Estilos CSS de solo lectura (correos HTML): no cambian `Marcas` ni la vuelta en
	// `escribirTramo` para que la fidelidad de Notepads no se altere.
	NegritaCSS     bool
	CursivaCSS     bool
	SubrayadoCSS   bool
	TachadoCSS     bool
	SinSubrayarCSS bool
}

// Bloque es una línea del documento.
type Bloque struct {
	Tipo TipoBloque
	// Nivel es 1..6 en un título y la profundidad de anidamiento en una lista.
	Nivel int
	// Marcada y Bloqueada son el `checked` y el `disabled` de la casilla de una tarea.
	Marcada   bool
	Bloqueada bool
	Tramos    []Tramo
	// Etiqueta es el elemento tal como venía: `p` o `div` en un párrafo —el editor de
	// la web escribe los dos y no son intercambiables al reescribir—, y el nombre del
	// elemento opaco para el cartel.
	Etiqueta string
	// Alineacion es el `text-align` del bloque, vacío si no traía.
	Alineacion string
	// Crudo es el HTML original de un bloque opaco, tal cual, para devolverlo igual.
	Crudo string
	// Celda es la celda de tabla en la que está el bloque; sin tabla, fuera de ellas.
	Celda Celda
	// Plegada es el `class="plegada"` de un `<li>` (la lista plegada): al leer la
	// nota no se ve lo que cuelga de él (plegar.go).
	Plegada bool
	// Caja es el panel o el desplegable en el que va el bloque (bloques_ricos.go): como
	// `Celda`, la comparten los bloques de una misma caja y no se cambia en su sitio.
	Caja *Caja
	// Lista es el `data-tipo` de la lista de un `<li>`: «decisiones» (`<ul
	// data-tipo="decisiones">`). Vacía: una lista corriente.
	Lista string
	// Lenguaje es el `data-lenguaje` de un bloque de código, `<pre><code
	// data-lenguaje="go">…</code></pre>`. Vacío: un `<pre>` sin más.
	Lenguaje string
	// Lineas y Ajuste son el `data-lineas` (números de línea) y el `data-ajuste`
	// (partir las líneas largas) de un bloque de código: `<pre data-lineas=""
	// data-ajuste="">`, en ese orden, que es el de la web (bloques_ricos.go).
	Lineas, Ajuste bool
}

// Celda dice en qué celda de qué tabla está un bloque. Con `Tabla` nil, en ninguna. Es
// un valor comparable: dos bloques están en la misma celda si sus `Celda` son iguales.
type Celda struct {
	Tabla     *Tabla
	Fila, Col int
}

// EnTabla dice si el bloque está dentro de una tabla.
func (c Celda) EnTabla() bool { return c.Tabla != nil }

// Tabla es lo que una tabla tiene además del texto de sus celdas. No se cambia en su
// sitio (ver la cabecera).
type Tabla struct {
	Atributos []html.Attribute
	Filas     []FilaTabla
	// Columnas es el `data-columnas` («2» o «3») cuando lo que se aplana no es una tabla
	// sino unas COLUMNAS, `<div data-columnas="2"><div data-columna="">…</div>…</div>`:
	// una sola fila sin rejilla, cada columna una celda (columnas.go). Vacío: una tabla.
	Columnas string
}

// EsColumnas dice si la «tabla» son unas columnas.
func (t *Tabla) EsColumnas() bool { return t != nil && t.Columnas != "" }

// FilaTabla es un `<tr>` con la sección en la que va.
type FilaTabla struct {
	// Seccion es `thead`, `tbody` o `tfoot`, y Nueva dice que esta fila ABRE su
	// elemento de sección: dos `<tbody>` seguidos no son uno.
	Seccion          string
	Nueva            bool
	AtributosSeccion []html.Attribute
	Atributos        []html.Attribute
	Celdas           []CeldaTabla
}

// CeldaTabla es un `<td>` o, con Cabecera, un `<th>`.
type CeldaTabla struct {
	Cabecera  bool
	Atributos []html.Attribute
}

// Texto es el bloque entero en plano, con los saltos donde estaban.
func (b Bloque) Texto() string {
	var s strings.Builder
	for _, t := range b.Tramos {
		if t.Salto {
			s.WriteByte('\n')
			continue
		}
		if t.Imagen != nil {
			s.WriteRune(Objeto) // una letra, para que las posiciones cuadren
			continue
		}
		s.WriteString(t.Texto)
	}
	return s.String()
}

// Objeto es la letra que ocupa una imagen en `Bloque.Texto()`: U+FFFC, el carácter de
// objeto incrustado. `TextoEntre` la quita, así que no llega al portapapeles.
const Objeto = '\ufffc'

// Documento es una nota ya interpretada.
type Documento struct {
	Bloques []Bloque
	// Imagenes da la imagen de un `src` para pintarla, o nil si no la hay (todavía). Es de
	// quien aloja el editor: Sytue Mail la saca de las partes `cid:` del mensaje. Sin él,
	// las imágenes se pintan como un hueco.
	Imagenes func(src string) image.Image
	// Pie es el pie que se lee debajo de una imagen con ese `alt`, o vacío; sin él no se
	// pinta ninguno. franjaCodigo deja en cada bloque de código sitio para su botón de copiar.
	// Los dos son de LEER la nota (lectura.go): la copia que se edita no los lleva.
	Pie          func(alt string) string
	franjaCodigo bool

	original  string
	fiel      bool
	noPintado []string
	// celda es la celda que se está leyendo, mientras se lee; caja, el panel o el
	// desplegable.
	celda Celda
	caja  *Caja
	// cerrado dice que el último bloque ya no admite más texto —su elemento se ha cerrado—, y
	// contexto, cómo es el que se abre entonces para el texto suelto: el de dentro de una cita
	// es de la cita. tolerante guarda entero lo que no se entiende (LeerNota).
	cerrado, tolerante bool
	contexto           Bloque
	// alinear es el `text-align` de los envoltorios que se están leyendo, que heredan los
	// bloques de dentro: centrar una lista en el navegador centra el `<div>` que la lleva.
	alinear string
	// desplegado enseña también lo plegado: es la copia que se edita (`ParaEditar`),
	// como en la web, donde el editor ve la lista entera.
	desplegado bool
	// rotuloExpandir es lo que se lee en un desplegable sin título mientras se escribe
	// («Desplegable»): lo pone el editor, que es quien tiene el idioma.
	rotuloExpandir string
	// alternadas son los desplegables que se han abierto o cerrado al LEER, pulsando su
	// título: cambia lo que se ve, no la nota (bloques_ricos.go).
	alternadas map[*Caja]bool
	// opacos guarda los documentos ya leídos de columnas anidadas (BloqueOpaco) para que
	// sus `*Caja` conserven la misma identidad en `alternadas` al remaquetar.
	opacos map[string]*Documento
	// correo es el árbol de cajas de un correo (LeerCorreo, correo.go); nil en una nota.
	correo *correoLeido
}

// Leer interpreta el HTML de una nota.
//
// Nunca devuelve nil ni error: una nota que no se entiende se abre en solo lectura, no
// tira la pantalla. Un documento vacío es fiel —no hay nada que perder—, y así una nota
// recién creada se puede escribir desde el primer momento.
func Leer(fuente string) *Documento {
	d := &Documento{original: fuente}
	if strings.TrimSpace(fuente) == "" {
		d.fiel = true
		return d
	}
	nodos, err := fragmento(fuente)
	if err != nil {
		return d // no fiel: no se ha podido leer entero
	}
	for _, n := range nodos {
		d.recorrer(n, Tramo{}, 0)
	}
	d.cerrarSuelto(Celda{}, nil)
	d.fiel = diceLoMismoHTML(fuente, d.HTML())
	return d
}

// fragmento analiza el HTML como INTERIOR de un `<div>`, que es lo que es el cuerpo de
// una nota. Con `html.Parse` la vuelta traería `<html>` y `<body>` y ninguna nota sería
// fiel.
func fragmento(s string) ([]*html.Node, error) {
	return html.ParseFragment(strings.NewReader(s), &html.Node{
		Type: html.ElementNode, Data: "div", DataAtom: atom.Div,
	})
}

// recorrer baja por el árbol acumulando bloques. `e` son las marcas heredadas.
//
//nolint:gocyclo,cyclop // es un despacho por etiqueta y partirlo esconde el vocabulario.
func (d *Documento) recorrer(n *html.Node, e Tramo, nivel int) {
	switch n.Type {
	case html.TextNode:
		// El blanco ENTRE elementos (`<ul>\n  <li>`) no es texto de la nota: meterlo en
		// el bloque anterior lo devolvería en otro sitio, y ninguna nota con el HTML
		// sangrado sería fiel.
		if blancoHTML(n.Data) && !d.blancoEsTexto(n.Parent) {
			return
		}
		d.añadirTexto(n.Data, e)
		return
	case html.ElementNode:
	case html.ErrorNode, html.DocumentNode, html.CommentNode, html.DoctypeNode, html.RawNode:
		// Un comentario ni se pinta ni se reescribe, así que su nota deja de ser fiel y
		// se abre en solo lectura. Es lo correcto: guardar encima lo borraría.
		return
	}
	if d.guardaEntero(n) {
		return
	}
	if !esDeLinea(n) {
		// Al salir de un bloque, el texto que siga es de otra línea.
		antes, alinear := d.contexto, d.alinear
		d.alinear = cmp.Or(alineacion(n), alinear)
		defer func() { d.contexto, d.alinear, d.cerrado = antes, alinear, true }()
	}
	switch n.Data {
	case "p", "div":
		if casillaDe(n) != nil {
			d.abrirTarea(n)
			break
		}
		if d.abrirColumnas(n) || d.abrirCaja(n) {
			return
		}
		d.abrir(Bloque{Tipo: Parrafo, Etiqueta: n.Data, Alineacion: alineacion(n)})
		e = aplicarEstiloCSS(atributo(n, "style"), e)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		d.abrir(Bloque{
			Tipo: Titulo, Nivel: int(n.Data[1] - '0'),
			Etiqueta: n.Data, Alineacion: alineacion(n),
		})
		e = aplicarEstiloCSS(atributo(n, "style"), e)
	case "blockquote":
		d.abrir(Bloque{Tipo: Cita, Etiqueta: n.Data, Alineacion: alineacion(n)})
		e = aplicarEstiloCSS(atributo(n, "style"), e)
		if enLineas(n) {
			d.recorrerLineas(n, e, nivel)
			return
		}
	case "pre":
		d.abrir(Bloque{
			Tipo: Codigo, Etiqueta: n.Data, Alineacion: alineacion(n), Lenguaje: lenguajeDe(n),
			Lineas: tiene(n, "data-lineas"), Ajuste: tiene(n, "data-ajuste"),
		})
	case "details":
		if d.abrirCaja(n) {
			return
		}
	case "hr":
		d.abrir(Bloque{Tipo: Regla})
		return
	case "br":
		d.añadirSalto(e)
		return
	case "li":
		d.abrir(elementoDeLista(n, nivel))
		d.contexto = Bloque{Tipo: Parrafo, Etiqueta: "div"} // lo de detrás de una sublista
		e = aplicarEstiloCSS(atributo(n, "style"), e)
		if enLineas(n) {
			d.recorrerLineas(n, e, nivel)
			return
		}
	case "ul", "ol":
		nivel++
	case "table":
		if d.celda.EnTabla() {
			// Una tabla DENTRO de una celda (la barra de la web la mete si se pulsa
			// «Tabla» con el cursor en una) no se aplana: va opaca y verbatim, con su
			// texto para buscar y copiar, y tabla.go la pinta con la misma rejilla.
			d.abrirOpaco(n, "table")
			return
		}
		d.leerTabla(n)
		return
	case "input":
		// Solo la casilla de una tarea, que se lee al abrir su `div.task-row`. Una
		// suelta no está modelada, y por eso su nota deja de ser fiel.
		return
	case "b", "strong", "i", "em", "u", "s", "strike", "del", "mark", "code", "sub", "sup":
		e = conMarcaLeida(n, e)
	case "time", "span":
		e = tramoDeLinea(n, e)
	case "img":
		d.asegurarBloque()
		e.Texto, e.Imagen = "", slices.Clone(n.Attr)
		b := &d.Bloques[len(d.Bloques)-1]
		b.Tramos = append(b.Tramos, e)
		return
	case "a":
		e.Enlace = atributo(n, "href")
		e.Externo = atributo(n, "target") == "_blank" &&
			atributo(n, "rel") == "noopener noreferrer"
		e = aplicarEstiloCSS(atributo(n, "style"), e)
	default:
		// Una etiqueta que el saneador del servicio permite y este lector no modela.
		//
		// NO se añade al cartel de «esto no se dibuja», y es a propósito: no hay clave
		// de catálogo con la que nombrarla —la web no tiene ninguna, porque allí se
		// pinta todo— e inventarla aquí sacaría el literal `note.block.unknown` en
		// pantalla. Lo que sí pasa, y es lo accionable, es que la vuelta no la lleva:
		// `Fiel` sale en falso solo y la nota se abre en SOLO LECTURA con su aviso.
		// Anotado en el informe: la clave hay que escribirla en la web.
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		d.recorrer(h, e, nivel)
	}
}

// abrirColumnas lee `n` si son unas columnas, y dice si lo eran.
//
// Dentro de una celda, de otra columna o de un panel la web las mete igual (inserta su
// plantilla con `insertHTML` donde esté el cursor), y el modelo no anida tablas. Ahí van opacas
// y verbatim, como la tabla de dentro de una celda, y columnas.go las pinta con su rejilla: la
// nota sigue siendo fiel y se edita todo lo demás.
func (d *Documento) abrirColumnas(n *html.Node) bool {
	switch {
	case !esColumnas(n):
		return false
	case d.celda.EnTabla() || d.caja != nil:
		d.abrirOpaco(n, opacoColumnas)
	default:
		d.leerColumnas(n)
	}
	return true
}

// elementoDeLista es el bloque de un `<li>`, sin su texto.
func elementoDeLista(n *html.Node, nivel int) Bloque {
	b := Bloque{Tipo: Vineta, Nivel: max(nivel, 1), Etiqueta: n.Data, Alineacion: alineacion(n), Plegada: atributo(n, "class") == claseplegada}
	if enOrdenada(n) {
		b.Tipo = Numerada
	}
	if p := n.Parent; p != nil && p.Data == "ul" && atributo(p, "data-tipo") == ListaDecisiones {
		b.Lista = ListaDecisiones
	}
	return b
}

// abrirOpaco guarda el elemento `n` entero en un bloque opaco, con su texto para buscar
// y copiar. `etiqueta` dice cómo se pinta: "table" o opacoColumnas.
func (d *Documento) abrirOpaco(n *html.Node, etiqueta string) {
	contexto := d.contexto
	crudo := serializar(n)
	if a := d.alinear; a != "" && a != alineacion(n) { // la que hereda va con él
		crudo = `<div style="text-align:` + html.EscapeString(a) + `">` + crudo + "</div>"
	}
	d.abrir(Bloque{Tipo: BloqueOpaco, Etiqueta: etiqueta, Crudo: crudo})
	d.añadirTexto(htmltext.Text(interior(n)), Tramo{})
	d.contexto, d.cerrado = contexto, true
}

// abrirTarea lee un `div.task-row` con su casilla y deja el bloque abierto para el
// texto que venga detrás.
func (d *Documento) abrirTarea(n *html.Node) {
	casilla := casillaDe(n)
	d.abrir(Bloque{
		Tipo: Tarea, Etiqueta: n.Data, Alineacion: alineacion(n),
		Marcada: tiene(casilla, "checked"), Bloqueada: tiene(casilla, "disabled"),
	})
}

// leerTabla aplana una tabla: su forma a `Tabla` y el contenido de cada celda a bloques
// con su `Celda`. Cada celda empieza con un párrafo suelto, que es donde va el texto que
// no viene envuelto en nada (`<td>12</td>`) y lo que queda de una celda vacía.
func (d *Documento) leerTabla(n *html.Node) {
	t := &Tabla{Atributos: n.Attr}
	for sec := n.FirstChild; sec != nil; sec = sec.NextSibling {
		switch sec.DataAtom {
		case atom.Thead, atom.Tbody, atom.Tfoot:
		default:
			// Blanco entre secciones, un `<caption>`… no está modelado, así que no
			// vuelve y la nota se abre en solo lectura.
			continue
		}
		nueva := true
		for tr := sec.FirstChild; tr != nil; tr = tr.NextSibling {
			if tr.DataAtom != atom.Tr {
				continue
			}
			fila := FilaTabla{Seccion: sec.Data, Nueva: nueva, AtributosSeccion: sec.Attr, Atributos: tr.Attr}
			nueva = false
			f := len(t.Filas)
			for c := tr.FirstChild; c != nil; c = c.NextSibling {
				if c.DataAtom != atom.Td && c.DataAtom != atom.Th {
					continue
				}
				d.celda = Celda{Tabla: t, Fila: f, Col: len(fila.Celdas)}
				fila.Celdas = append(fila.Celdas, CeldaTabla{Cabecera: c.DataAtom == atom.Th, Atributos: atributosCelda(c.Attr)})
				d.abrir(Bloque{Tipo: Parrafo})
				d.contexto = Bloque{}
				for h := c.FirstChild; h != nil; h = h.NextSibling {
					d.recorrer(h, Tramo{}, 0)
				}
			}
			t.Filas = append(t.Filas, fila)
		}
	}
	d.celda = Celda{}
}

// abrir empieza un bloque nuevo en la celda que se está leyendo, cerrando el anterior
// si nació vacío.
func (d *Documento) abrir(b Bloque) {
	b.Celda, b.Caja = d.celda, d.caja
	if b.Tipo != Regla && b.Tipo != BloqueOpaco {
		b.Alineacion = cmp.Or(b.Alineacion, d.alinear)
	}
	d.cerrarSuelto(b.Celda, b.Caja)
	d.Bloques = append(d.Bloques, b)
	d.cerrado, d.contexto = false, b
}

// cerrarSuelto tira el último bloque si no llegó a tener contenido: un `<div>`
// contenedor abre bloque y no aporta línea. La regla y la tarea nunca son vacías —la
// una es la línea y la otra es su casilla—, y un opaco tampoco. Tampoco el único
// bloque de una celda o de una caja vacías, si lo que viene ya es de otra: sin él no habría
// dónde poner el cursor. `sig` y `caja` son las de lo que viene. Un elemento de lista vacío
// tampoco: su viñeta se ve.
func (d *Documento) cerrarSuelto(sig Celda, caja *Caja) {
	n := len(d.Bloques)
	if n == 0 {
		return
	}
	u := d.Bloques[n-1]
	if u.Celda.EnTabla() && u.Celda != sig && (n == 1 || d.Bloques[n-2].Celda != u.Celda) {
		return
	}
	if u.Caja != nil && u.Caja != caja && (n == 1 || d.Bloques[n-2].Caja != u.Caja) {
		return
	}
	switch u.Tipo {
	case Regla, Tarea, BloqueOpaco, Vineta, Numerada:
	case Parrafo, Titulo, Cita, Codigo:
		if len(u.Tramos) == 0 {
			d.Bloques = d.Bloques[:n-1]
		}
	}
}

// añadirTexto mete un tramo en el bloque abierto, creando un párrafo si no hay ninguno
// (texto suelto en la raíz, que el editor de la web produce con la primera línea).
func (d *Documento) añadirTexto(s string, e Tramo) {
	if s == "" {
		return
	}
	d.asegurarBloque()
	e.Texto = s
	b := &d.Bloques[len(d.Bloques)-1]
	b.Tramos = append(b.Tramos, e)
}

// añadirSalto mete un `<br/>` conservando las marcas de donde aparece: un salto dentro
// de una negrita sigue estando dentro de la negrita.
func (d *Documento) añadirSalto(e Tramo) {
	d.asegurarBloque()
	e.Salto = true
	b := &d.Bloques[len(d.Bloques)-1]
	b.Tramos = append(b.Tramos, e)
}

// asegurarBloque abre un párrafo SIN ENVOLTORIO para el texto suelto de la raíz, o
// para el que sigue a una tabla (el último bloque es de una celda, y no es su sitio).
//
// `Etiqueta` vacía es «esto no venía dentro de nada», y al reescribir no se le pone
// nada: la nota `a<br>b` del saneador no tiene `<p>`, y envolverla la cambiaba. Se
// pinta igual que un párrafo, que es lo que hace el navegador con el texto anónimo.
func (d *Documento) asegurarBloque() {
	if d.sigueLinea() {
		return
	}
	b := d.contexto
	b.Celda, b.Caja, b.Tramos = d.celda, d.caja, nil
	d.Bloques = append(d.Bloques, b)
	d.cerrado = false
}

// sigueLinea dice si el texto que venga sigue en el último bloque.
func (d *Documento) sigueLinea() bool {
	n := len(d.Bloques)
	return n > 0 && !d.cerrado && d.Bloques[n-1].Celda == d.celda && d.Bloques[n-1].Caja == d.caja
}

// blancoEsTexto dice si un blanco entre etiquetas, dentro de `padre`, es texto de la nota: sí
// en medio de una línea, no entre dos bloques.
func (d *Documento) blancoEsTexto(padre *html.Node) bool {
	if !d.sigueLinea() {
		return llevaTexto(padre) && !d.cerrado
	}
	return llevaTexto(padre) || padre == nil && len(d.Bloques[len(d.Bloques)-1].Tramos) > 0
}

// Fiel dice si el documento se puede volver a escribir sin perder nada, y por lo tanto
// si se puede GUARDAR. Un `false` no es un error de la nota: es esta vista reconociendo
// que no la entiende entera.
func (d *Documento) Fiel() bool { return d != nil && d.fiel }

// NoPintado son las claves de catálogo de lo que la nota trae y esta vista no dibuja con
// su forma, sin repetir y en orden estable. Vacío: lo que se ve es lo que hay.
func (d *Documento) NoPintado() []string {
	if d == nil {
		return nil
	}
	return slices.Clone(d.noPintado)
}

// Vacio dice si no hay nada que pintar.
func (d *Documento) Vacio() bool { return d == nil || len(d.Bloques) == 0 }

// Original es el HTML tal como llegó. Es lo que se manda al servicio cuando la nota no
// se ha tocado: ni siquiera el paso por el serializador, que normaliza comillas.
func (d *Documento) Original() string {
	if d == nil {
		return ""
	}
	return d.original
}

// HTML vuelve a escribir el documento DESDE LOS BLOQUES. Es la vuelta del viaje, y es
// lo que se manda al servicio cuando la nota se ha editado.
func (d *Documento) HTML() string {
	if d == nil || len(d.Bloques) == 0 {
		return ""
	}
	var b strings.Builder
	escribirBloques(&b, d.Bloques)
	return b.String()
}

// listasAbiertas son las listas ANIDADAS que se están escribiendo: la abierta de cada nivel y
// si su último `<li>` sigue abierto, porque una lista más honda va DENTRO de ese `<li>`
// (`<ul><li>a<ul><li>b</li></ul></li></ul>`). Sangrar en el editor es subir el nivel, y sin
// esto la nota dejaba de ser fiel.
type listasAbiertas struct {
	b    *strings.Builder
	pila []listaAbierta
}

type listaAbierta struct {
	etiqueta string
	li       bool
	// alinear es el `text-align` de su último `<li>`, que heredan las listas de dentro.
	alinear string
	// lista es el `data-tipo` del `<ul>`: una lista de decisiones no sigue a una
	// corriente en el mismo `<ul>`.
	lista string
}

// cerrarHasta cierra las listas más hondas que `nivel`.
func (l *listasAbiertas) cerrarHasta(nivel int) {
	for len(l.pila) > nivel {
		a := l.pila[len(l.pila)-1]
		if a.li {
			l.b.WriteString("</li>")
		}
		l.b.WriteString("</" + a.etiqueta + ">")
		l.pila = l.pila[:len(l.pila)-1]
	}
}

// elemento escribe un punto de una lista `quiere` (`ul` u `ol`), abriéndola si hace falta.
func (l *listasAbiertas) elemento(bl Bloque, quiere string) {
	nivel := max(bl.Nivel, 1)
	l.cerrarHasta(nivel)
	if len(l.pila) == nivel {
		if u := &l.pila[nivel-1]; u.etiqueta != quiere || u.lista != bl.Lista {
			l.cerrarHasta(nivel - 1)
		} else if u.li {
			l.b.WriteString("</li>")
			u.li = false
		}
	}
	for len(l.pila) < nivel {
		if bl.Lista != "" && quiere == "ul" {
			l.b.WriteString(`<ul data-tipo="` + html.EscapeString(bl.Lista) + `">`)
		} else {
			l.b.WriteString("<" + quiere + ">")
		}
		l.pila = append(l.pila, listaAbierta{etiqueta: quiere, lista: bl.Lista})
	}
	if bl.Alineacion == "" && nivel > 1 && l.pila[nivel-2].alinear != "" {
		bl.Alineacion = "left" // la suya: sin decirla tomaría la del de fuera
	}
	escribirElemento(l.b, bl)
	l.pila[nivel-1].li, l.pila[nivel-1].alinear = true, bl.Alineacion
}

// escribirBloques escribe una lista de bloques: la del documento o la de una celda.
func escribirBloques(b *strings.Builder, bloques []Bloque) {
	listas := listasAbiertas{b: b}
	for i := 0; i < len(bloques); i++ {
		bl := bloques[i]
		if j, escribir := corrida(bloques, i); escribir != nil {
			// Una caja o una tabla: sus bloques van juntos dentro de su elemento.
			listas.cerrarHasta(0)
			escribir(b, bloques[i:j])
			i = j - 1
			continue
		}
		if quiere := etiquetaLista(bl.Tipo); quiere != "" {
			listas.elemento(bl, quiere)
			continue
		}
		listas.cerrarHasta(0)
		if bl.Tipo == Parrafo && bl.Etiqueta == "" && (bl.Alineacion != "" || i > 0 && suelta(bloques[i-1])) {
			bl.Etiqueta = "div" // dos líneas sueltas seguidas serían una
		}
		escribirBloque(b, bl)
	}
	listas.cerrarHasta(0)
}

// suelta dice si un bloque se escribe como texto suelto, sin envoltorio.
func suelta(b Bloque) bool {
	return b.Tipo == Parrafo && b.Etiqueta == "" && !b.Celda.EnTabla() && b.Caja == nil
}

func etiquetaLista(tipo TipoBloque) string {
	switch tipo {
	case Vineta:
		return "ul"
	case Numerada:
		return "ol"
	case Parrafo, Titulo, Cita, Codigo, Tarea, Regla, BloqueOpaco:
	}
	return ""
}

// escribirTabla escribe los bloques de UNA tabla con su forma. Una celda que se hubiera
// quedado sin bloques sale vacía, que es lo que era.
func escribirTabla(b *strings.Builder, run []Bloque) {
	t := run[0].Celda.Tabla
	porCelda := map[[2]int][]Bloque{}
	for _, bl := range run {
		k := [2]int{bl.Celda.Fila, bl.Celda.Col}
		bl.Celda = Celda{}
		porCelda[k] = append(porCelda[k], bl)
	}
	if t.EsColumnas() {
		escribirColumnas(b, t, porCelda)
		return
	}
	b.WriteString("<table" + atributos(t.Atributos) + ">")
	seccion := ""
	for f, fila := range t.Filas {
		if fila.Nueva || seccion == "" {
			if seccion != "" {
				b.WriteString("</" + seccion + ">")
			}
			seccion = cmp.Or(fila.Seccion, "tbody")
			b.WriteString("<" + seccion + atributos(fila.AtributosSeccion) + ">")
		}
		b.WriteString("<tr" + atributos(fila.Atributos) + ">")
		for c, celda := range fila.Celdas {
			etiqueta := "td"
			if celda.Cabecera {
				etiqueta = "th"
			}
			b.WriteString("<" + etiqueta + atributos(celda.Atributos) + ">")
			escribirBloques(b, porCelda[[2]int{f, c}])
			b.WriteString("</" + etiqueta + ">")
		}
		b.WriteString("</tr>")
	}
	if seccion != "" {
		b.WriteString("</" + seccion + ">")
	}
	b.WriteString("</table>")
}

// atributos escribe los atributos de un elemento tal como venían.
func atributos(as []html.Attribute) string {
	var b strings.Builder
	for _, a := range as {
		b.WriteString(" " + a.Key + `="` + html.EscapeString(a.Val) + `"`)
	}
	return b.String()
}

// escribirElemento abre un `<li>` con su texto y lo deja ABIERTO: lo cierra quien sabe si
// detrás viene una lista más honda que va dentro.
func escribirElemento(b *strings.Builder, bl Bloque) {
	b.WriteString("<" + bl.Etiqueta)
	if bl.Alineacion != "" {
		b.WriteString(` style="text-align:` + html.EscapeString(bl.Alineacion) + `"`)
	}
	if bl.Plegada {
		b.WriteString(` class="` + claseplegada + `"`)
	}
	b.WriteString(">")
	escribirTramos(b, bl.Tramos, false)
}

// escribirBloque escribe UN bloque con la etiqueta y los atributos que tenía.
func escribirBloque(b *strings.Builder, bl Bloque) {
	switch bl.Tipo {
	case BloqueOpaco:
		b.WriteString(bl.Crudo)
		return
	case Regla:
		b.WriteString("<hr/>")
		return
	case Tarea:
		b.WriteString(`<div class="task-row"`)
		if bl.Alineacion != "" {
			b.WriteString(` style="text-align:` + html.EscapeString(bl.Alineacion) + `"`)
		}
		b.WriteString(`><input type="checkbox"`)
		if bl.Marcada {
			b.WriteString(" checked")
		}
		if bl.Bloqueada {
			b.WriteString(" disabled")
		}
		b.WriteString("/>")
		escribirTramos(b, bl.Tramos, true)
		b.WriteString("</div>")
		return
	case Parrafo, Titulo, Cita, Codigo, Vineta, Numerada:
	}
	if bl.Etiqueta == "" { // texto suelto de la raíz: sin envoltorio
		escribirTramos(b, bl.Tramos, false)
		return
	}
	b.WriteString("<" + bl.Etiqueta)
	if bl.Tipo == Codigo {
		// El orden de la web (`BLOQUES_DE_NOTAS.sinValor.pre`): así la vuelta sale igual
		// byte a byte.
		if bl.Lineas {
			b.WriteString(` data-lineas=""`)
		}
		if bl.Ajuste {
			b.WriteString(` data-ajuste=""`)
		}
	}
	if bl.Alineacion != "" {
		b.WriteString(` style="text-align:` + html.EscapeString(bl.Alineacion) + `"`)
	}
	b.WriteString(">")
	if bl.Tipo == Codigo && bl.Lenguaje != "" {
		b.WriteString(`<code data-lenguaje="` + html.EscapeString(bl.Lenguaje) + `">`)
	} else if bl.Tipo == Codigo && strings.HasPrefix(bl.Texto(), "\n") {
		b.WriteString("\n") // el primer salto detrás de `<pre>` no cuenta para el navegador
	}
	escribirTramos(b, bl.Tramos, false)
	if bl.Tipo == Codigo && bl.Lenguaje != "" {
		b.WriteString("</code>")
	}
	b.WriteString("</" + bl.Etiqueta + ">")
}

// escribirTramos escribe el texto de un bloque. Lo que dos tramos seguidos comparten se abre
// una vez: `<b>uno <i>dos</i></b>`, y no `<b>uno </b><b><i>dos</i></b>`, que en un `<code>` o
// en un resaltado se ve partido.
//
// En una tarea, además, todo va en UN `<span>`: la fila es un `flex` en la web, y cada trozo
// suelto sería una columna.
func escribirTramos(b *strings.Builder, ts []Tramo, tarea bool) {
	var abiertas []envoltura
	cerrarHasta := func(n int) {
		for _, x := range slices.Backward(abiertas[n:]) {
			b.WriteString(x.cierra)
		}
		abiertas = abiertas[:n]
	}
	for _, t := range ts {
		quiere := envolturas(t, tarea)
		n := 0
		for n < len(abiertas) && n < len(quiere) && abiertas[n] == quiere[n] {
			n++
		}
		cerrarHasta(n)
		if t.Salto {
			b.WriteString("<br/>")
			continue
		}
		for _, x := range quiere[n:] {
			b.WriteString(x.abre)
		}
		abiertas = quiere
		escribirPieza(b, t)
	}
	cerrarHasta(0)
}

// envoltura es una etiqueta alrededor del texto.
type envoltura struct{ abre, cierra string }

// envolturas son las de un tramo, de fuera a dentro: el enlace, las marcas y el `span`, que es
// el orden en que salen del saneador.
func envolturas(t Tramo, tarea bool) []envoltura {
	var out []envoltura
	if tarea && t.EnSpan {
		out = append(out, envoltura{"<span>", "</span>"})
	}
	if t.Enlace != "" {
		externo := ""
		if t.Externo {
			externo = ` target="_blank" rel="noopener noreferrer"`
		}
		out = append(out, envoltura{`<a href="` + html.EscapeString(t.Enlace) + `"` + externo + ">", "</a>"})
	}
	for _, m := range t.Marcas {
		out = append(out, envoltura{"<" + m + ">", "</" + m + ">"})
	}
	if estilo := estiloDe(t); t.EnSpan && (!tarea || estilo != "") {
		out = append(out, envoltura{"<span" + estilo + ">", "</span>"})
	}
	return out
}

// escribirPieza escribe el texto o la imagen de un tramo, con su etiqueta de estado o su fecha:
// esas son una pieza, y no se comparten.
func escribirPieza(b *strings.Builder, t Tramo) {
	if t.Estado != "" {
		b.WriteString(`<span data-estado="` + html.EscapeString(t.Estado) + `">`)
	}
	if t.Fecha != "" {
		b.WriteString(`<time datetime="` + html.EscapeString(t.Fecha) + `">`)
	}
	if t.Imagen != nil {
		b.WriteString("<img" + atributos(t.Imagen) + "/>")
	} else {
		b.WriteString(html.EscapeString(t.Texto))
	}
	if t.Fecha != "" {
		b.WriteString("</time>")
	}
	if t.Estado != "" {
		b.WriteString("</span>")
	}
}

// estiloDe reescribe el `style` de un span con las propiedades del modelo, EN SU ORDEN:
// `color` y `background-color`, que es el de `estiloPermitido` del servicio de notas, y
// detrás `font-family` y `font-size`, que solo escribe Mail.
func estiloDe(t Tramo) string {
	var partes []string
	for _, p := range [][2]string{{"color", t.Color}, {"background-color", t.Fondo}, {"font-family", t.Fuente}, {"font-size", t.Tamano}} {
		if p[1] != "" {
			partes = append(partes, p[0]+":"+p[1])
		}
	}
	if len(partes) == 0 {
		return ""
	}
	return ` style="` + html.EscapeString(strings.Join(partes, ";")) + `"`
}

// normalizar pasa un HTML por el analizador y lo vuelve a escribir, para comparar dos
// documentos como HTML y no como cadenas: así las comillas de atributo, `<br>` contra
// `<br/>` y las entidades dejan de contar, que es lo que hace el navegador.
func normalizar(s string) string {
	nodos, err := fragmento(s)
	if err != nil {
		return s
	}
	var b strings.Builder
	for _, n := range nodos {
		ordenarAtributos(n)
		if html.Render(&b, n) != nil {
			return s
		}
	}
	return b.String()
}

// ordenarAtributos pone por orden de nombre los atributos de un árbol. El orden de los
// atributos no es parte del documento —el navegador los lee igual en cualquiera—, y la
// web los deja en el orden en que se pulsaron (`<pre data-ajuste="" data-lineas="">` si
// se pidió antes el ajuste): sin esto, esa nota no sería fiel aunque la vuelta escriba
// lo mismo. Un atributo repetido no llega aquí: el analizador se queda con el primero.
func ordenarAtributos(n *html.Node) {
	if len(n.Attr) > 1 {
		slices.SortStableFunc(n.Attr, func(a, b html.Attribute) int { return cmp.Compare(a.Key, b.Key) })
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		ordenarAtributos(h)
	}
}

// enOrdenada dice si el `li` cuelga de un `<ol>`.
func enOrdenada(li *html.Node) bool {
	for p := li.Parent; p != nil; p = p.Parent {
		switch p.Data {
		case "ol":
			return true
		case "ul":
			return false
		}
	}
	return false
}

// llevaTexto dice si dentro de ese elemento el blanco cuenta como texto. Es la lista de
// los que en la web tienen contenido de flujo; `ul`, `ol` y los de tabla, no.
func llevaTexto(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "ul", "ol", "table", "thead", "tbody", "tr":
		return false
	}
	return true
}

// alineacion saca el `text-align` del `style`, que es lo único que el saneador deja en
// un bloque.
func alineacion(n *html.Node) string { return propiedad(atributo(n, "style"), "text-align") }

// propiedad busca una declaración en un `style` ya saneado. Se compara el nombre
// COMPLETO: con un `strings.Contains`, buscar `color` devolvería el fondo.
func propiedad(estilo, nombre string) string {
	for decl := range strings.SplitSeq(estilo, ";") {
		prop, valor, ok := strings.Cut(decl, ":")
		if ok && strings.TrimSpace(prop) == nombre {
			return strings.TrimSpace(valor)
		}
	}
	return ""
}

func atributo(n *html.Node, nombre string) string {
	for _, a := range n.Attr {
		if a.Key == nombre {
			return a.Val
		}
	}
	return ""
}

func tiene(n *html.Node, nombre string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == nombre })
}

// interior serializa los HIJOS de un nodo, para sacarles el texto con `htmltext`.
func interior(n *html.Node) string {
	var b strings.Builder
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if html.Render(&b, h) != nil {
			return ""
		}
	}
	return b.String()
}

// serializar escribe un nodo ENTERO, con su etiqueta: es lo que se guarda en `Crudo`.
func serializar(n *html.Node) string {
	var b strings.Builder
	if html.Render(&b, n) != nil {
		return ""
	}
	return b.String()
}
