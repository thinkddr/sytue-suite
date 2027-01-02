// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// OpcionesBusqueda son los campos del panel «Opciones de búsqueda». Es
// `OpcionesBusqueda` de utils.ts, campo a campo.
//
// POR QUÉ EXISTE: el servicio entiende `from:`, `to:`, `subject:`, `has:attachment`,
// `is:unread`, `is:starred`, `after:` y `before:` (apps/nucleo/mail/model/consulta.go),
// pero eso solo lo sabía quien lo hubiera leído en un `title` en inglés técnico. El
// panel pregunta en lenguaje llano y escribe la consulta; los nombres de los
// operadores no se traducen porque son los que entiende el servicio.
//
// Los vectores de testdata/consulta-busqueda.json usan los nombres de utils.ts
// (`conAdjuntos`), que `encoding/json` casa con estos sin distinguir mayúsculas.
type OpcionesBusqueda struct {
	De       string
	Para     string
	Asunto   string
	Contiene string
	// ConAdjuntos, SinLeer y Destacados son las tres casillas.
	ConAdjuntos bool
	SinLeer     bool
	Destacados  bool
	// Desde y Hasta son AAAA-MM-DD y LOS DOS inclusivos, que es lo que entiende
	// quien rellena «Hasta el 28»; vacío, sin acotar.
	Desde string
	Hasta string
}

// ComponerConsulta escribe la consulta que entiende el servicio. Los casos, en
// testdata/consulta-busqueda.json, los pasa también la web.
//
//   - Un valor con espacios va entre comillas (`subject:"informe anual"`), y las
//     comillas que traiga dentro se quitan: el servicio no tiene cómo escaparlas, y
//     una suelta partiría la consulta por donde no es.
//   - `before:` EXCLUYE su día, así que «Hasta el 28 de febrero» es
//     `before:2026-03-01`. Escribir el 28 tal cual dejaría fuera justo ese día.
//   - Una fecha que no sea AAAA-MM-DD válida no se escribe: el servicio la tomaría
//     por texto y buscaría la palabra.
func ComponerConsulta(o OpcionesBusqueda) string {
	var partes []string
	for _, c := range []struct{ op, valor string }{
		{"from", o.De}, {"to", o.Para}, {"subject", o.Asunto},
	} {
		if v := valorDeOperador(c.valor); v != "" {
			partes = append(partes, c.op+":"+v)
		}
	}
	if o.ConAdjuntos {
		partes = append(partes, "has:attachment")
	}
	if o.SinLeer {
		partes = append(partes, "is:unread")
	}
	if o.Destacados {
		partes = append(partes, "is:starred")
	}
	if d, ok := leerDia(o.Desde); ok {
		partes = append(partes, "after:"+d.Format(time.DateOnly))
	}
	if d, ok := leerDia(o.Hasta); ok {
		partes = append(partes, "before:"+d.AddDate(0, 0, 1).Format(time.DateOnly))
	}
	if t := strings.Join(strings.Fields(o.Contiene), " "); t != "" {
		partes = append(partes, t)
	}
	return strings.Join(partes, " ")
}

// DesmontarConsulta es lo contrario: al reabrir el panel con una consulta ya escrita,
// cada operador vuelve a su campo. Lee como `ParseSearchQuery` —sin distinguir
// mayúsculas en el operador, con sus sinónimos y ganando el último repetido— y lo que
// el panel no tiene (`is:read`, un operador que no existe, una fecha mal escrita) se
// queda en «Contiene» tal cual, para que aplicar el panel no lo borre.
func DesmontarConsulta(q string) OpcionesBusqueda {
	var o OpcionesBusqueda
	var libre []string
	for _, tok := range trocearConsulta(q) {
		op, val, ok := strings.Cut(tok.texto, ":")
		if !ok || tok.entrecomillado || val == "" {
			libre = append(libre, tok.texto)
			continue
		}
		val = strings.Trim(val, `"`)
		entendido := true
		switch strings.ToLower(op) {
		case "from":
			o.De = val
		case "to":
			o.Para = val
		case "subject":
			o.Asunto = val
		case "has":
			entendido = strings.EqualFold(val, "attachment") || strings.EqualFold(val, "attachments")
			o.ConAdjuntos = o.ConAdjuntos || entendido
		case "is":
			entendido = o.ponerEstado(strings.ToLower(val))
		case "after", "since":
			var d time.Time
			if d, entendido = leerDia(val); entendido {
				o.Desde = d.Format(time.DateOnly)
			}
		case "before", "until":
			var d time.Time
			if d, entendido = leerDia(val); entendido {
				o.Hasta = d.AddDate(0, 0, -1).Format(time.DateOnly)
			}
		default:
			entendido = false
		}
		if !entendido {
			libre = append(libre, tok.texto)
		}
	}
	o.Contiene = strings.Join(libre, " ")
	return o
}

// ponerEstado enciende la casilla de un `is:`; falso si el panel no la tiene.
func (o *OpcionesBusqueda) ponerEstado(val string) bool {
	switch val {
	case "unread", "unseen":
		o.SinLeer = true
	case "starred", "flagged":
		o.Destacados = true
	default:
		return false
	}
	return true
}

// valorDeOperador limpia lo escrito en un campo para ponerlo detrás de `op:`.
func valorDeOperador(v string) string {
	v = strings.Join(strings.Fields(strings.ReplaceAll(v, `"`, "")), " ")
	if strings.Contains(v, " ") {
		return `"` + v + `"`
	}
	return v
}

// leerDia lee AAAA-MM-DD y nada más, con el día de verdad (`2026-02-30` no vale).
func leerDia(s string) (time.Time, bool) {
	d, err := time.Parse(time.DateOnly, strings.TrimSpace(s))
	return d, err == nil
}

// trozoConsulta es una palabra o una frase entre comillas de la consulta.
type trozoConsulta struct {
	texto string
	// entrecomillado es la frase que venía ENTERA entre comillas: texto, aunque lleve
	// dos puntos.
	entrecomillado bool
}

// trocearConsulta parte como `tokenizeQuery` del servicio: por espacios, tabuladores y
// saltos fuera de las comillas, que se conservan, y una comilla sin cerrar llega
// hasta el final.
func trocearConsulta(q string) []trozoConsulta {
	var out []trozoConsulta
	var cur strings.Builder
	enComillas, empezoConComilla := false, false
	soltar := func() {
		if cur.Len() > 0 {
			out = append(out, trozoConsulta{texto: cur.String(), entrecomillado: empezoConComilla})
			cur.Reset()
		}
		empezoConComilla = false
	}
	for _, r := range q {
		switch {
		case r == '"':
			if !enComillas && cur.Len() == 0 {
				empezoConComilla = true
			}
			enComillas = !enComillas
			cur.WriteRune(r)
		case (r == ' ' || r == '\t' || r == '\n') && !enComillas:
			soltar()
		default:
			cur.WriteRune(r)
		}
	}
	soltar()
	return out
}

// El panel es PanelOpcionesBusqueda.tsx de la web.
//
// AnchoOpcionesBusqueda es el `w-72` del formulario del panel, y HuecoOpcionesBusqueda
// su `gap-3` entre grupos.
var (
	AnchoOpcionesBusqueda float32 = 72 * 0.25 * tema.Rem
	HuecoOpcionesBusqueda         = tema.Espacio(3)
)

// PonerConsulta escribe `q` en el buscador y busca, como si se hubiera tecleado: lo usan
// el panel y «Buscar correos de esta persona».
func (b *Bandeja) PonerConsulta(q string) {
	avisado := false
	if b.r != nil {
		// Escribir en el campo ya avisa a quien busca (es su `OnChanged`); si el texto
		// no cambia, no avisa, y la búsqueda se pide igual abajo.
		antes := b.AlBuscar
		b.AlBuscar = func(s string) {
			avisado = true
			if antes != nil {
				antes(s)
			}
		}
		b.r.busqueda.PonerTexto(q)
		b.AlBuscar = antes
		b.r.Refresh()
	}
	if !avisado && b.AlBuscar != nil {
		b.AlBuscar(q)
	}
}

// panelBusqueda son los controles del panel «Opciones de búsqueda» mientras está
// abierto. Es el `Formulario` de PanelOpcionesBusqueda.tsx.
type panelBusqueda struct {
	ancho                                    float32 // AnchoOpcionesBusqueda, o lo que quepa
	de, para, asunto, contiene, desde, hasta *ui.Entrada
	adjuntos, sinLeer, destacados            *ui.Eleccion
	buscar, vaciar                           *ui.Boton
	operadores                               *ui.PistaCampo
	emergente                                *ui.Emergente
	// pintarAntes rehace lo reciente y lo guardado, tras guardar o quitar una.
	pintarAntes func()
	// repetir son los botones que repiten una búsqueda, por su texto.
	repetir map[string]*ui.Boton
}

// filasBusquedasVisibles es el `max-h-40` de cada lista: el resto se desplaza.
const filasBusquedasVisibles = 5

// busquedasDeAntes es `BusquedasDeAntes`: guardar la de ahora, y las guardadas y las
// recientes para repetirlas de una pulsación. Nil si no hay nada que ofrecer.
func (b *Bandeja) busquedasDeAntes(p *panelBusqueda, buscar func(string)) *fyne.Container {
	if b.Busquedas == nil || b.AlCambiarBusquedas == nil {
		return nil
	}
	t, antes := b.T, b.Busquedas()
	cambiar := func(x Busquedas) {
		b.AlCambiarBusquedas(x)
		p.pintarAntes()
	}
	p.repetir = map[string]*ui.Boton{}
	bloque := container.New(ui.Columna{Hueco: HuecoOpcionesBusqueda})
	if actual := strings.TrimSpace(b.Consulta); actual != "" && !slices.Contains(antes.Guardadas, actual) {
		guardar := ui.NuevoBoton(t.T("list.saveSearch", i18n.Vars{"query": actual}), func() { cambiar(antes.alternarGuardada(actual)) }).
			Con(ui.Secundario, ui.TallaSM)
		guardar.Icono, guardar.TamIcono = iconos.Mas, 14
		// Una consulta larga se recorta en el botón, que si no ensancharía el panel.
		guardar.Ancho = min(guardar.MinSize().Width, p.ancho)
		bloque.Add(container.New(ui.Fila{}, guardar))
	}
	for _, g := range []struct {
		clave  string
		lista  []string
		quitar func(string) Busquedas
	}{
		{"list.savedSearches", antes.Guardadas, antes.alternarGuardada},
		{"list.recentSearches", antes.Recientes, func(q string) Busquedas {
			return Busquedas{Recientes: sin(antes.Recientes, q), Guardadas: antes.Guardadas}
		}},
	} {
		if len(g.lista) == 0 {
			continue
		}
		filas := container.New(ui.Columna{})
		for _, q := range g.lista {
			nombre := q
			if b.NombreDeBusqueda != nil {
				nombre = b.NombreDeBusqueda(q)
			}
			repetir := ui.NuevoBoton(nombre, func() { buscar(q) }).Con(ui.Fantasma, ui.TallaSM)
			repetir.AlInicio = true
			p.repetir[q] = repetir
			filas.Add(container.New(filaConCola{}, repetir,
				botonQuitar(t.T("list.removeSearch", i18n.Vars{"query": nombre}), func() { cambiar(g.quitar(q)) })))
		}
		lista := fyne.CanvasObject(filas)
		if len(g.lista) > filasBusquedasVisibles {
			lista = container.New(altoFijo(filasBusquedasVisibles*altoFilaAviso()), container.NewVScroll(filas))
		}
		bloque.Add(container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(t.T(g.clave, nil), tema.TextoXS, ui.SemiNegrita, "text-subtle"), lista))
	}
	if len(bloque.Objects) == 0 {
		return nil
	}
	return bloque
}

// abrirOpcionesBusqueda despliega el panel desde el embudo. Cada apertura desmonta la
// consulta de ese momento: se afina lo que ya se buscaba sin volver a teclearlo.
func (b *Bandeja) abrirOpcionesBusqueda(disparador fyne.CanvasObject) *panelBusqueda {
	t := b.T
	o := DesmontarConsulta(b.Consulta)
	hueco := tema.Espacio(2)
	p := &panelBusqueda{ancho: AnchoOpcionesBusqueda}
	if disparador != nil {
		p.ancho = ui.AnchoEnPopover(disparador, AnchoOpcionesBusqueda)
	}
	texto := func(valor string) *ui.Entrada {
		e := ui.NuevaEntrada("")
		e.Ancho = p.ancho
		e.PonerTexto(valor)
		return e
	}
	p.de, p.para, p.asunto, p.contiene = texto(o.De), texto(o.Para), texto(o.Asunto), texto(o.Contiene)
	// El `type="date"` de la web: aquí se teclea, con el día delante, y se le pasa al
	// servicio como AAAA-MM-DD.
	fecha := func(iso string) *ui.Entrada {
		e := ui.CampoFecha(ui.CampoMD)
		e.Ancho = (p.ancho - hueco) / 2
		if d, ok := leerDia(iso); ok {
			e.PonerTexto(ui.EscribirFecha(d))
		}
		return e
	}
	p.desde, p.hasta = fecha(o.Desde), fecha(o.Hasta)
	p.adjuntos = ui.NuevaCasilla(t.T("filter.attachments", nil), nil)
	p.sinLeer = ui.NuevaCasilla(t.T("filter.unread", nil), nil)
	p.destacados = ui.NuevaCasilla(t.T("filter.starred", nil), nil)
	p.adjuntos.Marcada, p.sinLeer.Marcada, p.destacados.Marcada = o.ConAdjuntos, o.SinLeer, o.Destacados

	enviar := func() {
		b.PonerConsulta(ComponerConsulta(p.leer()))
		if p.emergente != nil {
			p.emergente.Cerrar()
		}
	}
	p.buscar = ui.NuevoBoton(t.T("list.searchApply", nil), enviar).Con(ui.Primario, ui.TallaSM)
	p.vaciar = ui.NuevoBoton(t.T("list.searchReset", nil), p.limpiar).Con(ui.Fantasma, ui.TallaSM)
	// Intro en cualquier campo es el `submit` del formulario.
	for _, e := range p.campos() {
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			enviar()
			return true
		}
	}

	grupo := func(clave string, control fyne.CanvasObject) fyne.CanvasObject {
		return ui.GrupoCampo(t.T(clave, nil), false, control, "", "")
	}
	// Los operadores que también se pueden teclear: en la web son el `title` del buscador, que
	// solo sale con un ratón parado encima.
	p.operadores = ui.NuevaPistaCampo(t.T("list.searchHint", nil))
	p.operadores.Ancho = p.ancho
	formulario := container.New(ui.Columna{Hueco: HuecoOpcionesBusqueda},
		grupo("list.searchFrom", p.de),
		grupo("list.searchTo", p.para),
		grupo("list.searchSubject", p.asunto),
		grupo("list.searchWords", p.contiene),
		container.New(ui.Fila{Hueco: hueco}, grupo("list.searchSince", p.desde), grupo("list.searchUntil", p.hasta)),
		container.New(ui.Columna{Hueco: hueco}, p.adjuntos, p.sinLeer, p.destacados),
		p.operadores,
		container.New(ui.PieAcciones{Hueco: hueco}, p.vaciar, p.buscar),
	)
	contenido := container.New(ui.Columna{Hueco: tema.Espacio(4)}, formulario)
	p.pintarAntes = func() {
		contenido.Objects = []fyne.CanvasObject{formulario}
		if antes := b.busquedasDeAntes(p, func(q string) {
			b.PonerConsulta(q)
			if p.emergente != nil {
				p.emergente.Cerrar()
			}
		}); antes != nil {
			contenido.Objects = []fyne.CanvasObject{antes, formulario}
		}
		contenido.Refresh()
		if p.emergente != nil {
			p.emergente.Recolocar()
		}
	}
	p.pintarAntes()
	if disparador != nil {
		p.emergente = ui.MostrarPopover(disparador, contenido)
		p.emergente.Rotulo = t.T("list.searchOptions", nil)
	}
	return p
}

func (p *panelBusqueda) campos() []*ui.Entrada {
	return []*ui.Entrada{p.de, p.para, p.asunto, p.contiene, p.desde, p.hasta}
}

// leer es lo que hay en el panel. Una fecha que no se entiende se queda fuera, como
// en ComponerConsulta.
func (p *panelBusqueda) leer() OpcionesBusqueda {
	iso := func(e *ui.Entrada) string {
		d, vacia, ok := ui.LeerFecha(e.Texto(), time.UTC)
		if vacia || !ok {
			return ""
		}
		return d.Format(time.DateOnly)
	}
	return OpcionesBusqueda{
		De: p.de.Texto(), Para: p.para.Texto(), Asunto: p.asunto.Texto(), Contiene: p.contiene.Texto(),
		ConAdjuntos: p.adjuntos.Marcada, SinLeer: p.sinLeer.Marcada, Destacados: p.destacados.Marcada,
		Desde: iso(p.desde), Hasta: iso(p.hasta),
	}
}

// limpiar es «Vaciar campos»: el panel en blanco, sin buscar todavía.
func (p *panelBusqueda) limpiar() {
	for _, e := range p.campos() {
		e.PonerTexto("")
	}
	for _, c := range []*ui.Eleccion{p.adjuntos, p.sinLeer, p.destacados} {
		c.Marcada = false
		c.Refresh()
	}
}
