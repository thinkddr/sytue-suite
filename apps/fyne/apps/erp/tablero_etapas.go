// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"image/color"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Una lista vista por etapas (`TableroEtapas.tsx`)
//
// Una columna por estado del modelo y una tarjeta por registro. Solo para lo que se empuja
// de una etapa a la siguiente sin más consecuencia: cambiar el estado de una factura asienta
// o anula, y eso no se hace soltando una tarjeta donde no era.
//
// Se mueve arrastrando el asa o, sin arrastrar (WCAG 2.5.7), desde el menú «⋯» de la
// tarjeta. La tarjeta se mueve ya; si el servicio no deja, vuelve a su sitio y se dice por
// qué. Cada columna pide lo suyo y dice cuántas de cuántas enseña.

// modelosTablero son los que se llevan por etapas: `MODELOS_TABLERO`.
var modelosTablero = []string{"oportunidad", "ticket", "tarea", "candidato"}

// ConTablero dice si el modelo tiene vista de tablero.
func ConTablero(m Modelo) bool {
	return slices.Contains(modelosTablero, m.Clave) && !m.Contable && len(m.Estados) > 1
}

// anchoEtapa es el `w-72` de una columna y margenEtapa el `p-3` de la columna.
const (
	anchoEtapa  float32 = 18 * tema.Rem
	margenEtapa float32 = 3 * 0.25 * tema.Rem
	margenFicha float32 = 2 * 0.25 * tema.Rem
)

// columnaEtapa es lo traído de una etapa. siguiente es el cursor de lo que falta; vacío,
// están todas.
type columnaEtapa struct {
	registros []Registro
	siguiente string
}

// TableroEtapas es el estado del tablero del modelo abierto.
type TableroEtapas struct {
	// clave es la lista de la que es (lo que la acota): si cambia, se vuelve a pedir.
	clave string
	// columnas es lo de cada estado; nil, todavía no ha llegado.
	columnas  map[string]*columnaEtapa
	etiquetas map[string]string
	// Fallo es lo que se dice encima: no se ha podido leer, o la tarjeta que ha vuelto.
	Fallo string
	// ocupado es la tarjeta que se está moviendo o la columna que pide más.
	ocupado string

	AlMover func(r Registro, a string)
	AlMas   func(estado string)

	// lado es el MISMO desplazador de una pintada a otra: uno nuevo volvía a la primera
	// columna cada vez que se movía una tarjeta.
	lado   *ui.DesplazaLado
	Afuera func() Desplazador
}

// llevar pasa la tarjeta de columna, sin preguntar a nadie: arriba del todo en `a`.
func (t *TableroEtapas) llevar(r Registro, a string) {
	for estado, c := range t.columnas {
		c.registros = slices.DeleteFunc(slices.Clone(c.registros), func(x Registro) bool { return x.ID == r.ID })
		if estado == a {
			r.Estado = a
			c.registros = append([]Registro{r}, c.registros...)
		}
	}
}

// cuenta es lo que dice la cabecera de una columna: «50 / 120» y no «50», porque lo que
// no se ha traído también está en esa etapa; sin saber cuántas son, «50+».
func (c *columnaEtapa) cuenta(estado string, porEstado map[string]int) string {
	n := len(c.registros)
	total, hay := n, true
	if c.siguiente != "" {
		total, hay = porEstado[estado]
	}
	switch {
	case !hay:
		return strconv.Itoa(n) + "+"
	case total > n:
		return strconv.Itoa(n) + " / " + strconv.Itoa(total)
	}
	return strconv.Itoa(n)
}

// Objeto pinta las columnas de `l` a `ancho`, con el alto que ocupan.
func (t *TableroEtapas) Objeto(l *Lista, v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	var hijos []fyne.CanvasObject
	if t.Fallo != "" {
		hijos = append(hijos, avisoEn(t.Fallo, ui.AyudaPeligro, ancho))
	}
	if t.columnas != nil || t.Fallo == "" {
		hijos = append(hijos, t.columnasEn(l, v))
	}
	o := columna(HuecoCabeceraFila, hijos...)
	return o, ui.AltoA(o, ancho)
}

func (t *TableroEtapas) columnasEn(l *Lista, v tema.Variante) fyne.CanvasObject {
	w := anchoEtapa
	// Por debajo de sm, la columna siguiente asoma: `max-sm:w-[min(82vw,18rem)]`.
	if !l.haySM() {
		w = min(anchoEtapa, l.Ventana*0.82)
	}
	estados := l.Modelo.Estados
	columnas := make([]fyne.CanvasObject, len(estados))
	if t.columnas == nil {
		b := ui.NuevosBloquesEsqueleto()
		for i := range estados {
			columnas[i] = b.BloqueFijo(w, 12*tema.Rem)
		}
		return b.Con(t.desplazar(container.New(ui.Fila{Hueco: SeparaBloques}, columnas...)))
	}
	arr := &arrastreEtapas{t: t, columnas: columnas, aros: make([]*canvas.Rectangle, len(estados)), l: l}
	// `bg-bg-subtle/50`: el gris a medias.
	fondo := tema.Color("bg-subtle", v)
	fondo.A /= 2
	dentro := w - 2*margenEtapa - 2*tema.Borde
	for i, e := range estados {
		col := t.columnas[e.Valor]
		if col == nil {
			col = &columnaEtapa{}
		}
		cuenta := ui.NuevoRotulo(col.cuenta(e.Valor, l.PorEstado), tema.TextoXS, ui.Medio, "text-muted")
		partes := []fyne.CanvasObject{container.New(ui.FilaAuto{Hueco: HuecoCabecera, Derecha: 1},
			ui.NuevaInsignia(e.Etiqueta, tonosEstado[Tono(e.Valor)]), cuenta)}
		if len(col.registros) == 0 {
			partes = append(partes, etapaVacia(l.t("board.empty")))
		} else {
			tarjetas := make([]fyne.CanvasObject, 0, len(col.registros))
			for _, r := range col.registros {
				tarjetas = append(tarjetas, t.tarjeta(l, v, r, i, arr, dentro))
			}
			partes = append(partes, columna(HuecoCabecera, tarjetas...))
		}
		if col.siguiente != "" {
			estado := e.Valor
			mas := ui.NuevoBoton(l.t("action.more"), func() { t.AlMas(estado) }).Con(ui.Fantasma, ui.TallaSM)
			mas.Cargando = t.ocupado == estado
			partes = append(partes, container.New(ui.Fila{}, mas))
		}
		arr.aros[i] = aroDeEtapa(v)
		columnas[i] = ui.AlAncho(w, container.New(encimaDe{},
			cajaCon(fondo, tema.RadioLG, margenEtapa, v, columna(HuecoCabeceraFila, partes...)), arr.aros[i]))
	}
	// Las columnas, todas del alto de la más larga: se suelta en cualquier punto de ellas.
	fila := container.New(filaIgualada{Hueco: SeparaBloques}, columnas...)
	lado := t.desplazar(container.New(ui.Margen{Abj: tema.Espacio(2)}, fila))
	return lado
}

// desplazar mete `o` en el desplazador de siempre.
func (t *TableroEtapas) desplazar(o fyne.CanvasObject) fyne.CanvasObject {
	if t.lado == nil {
		t.lado = nuevoDesplazaLado(o, 0, func() Desplazador {
			if t.Afuera == nil {
				return nil
			}
			return t.Afuera()
		})
	}
	t.lado.Contenido = o
	t.lado.Refresh()
	return t.lado
}

// filaIgualada es `flex items-stretch gap-4`: los hijos en fila, todos del alto del mayor.
type filaIgualada struct{ Hueco float32 }

func (f filaIgualada) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var t fyne.Size
	for i, o := range objs {
		m := o.MinSize()
		if i > 0 {
			t.Width += f.Hueco
		}
		t.Width += m.Width
		t.Height = max(t.Height, m.Height, 12*tema.Rem) // `min-h-48`
	}
	return t
}

func (f filaIgualada) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	x := float32(0)
	for _, o := range objs {
		w := o.MinSize().Width
		o.Move(fyne.NewPos(x, 0))
		o.Resize(fyne.NewSize(w, t.Height))
		x += w + f.Hueco
	}
}

// etapaVacia es el recuadro discontinuo de una columna sin tarjetas.
func etapaVacia(texto string) fyne.CanvasObject {
	return container.New(encimaDe{}, ui.NuevoBordeDiscontinuo(tema.Borde, tema.RadioMD, "border"),
		container.New(ui.Margen{Izq: margenEtapa, Arr: 2 * margenEtapa, Der: margenEtapa, Abj: 2 * margenEtapa},
			container.NewCenter(ui.NuevoRotulo(texto, tema.TextoXS, ui.Normal, "text-muted"))))
}

// tarjeta es un registro: su nombre, que lo abre, el menú «⋯» con las otras etapas y tres
// campos de los que enseña la lista.
func (t *TableroEtapas) tarjeta(l *Lista, v tema.Variante, r Registro, actual int, arr *arrastreEtapas, ancho float32) fyne.CanvasObject {
	nombre := NombreDe(r)
	dentro := ancho - 2*margenFicha - 2*tema.Borde
	abrir := func() {
		if l.AlAbrir != nil {
			l.AlAbrir(r)
		}
	}
	libre := dentro
	// El asa, el título y el menú; quien solo lee ve el título.
	fila := make([]fyne.CanvasObject, 0, 3)
	var menu *ui.BotonIcono
	if !l.SoloLectura {
		rotulo := l.t("board.moveCard", i18n.Vars{"name": nombre})
		menu = ui.NuevoBotonIcono(iconos.Puntos, rotulo, func() {
			m := ui.NuevoMenu(t.destinos(l, r, actual)...)
			m.Rotulo, m.AlInicio = rotulo, false
			m.Mostrar(menu)
		})
		menu.Lado = ui.SueloTactil(ui.LadoIconoSM)
		// Pulsar el asa sin arrastrar abre el mismo menú.
		asa := arr.asa(r, actual, rotulo)
		asa.AlPulsar = menu.AlPulsar
		libre -= menu.MinSize().Width + asa.MinSize().Width + 2*tema.Espacio(1)
		fila = append(fila, asa)
	}
	titulo := ui.NuevaFilaPulsable(nombre, parrafoEn(nombre, tema.TextoSM, ui.SemiNegrita, "text", v, max(libre, 0)), abrir)
	titulo.SinRelleno = true
	titulo.AltoMinimo = ui.SueloTactil(2 * tema.Rem)
	fila = append(fila, ui.AlAncho(max(libre, 0), titulo))
	if menu != nil {
		fila = append(fila, menu)
	}
	partes := []fyne.CanvasObject{container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: len(fila)}, fila...)}
	puestas := 0
	for _, x := range l.paresCon(r, 0, t.etiquetas) {
		if x.valor == nombre || puestas == 3 {
			continue
		}
		puestas++
		rot := x.rotulo[:len(x.rotulo)-1] // sin los dos puntos: aquí van en dos columnas
		wr := min(ui.Medir(rot, tema.TextoXS, ui.Normal).Width, dentro/2)
		rotulo := ui.NuevoParrafo(rot, tema.TextoXS, ui.Normal, "text-muted", v).A(wr).Recortado(1)
		wv := min(ui.Medir(x.valor, tema.TextoXS, ui.Normal).Width+HolguraReparto, dentro-wr-HuecoCabecera)
		valor := ui.NuevoParrafo(x.valor, tema.TextoXS, ui.Normal, "text", v).A(wv).Recortado(1)
		partes = append(partes, container.New(ui.FilaAuto{Hueco: HuecoCabecera, Derecha: 1},
			ui.AlAncho(wr, rotulo), ui.AlAncho(wv, valor)))
	}
	return cajaCon(tema.Color("surface", v), tema.RadioMD, margenFicha, v, columna(tema.Espacio(1), partes...))
}

// destinos son las otras etapas, para el menú de la tarjeta. Se arman en cada apertura: un
// elemento recuerda el menú en el que va.
func (t *TableroEtapas) destinos(l *Lista, r Registro, actual int) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	for i, e := range l.Modelo.Estados {
		if i != actual {
			out = append(out, ui.NuevoElementoMenu(l.t("form.moveTo", i18n.Vars{"state": e.Etiqueta}), iconos.ChevronDerecha,
				func() { t.AlMover(r, e.Valor) }))
		}
	}
	return out
}

// aroDeEtapa es el recuadro de la columna sobre la que se arrastra una tarjeta.
func aroDeEtapa(v tema.Variante) *canvas.Rectangle {
	aro := canvas.NewRectangle(color.NRGBA{})
	aro.StrokeColor, aro.StrokeWidth, aro.CornerRadius = tema.Color("indicator", v), tema.AnilloFoco, tema.RadioLG
	aro.Hide()
	return aro
}

// arrastreEtapas es el arrastre de una tarjeta entre columnas, el de Sytue Bases.
type arrastreEtapas struct {
	t        *TableroEtapas
	l        *Lista
	columnas []fyne.CanvasObject
	aros     []*canvas.Rectangle
	scroll   ui.AutoScrollArrastre
}

func (a *arrastreEtapas) destino(pos fyne.Position) int {
	if !contienePunto(a.t.lado, pos) {
		return -1
	}
	return slices.IndexFunc(a.columnas, func(o fyne.CanvasObject) bool { return contienePunto(o, pos) })
}

func contienePunto(o fyne.CanvasObject, pos fyne.Position) bool {
	p := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
	t := o.Size()
	return pos.X >= p.X && pos.Y >= p.Y && pos.X < p.X+t.Width && pos.Y < p.Y+t.Height
}

// marcar enciende el recuadro de la columna de debajo; -1, ninguno.
func (a *arrastreEtapas) marcar(destino, actual int) {
	for i, aro := range a.aros {
		aro.Hidden = i != destino || i == actual
		aro.Refresh()
	}
}

func (a *arrastreEtapas) asa(r Registro, actual int, rotulo string) *ui.AsaArrastre {
	asa := ui.NuevaAsaArrastre(rotulo)
	asa.Puede = func() bool { return a.t.ocupado == "" && !a.l.SoloLectura }
	asa.AlArrastrar = func(pos fyne.Position) {
		a.marcar(a.destino(pos), actual)
		a.scroll.Actualizar(a.t.lado, pos, func(dx, dy float32) {
			a.t.lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-dx, 0)})
			if a.t.Afuera != nil {
				if s := a.t.Afuera(); s != nil {
					s.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -dy)})
				}
			}
			a.marcar(a.destino(pos), actual)
		})
	}
	soltar := func() { a.scroll.Parar(); a.marcar(-1, actual) }
	asa.AlCancelar = soltar
	asa.AlSoltar = func(pos fyne.Position) {
		destino := a.destino(pos)
		soltar()
		if destino >= 0 && destino != actual {
			a.t.AlMover(r, a.l.Modelo.Estados[destino].Valor)
		}
	}
	return asa
}

// --- Lo que habla con el servicio -------------------------------------------------

// pedirTablero lee la primera página de cada etapa de lo que acota la lista.
func (p *Pantalla) pedirTablero() {
	l := p.lista
	clave := l.clave()
	t := l.Tablero
	if t == nil || t.clave != clave {
		t = &TableroEtapas{clave: clave}
		t.Afuera = p.desplazadorMain
		t.AlMover = func(r Registro, a string) { p.moverEtapa(t, r, a) }
		t.AlMas = func(e string) { p.masEtapa(t, e) }
		if l.Tablero != nil {
			t.lado = l.Tablero.lado
		}
		l.Tablero = t
	}
	if p.svc == nil {
		return
	}
	modelo, f, estados := l.Modelo.Clave, l.filtro(""), l.Modelo.Estados
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		cols, etiquetas := map[string]*columnaEtapa{}, map[string]string{}
		var fallo error
		for _, e := range estados {
			f.Estado = e.Valor
			pag, err := p.svc.ListarCon(ctx, modelo, f)
			if err != nil {
				fallo = err
				break
			}
			cols[e.Valor] = &columnaEtapa{registros: pag.Registros, siguiente: pag.Siguiente}
			for k, v := range pag.Etiquetas {
				etiquetas[k] = v
			}
		}
		enHilo(func() {
			if l.Tablero != t || l.clave() != clave {
				return
			}
			if fallo != nil {
				t.Fallo = MensajeDeError(fallo, p.tr)
			} else {
				t.columnas, t.etiquetas, t.Fallo = cols, etiquetas, ""
			}
			p.Repintar()
		})
	})
}

// masEtapa pide la página siguiente de una columna.
func (p *Pantalla) masEtapa(t *TableroEtapas, estado string) {
	c := t.columnas[estado]
	if p.svc == nil || c == nil || c.siguiente == "" || t.ocupado != "" {
		return
	}
	l := p.lista
	t.ocupado = estado
	p.Repintar()
	modelo, f := l.Modelo.Clave, l.filtro(c.siguiente)
	f.Estado = estado
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		pag, err := p.svc.ListarCon(ctx, modelo, f)
		enHilo(func() {
			t.ocupado = ""
			switch {
			case l.Tablero != t:
				return
			case err != nil:
				t.Fallo = MensajeDeError(err, p.tr)
			case t.columnas[estado] == c && c.siguiente == f.Cursor:
				for _, r := range pag.Registros {
					if !slices.ContainsFunc(c.registros, func(x Registro) bool { return x.ID == r.ID }) {
						c.registros = append(c.registros, r)
					}
				}
				c.siguiente = pag.Siguiente
				for k, v := range pag.Etiquetas {
					t.etiquetas[k] = v
				}
			}
			p.Repintar()
		})
	})
}

// moverEtapa cambia la etapa de una tarjeta. Se mueve ya y, si el servicio no deja, vuelve
// a su sitio y se dice por qué: una tarjeta que salta sola parece un error.
func (p *Pantalla) moverEtapa(t *TableroEtapas, r Registro, a string) {
	l := p.lista
	de := r.Estado
	if p.svc == nil || de == a || t.ocupado != "" || l.SoloLectura {
		return
	}
	t.ocupado, t.Fallo = r.ID, ""
	t.llevar(r, a)
	p.Repintar()
	m := l.Modelo
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		_, err := p.svc.CambiarEstado(ctx, m.Clave, r.ID, a)
		enHilo(func() {
			t.ocupado = ""
			if err != nil {
				t.llevar(r, de)
				t.Fallo = p.t("board.returned", i18n.Vars{
					"name": NombreDe(r), "state": RotuloEstado(m, de), "reason": MensajeDeError(err, p.tr),
				})
				p.Repintar()
				return
			}
			p.avisar(ui.AvisoExito, p.t("board.moved", i18n.Vars{"name": NombreDe(r), "state": RotuloEstado(m, a)}))
			// Los recuentos ya no son los de antes; las columnas sí, y releerlas perdería lo
			// que se había pedido con «Ver más».
			p.revision++
			p.olvidar(m.Clave)
			if l.Tablero == t {
				p.pedirEstadisticas()
			}
			p.Repintar()
		})
	})
}
