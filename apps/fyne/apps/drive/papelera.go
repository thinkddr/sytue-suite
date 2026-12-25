// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La papelera
//
// `TrashView` de FileBrowser.tsx. No es la lista del explorador aunque se parezca: NO
// tiene cabecera de columnas y cada fila lleva sus dos botones —«Restaurar» y «Eliminar
// definitivamente», este solo donde se puede (SinPurga)— pegados a la derecha. Se busca
// por nombre y, marcando varias, se restauran de una vez. La fila es
// `border-b px-3 py-2` con la misma tesela de 36, así que mide lo mismo que la del
// explorador cuando los botones (28) no la estiran; con ellos manda la tesela igual,
// porque 36 > 28.
//
// Y no es una rejilla. La papelera que sí lo es —en filas justificadas, como su
// galería— es la de Sytue Photos (`photos.Filas`); confundirlas cuesta una pantalla
// entera.

// VistaPapelera es la pantalla de la papelera.
type VistaPapelera struct {
	tr  *i18n.Translator
	loc i18n.Locale

	Fase      Fase
	Elementos []Elemento
	// Ocupado apaga los botones mientras hay una operación en curso, como el `busy`
	// de la web: dos «restaurar» seguidos sobre lo mismo dan un 409 confuso.
	Ocupado bool
	// Desconectado: el monitor de red dice que no hay. Se ve lo cargado y no se muta.
	Desconectado bool
	// SinPurga: estos datos no se pueden borrar del todo (`api.Drive.PuedePurgar`).
	// Sin «Vaciar papelera», sin «Eliminar definitivamente» y sin la ayuda que manda
	// hacerlo para liberar espacio, como la web con `privateData`.
	SinPurga bool
	Ventana  float32
	// Ahora es desde cuándo se cuenta la cuenta atrás. Se inyecta para que el
	// guardián pueda fijar el día y comparar un número, en vez de depender del reloj.
	Ahora time.Time

	AlRestaurar  func(Elemento)
	AlEliminar   func(Elemento)
	AlReintentar func()
	// AlVaciar es «Vaciar papelera», de la cabecera: lo pide quien lo confirma.
	AlVaciar func()
	// CuerpoPurga, si no es nil, es el texto de «eliminar definitivamente» (Sytue Office:
	// se borra del equipo, no de un servidor). nil, el del catálogo.
	CuerpoPurga func(Elemento) string
	// Propio, si no es nil, da el texto que sustituye al de una clave del catálogo (Sytue
	// Office: la papelera del equipo no es la de un servidor); false, el del catálogo.
	Propio func(clave string) (string, bool)

	// Consulta es lo escrito en el buscador y Marcados, lo que se restaura de una vez.
	Consulta          string
	Marcados          map[string]bool
	AlRestaurarVarios func([]Elemento)
	// AlRepintar rehace la pantalla: lo piden el buscador y quitar la selección.
	AlRepintar func()
	// Franja pinta el progreso del trabajo en curso; nil, no hay ninguno.
	Franja func(tema.Variante) fyne.CanvasObject

	desplazable *container.Scroll
	// buscador es el MISMO de un pintado a otro, o perdería el foco en cada letra. barra
	// es el hueco de las acciones de la selección, que cambia sin rehacer la lista.
	buscador     *ui.Entrada
	barra, marco *fyne.Container
}

// NuevaVistaPapelera crea la pantalla en su estado inicial: cargando.
func NuevaVistaPapelera(tr *i18n.Translator) *VistaPapelera {
	return &VistaPapelera{tr: tr, loc: tr.Locale(), Marcados: map[string]bool{}}
}

// Visibles es lo que responde a la búsqueda.
func (p *VistaPapelera) Visibles() []Elemento {
	q := strings.TrimSpace(p.Consulta)
	if q == "" {
		return p.Elementos
	}
	out := make([]Elemento, 0, len(p.Elementos))
	for _, e := range p.Elementos {
		if buscar.Contiene(e.Nombre, q) {
			out = append(out, e)
		}
	}
	return out
}

// elegidos es lo marcado que se ve: lo que tapa la búsqueda no se restaura sin verlo.
func (p *VistaPapelera) elegidos() []Elemento {
	var out []Elemento
	for _, e := range p.Visibles() {
		if p.Marcados[e.ID] {
			out = append(out, e)
		}
	}
	return out
}

func (p *VistaPapelera) repintar() {
	if p.AlRepintar != nil {
		p.AlRepintar()
	}
}

// campoBusqueda es el buscador, debajo de la cabecera como en la web.
func (p *VistaPapelera) campoBusqueda() fyne.CanvasObject {
	if p.buscador == nil {
		b := ui.NuevaEntrada(p.t("trash.search"))
		b.Rotulo, b.Icono = p.t("trash.search"), iconos.Buscar
		b.PonerTexto(p.Consulta)
		b.AlCambiar(func(s string) {
			if p.Consulta != s {
				p.Consulta = s
				p.repintar()
			}
		})
		p.buscador = b
	}
	c := CanalonCabecera(p.Ventana)
	return container.New(ui.Margen{Izq: c, Der: c, Arr: tema.Espacio(3), Abj: tema.Espacio(1)}, p.buscador)
}

// pintarBarra pone o quita la barra de la selección según lo marcado.
func (p *VistaPapelera) pintarBarra() {
	p.barra.Objects = nil
	if els := p.elegidos(); len(els) > 0 {
		si := ui.NuevoBoton(p.t("trash.restore"), func() {
			if p.AlRestaurarVarios != nil {
				p.AlRestaurarVarios(els)
			}
		}).Con(ui.Secundario, ui.TallaSM)
		si.Inerte = p.Ocupado || p.SinRed()
		p.barra.Objects = []fyne.CanvasObject{ui.NuevaBarraDeLote(
			p.t("files.selection.count", i18n.Vars{"count": len(els)}), p.t("ui.bulk.region"), p.t("files.selection.clear"),
			[]*ui.Boton{si}, func() { clear(p.Marcados); p.repintar() }).Con(CanalonCabecera(p.Ventana)).ConNumero(len(els))}
	}
	p.barra.Refresh()
}

func (p *VistaPapelera) t(clave string, vars ...i18n.Vars) string {
	if p.Propio != nil {
		if texto, ok := p.Propio(clave); ok {
			return texto
		}
	}
	var v i18n.Vars
	if len(vars) > 0 {
		v = vars[0]
	}
	return p.tr.T(clave, v)
}

// SinRed dice si la pantalla está sin conexión, que apaga restaurar y eliminar: las dos
// son mutaciones y el contrato offline las bloquea.
func (p *VistaPapelera) SinRed() bool { return p.Fase == SinConexion || p.Desconectado }

// DiasHasta son los días enteros que faltan para una fecha, desde `ahora`. Cero o menos
// es «hoy o ya pasó».
func DiasHasta(ahora, cuando time.Time) int {
	if cuando.IsZero() {
		return 0
	}
	return int(cuando.Sub(ahora).Hours() / 24)
}

// Urgente es el criterio de la web: tres días o menos. A partir de ahí, no restaurarlo
// ES perderlo, y por eso el texto va en rojo.
func Urgente(ahora, purga time.Time) bool {
	return !purga.IsZero() && DiasHasta(ahora, purga) <= 3
}

// Objeto arma la pantalla: cabecera de sección y cuerpo.
func (p *VistaPapelera) Objeto(v tema.Variante) fyne.CanvasObject {
	cab := ui.NuevaCabeceraApp(p.t("trash.title"))
	cab.Subtitulo = subtituloDeSeccion(p.Ventana, p.t("trash.subtitle"))
	cab.Icono = iconos.Trazo(iconos.Papelera, ui.GlifoMenu, "text", v).Objeto()
	if b := p.BotonVaciar(v); b != nil {
		cab.Acciones = []fyne.CanvasObject{b}
	}
	partes := []fyne.CanvasObject{cab}
	if p.Franja != nil {
		partes = append(partes, p.Franja(v))
	}
	if p.Fase == Exito && len(p.Elementos) > 0 {
		p.barra = container.New(ui.Columna{})
		p.pintarBarra()
		partes = append(partes, p.campoBusqueda(), p.barra)
	}
	p.marco = container.New(Pila{Elastico: len(partes)}, append(partes, p.cuerpo(v))...)
	return p.marco
}

// BotonVaciar es «Vaciar papelera» de la cabecera: fantasma, con la papelera en
// `danger-text`, y solo si hay algo que vaciar y se puede. Pregunta antes (lo hace
// `AlVaciar`).
func (p *VistaPapelera) BotonVaciar(v tema.Variante) *ui.Boton {
	if p.SinPurga || p.Fase != Exito || len(p.Elementos) == 0 {
		return nil
	}
	b := ui.NuevoBoton(p.t("trash.emptyAll"), func() {
		if p.AlVaciar != nil {
			p.AlVaciar()
		}
	}).Con(ui.Fantasma, ui.TallaSM)
	b.Glifo = glifoCon(glifoPapelera, iconos.TallaSM, tema.Color("danger-text", v))
	b.Inerte = p.Ocupado || p.SinRed()
	return b
}

// ConfirmacionVaciar es el diálogo de «Vaciar papelera»: `sm`, irreversible y para
// todo, así que dice cuántos elementos se pierden.
func (p *VistaPapelera) ConfirmacionVaciar(v tema.Variante, alCancelar, alVaciar func()) *ui.Dialogo {
	cuerpo := parrafo(v, p.t("trash.emptyAllBody", i18n.Vars{"count": len(p.Elementos)}))
	d := ui.Confirmacion(p.t("trash.emptyAllTitle"), p.tr.T("ui.cancel", nil), p.t("trash.emptyAll"),
		true, cuerpo, alCancelar, alVaciar)
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	return d
}

func (p *VistaPapelera) cuerpo(v tema.Variante) fyne.CanvasObject {
	switch p.Fase {
	case Cargando:
		return (&Explorador{tr: p.tr, loc: p.loc, Ventana: p.Ventana}).esqueletoCuerpo(v)
	case Vacia:
		x := ui.NuevoVacio(p.t("trash.emptyTitle"), p.t("trash.emptyBody"))
		x.Ilustracion = ilustracion(iconos.VacioDrive, v)
		return centrar(x, v)
	case Fallo, SinSesion, Prohibida, SinConexion:
		return centrar(p.problema(v), v)
	case Exito:
		if len(p.Visibles()) == 0 {
			x := ui.NuevoVacio(p.t("files.search.emptyTitle", i18n.Vars{"query": strings.TrimSpace(p.Consulta)}), "")
			x.Ilustracion = ilustracion(iconos.VacioBusqueda, v)
			if p.buscador != nil {
				x.Accion = ui.NuevoBoton(p.t("files.search.clear"), func() { p.buscador.PonerTexto("") }).Con(ui.Secundario, ui.TallaSM)
			}
			return centrar(x, v)
		}
	}
	return p.listado(v)
}

func (p *VistaPapelera) problema(v tema.Variante) *ui.Vacio {
	var x *ui.Vacio
	switch p.Fase {
	case SinSesion:
		x = ui.NuevoVacio(p.t("files.error.sessionTitle"), p.t("files.error.sessionBody"))
		x.Accion = ui.NuevoBoton(p.t("files.error.sessionCta"), p.AlReintentar).Con(ui.Primario, ui.TallaSM)
	case Prohibida:
		x = ui.NuevoVacio(p.tr.T("forbidden.title", nil), p.tr.T("forbidden.description", nil))
	case SinConexion:
		x = ui.NuevoVacio(p.tr.T("offline.status", nil), p.tr.T("offline.description", nil))
		x.Ilustracion = iconos.Trazo(iconos.Nube, 40, "text-subtle", v).Objeto()
		return x
	case Cargando, Exito, Vacia, Fallo:
		x = ui.NuevoVacio(p.t("trash.errorTitle"), p.t("files.error.network"))
		x.Accion = ui.NuevoBoton(p.t("files.retry"), p.AlReintentar).Con(ui.Secundario, ui.TallaSM)
	}
	x.Ilustracion = iconos.Trazo(iconos.Aviso, 40, "danger-text", v).Objeto()
	return x
}

// ayuda es la frase de encima de las filas y lo que mide de alto.
func (p *VistaPapelera) ayuda() (fyne.CanvasObject, float32) {
	var texto strings.Builder
	texto.WriteString(p.t("trash.help"))
	// Dos frases INDEPENDIENTES del catálogo, y la segunda solo si hay cuenta atrás:
	// cada una se traduce entera, sin componerlas a trozos.
	for _, e := range p.Elementos {
		if !e.Purga.IsZero() {
			texto.WriteString(" " + p.t("trash.helpCountdown"))
			break
		}
	}
	// El ancho de verdad lo pone el layout; para repartir líneas se usa el de la
	// ventana menos los canalones, que es lo que la pantalla va a tener.
	ancho := max(ui.AnchoHoja(p.Ventana, ui.AnchoMenu(false), 0)-2*(canalonLista(p.Ventana)+MargenAyuda), 1)
	ayuda := ui.NuevaAyudaEnLinea(texto.String())
	return ayuda, ui.AltoAyudaEnLinea(ayuda, ancho)
}

// listado es la ayuda en línea y las filas, dentro del `px-3 pb-6 max-sm:px-1`.
func (p *VistaPapelera) listado(v tema.Variante) fyne.CanvasObject {
	visibles := p.Visibles()
	hijos := make([]fyne.CanvasObject, 0, 2+len(visibles))
	hijos = append(hijos, canvas.NewRectangle(tema.Color(ui.FondoHoja(), v)))
	// El ancho de las filas, que es de lo que depende su alto (ver filaPapelera).
	canalon := canalonLista(p.Ventana)
	l := &listaPapelera{canalon: canalon, ancho: max(ui.AnchoHoja(p.Ventana, ui.AnchoMenu(false), 0)-2*canalon, 0)}
	if !p.SinPurga {
		l.ayuda, l.ayudaAlto = p.ayuda()
		hijos = append(hijos, l.ayuda)
	}
	for _, e := range visibles {
		f := p.fila(v, e)
		l.filas = append(l.filas, f)
		hijos = append(hijos, f)
	}
	// `min-h-0 flex-1 overflow-y-auto`: la lista se desplaza dentro de su hueco. Sin
	// esto, con más filas de las que caben las últimas quedaban fuera de la ventana y
	// no había forma de restaurarlas.
	antes := p.desplazable
	p.desplazable = container.NewVScroll(container.New(l, hijos...))
	if antes != nil {
		p.desplazable.Offset = antes.Offset
	}
	return p.desplazable
}

// MedidaFilaPapelera es el alto de una fila de UN renglón: `py-2` a cada lado más la
// tesela de 36 y el `border-b` por dentro. Los mismos 51 que la fila del explorador, y
// por la misma razón: manda la tesela, no el texto ni los botones (36 > 28).
func MedidaFilaPapelera() float32 { return 2*ui.AltoFila + ui.TeselaDrive + tema.Borde }

// BaseNombrePapelera es el `basis-40` del nombre: lo mínimo que se le deja junto a los
// botones antes de que estos bajen de renglón. BajoNombrePapelera es el `gap-y-1` entre
// los dos renglones.
const (
	BaseNombrePapelera float32 = 40 * 0.25 * tema.Rem
	BajoNombrePapelera float32 = 1 * 0.25 * tema.Rem
)

// fila es una fila de la papelera: tesela, nombre, meta con la cuenta atrás y los
// botones a la derecha —o debajo, si no caben junto al nombre (ver filaPapelera)—.
//
// Es un CONTENEDOR y no un widget: la fila no se pulsa ni se enfoca —lo interactivo son su
// casilla y sus botones, que ya son widgets—. La regla del catálogo es elegir por
// comportamiento, y esta no tiene ninguno propio.
func (p *VistaPapelera) fila(v tema.Variante, e Elemento) fyne.CanvasObject {
	el := e
	f := &filaPapelera{
		tesela: ui.NuevaTeselaTipo(Extension(e.Nombre), e.Carpeta, ui.TeselaDrive),
		nombre: ui.Texto(e.Nombre, tema.TextoBase, ui.Medio, tema.Color("text", v)),
		linea:  canvas.NewRectangle(ui.BordeConOpacidad("border", 0.6, color.NRGBA{}, v)),
	}
	tintaMeta := "text-subtle"
	if Urgente(p.Ahora, e.Purga) {
		// Tres días o menos: a partir de ahí, no restaurarlo ES perderlo.
		tintaMeta = "danger-text"
	}
	for range maxLineasMeta {
		f.meta = append(f.meta, ui.Texto("", tema.TextoXS, ui.Normal, tema.Color(tintaMeta, v)))
	}
	f.botones = []*ui.Boton{ui.NuevoBoton(p.t("trash.restore"), func() {
		if p.AlRestaurar != nil {
			p.AlRestaurar(el)
		}
	}).Con(ui.Secundario, ui.TallaSM)}
	if !p.SinPurga {
		f.botones = append(f.botones, ui.NuevoBoton(p.t("trash.purge"), func() {
			if p.AlEliminar != nil {
				p.AlEliminar(el)
			}
		}).Con(ui.Fantasma, ui.TallaSM))
	}
	inerte := p.Ocupado || p.SinRed()
	f.casilla = ui.NuevaCasilla(p.t("files.select", i18n.Vars{"name": e.Nombre}), func(si bool) {
		p.Marcados[el.ID] = si
		if p.barra != nil {
			// Sin rehacer la lista, que quitaría el foco de esta casilla.
			p.pintarBarra()
			p.marco.Refresh()
		}
	})
	f.casilla.SinEtiqueta, f.casilla.Marcada, f.casilla.LadoDedo = true, p.Marcados[e.ID], ui.LadoEleccionDedo
	if inerte {
		f.casilla.Disable()
	}

	f.completo, f.metaCompleta = e.Nombre, p.meta(e)
	hijos := append([]fyne.CanvasObject{f.casilla}, f.tesela.Objetos()...)
	hijos = append(hijos, f.nombre)
	for _, t := range f.meta {
		hijos = append(hijos, t)
	}
	for _, b := range f.botones {
		b.Inerte = inerte
		hijos = append(hijos, b)
	}
	return container.New(f, append(hijos, f.linea)...)
}

// filaPapelera coloca la fila: `flex flex-wrap items-center gap-x-3 gap-y-1`, con el
// nombre en `min-w-0 flex-1 basis-40` y los botones en `ms-auto shrink-0`.
//
// Si los botones no caben junto a 160 px de nombre, bajan a un segundo renglón, a la
// derecha, y el nombre se queda con el ancho entero. En línea siempre, en el teléfono
// «Restaurar» y «Eliminar definitivamente» se comían la fila y el nombre se quedaba en
// cero: no se sabía qué se estaba restaurando.
//
// Con los botones debajo, la meta ocupa los renglones que necesite: cortada, se perdía
// justo lo que dice, hasta cuándo se guarda cada cosa.
type filaPapelera struct {
	casilla *ui.Eleccion
	tesela  *ui.TeselaTipo
	nombre  *canvas.Text
	meta    []*canvas.Text
	// botones, de izquierda a derecha: «Restaurar» y, donde se puede, «Eliminar
	// definitivamente».
	botones []*ui.Boton
	linea   *canvas.Rectangle
	// completo y metaCompleta son los textos sin truncar: `Truncar` parte siempre de
	// ellos, o al ensanchar la ventana se quedaría con lo ya recortado.
	completo, metaCompleta string
	// renglones son los de la meta a `anchoRenglones`: el alto y el pintado los piden a la
	// vez, y medir texto es lo caro de una lista larga.
	renglones      []string
	anchoRenglones float32
}

// maxLineasMeta es lo que ocupa como mucho la meta: la frase más larga de los catálogos,
// en el teléfono más estrecho, cabe en tres.
const maxLineasMeta = 3

var _ fyne.Layout = (*filaPapelera)(nil)

// medidaBotones es lo que ocupan los botones en fila, con el hueco entre ellos.
func (f *filaPapelera) medidaBotones() fyne.Size {
	var t fyne.Size
	for i, b := range f.botones {
		m := b.MinSize()
		if i > 0 {
			t.Width += ui.HuecoFila
		}
		t.Width, t.Height = t.Width+m.Width, max(t.Height, m.Height)
	}
	return t
}

// inicio es dónde empieza la tesela: detrás de la casilla.
func (f *filaPapelera) inicio() float32 {
	return ui.MargenFila + medidaCasillaTactil().Width + ui.HuecoFila
}

// envuelve dice si a ese ancho los botones bajan de renglón.
func (f *filaPapelera) envuelve(ancho float32) bool {
	if ancho <= 0 {
		return false
	}
	return f.inicio()+ui.TeselaDrive+ui.HuecoFila+BaseNombrePapelera+ui.HuecoFila+f.medidaBotones().Width+ui.MargenFila > ancho
}

// lineasMeta son los renglones de la meta a ese ancho: uno, que se trunca, con los botones
// al lado; los que hagan falta, con los botones debajo.
func (f *filaPapelera) lineasMeta(ancho float32) []string {
	if !f.envuelve(ancho) {
		return []string{f.metaCompleta}
	}
	if f.renglones == nil || f.anchoRenglones != ancho {
		cabe := ancho - ui.MargenFila - f.inicio() - ui.TeselaDrive - ui.HuecoFila
		l := ui.Repartir(f.metaCompleta, tema.TextoXS, ui.Normal, cabe)
		if len(l) > len(f.meta) {
			l = append(l[:len(f.meta)-1:len(f.meta)-1], strings.Join(l[len(f.meta)-1:], " "))
		}
		f.renglones, f.anchoRenglones = l, ancho
	}
	return f.renglones
}

// deMas es lo que crece el primer renglón de la fila cuando la meta ocupa varios suyos.
func (f *filaPapelera) deMas(ancho float32) float32 {
	return float32(len(f.lineasMeta(ancho))-1) * tema.TextoXS.Linea
}

// alto es lo que mide la fila a ese ancho: la única cuenta, la del mínimo, la de la
// lista y la del guardián.
func (f *filaPapelera) alto(ancho float32) float32 {
	if f.envuelve(ancho) {
		return 2*ui.AltoFila + altoTextoPapelera + f.deMas(ancho) + BajoNombrePapelera + f.medidaBotones().Height + tema.Borde
	}
	return MedidaFilaPapelera()
}

// altoTextoPapelera es el nombre con su meta: lo que mide el primer renglón cuando los
// botones bajan. Con los 36 de la tesela, la meta quedaba a 1 px de «Restaurar».
var altoTextoPapelera = tema.TextoBase.Linea + SeparaMeta + tema.TextoXS.Linea

func (f *filaPapelera) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(2*ui.MargenFila+ui.TeselaDrive, MedidaFilaPapelera())
}

func (f *filaPapelera) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	contenido := t.Height - tema.Borde
	f.linea.Move(fyne.NewPos(0, contenido))
	f.linea.Resize(fyne.NewSize(t.Width, tema.Borde))

	// El primer renglón mide lo que la tesela; si los botones bajan, lo que el texto —con
	// los renglones que ocupe la meta—, y ellos van debajo.
	debajo := f.envuelve(t.Width)
	renglon := ui.TeselaDrive
	if debajo {
		renglon = altoTextoPapelera + f.deMas(t.Width)
	}
	arriba := ui.AltoFila
	centro := func(alto float32) float32 { return arriba + (renglon-alto)/2 }
	m := medidaCasillaTactil()
	ui.ColocarDiana(f.casilla, fyne.NewPos(ui.MargenFila, centro(m.Height)), m)
	x := f.inicio()
	f.tesela.Colocar(x, centro(ui.TeselaDrive))
	x += ui.TeselaDrive + ui.HuecoFila

	derecha := t.Width - ui.MargenFila
	finNombre := derecha
	for _, b := range slices.Backward(f.botones) {
		m := b.MinSize()
		y := centro(m.Height)
		if debajo {
			y = arriba + renglon + BajoNombrePapelera
		}
		b.Move(fyne.NewPos(derecha-m.Width, y))
		b.Resize(m)
		derecha -= m.Width + ui.HuecoFila
	}
	if !debajo {
		finNombre = derecha
	}

	cabe := max(finNombre-x, 0)
	// Nombre y meta apilados y centrados juntos, como el `flex-col` de la web.
	y := centro(altoTextoPapelera + f.deMas(t.Width))
	ui.Truncar(f.nombre, f.completo, tema.TextoBase, ui.Medio, cabe)
	ui.ColocarTexto(f.nombre, tema.TextoBase, x, y)
	y += tema.TextoBase.Linea + SeparaMeta
	lineas := f.lineasMeta(t.Width)
	for i, texto := range f.meta {
		linea := ""
		if i < len(lineas) {
			linea = lineas[i]
		}
		ui.Truncar(texto, linea, tema.TextoXS, ui.Normal, cabe)
		ui.ColocarTexto(texto, tema.TextoXS, x, y+float32(i)*tema.TextoXS.Linea)
	}
}

// parrafo reparte un texto en líneas de `text-base` y las devuelve como un objeto que
// mide lo que ocupan. Es lo que va dentro de un diálogo de confirmación `sm`, cuyo
// cuerpo mide 320 menos su `px-6`.
func parrafo(v tema.Variante, texto string) fyne.CanvasObject {
	ancho := float32(320 - 2*tema.Espacio(6))
	lineas := ui.Repartir(texto, tema.TextoBase, ui.Normal, ancho)
	p := &bloqueTexto{}
	hijos := make([]fyne.CanvasObject, 0, len(lineas))
	for _, l := range lineas {
		t := ui.Texto(l, tema.TextoBase, ui.Normal, tema.Color("text-muted", v))
		p.lineas = append(p.lineas, t)
		hijos = append(hijos, t)
	}
	return container.New(p, hijos...)
}

// bloqueTexto apila líneas de `text-base` con `leading-relaxed` (1,625).
type bloqueTexto struct{ lineas []*canvas.Text }

var _ fyne.Layout = (*bloqueTexto)(nil)

func (b *bloqueTexto) alto() float32 { return float32(len(b.lineas)) * 1.625 * tema.TextoBase.Tam }

func (b *bloqueTexto) MinSize([]fyne.CanvasObject) fyne.Size {
	var ancho float32
	for _, l := range b.lineas {
		ancho = max(ancho, ui.Medir(l.Text, tema.TextoBase, ui.Normal).Width)
	}
	return fyne.NewSize(ancho, b.alto())
}

func (b *bloqueTexto) Layout([]fyne.CanvasObject, fyne.Size) {
	linea := 1.625 * tema.TextoBase.Tam
	for i, l := range b.lineas {
		ui.ColocarTexto(l, tema.Escalon{Tam: tema.TextoBase.Tam, Linea: linea}, 0, float32(i)*linea)
	}
}

// meta es «Carpeta» o el tamaño, y detrás la cuenta atrás si la hay.
func (p *VistaPapelera) meta(e Elemento) string {
	meta := Tamano(p.loc, e.Tamano)
	if e.Carpeta {
		meta = p.t("files.folder")
	}
	if frase := p.frasePurga(e); frase != "" {
		meta += " · " + frase
	}
	return meta
}

// frasePurga es el `purgePhrase` de la web: la cuenta atrás en llano, no una fecha que
// haya que restar mentalmente.
//
// Sin retención la auto-purga está desactivada y se DICE («no se borra solo»), salvo donde
// no se puede eliminar del todo: ahí «hasta que lo elimines» no sería verdad. Sin nada de
// nada no se afirma nada, que es lo contrario de escribir «caduca pronto» sobre un dato
// que no se tiene. El plural lo decide el catálogo, no un `== 1`.
func (p *VistaPapelera) frasePurga(e Elemento) string {
	if e.Purga.IsZero() {
		if e.SeQueda && !p.SinPurga {
			return p.t("purge.never")
		}
		return ""
	}
	switch d := DiasHasta(p.Ahora, e.Purga); {
	case d <= 0:
		return p.t("purge.today")
	case d == 1:
		return p.t("purge.tomorrow")
	default:
		return p.t("purge.days", i18n.Vars{"count": d, "date": Fecha(p.loc, e.Purga)})
	}
}

// ConfirmacionPurga es el diálogo de «eliminar definitivamente»: `sm`, con el verbo en
// el botón rojo y el cuerpo que dice qué se pierde. La acción es irreversible y por eso
// pregunta; el texto es distinto para una carpeta y para un fichero.
func (p *VistaPapelera) ConfirmacionPurga(v tema.Variante, e Elemento, alCancelar, alPurgar func()) *ui.Dialogo {
	clave := "trash.purgeBodyFile"
	if e.Carpeta {
		clave = "trash.purgeBodyFolder"
	}
	texto := p.t(clave, i18n.Vars{"name": e.Nombre})
	if p.CuerpoPurga != nil {
		texto = p.CuerpoPurga(e)
	}
	cuerpo := parrafo(v, texto)
	d := ui.Confirmacion(p.t("trash.purgeTitle"), p.tr.T("ui.cancel", nil), p.t("trash.purge"),
		true, cuerpo, alCancelar, alPurgar)
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	return d
}

// listaPapelera coloca la ayuda y las filas con el canalón del contenedor (canalonLista).
type listaPapelera struct {
	// ayuda es nil donde no se puede borrar del todo: las filas empiezan arriba.
	ayuda     fyne.CanvasObject
	ayudaAlto float32
	filas     []fyne.CanvasObject
	canalon   float32
	// ancho es el de las filas: su alto depende de él (los botones bajan de renglón si
	// no caben), y el desplazable pregunta el mínimo antes de colocar.
	ancho float32
}

// altoFila es lo que mide esa fila al ancho de la lista.
func (l *listaPapelera) altoFila(o fyne.CanvasObject) float32 {
	if c, es := o.(*fyne.Container); es {
		if f, es := c.Layout.(*filaPapelera); es {
			return f.alto(l.ancho)
		}
	}
	return MedidaFilaPapelera()
}

var _ fyne.Layout = (*listaPapelera)(nil)

// MargenAyuda es el `px-3 pt-3 pb-1` del `<li>` que envuelve la ayuda.
const (
	MargenAyuda float32 = 3 * 0.25 * tema.Rem
	ArribaAyuda float32 = 3 * 0.25 * tema.Rem
	DebajoAyuda float32 = 1 * 0.25 * tema.Rem
)

// principio es dónde empieza la primera fila: debajo de la ayuda, si la hay.
func (l *listaPapelera) principio() float32 {
	if l.ayuda == nil {
		return 0
	}
	return ArribaAyuda + l.ayudaAlto + DebajoAyuda
}

func (l *listaPapelera) MinSize([]fyne.CanvasObject) fyne.Size {
	alto := l.principio()
	for _, f := range l.filas {
		alto += l.altoFila(f)
	}
	return fyne.NewSize(0, alto+PieLista)
}

func (l *listaPapelera) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) > 0 {
		objs[0].Move(fyne.NewPos(0, 0))
		objs[0].Resize(t)
	}
	if l.ayuda != nil {
		izq := l.canalon + MargenAyuda
		l.ayuda.Move(fyne.NewPos(izq, ArribaAyuda))
		l.ayuda.Resize(fyne.NewSize(max(t.Width-2*izq, 0), l.ayudaAlto))
	}
	y := l.principio()
	l.ancho = max(t.Width-2*l.canalon, 0)
	for _, f := range l.filas {
		h := l.altoFila(f)
		f.Move(fyne.NewPos(l.canalon, y))
		f.Resize(fyne.NewSize(l.ancho, h))
		y += h
	}
}
