// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El panel lateral del editor de dibujo: las capas, los objetos de la activa, las propiedades
// de lo elegido (o del lienzo, o del lápiz) y el formulario para comentarlo.

// seccionDibujo es una de ellas. Solo se rehace si cambia lo que enseña (`clave`); si no, sus
// piezas se ponen al día: rehacerla mientras se pasa de un campo a otro con el tabulador
// dejaría el foco en un campo que ya no está.
type seccionDibujo struct {
	caja  *fyne.Container
	clave string
	poner []func()
}

func nuevaSeccionDibujo() *seccionDibujo {
	return &seccionDibujo{caja: container.New(ui.Columna{Hueco: tema.Espacio(1)})}
}

// alDia la rehace con `hacer` si su clave ha cambiado, o pone al día lo que ya tiene.
func (s *seccionDibujo) alDia(clave string, hacer func() []fyne.CanvasObject) {
	if clave != s.clave || len(s.caja.Objects) == 0 {
		s.clave, s.poner = clave, nil
		s.caja.Objects = hacer()
		s.caja.Refresh()
	}
	for _, f := range s.poner {
		f()
	}
}

// panelDibujo son las tres, y el formulario para comentar.
type panelDibujo struct {
	ed                      *editorDibujo
	capas, objetos, propias *seccionDibujo
	comentario              *comentarDibujo // nil si aún no se puede comentar
	todo                    *fyne.Container
	// sinSoltar es lo escrito en un campo que aún no se ha aplicado.
	sinSoltar func()
}

func nuevoPanelDibujo(ed *editorDibujo) *panelDibujo {
	p := &panelDibujo{ed: ed, capas: nuevaSeccionDibujo(), objetos: nuevaSeccionDibujo(), propias: nuevaSeccionDibujo()}
	p.propias.caja.Layout = ui.Columna{Hueco: tema.Espacio(2)}
	p.todo = container.New(ui.Columna{Hueco: tema.Espacio(3)}, p.capas.caja, p.objetos.caja, p.propias.caja)
	if ed.comentar != nil {
		p.comentario = nuevoComentarDibujo(p)
		p.todo.Add(p.comentario.caja)
	}
	return p
}

// soltar aplica lo que se esté escribiendo en un campo, como al salir de él.
func (p *panelDibujo) soltar() {
	if f := p.sinSoltar; f != nil {
		p.sinSoltar = nil
		f()
	}
}

func (p *panelDibujo) alDia() {
	d := p.ed.d
	e := d.escena()

	claves := make([]string, 0, len(e.Capas))
	for _, c := range e.Capas {
		claves = append(claves, c.ID)
	}
	p.capas.alDia(strings.Join(claves, " "), p.filasCapas)

	claves = claves[:0]
	if c := e.CapaDe(d.capa); c != nil {
		for _, n := range c.Nodos {
			claves = append(claves, n.ID)
		}
	}
	p.objetos.alDia(strings.Join(claves, " "), p.filasObjetos)

	v, uno := d.unico()
	switch {
	case d.herr == herrLapiz:
		p.propias.alDia("lapiz", p.camposLapiz)
	case uno:
		p.propias.alDia("nodo "+v.Nodo.ID, func() []fyne.CanvasObject { return p.camposNodo(v.Nodo) })
	default:
		p.propias.alDia("lienzo", p.camposLienzo)
	}
	if p.comentario != nil {
		p.comentario.alDia()
	}
}

// ---- las piezas ----

func (p *panelDibujo) t(clave string, vars ...i18n.Vars) string {
	return p.ed.c.Traducir(clave, vars...)
}

func tituloSeccion(texto string) *ui.Rotulo {
	return ui.NuevoRotulo(texto, tema.TextoSM, ui.SemiNegrita, "text")
}

// botonFila es uno de los botones-icono de una capa; el rótulo lo pone quien la rellena.
func (p *panelDibujo) botonFila(i iconos.Ed, fn func()) *editor.BotonCinta {
	b := editor.NuevoBotonCinta(i, "", func() { p.ed.hacer(fn) })
	b.LadoMin, b.LadoGlifo = tema.Espacio(8), 14
	b.Glifo = iconos.TrazoEd(i, b.LadoGlifo, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	return b
}

// campo es uno de texto que se aplica al salir de él o con Intro: cada valor es un paso del
// historial, no cada letra. `valor` es el actual, y `aplicar` el que se ha escrito.
func (p *panelDibujo) campo(s *seccionDibujo, rotulo, marca string, valor func() string, aplicar func(string)) *ui.Entrada {
	e := ui.NuevaEntrada(marca)
	if !ui.EsTactil() {
		e.Con(ui.CampoSM)
	}
	e.Rotulo = rotulo
	e.PonerTexto(valor())
	poniendo := false
	poner := func() {
		if v := valor(); e.Texto() != v {
			poniendo = true
			e.PonerTexto(v)
			poniendo = false
		}
	}
	enviar := func() {
		p.sinSoltar = nil
		if t := e.Texto(); t != valor() {
			aplicar(t)
			poner() // lo que no valía, o lo que se ha ajustado
			p.ed.cambio()
		}
	}
	e.AlCambiar(func(string) {
		if !poniendo {
			p.sinSoltar = enviar
		}
	})
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		enviar()
		return true
	}
	e.AlEnfocar = func(dentro bool) {
		if !dentro && p.sinSoltar != nil {
			enviar()
		}
	}
	s.poner = append(s.poner, poner)
	return e
}

// numero es un campo de cifras; lo que no lo es deja el valor como estaba.
func (p *panelDibujo) numero(s *seccionDibujo, clave string, valor func() float64, aplicar func(float64)) (*ui.Entrada, fyne.CanvasObject) {
	e := p.campo(s, p.t(clave), "", func() string { return cifraExacta(valor()) }, func(t string) {
		if v, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(t), ",", ".", 1), 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			aplicar(v)
		}
	})
	return e, ui.GrupoCampo(p.t(clave), false, e, "", "")
}

func cifraExacta(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func (p *panelDibujo) texto(s *seccionDibujo, clave, marca string, valor func() string, aplicar func(string)) fyne.CanvasObject {
	return ui.GrupoCampo(p.t(clave), false, p.campo(s, p.t(clave), marca, valor, aplicar), "", "")
}

// color es la muestra con su botón «Automático», que quita el color fijo: vuelve a ser la
// tinta del tema.
func (p *panelDibujo) color(s *seccionDibujo, clave string, valor func() string, aplicar func(string)) fyne.CanvasObject {
	rotulo := p.t(clave)
	m := editor.NuevaMuestraCinta(p.ed.c, iconos.EdNinguno, rotulo, "", nil, func(v string) {
		p.ed.hacer(func() { aplicar(strings.ToLower(v)) })
	})
	m.Degradados = clave == "shape.fill"
	auto := editor.NuevoBotonPequeno(p.t("drawing.prop.auto"), func() { p.ed.hacer(func() { aplicar("") }) })
	auto.SinBorde, auto.Nombre = true, rotulo+": "+auto.Texto
	s.poner = append(s.poner, func() {
		v := valor()
		m.Color, auto.Inerte = v, v == ""
		if v == "" {
			m.Color = "#000000" // el del `<input type="color">` sin valor
		}
		m.Refresh()
		auto.Refresh()
	})
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, tituloSeccion(rotulo), container.New(ui.Fila{Hueco: tema.Espacio(1)}, m, auto))
}

func dosColumnas(piezas ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(2)}, piezas...)
}

// ---- las capas ----

func (p *panelDibujo) filasCapas() []fyne.CanvasObject {
	d := p.ed.d
	nueva := editor.NuevoBotonPequeno(p.t("drawing.layer.add"), func() { p.ed.hacer(d.capaNueva) })
	nueva.SinBorde, nueva.Alto = true, ui.SueloTactil(tema.Espacio(8))
	nueva.Glifo = iconos.TrazoEd(iconos.EdMas, 14, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	filas := []fyne.CanvasObject{container.New(filaAcciones{}, tituloSeccion(p.t("drawing.layers")), nueva)}
	capas := d.escena().Capas
	for i, c := range slices.Backward(capas) { // la de más arriba, la primera
		filas = append(filas, p.filaCapa(c.ID, i, len(capas)))
	}
	return filas
}

func (p *panelDibujo) filaCapa(id string, i, total int) fyne.CanvasObject {
	d, s := p.ed.d, p.capas
	capa := func() *escena.Capa {
		if c := d.escena().CapaDe(id); c != nil {
			return c
		}
		return &escena.Capa{ID: id}
	}
	activa := p.botonFila(iconos.EdTic, func() { d.capa = id })
	nombre := p.campo(s, p.t("drawing.layer.name", i18n.Vars{"n": i + 1}), "", func() string { return capa().Nombre }, func(v string) {
		if v = strings.TrimSpace(v); v == "" {
			v = d.nombreCapa(i + 1)
		}
		if v != capa().Nombre {
			d.cambiarCapa(id, func(c *escena.Capa) { c.Nombre = v })
		}
	})
	ver := p.botonFila(iconos.EdEye, func() { d.cambiarCapa(id, func(c *escena.Capa) { c.Visible = !c.Visible }) })
	bloquear := p.botonFila(iconos.EdCandado, func() { d.cambiarCapa(id, func(c *escena.Capa) { c.Bloqueada = !c.Bloqueada }) })
	subir := p.botonFila(iconos.EdChevronArriba, func() { d.ordenarCapa(id, escena.Adelante) })
	bajar := p.botonFila(iconos.EdChevronAbajo, func() { d.ordenarCapa(id, escena.Atras) })
	quitar := p.botonFila(iconos.EdCerrar, func() { d.borrarCapa(id) })
	subir.Inerte, bajar.Inerte, quitar.Inerte = i == total-1, i == 0, total < 2
	s.poner = append(s.poner, func() {
		c := capa()
		n := i18n.Vars{"name": c.Nombre}
		activa.Activo, bloquear.Activo = id == d.capa, c.Bloqueada
		ver.TintaReposo = "text-muted"
		if c.Visible {
			ver.TintaReposo = "text"
		}
		for b, clave := range map[*editor.BotonCinta]string{
			activa: "active", ver: "show", bloquear: "lock", subir: "up", bajar: "down", quitar: "delete",
		} {
			b.Rotulo = p.t("drawing.layer."+clave, n)
			b.Refresh()
		}
	})
	return container.New(&filaEstirada{hueco: tema.Espacio(1), estira: 1}, activa, nombre, ver, bloquear, subir, bajar, quitar)
}

// ---- los objetos ----

// altoObjetos es el `max-h-40` de la lista.
var altoObjetos = tema.Espacio(40)

func (p *panelDibujo) filasObjetos() []fyne.CanvasObject {
	d, s := p.ed.d, p.objetos
	titulo := tituloSeccion(p.t("drawing.objects"))
	c := d.escena().CapaDe(d.capa)
	if c == nil || len(c.Nodos) == 0 {
		return []fyne.CanvasObject{titulo, ui.NuevoParrafo(p.t("drawing.empty"), tema.TextoXS, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))}
	}
	filas := make([]fyne.CanvasObject, 0, len(c.Nodos))
	for _, n := range slices.Backward(c.Nodos) {
		id := n.ID
		fondo := canvas.NewRectangle(tema.Color("selected", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
		fondo.CornerRadius = tema.RadioSM
		rotulo := ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text")
		rotulo.Truncar = true
		f := ui.NuevaFilaPulsable("", container.NewStack(fondo, container.New(ui.Margen{Izq: tema.Espacio(1.5), Der: tema.Espacio(1.5), Arr: tema.Espacio(2), Abj: tema.Espacio(2)}, rotulo)), func() {
			p.ed.hacer(func() { d.elegir(id, sumando()) })
		})
		f.SinRelleno, f.Radio, f.AltoMinimo = true, tema.RadioSM, tema.Espacio(8)
		s.poner = append(s.poner, func() {
			v, ok := escena.Buscar(d.escena(), id)
			if !ok {
				return
			}
			f.Nombre, rotulo.Texto = d.nombreDe(v.Nodo), d.nombreDe(v.Nodo)
			if fondo.Hidden = !slices.Contains(d.seleccion(), id); fondo.Hidden {
				rotulo.Token = "text-muted"
			} else {
				rotulo.Token = "text"
			}
			rotulo.Refresh()
			f.Refresh()
		})
		filas = append(filas, f)
	}
	lista := container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)
	if ui.EsTactil() { // con el dedo se desplaza la hoja entera
		return []fyne.CanvasObject{titulo, lista}
	}
	return []fyne.CanvasObject{titulo, container.New(altoMax{alto: altoObjetos, contenido: lista}, container.NewVScroll(lista))}
}

// ---- las propiedades ----

func (p *panelDibujo) camposLapiz() []fyne.CanvasObject {
	d, s := p.ed.d, p.propias
	_, grosor := p.numero(s, "drawing.prop.lineWidth", func() float64 { return d.grosorLapiz }, func(v float64) {
		if v != 0 {
			d.grosorLapiz = min(64, max(0.5, v))
		}
	})
	return []fyne.CanvasObject{
		tituloSeccion(p.t("drawing.properties")),
		dosColumnas(p.color(s, "drawing.prop.penColor", func() string { return d.tintaLapiz }, func(v string) { d.tintaLapiz = v }), grosor),
	}
}

func (p *panelDibujo) camposLienzo() []fyne.CanvasObject {
	d, s := p.ed.d, p.propias
	lado := func(clave string, campo func(*escena.Escena) *float64) fyne.CanvasObject {
		_, g := p.numero(s, clave, func() float64 { return *campo(d.escena()) }, func(v float64) {
			d.lienzo(func(e *escena.Escena) { *campo(e) = min(4000, max(100, v)) })
		})
		return g
	}
	return []fyne.CanvasObject{
		tituloSeccion(p.t("drawing.properties")),
		p.texto(s, "drawing.prop.canvasTitle", "", func() string { return d.escena().Titulo }, func(v string) {
			d.lienzo(func(e *escena.Escena) { e.Titulo = strings.TrimSpace(v) })
		}),
		p.texto(s, "drawing.prop.canvasDesc", "", func() string { return d.escena().Descripcion }, func(v string) {
			d.lienzo(func(e *escena.Escena) { e.Descripcion = strings.TrimSpace(v) })
		}),
		dosColumnas(
			lado("drawing.prop.canvasW", func(e *escena.Escena) *float64 { return &e.Ancho }),
			lado("drawing.prop.canvasH", func(e *escena.Escena) *float64 { return &e.Alto }),
		),
	}
}

// camposNodo son las del único objeto elegido. `n` solo dice de qué tipo es, que no cambia;
// los valores se leen de la escena cada vez.
//
//nolint:gocyclo // una rama por propiedad del panel
func (p *panelDibujo) camposNodo(n *escena.Nodo) []fyne.CanvasObject {
	d, s, id := p.ed.d, p.propias, n.ID
	nodo := func() *escena.Nodo {
		if v, ok := escena.Buscar(d.escena(), id); ok {
			return v.Nodo
		}
		return n
	}
	cambiar := func(fn func(*escena.Nodo)) { d.cambiar(id, fn) }
	campos := []fyne.CanvasObject{
		tituloSeccion(p.t("drawing.properties")),
		p.texto(s, "drawing.prop.name", d.rotuloTipo(n), func() string { return nodo().Nombre }, func(v string) {
			cambiar(func(x *escena.Nodo) { x.Nombre = strings.TrimSpace(v) })
		}),
	}
	if n.Tipo == escena.Forma || n.Tipo == escena.Texto {
		campos = append(campos, p.texto(s, "drawing.prop.text", "", func() string { return nodo().Texto }, func(v string) {
			cambiar(func(x *escena.Nodo) { x.Texto = v })
		}))
	}
	if n.EsCaja() {
		campos = append(campos, p.camposCaja(n, nodo, cambiar))
	}
	if n.Tipo == escena.Conector {
		trazado := editor.NuevoSelectorCinta(p.t("connector.type"), 0, []editor.Opcion{
			{Valor: "straight", Rotulo: p.t("slides.connector.straight")},
			{Valor: "elbow", Rotulo: p.t("slides.connector.elbow")},
			{Valor: "curved", Rotulo: p.t("slides.connector.curved")},
		}, nodo().Trazado, func(v string) { p.ed.hacer(func() { cambiar(func(x *escena.Nodo) { x.Trazado = v }) }) })
		s.poner = append(s.poner, func() { trazado.Valor = nodo().Trazado; trazado.Refresh() })
		campos = append(campos, ui.GrupoCampo(p.t("connector.type"), false, trazado, "", ""))
	}
	if n.Tipo == escena.Conector || n.Tipo == escena.Linea {
		punta := func(clave string, campo func(*escena.Nodo) *bool) fyne.CanvasObject {
			c := ui.NuevaCasilla(p.t(clave), func(v bool) { p.ed.hacer(func() { cambiar(func(x *escena.Nodo) { *campo(x) = v }) }) })
			s.poner = append(s.poner, func() { c.Marcada = *campo(nodo()); c.Refresh() })
			return c
		}
		campos = append(campos, container.New(ui.Columna{Hueco: tema.Espacio(1)},
			punta("connector.arrowStart", func(x *escena.Nodo) *bool { return &x.FlechaIni }),
			punta("connector.arrowEnd", func(x *escena.Nodo) *bool { return &x.FlechaFin })))
	}
	if n.Tipo == escena.Imagen || n.Tipo == escena.Grupo {
		return campos
	}
	estilo := func() escena.Estilo {
		if e := nodo().Estilo; e != nil {
			return *e
		}
		return escena.Estilo{}
	}
	relleno := func(clave string) fyne.CanvasObject {
		return p.color(s, clave, func() string { return estilo().Relleno }, func(v string) { d.estilo(id, func(e *escena.Estilo) { e.Relleno = v }) })
	}
	if n.Tipo == escena.Texto {
		return append(campos, relleno("drawing.prop.textColor"))
	}
	var pares []fyne.CanvasObject
	if n.Tipo == escena.Forma {
		pares = append(pares, relleno("shape.fill"))
	}
	_, grosor := p.numero(s, "drawing.prop.lineWidth", func() float64 {
		if g := estilo().Grosor; g != nil {
			return *g
		}
		return 1.5
	}, func(v float64) {
		g := min(64, max(0, v))
		d.estilo(id, func(e *escena.Estilo) { e.Grosor = &g })
	})
	pares = append(pares,
		p.color(s, "shape.outline", func() string { return estilo().Trazo }, func(v string) { d.estilo(id, func(e *escena.Estilo) { e.Trazo = v }) }),
		grosor)
	return append(campos, dosColumnas(pares...))
}

// camposCaja son la posición, las medidas y el giro.
func (p *panelDibujo) camposCaja(n *escena.Nodo, nodo func() *escena.Nodo, cambiar func(func(*escena.Nodo))) fyne.CanvasObject {
	d, s := p.ed.d, p.propias
	_, x := p.numero(s, "drawing.prop.x", func() float64 { return entero(nodo().X) }, func(v float64) { cambiar(func(x *escena.Nodo) { x.X = v }) })
	_, y := p.numero(s, "drawing.prop.y", func() float64 { return entero(nodo().Y) }, func(v float64) { cambiar(func(x *escena.Nodo) { x.Y = v }) })
	medir := func(w, h float64) {
		a := nodo()
		d.aplicar(escena.Redimensionar(d.presente, n.ID, escena.Rect{X: a.X, Y: a.Y, W: w, H: h}))
	}
	cw, w := p.numero(s, "drawing.prop.w", func() float64 { return entero(nodo().W) }, func(v float64) { medir(v, nodo().H) })
	ch, h := p.numero(s, "drawing.prop.h", func() float64 { return entero(nodo().H) }, func(v float64) { medir(nodo().W, v) })
	if n.Tipo == escena.Grupo { // un grupo mide lo que sus hijos
		cw.Inerte(true)
		ch.Inerte(true)
	}
	_, rot := p.numero(s, "drawing.prop.rot", func() float64 { return nodo().Rot }, func(v float64) {
		cambiar(func(x *escena.Nodo) { x.Rot = math.Mod(math.Mod(v, 360)+360, 360) })
	})
	return dosColumnas(x, y, w, h, rot)
}

// ---- comentar ----

// destinoDibujo es a qué apunta un comentario: a una forma, por su id, o a un punto.
type destinoDibujo struct {
	Nodo, Nombre string
	X, Y         float64
}

// comentarDibujo es `ComentarDibujo.tsx`. Se construye una vez: lo que se está escribiendo no
// se pierde al elegir otra forma.
type comentarDibujo struct {
	p      *panelDibujo
	caja   *fyne.Container
	titulo *ui.Rotulo
	punto  *seccionDibujo // las coordenadas, solo sin nada elegido
	area   *ui.AreaTexto
	nota   *ui.Parrafo
	estado *ui.Parrafo
	enviar *ui.Boton

	x, y     float64
	enviando bool
}

func nuevoComentarDibujo(p *panelDibujo) *comentarDibujo {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	e := p.ed.d.presente
	c := &comentarDibujo{p: p, titulo: tituloSeccion(""), punto: nuevaSeccionDibujo(), x: entero(e.Ancho / 2), y: entero(e.Alto / 2)}
	c.titulo.Truncar = true
	coordenada := func(clave string, valor *float64, tope func(*escena.Escena) float64) fyne.CanvasObject {
		_, g := p.numero(c.punto, clave, func() float64 { return *valor }, func(n float64) {
			*valor = min(tope(p.ed.d.presente), max(0, n))
		})
		return g
	}
	c.punto.caja.Objects = []fyne.CanvasObject{dosColumnas(
		coordenada("drawing.prop.x", &c.x, func(e *escena.Escena) float64 { return e.Ancho }),
		coordenada("drawing.prop.y", &c.y, func(e *escena.Escena) float64 { return e.Alto }))}
	c.area = ui.NuevaAreaTexto(p.t("drawing.comment.placeholder"))
	c.area.Rotulo, c.area.Filas = p.t("drawing.comment.label"), 2
	c.area.AlCambiar(func(string) { c.estado.Texto = ""; c.alDia() })
	c.nota = ui.NuevoParrafo(p.t("drawing.comment.unsaved"), tema.TextoXS, ui.Normal, "text-muted", v)
	c.estado = ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text-muted", v)
	c.enviar = ui.NuevoBoton(p.t("drawing.comment.send"), c.mandar).Con(ui.Primario, ui.TallaSM)
	c.caja = container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, rayaDeCuerpo(), c.titulo, c.punto.caja, c.area, c.nota, c.estado,
		container.New(ui.FilaAuto{}, c.enviar))
	return c
}

// destino es la forma elegida o, sin una sola, el punto. `falta` dice que la forma se ha
// dibujado en esta sesión y el documento aún no la tiene.
func (c *comentarDibujo) destino() (d destinoDibujo, falta bool) {
	s := c.p.ed.d
	v, uno := s.unico()
	if !uno {
		return destinoDibujo{X: c.x, Y: c.y}, false
	}
	_, esta := escena.Buscar(s.inicial, v.Nodo.ID)
	return destinoDibujo{Nodo: v.Nodo.ID, Nombre: s.nombreDe(v.Nodo)}, !esta
}

func (c *comentarDibujo) alDia() {
	c.caja.Hidden = c.p.ed.d.herr == herrLapiz
	d, falta := c.destino()
	c.titulo.Texto = c.p.t("drawing.comment.atPoint")
	if d.Nodo != "" {
		c.titulo.Texto = c.p.t("drawing.comment.on", i18n.Vars{"name": d.Nombre})
	}
	c.titulo.Refresh()
	c.punto.caja.Hidden = d.Nodo != ""
	for _, f := range c.punto.poner {
		f()
	}
	c.nota.Hidden = !falta
	if c.area.Disabled() != falta {
		c.area.Inerte(falta)
	}
	c.estado.Hidden = c.estado.Texto == ""
	c.estado.Refresh()
	c.enviar.Inerte = falta || c.enviando || strings.TrimSpace(c.area.Texto()) == ""
	c.enviar.Refresh()
	c.caja.Refresh()
}

func (c *comentarDibujo) mandar() {
	c.p.soltar()
	d, falta := c.destino()
	cuerpo := strings.TrimSpace(c.area.Texto())
	if cuerpo == "" || falta || c.enviando {
		return
	}
	c.enviando = true
	c.alDia()
	c.p.ed.comentar(d, cuerpo, func(err error) {
		c.enviando = false
		clave := "drawing.comment.error"
		if err == nil {
			clave = "drawing.comment.sent"
			c.area.PonerTexto("")
		}
		c.estado.Texto = c.p.t(clave)
		c.p.ed.cambio()
	})
}
