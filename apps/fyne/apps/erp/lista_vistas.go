// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/erp/catalogo"
	"git.sytue.eu/sytue/one/apps/nucleo/erp/dominio"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Cómo se mira una lista (`FiltrosLista.tsx`)
//
// La forma (tabla, tarjetas, tablero o calendario), el filtro por un campo, las vistas
// guardadas y las columnas que se ven.

// ModoLista es la forma de la lista: el `VistaModo` de la web.
type ModoLista string

// Las cuatro formas. El valor cero es la tabla.
const (
	ModoTabla      ModoLista = ""
	ModoTarjetas   ModoLista = "tarjetas"
	ModoTablero    ModoLista = "tablero"
	ModoCalendario ModoLista = "calendario"
)

// aspectoModo es el rótulo y el icono de cada forma: `MODOS_LISTA`.
var aspectoModo = map[ModoLista]struct {
	rotulo string
	icono  iconos.Icono
}{
	ModoTabla:      {"list.viewTable", iconos.Tabla},
	ModoTarjetas:   {"list.viewCards", iconos.Rejilla},
	ModoTablero:    {"board.title", iconos.Grafico},
	ModoCalendario: {"calendar.title", iconos.Calendario},
}

// modos son las formas que tiene este modelo. Lo tirado no se lleva por etapas ni por días.
func (l *Lista) modos() []ModoLista {
	out := []ModoLista{ModoTabla, ModoTarjetas}
	if ConTablero(l.Modelo) && !l.Papelera {
		out = append(out, ModoTablero)
	}
	if ConCalendario(l.Modelo) && !l.Papelera {
		out = append(out, ModoCalendario)
	}
	return out
}

// modo es la forma en que se pinta: la elegida o, si este modelo no la tiene, la tabla.
func (l *Lista) modo() ModoLista {
	if slices.Contains(l.modos(), l.Modo) {
		return l.Modo
	}
	return ModoTabla
}

// columnas son las que se ven, en el orden del catálogo.
func (l *Lista) columnas() []string { return ColumnasVisibles(l.Modelo, l.Columnas) }

// grupoVista es el selector de la forma. En el teléfono la tabla y las tarjetas son lo
// mismo: solo se elige si hay más, y sin las tarjetas.
func (l *Lista) grupoVista() *GrupoVista {
	modos := l.modos()
	muchos := len(modos) > 2
	if !l.haySM() {
		if !muchos {
			return nil
		}
		modos = slices.DeleteFunc(modos, func(m ModoLista) bool { return m == ModoTarjetas })
	}
	opciones := make([]OpcionDeVista, len(modos))
	for i, m := range modos {
		opciones[i] = OpcionDeVista{Rotulo: l.t(aspectoModo[m].rotulo), Icono: aspectoModo[m].icono}
	}
	soloIconos := muchos && l.Ventana > 0 && l.Ventana < ui.CorteLG
	return NuevoGrupoVista(l.t("list.viewOptions"), opciones, max(slices.Index(modos, l.modo()), 0), soloIconos, func(i int) {
		if l.AlModo != nil {
			l.AlModo(modos[i])
		}
	})
}

// acotar es la derecha de la fila de filtros: el filtro puesto, los botones que acotan la
// lista o la guardan y, con algo que quitar, «Restablecer vista».
func (l *Lista) acotar(ancho float32) []pieza {
	var out []pieza
	boton := func(clave string, al func()) {
		b := ui.NuevoBoton(l.t(clave), al).Con(ui.Fantasma, ui.TallaXS)
		out = append(out, piezaDe(b, b.MinSize()))
	}
	if nombre := l.nombreFiltro(); nombre != "" && l.AlQuitarFiltro != nil {
		f := NuevoFiltroPuesto(nombre, l.t("list.filterRemove", i18n.Vars{"name": nombre}), l.AlQuitarFiltro)
		m := f.MinSize()
		out = append(out, piezaDe(f, fyne.NewSize(min(m.Width, ancho), m.Height)))
	}
	if l.AlFiltro != nil {
		boton("list.filterByField", l.AlFiltro)
	}
	if l.AlVistas != nil {
		boton("views.title", l.AlVistas)
	}
	if l.AlColumnas != nil && l.modo() != ModoCalendario {
		boton("columns.title", l.AlColumnas)
	}
	if l.filtrada() && l.AlLimpiar != nil {
		boton("action.resetView", l.AlLimpiar)
	}
	return out
}

// nombreFiltro es «Cliente: Ana»; vacío, sin filtro.
func (l *Lista) nombreFiltro() string {
	for _, c := range l.Modelo.Campos {
		if c.Clave == l.Filtro.Campo {
			texto := l.Filtro.Texto
			if texto == "" {
				texto = l.Filtro.Valor
			}
			return c.Etiqueta + ": " + texto
		}
	}
	return ""
}

// FiltroPuesto es «Cliente: Ana ×»: por qué está acotada la lista, y cómo se quita.
type FiltroPuesto struct {
	ui.Pulsable
	Texto string
}

// NuevoFiltroPuesto crea la pastilla; `nombre` es lo que hace al pulsarla.
func NuevoFiltroPuesto(texto, nombre string, alQuitar func()) *FiltroPuesto {
	f := &FiltroPuesto{Texto: texto}
	f.Nombre, f.AlPulsar = nombre, alQuitar
	f.ExtendBaseWidget(f)
	return f
}

const aspaFiltro float32 = 12

// MinSize es `min-h-[24px] px-3 py-1 text-xs font-semibold` con el aspa detrás.
func (f *FiltroPuesto) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(ui.Medir(f.Texto, tema.TextoXS, ui.SemiNegrita).Width+HuecoUno+aspaFiltro+2*PildoraPX, ui.SueloTactil(AltoPildora))
}

// CreateRenderer construye fondo, texto y aspa.
func (f *FiltroPuesto) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filtroPuestoRenderer{
		f:     f,
		aro:   ui.NuevoAro(tema.Forma("radius-control"), ui.SinHueco, v).Abierto(),
		caja:  ui.NuevaCaja(tema.Color("selected", v), sinColor, tema.Forma("radius-control")),
		texto: ui.Texto(f.Texto, tema.TextoXS, ui.SemiNegrita, tema.Color("text", v)),
		aspa:  iconos.Trazo(iconos.Cerrar, aspaFiltro, "text", v),
	}
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.texto, r.aspa.Objeto())
	return r
}

type filtroPuestoRenderer struct {
	f       *FiltroPuesto
	aro     *ui.Aro
	caja    *ui.Caja
	texto   *canvas.Text
	aspa    *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *filtroPuestoRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *filtroPuestoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filtroPuestoRenderer) Destroy()                     {}

func (r *filtroPuestoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	ui.Truncar(r.texto, r.f.Texto, tema.TextoXS, ui.SemiNegrita, t.Width-2*PildoraPX-HuecoUno-aspaFiltro)
	ui.ColocarTexto(r.texto, tema.TextoXS, PildoraPX, (t.Height-tema.TextoXS.Linea)/2)
	r.aspa.Colocar(t.Width-PildoraPX-aspaFiltro, (t.Height-aspaFiltro)/2, aspaFiltro)
}

func (r *filtroPuestoRenderer) Refresh() {
	r.aro.Ver(r.f.Enfocado())
	r.aro.Pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

// --- Lo que hace la pantalla con ello ---------------------------------------------

// recuerdo lee lo guardado de un modelo; "" sin dónde guardarlo.
func (p *Pantalla) recuerdo(que, modelo string) string {
	if p.Recuerdos == nil || modelo == "" {
		return ""
	}
	return p.Recuerdos.Leer(claveRecuerdo(que, modelo))
}

// recordarEn guarda `valor` y dice si ha quedado: el almacén no avisa de que no puede, así
// que se vuelve a leer.
func (p *Pantalla) recordarEn(que, modelo string, valor any) bool {
	if p.Recuerdos == nil {
		return false
	}
	crudo, err := json.Marshal(valor)
	if err != nil {
		return false
	}
	p.Recuerdos.Poner(claveRecuerdo(que, modelo), string(crudo))
	return p.recuerdo(que, modelo) == string(crudo)
}

// engancharVistas conecta la forma de la lista y lo que la acota.
func (p *Pantalla) engancharVistas() {
	l := p.lista
	l.Afuera = p.desplazadorMain
	l.AlModo = func(m ModoLista) {
		l.Modo = m
		// El lote es de las filas marcadas, y en estas dos formas no se marcan. El tablero,
		// además, ya enseña todas las etapas: acotarlo a una no dice nada.
		if m == ModoTablero || m == ModoCalendario {
			l.Marcadas = map[string]bool{}
		}
		if m == ModoTablero {
			l.Estado = ""
		}
		p.recargar()
	}
	l.AlFiltro = p.abrirFiltro
	l.AlQuitarFiltro = func() { p.ponerFiltro(FiltroCampo{}) }
}

// prepararLista pone lo que depende de lo que la app le haya dado a la pantalla.
func (p *Pantalla) prepararLista() {
	l := p.lista
	l.AlVistas, l.AlColumnas, l.AlRecordar = nil, nil, nil
	if p.Recuerdos != nil {
		l.AlVistas, l.AlColumnas = p.abrirVistas, p.abrirColumnas
	}
	if l.Modelo.Clave == api.ERPFacturaVenta && p.svc != nil {
		l.AlRecordar = func() { p.recordarLote() }
	}
}

// pedirForma pide lo del tablero o del calendario, si es lo que se mira.
func (p *Pantalla) pedirForma() {
	switch p.lista.modo() {
	case ModoTablero:
		p.pedirTablero()
	case ModoCalendario:
		p.pedirCalendario()
	case ModoTabla, ModoTarjetas:
	}
}

// ponerFiltro acota la lista por un campo (o deja de hacerlo, con el valor cero).
func (p *Pantalla) ponerFiltro(f FiltroCampo) {
	p.lista.Filtro = f
	p.lista.Marcadas = map[string]bool{}
	p.recargar()
}

// --- «Filtrar por un campo» --------------------------------------------------------

// filtroAbierto es el diálogo: el campo elegido y su control, que es el de la ficha.
type filtroAbierto struct {
	p       *Pantalla
	campos  []Campo
	campo   Campo
	ficha   *Ficha
	repinta func()
	aplicar func()
}

// elegir cambia de campo: el control nuevo empieza vacío.
func (x *filtroAbierto) elegir(i int, f FiltroCampo) {
	x.campo = x.campos[i]
	c := x.campo
	c.Requerido = false
	if c.Tipo == api.ERPBooleano {
		// Una casilla no distingue «no» de «sin elegir».
		c.Tipo = api.ERPSeleccion
		c.Opciones = []api.ERPOpcion{
			{Valor: "true", Etiqueta: x.p.t("common.yes")}, {Valor: "false", Etiqueta: x.p.t("common.no")},
		}
	}
	x.ficha = NuevaFicha(x.p.tr, Modelo{Campos: []Campo{c}}, nil, nil, map[string]string{f.Valor: f.Texto})
	x.ficha.BuscarRelacion = x.p.buscarRelacion
	x.ficha.alRepintar = func() { x.repinta() }
	if e := x.ficha.controles[0].entrada; e != nil && e.AlTeclear == nil {
		e.AlTeclear = alIntro(func() { x.aplicar() })
	}
	if f.Valor != "" {
		x.ficha.Rellenar(map[string]any{c.Clave: valorGuardado(x.campo, f.Valor)}, nil)
	}
}

func valorDeFiltro(c Campo, valor string) (any, bool) {
	return dominio.ValorDeFiltro(catalogo.Campo{Clave: c.Clave, Tipo: c.Tipo}, valor)
}

// valorGuardado es el valor de un filtro como lo trae un registro: sus números, números.
func valorGuardado(c Campo, valor string) any {
	if v, ok := valorDeFiltro(c, valor); ok {
		if n, es := v.(int64); es {
			return float64(n)
		}
		if b, es := v.(bool); es {
			return fmt.Sprint(b)
		}
		return v
	}
	return valor
}

// filtro es lo escrito, como lo compara el servicio: el dinero en céntimos y las fechas en
// ISO. ok es falso si no es un valor de ese campo.
func (x *filtroAbierto) filtro() (FiltroCampo, bool) {
	clave := x.campo.Clave
	v, hay := ACuerpo(x.ficha.Modelo, x.ficha.Valores, time.Local)[clave]
	valor := fmt.Sprint(v)
	if !hay || strings.TrimSpace(valor) == "" {
		return FiltroCampo{}, false
	}
	limpio, ok := valorDeFiltro(x.campo, valor)
	if !ok {
		return FiltroCampo{}, false
	}
	var texto string
	switch x.campo.Tipo {
	case api.ERPRelacion:
		texto = x.ficha.Rotulos[valor]
	case api.ERPBooleano:
		texto = x.p.t("common.no")
		if valor == "true" {
			texto = x.p.t("common.yes")
		}
	default:
		if n, es := limpio.(int64); es {
			limpio = float64(n)
		}
		texto = Celda(x.campo, limpio, x.p.lista.loc, nil)
	}
	return FiltroCampo{Campo: clave, Valor: valor, Texto: texto}, true
}

func (p *Pantalla) abrirFiltro() {
	l := p.lista
	campos := camposFiltrables(l.Modelo)
	if p.lienzo == nil || len(campos) == 0 {
		return
	}
	x := &filtroAbierto{p: p, campos: campos}
	i := max(slices.IndexFunc(campos, func(c Campo) bool { return c.Clave == l.Filtro.Campo }), 0)
	x.elegir(i, l.Filtro)
	d := p.nuevoDialogoVivo(p.t("list.filterByField"), ui.DialogoSM)
	x.repinta = d.pintar
	rotulos := make([]string, len(campos))
	for i, c := range campos {
		rotulos[i] = c.Etiqueta
	}
	sel := ui.NuevoSelector(rotulos, func(i int) { x.elegir(i, FiltroCampo{}); d.pintar() })
	sel.Rotulo, sel.Elegida = p.t("list.filterField"), i
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		sel.Ancho = ancho
		return columna(tema.Espacio(3),
			ui.GrupoCampo(p.t("list.filterField"), false, sel, "", ""),
			x.ficha.cuerpoAlta(v, ancho),
			notaEn(p.t("list.filterExact"), v, ancho))
	}
	x.aplicar = func() {
		f, ok := x.filtro()
		if !ok {
			x.ficha.Errores[x.campo.Clave] = p.t("list.filterInvalid")
			d.pintar()
			return
		}
		d.Cerrar()
		p.ponerFiltro(f)
	}
	d.Pie = func() []fyne.CanvasObject {
		return []fyne.CanvasObject{
			ui.NuevoBoton(p.t("action.close"), d.Cerrar).Con(ui.Fantasma, ui.TallaMD),
			ui.NuevoBoton(p.t("list.filterApply"), x.aplicar).Con(ui.Primario, ui.TallaMD),
		}
	}
	d.abrir()
}

// --- «Vistas» ------------------------------------------------------------------------

func (p *Pantalla) abrirVistas() {
	l := p.lista
	if p.lienzo == nil || p.Recuerdos == nil {
		return
	}
	m := l.Modelo
	d := p.nuevoDialogoVivo(p.t("views.title"), ui.DialogoSM)
	fallo := false
	var guardar *ui.Boton
	nombre := ui.NuevaEntrada("")
	nombre.Rotulo = p.t("views.name")
	poner := func(vs []VistaGuardada) {
		if vs == nil {
			vs = []VistaGuardada{} // «[]», no «null»
		}
		fallo = !p.recordarEn("vistas", m.Clave, vs)
	}
	apuntar := func() {
		n := strings.TrimSpace(nombre.Texto())
		if n == "" {
			return
		}
		if letras := []rune(n); len(letras) > 60 { // el `maxLength` de la web
			n = strings.TrimSpace(string(letras[:60]))
		}
		poner(ConVista(VistasDe(p.recuerdo("vistas", m.Clave)), VistaGuardada{
			Nombre: n, Q: l.Busqueda, Estado: l.Estado, Orden: l.Orden.Campo, Asc: l.Orden.Asc, Filtro: l.Filtro,
		}))
		if !fallo {
			nombre.PonerTexto("")
		}
		d.pintar()
	}
	nombre.AlCambiar(func(s string) {
		if guardar != nil {
			guardar.Inerte = strings.TrimSpace(s) == ""
			guardar.Refresh()
		}
	})
	nombre.AlTeclear = alIntro(apuntar)
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		vistas := VistasDe(p.recuerdo("vistas", m.Clave))
		var hijos []fyne.CanvasObject
		if len(vistas) == 0 {
			x := ui.NuevoVacio(p.t("views.empty"), "")
			x.Compacto = true
			hijos = append(hijos, x)
		} else {
			filas := make([]fyne.CanvasObject, 0, len(vistas))
			for _, g := range vistas {
				borrar := ui.NuevoBotonIcono(iconos.Papelera, p.t("views.delete", i18n.Vars{"name": g.Nombre}), func() {
					poner(slices.DeleteFunc(slices.Clone(vistas), func(o VistaGuardada) bool { return o.Nombre == g.Nombre }))
					d.pintar()
				})
				borrar.Lado = ui.SueloTactil(ui.LadoIconoSM)
				filas = append(filas, extremos(ancho, func(libre float32) fyne.CanvasObject {
					return ui.NuevaFilaPulsable(g.Nombre,
						parrafoEn(g.Nombre, tema.TextoSM, ui.Normal, "text", v, libre-2*tema.Espacio(2)),
						func() { d.Cerrar(); p.aplicarVista(g) })
				}, borrar))
			}
			hijos = append(hijos, listaConFiletes(v, filas...))
		}
		guardar = ui.NuevoBoton(p.t("action.save"), apuntar).Con(ui.Secundario, ui.TallaMD)
		guardar.Inerte = strings.TrimSpace(nombre.Texto()) == ""
		filete := canvas.NewRectangle(tema.Color("border", v))
		filete.SetMinSize(fyne.NewSize(0, tema.Borde))
		campo := ui.GrupoCampo(p.t("views.name"), false, nombre, "", "")
		hijos = append(hijos, filete,
			container.New(campoYBoton{Hueco: HuecoCabecera, Boton: guardar.MinSize()}, campo, guardar),
			notaEn(p.t("views.hint"), v, ancho))
		if fallo {
			hijos = append(hijos, avisoEn(p.t("views.notSaved"), ui.AyudaPeligro, ancho))
		}
		return columna(tema.Espacio(4), hijos...)
	}
	d.Pie = func() []fyne.CanvasObject {
		return []fyne.CanvasObject{ui.NuevoBoton(p.t("action.close"), d.Cerrar).Con(ui.Primario, ui.TallaMD)}
	}
	d.abrir()
}

// campoYBoton es un campo que crece y su botón detrás, alineados por abajo (`items-end`).
type campoYBoton struct {
	Hueco float32
	Boton fyne.Size
}

func (c campoYBoton) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, max(objs[0].MinSize().Height, c.Boton.Height))
}

func (c campoYBoton) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.Position{})
	objs[0].Resize(fyne.NewSize(max(t.Width-c.Hueco-c.Boton.Width, 0), t.Height))
	objs[1].Resize(c.Boton)
	objs[1].Move(fyne.NewPos(t.Width-c.Boton.Width, t.Height-c.Boton.Height))
}

// aplicarVista deja la lista como en la vista guardada, con lo que hoy existe del catálogo.
func (p *Pantalla) aplicarVista(g VistaGuardada) {
	l := p.lista
	g = VistaAplicable(g, l.Modelo)
	p.pararEspera()
	l.Busqueda, l.Estado, l.Papelera, l.Filtro = g.Q, g.Estado, false, g.Filtro
	l.Orden = Orden{Campo: g.Orden, Asc: g.Asc}
	l.Marcadas = map[string]bool{}
	if g.Estado != "" && l.Modo == ModoTablero {
		l.Modo = ModoTabla // el tablero no se acota a una etapa
	}
	l.buscador.PonerTexto(g.Q)
	p.recargar()
}

// --- «Columnas» ----------------------------------------------------------------------

func (p *Pantalla) abrirColumnas() {
	l := p.lista
	if p.lienzo == nil || p.Recuerdos == nil {
		return
	}
	m := l.Modelo
	d := p.nuevoDialogoVivo(p.t("columns.title"), ui.DialogoSM)
	fallo := false
	poner := func(cs []string) {
		if cs == nil {
			cs = []string{}
		}
		l.Columnas = cs
		fallo = !p.recordarEn("columnas", m.Clave, cs)
		p.Repintar()
		d.pintar()
	}
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		visibles := l.columnas()
		cols, w := 1, ancho
		if p.Ventana.Width >= ui.CorteSM {
			cols, w = 2, (ancho-tema.Espacio(1))/2
		}
		filas, fila := []fyne.CanvasObject{}, make([]fyne.CanvasObject, 0, cols)
		for _, c := range ColumnasPosibles(m) {
			puesta := slices.Contains(visibles, c)
			k := ui.NuevaCasilla(l.rotuloColumna(c), func(si bool) {
				if si {
					poner(append(slices.Clone(visibles), c))
					return
				}
				poner(slices.DeleteFunc(slices.Clone(visibles), func(x string) bool { return x == c }))
			})
			k.Escalon, k.Marcada, k.AnchoEtiqueta = tema.TextoSM, puesta, max(w-2*tema.Rem, 0)
			if puesta && len(visibles) == 1 {
				k.Disable() // la última no se quita: una tabla sin columnas no es una lista
			}
			fila = append(fila, ui.AlAncho(w, container.New(ui.Margen{Arr: tema.Espacio(1), Abj: tema.Espacio(1)}, k)))
			if len(fila) == cols {
				filas, fila = append(filas, container.New(ui.Fila{Hueco: tema.Espacio(1)}, fila...)), make([]fyne.CanvasObject, 0, cols)
			}
		}
		if len(fila) > 0 {
			filas = append(filas, container.New(ui.Fila{Hueco: tema.Espacio(1)}, fila...))
		}
		hijos := []fyne.CanvasObject{columna(0, filas...), notaEn(p.t("views.hint"), v, ancho)}
		if fallo {
			hijos = append(hijos, avisoEn(p.t("views.notSaved"), ui.AyudaPeligro, ancho))
		}
		return columna(tema.Espacio(3), hijos...)
	}
	d.Pie = func() []fyne.CanvasObject {
		return []fyne.CanvasObject{
			ui.NuevoBoton(p.t("columns.reset"), func() { poner(nil) }).Con(ui.Fantasma, ui.TallaMD),
			ui.NuevoBoton(p.t("action.close"), d.Cerrar).Con(ui.Primario, ui.TallaMD),
		}
	}
	d.abrir()
}

// rotuloColumna es cómo se llama una columna.
func (l *Lista) rotuloColumna(clave string) string {
	switch clave {
	case "ref":
		return l.t("ledger.reference")
	case "estado":
		return l.t("list.status")
	}
	for _, c := range l.Modelo.Campos {
		if c.Clave == clave {
			return c.Etiqueta
		}
	}
	return clave
}
