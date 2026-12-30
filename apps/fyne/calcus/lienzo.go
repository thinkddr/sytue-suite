// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Lienzo es lo que el cromo del editor aloja cuando el documento es una hoja de
// cálculo: la barra de fórmulas, la rejilla y, debajo, la barra de hojas.
//
// # Los seis estados, y de quién son
//
// Cuatro de los seis —carga, error, sin conexión y vacío— NO son del lienzo, ni en la
// web: los pinta `EditorApp` antes de decidir qué lienzo montar (el esqueleto del
// cromo con `role="status"` mientras carga, y un `EmptyState` con reintentar/volver si
// falla), así que el lienzo solo existe cuando ya hay documento. Duplicarlos aquí
// sería pintar dos veces el mismo estado y que se contradigan.
//
// Los dos que SÍ son de aquí:
//
//   - **Éxito**: la rejilla con sus datos, que es el caso normal.
//   - **Permiso denegado**: `SoloLectura`, que es la hoja protegida de la web
//     (`sheet.protect` + `canEditCellContent`). Se ve, se recorre, se copia y se
//     anuncia como de solo lectura; no se escribe. No es un cartel, es el estado de
//     los controles, igual que el `readOnly` del `<input>` de la barra.
//
// # Todo corre en la rutina de la interfaz, y es deliberado
//
// El motor de fórmulas no es seguro para uso concurrente y `fyne.Do` **no marshalla
// nada en el driver de pruebas**, así que un recálculo en segundo plano no estaría
// serializado por nadie. Aquí no hay gorrutinas: se pregunta al motor desde el
// `Layout`, que ya corre donde debe. Cuando haga falta recalcular en frío —un libro
// grande al abrirlo—, se hace con el patrón de `ui/aviso.go`: un cerrojo para los
// datos y otro para el `Refresh()` entero, en ese orden.
type Lienzo struct {
	widget.BaseWidget

	Libro    *Libro
	Barra    *Barra
	Rejilla  *Rejilla
	Pestanas *Pestanas
	// busqueda es la de «Buscar», para repintar o quitar su amarillo al abrir y
	// cerrar el panel; la pone panelesDe.
	busqueda *busqueda

	// T traduce, con la firma de `i18n.Translator.T`. Sin él se enseñan las claves, que
	// es lo que quiere un guardián.
	T func(clave string, vars i18n.Vars) string
	// AlCambiar avisa de que el libro ha cambiado —una celda, un formato, otra hoja
	// activa, una hoja más o menos—: el cromo repinta la barra de estado («Hoja 2 de
	// 3») y la cinta, y quien guarda sabe que hay algo que guardar.
	AlCambiar func()
	// AlSeleccionar avisa de que la celda ancla o el rango se han movido: la cinta
	// enciende sus botones con el formato de la celda nueva.
	AlSeleccionar func()
	// AlAviso enseña un aviso —«Se han quitado 3 duplicados»—, que en la web es un
	// `notify` de la pila de avisos, con su tono. Lo pone quien monta el lienzo.
	AlAviso func(tono ui.TonoAviso, titulo, detalle string)
	// AlImprimirSeleccion imprime solo esa parte del libro. nil: no se ofrece.
	AlImprimirSeleccion func(model.SeleccionImpresa)
	// PersonaPorCorreo busca a alguien de la organización y lo entrega en el hilo de la
	// interfaz, con ok=false si no lo hay: los rangos editables de una hoja protegida se
	// conceden a un `sub`, no a un correo. nil (un fichero suelto): no se ofrecen.
	PersonaPorCorreo func(correo string, listo func(p api.Persona, ok bool))
	// tam es lo que ocupaba el libro tras el último cambio (siNoCabe), y perdidasDichas, que
	// ya se ha avisado de lo que el fichero traía y no se guarda.
	tam            int
	perdidasDichas bool
	// combinarPendiente es «Combinar» esperando a que se confirme que se vacían celdas
	// escritas (nil si no se pregunta nada): es lo que hace el botón de confirmar.
	combinarPendiente func()
	// avisoProtegida es cuándo se dijo por última vez «hoja protegida» (el antirrebote).
	avisoProtegida time.Time
	// IA es la consulta a Sytue AI del relleno con IA; nil, sin servicio, y el botón no
	// sale (la web sin `aiEnabled`).
	IA ConsultaIA
	// Externos es el servicio que guarda los orígenes de datos y les pregunta; nil, o el de
	// unos documentos privados, y no hay datos de fuera que traer (externas_actualizar.go).
	Externos *api.Docs
	// actualizando dice que se están volviendo a pedir, y tiene apagados sus dos botones.
	actualizando bool
	// lanzar corre una consulta fuera del hilo de la interfaz; las pruebas la cambian por
	// una llamada directa.
	lanzar func(func())

	// fx es la fórmula que se está escribiendo (en la celda o en la barra), o nil.
	fx *edicionFx
	// fxAplicando tapa el eco: escribir en un editor desde aquí dispara su OnChanged, y
	// eso no es teclear.
	fxAplicando bool
	// mantenerFx dice que el editor va a perder el foco por un clic que NO acaba la
	// fórmula (señalar una celda, elegir de la lista).
	mantenerFx bool
	sug        *sugerencias
	// valAbierto es la lista de la validación de la celda ancla, abierta.
	valAbierto bool
	// anclaFiltro es de donde cuelga el desplegable del autofiltro (transparente).
	anclaFiltro *canvas.Rectangle
	// Las tarjetas de las figuras, los gráficos y las segmentaciones (`flotantes.go`).
	juegoTarjetas
	// ventana son sus paneles, si está dividida (`division.go`).
	ventana ventanaPartida
	// chip es el del enlace de la celda activa (`flotantes.go`), y chipHref su destino.
	chip     *ui.Boton
	chipHref string
	// menuCtx es el menú contextual de la rejilla (`menu_celda.go`), abierto o el último.
	menuCtx *ui.Menu
	// especial es «Ir a especial» en marcha (nil: no), y pieEspecial, su barra
	// (`recorrido.go`). mensaje es el mensaje de entrada de la celda activa (`pintor_hoja.go`).
	especial    *recorridoEspecial
	pieEspecial *fyne.Container
	// inspeccion es la ventana de inspección (nil: cerrada).
	inspeccion *panelInspeccion
	mensaje    *avisoCelda
	// figuraElegida es la que enseña sus asas y, en el pie, su panel (`figuras_panel.go`).
	figuraElegida string
	panel         panelFigura
	// ElegirImagen abre el selector de imágenes del sistema. Lo pone quien monta la ventana;
	// sin él, «Imagen» va apagado.
	ElegirImagen editor.SelectorImagen
}

var _ fyne.Widget = (*Lienzo)(nil)

// NuevoLienzo monta la barra y la rejilla sobre un libro, y las ata: al moverse la
// selección o cambiar una celda, la barra se sincroniza.
func NuevoLienzo(l *Libro) *Lienzo {
	c := &Lienzo{
		Libro: l, anclaFiltro: canvas.NewRectangle(color.Transparent), lanzar: func(f func()) { go f() },
		juegoTarjetas: nuevoJuegoTarjetas(false), pieEspecial: container.New(ui.Columna{}),
	}
	c.ExtendBaseWidget(c)
	l.rotulo = c.t
	c.Rejilla = NuevaRejilla(l)
	c.Rejilla.T = c.t
	c.Rejilla.Flotantes = c.flotantes
	c.ventana.espejos = map[panelHoja]*espejo{}
	c.ventana.marco = container.New(repartoPaneles{c}, c.Rejilla)
	c.Rejilla.AlPintar, c.Rejilla.AlPanel = c.trasPintar, c.otroPanel
	c.Rejilla.personal = leerVistaPersonal()
	c.Rejilla.AlBrocha = c.aplicarBrocha
	c.Rejilla.AlCasillas = c.alternarCasillas
	c.Barra = NuevaBarra(c.Rejilla)
	c.Barra.T = func(clave string) string { return c.t(clave, nil) }
	c.Barra.AlCambiarAlto = c.Refresh
	c.Pestanas = nuevasPestanas(c)
	c.Rejilla.AlMoverse = func() {
		c.cerrarValores() // cambiar de celda cierra el desplegable, como en la web
		c.sincronizar()
		if c.AlSeleccionar != nil {
			c.AlSeleccionar()
		}
	}
	c.Rejilla.AlEditar = func() { c.sincronizar(); c.avisar() }
	c.Rejilla.AlDeshacer = c.Deshacer
	c.Rejilla.AlEnfocar = func() { c.elegirFigura("") }
	c.Rejilla.AlAtajos = c.MostrarAtajos
	// Por el cromo si lo hay (graba la macro y repinta la cinta), como un botón.
	c.Rejilla.AlMandar = func(cmd editor.Comando, valor string) {
		if ctx := c.Rejilla.Contexto; ctx != nil {
			ctx.Mandar(cmd, valor)
			return
		}
		c.Mandar(cmd, valor)
	}
	c.Rejilla.AlHojaVecina = func(dir int) {
		if i := c.Libro.VecinaVisible(c.Libro.Activa(), dir); i >= 0 {
			c.CambiarHoja(i)
		}
	}
	c.Rejilla.AlIrA = c.Barra.EnfocarCuadro
	c.Barra.AlIrA = c.IrA
	c.sug = nuevasSugerencias(c)
	c.engancharFx()
	return c
}

// engancharFx conecta la edición de fórmulas con los dos editores: lo que se teclea y
// dónde está el cursor, las teclas que se queda la lista, el señalar en la rejilla y el
// fin de la edición.
func (c *Lienzo) engancharFx() {
	// La barra tiene dos campos, el de una línea y el desplegado, y los dos editan.
	eds := c.Barra.Editores()
	for i, ed := range []*ui.EditorPlano{c.Rejilla.ed, eds[0], eds[1]} {
		barra := i > 0
		ed.AlCambiar(func(string) {
			if barra {
				c.Barra.escrita()
			}
			c.sincronizarFx(barra)
			c.trasPintar()
		})
		ed.OnCursorChanged = func() { c.sincronizarFx(barra) }
		previa := ed.Tecla
		ed.Tecla = func(k *fyne.KeyEvent) bool { return c.teclaFx(barra, k) || previa(k) }
	}
	atajos := c.Rejilla.ed.Atajo
	c.Rejilla.ed.Atajo = func(s fyne.Shortcut) bool { return c.atajoFx(s) || atajos(s) }
	c.Rejilla.Señalar = func(zona int, celda Celda, gesto int) bool {
		if c.señalar(zona, celda, gesto) {
			c.mantenerFx = true
			return true
		}
		return false
	}
	c.Rejilla.AlSeñalar = func() {
		c.mantenerFx = false
		c.devolverFoco()
	}
	c.Rejilla.AlCerrarEdicion = c.terminarFx
	c.Rejilla.AlDejarBarra = c.Barra.guardar
	c.Rejilla.AlBotonValores = func() {
		c.valAbierto = !c.valAbierto
		c.Refresh()
	}
	c.Rejilla.AlPulsarFuera = c.cerrarValores
	c.Rejilla.AlBotonFiltro = c.abrirFiltro
	c.Rejilla.AlEsquema = func(valor string) { c.Mandar(CmdEsquema, valor) }
	c.Rejilla.AlProtegida = c.avisarProtegida
	c.Rejilla.AlNoCaber = func() { c.advertir("sheet.msg.pasteFailed", "") }
	c.Rejilla.AlMenu = c.abrirMenuContextual
	c.Rejilla.AlDobleToque = c.verDetalle
	c.Rejilla.AlRechazar = func(titulo, msg string) {
		if c.AlAviso != nil {
			if titulo == "" {
				titulo = c.t("sheet.msg.badValue", nil)
			}
			c.AlAviso(ui.AvisoAdvertencia, titulo, msg)
		}
	}
	c.Barra.AlEnfocar = func(si bool) {
		if si {
			c.sincronizarFx(true)
			return
		}
		if c.mantenerFx {
			return
		}
		if c.fx != nil && c.fx.barra {
			c.terminarFx()
		}
		c.Barra.guardar()
	}
}

// guardarEdicion pasa a su celda lo que se esté escribiendo, en ella o en la barra. Va antes
// de todo lo que cambia el libro por otro lado —la cinta, otra hoja, salir—: es el `blur` de
// la web.
func (c *Lienzo) guardarEdicion() {
	c.Rejilla.guardarEdicion()
	c.Barra.guardar()
	for _, t := range c.figuras {
		t.guardarTexto()
	}
}

// Deshacer vuelve un paso atrás, o adelante con `rehacer`. La selección se queda donde
// estaba, como en la web; lo que cambia es el libro, que puede tener otra hoja activa o
// una hoja menos.
func (c *Lienzo) Deshacer(rehacer bool) {
	c.guardarEdicion()
	var hecho bool
	if rehacer {
		hecho = c.Libro.Rehacer()
	} else {
		hecho = c.Libro.Deshacer()
	}
	if !hecho {
		return
	}
	c.sincronizar()
	c.Rejilla.Refresh()
	c.avisar()
}

// sincronizar trae a la barra de fórmulas y a la de hojas lo que ha cambiado en la
// rejilla: la celda ancla, el rango (el resumen) o el contenido.
func (c *Lienzo) sincronizar() {
	c.Barra.Sincronizar()
	c.Pestanas.Refresh()
	c.pieAlDia()
}

// t traduce con el hueco tapado: sin traductor, la clave.
func (c *Lienzo) t(clave string, vars i18n.Vars) string {
	if c.T == nil {
		return clave
	}
	return c.T(clave, vars)
}

// SoloLectura pone (o quita) el estado de permiso denegado en las tres piezas.
func (c *Lienzo) SoloLectura(si bool) {
	c.Rejilla.SoloLectura = si
	c.sincronizar()
}

// MinSize es la barra de fórmulas, lo mínimo de la rejilla y la barra de hojas.
func (c *Lienzo) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	m := c.Rejilla.MinSize()
	return fyne.NewSize(max(m.Width, MedidaBarra().Width), c.Barra.Alto()+m.Height+AltoPestanas)
}

// CreateRenderer apila barra, rejilla y pestañas, y encima la lista o la pista de la
// fórmula en edición con su sombra (`z-[var(--z-popover)]`).
func (c *Lienzo) CreateRenderer() fyne.WidgetRenderer {
	sombra := ui.NuevaSombra(tema.SombraMD, tema.RadioLG)
	return &lienzoRenderer{
		c: c, sombra: sombra,
		objetos: []fyne.CanvasObject{c.Barra, c.ventana.marco, c.pieEspecial, c.Pestanas, sombra.Objeto(), c.sug, c.anclaFiltro},
	}
}

// recolocar rehace el reparto del lienzo: ha aparecido o se ha ido la barra del pie.
func (c *Lienzo) recolocar() {
	if t := c.Size(); !t.IsZero() {
		c.Resize(t.AddWidthHeight(0, 1)) // Fyne no recoloca un widget al que se le pide su mismo tamaño
		c.Resize(t)
	}
	c.Refresh()
}

type lienzoRenderer struct {
	c       *Lienzo
	sombra  *ui.Sombra
	objetos []fyne.CanvasObject
}

func (r *lienzoRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *lienzoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *lienzoRenderer) Destroy()                     {}

func (r *lienzoRenderer) Layout(t fyne.Size) {
	alto := r.c.Barra.AltoEn(t.Width)
	r.c.Barra.Move(fyne.NewPos(0, 0))
	r.c.Barra.Resize(fyne.NewSize(t.Width, alto))
	altoPest := AltoPestanas
	if ui.EsTactil() && t.Width > 0 && t.Width < ui.CorteMD && t.Height >= 400 {
		altoPest = max(AltoPestanas, ui.SueloTactil(editor.LadoBotonCinta)+tema.Borde)
	}
	altoPie := ui.AltoA(r.c.pieEspecial, t.Width) // el panel de la figura y la barra de «Ir a especial», si están
	altoRejilla := max(t.Height-alto-altoPie-altoPest, 0)
	r.c.ventana.marco.Move(fyne.NewPos(0, alto))
	r.c.ventana.marco.Resize(fyne.NewSize(t.Width, altoRejilla))
	r.c.pieEspecial.Move(fyne.NewPos(0, alto+altoRejilla))
	r.c.pieEspecial.Resize(fyne.NewSize(t.Width, altoPie))
	altoRejilla += altoPie
	r.c.Pestanas.Move(fyne.NewPos(0, alto+altoRejilla))
	r.c.Pestanas.Resize(fyne.NewSize(t.Width, altoPest))
	r.colocarSugerencias()
}

// enLienzo pasa un punto de la rejilla a las coordenadas del lienzo.
func (c *Lienzo) enLienzo(p fyne.Position) fyne.Position {
	return p.Add(c.Rejilla.Position()).AddXY(0, c.Barra.Alto())
}

// colocarSugerencias pone la lista o la pista donde la web: bajo la celda en edición
// (`left: colX[sel.c]`, `top` de la fila siguiente) o bajo el campo de la barra
// (`top-full left-0 mt-1`).
func (r *lienzoRenderer) colocarSugerencias() {
	c := r.c
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if (c.fx == nil && c.valoresAbiertos() == nil) || !c.sug.poner() {
		c.sug.Hide()
		r.sombra.Objeto().Hide()
		return
	}
	var pos fyne.Position
	tam := c.sug.MinSize()
	switch {
	case c.sug.valores:
		// `absolute top-full right-0 mt-0.5` bajo el «▾».
		p, t, _ := c.Rejilla.botonValores()
		pos = c.enLienzo(fyne.NewPos(p.X+t.Width-tam.Width, p.Y+t.Height+SeparacionValores))
	case c.fx.barra:
		x, abajo := c.Barra.campoX()
		pos = fyne.NewPos(x, abajo+SeparacionEmergenteFx)
	default:
		rj := c.Rejilla
		vw := rj.vista()
		pos = c.enLienzo(fyne.NewPos(vw.x(rj.sel.C), vw.y(rj.sel.F)+vw.alto(rj.sel.F)))
	}
	if ui.EsTactil() { // en el teléfono, desde la segunda columna la lista se salía por la derecha
		pos.X = max(min(pos.X, c.Size().Width-tam.Width-MargenFilaAC), 0)
	}
	c.sug.Move(pos)
	c.sug.Resize(tam)
	c.sug.Show()
	r.sombra.Objeto().Show() // la escondió la vuelta de arriba sin sugerencias
	r.sombra.Ajustar(pos, tam, v)
}

func (r *lienzoRenderer) Refresh() {
	// La barra de fórmulas se ha desplegado o recogido: la rejilla y la barra de hojas
	// se recolocan bajo su alto nuevo. Solo entonces, que recolocar en cada repintado
	// sobraría.
	if t := r.c.Size(); t.Height > 0 && r.c.Barra.Size().Height != r.c.Barra.AltoEn(t.Width) {
		r.Layout(t)
	}
	r.colocarSugerencias()
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// valoresAbiertos es la validación cuya lista está abierta, o nil.
func (c *Lienzo) valoresAbiertos() *Validacion {
	if !c.valAbierto {
		return nil
	}
	return c.Rejilla.ListaValidacion()
}

// cerrarValores cierra la lista de la validación; devuelve si estaba abierta.
func (c *Lienzo) cerrarValores() bool {
	if !c.valAbierto {
		return false
	}
	c.valAbierto = false
	c.Refresh()
	return true
}

// elegirValor es `pickValue`: escribe el valor en la celda ancla con su formato, cierra
// la lista y devuelve el foco a la rejilla.
func (c *Lienzo) elegirValor(v string) {
	c.valAbierto = false
	c.Rejilla.Escribir(v)
	c.Rejilla.recuperarFoco()
	c.Refresh()
}
