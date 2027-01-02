// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"maps"
	"slices"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Las medidas de la rejilla (Rejilla.tsx). medidas_test.go las contrasta con las
// clases de la web: si cambia una allí, cambia aquí.
var (
	// margenCelda es el `px-3` de una celda y margenFila0 el `px-2` de la primera columna.
	margenCelda = tema.Espacio(3)
	margenFila0 = tema.Espacio(2)
	// minCelda es el `min-w-36` de una celda.
	minCelda = tema.Espacio(36)
	// maxCelda es el tope de una columna.
	//
	// ponytail: la tabla de la web es `min-w-max` y crece lo que pida su celda más
	// larga; aquí una columna se queda en 20rem y recorta con puntos suspensivos, que
	// es lo que deja medir y pintar 300 filas sin repartir párrafos. Lo entero se ve al
	// editar la celda. Si hace falta, repartir en líneas con ui.Parrafo.
	maxCelda = 20 * float32(tema.Rem)
	// margenCabeza es el `py-3` de la cabecera de un campo y altoCabeza ese relleno más
	// la línea de `text-sm`. Con el menú ▾ de cada campo (el propietario) la cabecera
	// crece hasta el botón, como en la web: ver rejilla.altoCab.
	margenCabeza = tema.Espacio(3)
	altoCabeza   = 2*margenCabeza + tema.TextoSM.Linea
	// ladoMenuCampo es el `IconButton size="sm"` del menú ▾ de una cabecera y
	// iconoMenuCampo su `size={14}`.
	ladoMenuCampo  = ui.LadoIconoSM
	iconoMenuCampo = float32(14)
	// esquinaDentro es la esquina del marco por dentro del borde: la de la cabecera
	// arriba y la de la última fila abajo (`overflow-auto` recorta en la web).
	esquinaDentro = tema.RadioLG - tema.Borde
	// ladoCasilla es el `h-4 w-4` de la casilla de una celda.
	ladoCasilla = tema.Espacio(4)
	// ladoIconoCabeza es el `size={15}` del glifo de tipo de cada cabecera, y
	// huecoCabeza el `gap-2` que lo separa del nombre.
	ladoIconoCabeza = float32(15)
	huecoCabeza     = tema.Espacio(2)
	// huecoChips es el `gap-1` entre los chips de una celda de elección, enlace o adjuntos.
	huecoChips = tema.Espacio(1)
)

// rejilla es la rejilla editable de una tabla, con el patrón «grid» de WAI-ARIA de la
// web: una sola parada de tabulador (ella), flechas, Inicio, Fin, RePág y AvPág para
// moverse, Intro, F2 o escribir para editar, Escape para cancelar, Espacio para marcar
// una casilla y Supr para vaciar. Lo que se edita se envía al servicio, que lo vuelve a
// validar: aquí solo se evita mandar lo que ya se sabe que no encaja.
//
// Es UN widget y no una tabla de widgets: con tres ventanas de cien registros son miles
// de celdas, y el foco, el editor y lo desplazado tienen que sobrevivir a cada repintado
// de la pantalla.
type rejilla struct {
	widget.BaseWidget
	t func(clave string, vars ...i18n.Vars) string
	// idioma da el formato de los importes de un campo de moneda.
	idioma i18n.Locale

	Tabla       string
	Campos      []api.BasesField
	Registros   []api.BasesRecord
	PuedeEditar bool
	// Etiquetas son las de los registros de cada tabla enlazada, por id de tabla.
	Etiquetas map[string]map[string]string
	// Desde es cuántos registros hay ANTES de los que se enseñan (carga por ventanas).
	Desde int
	// Numeros es el puesto de cada fila entre las cargadas (desde 0) cuando no van en ese
	// orden, porque se agrupan. Nil: el suyo. Grupos son las cabeceras que las separan.
	Numeros []int
	Grupos  []grupoDeFilas
	// Marcadas son las filas marcadas, por id.
	Marcadas map[string]bool
	// Anchos son los de las columnas que alguien ha ajustado; Color, el campo de selección
	// que da color a las filas (nil, ninguno).
	Anchos map[string]int
	Color  *api.BasesField
	// Presentes son las OTRAS personas en cada celda (clave `registro:campo`, de
	// presentesPorCelda): la celda va recuadrada (`ring-2 ring-primary ring-inset`) y con
	// sus nombres, como en la web. Se cambia con PonerPresentes.
	Presentes map[string][]string

	// AlCambiar guarda el valor de una celda (nil la vacía).
	AlCambiar func(r api.BasesRecord, campo api.BasesField, valor any)
	// AlElegirVarios abre el selector de una selección múltiple o de un enlace.
	AlElegirVarios func(r api.BasesRecord, campo api.BasesField)
	// AlAdjuntos abre los ficheros de una celda de adjuntos (también quien solo lee).
	AlAdjuntos func(r api.BasesRecord, campo api.BasesField)
	// AlPegar escribe un bloque copiado de una hoja de cálculo desde una celda.
	AlPegar func(desde celda, texto string)
	// AlAbrir abre la ficha del registro: el botón de cada fila, también para quien lee.
	AlAbrir func(r api.BasesRecord)
	// AlComentar abre los comentarios del registro: el otro botón de cada fila.
	AlComentar func(r api.BasesRecord)
	// AlNuevoCampo añade un campo: el «+» del final de la cabecera, solo del propietario.
	AlNuevoCampo func()
	// AlCampo hace algo con un campo desde el menú ▾ de su cabecera. Solo para quien
	// puede cambiar el esquema (el propietario): sin él no hay menú, y la cabecera mide
	// solo su texto.
	AlCampo func(accion accionCampo, campo api.BasesField)
	// AlMoverCampo pone `campo` en el sitio de `destino` (el menú ▾ y Alt+← / Alt+→ sobre
	// una celda de esa columna, o arrastrar su cabecera con el ratón). Solo con AlCampo y
	// cuando la rejilla enseña el orden de la tabla.
	AlMoverCampo func(campo, destino api.BasesField)
	// AlMover avisa de que el foco ha cambiado de celda, con su caja dentro de la
	// rejilla, para que quien desplaza la deje a la vista.
	AlMover func(pos fyne.Position, tam fyne.Size)
	// AlEscribir escribe de una vez los cambios de un rango (rellenar, vaciar).
	AlEscribir func([]cambioDeFila)
	// AlHistoria deshace o rehace el último cambio de celda.
	AlHistoria func(rehacer bool)
	// AlRango avisa de que el rango marcado abarca otras celdas.
	AlRango func()
	// AlMarcar marca o desmarca una fila (con Mayús, el tramo desde la última) y
	// AlMarcarTodas, las que se ven. Sin ellas no hay casillas.
	AlMarcar      func(fila int, mayus bool)
	AlMarcarTodas func(si bool)
	// AlPlegar pliega o despliega un grupo.
	AlPlegar func(valor string)
	// AlAbrirEnlazado abre el registro enlazado cuyo nombre se pulsa en una celda.
	AlAbrirEnlazado func(campo api.BasesField, id string)
	// Ajustes es lo que cada cual ajusta de una columna en su dispositivo, también quien
	// solo lee. Con él, todas las cabeceras llevan su menú ▾.
	Ajustes *ajustesDeColumna
	// AlAyuda abre la hoja de atajos: «?» sobre una celda que no se escribe tecleando
	// (en una de texto, «?» empieza a escribirla, como en la web).
	AlAyuda func()

	foco     celda
	enfocada bool
	// ancla es la otra esquina del rango marcado con Mayús (rejilla_rango.go); nil, no hay
	// más que la celda con el foco.
	ancla *celda
	// mayus dice si Mayús está pulsada: las flechas no lo traen. Las pruebas ponen la suya.
	mayus func() bool
	// filaEncima es la fila bajo el puntero (`hover:` de la fila), si hayEncima.
	filaEncima int
	hayEncima  bool
	// version sube cuando cambian los datos: el renderer vuelve a armar las celdas.
	version int
	// tocada dice si el foco ha llegado alguna vez a la rejilla: hasta entonces la celda
	// (0, 0) no es de nadie y el latido no la cuenta, como `celdaConFoco` en la web.
	tocada bool
	// Edición de texto, número o fecha: el campo va encima de la celda. abierto es el
	// registro como estaba al abrirla: lo de otra persona puede llegar mientras se escribe,
	// y lo escrito es sobre lo que se veía.
	editando bool
	abierto  api.BasesRecord
	editor   *ui.Entrada
	resuelto bool
	// focoEditor dice si el campo de edición (o su editor de dentro) tiene el foco.
	focoEditor bool
	// Aviso es lo último que la rejilla ha dicho (el `role="status"` de la web): un
	// valor que no encaja, un campo que se calcula solo.
	Aviso string
	// resaltada recuadra la rejilla mientras hay ficheros encima: se pueden soltar ahí.
	resaltada bool
	// fijas es dónde se han quedado la cabecera (Y) y la primera columna (X) al desplazar, y
	// destino, el campo sobre el que se arrastra una cabecera (rejilla_fija.go).
	fijas   fyne.Position
	destino string
	r       *rejillaRenderer
}

// Resaltar enciende o apaga el recuadro de «suelta aquí».
func (g *rejilla) Resaltar(si bool) {
	if g.resaltada == si {
		return
	}
	g.resaltada = si
	g.Refresh()
}

var (
	_ fyne.Tappable          = (*rejilla)(nil)
	_ fyne.SecondaryTappable = (*rejilla)(nil)
	_ fyne.DoubleTappable    = (*rejilla)(nil)
	_ fyne.Focusable         = (*rejilla)(nil)
	_ fyne.Shortcutable      = (*rejilla)(nil)
	_ desktop.Hoverable      = (*rejilla)(nil)
)

func nuevaRejilla(t func(string, ...i18n.Vars) string) *rejilla {
	g := &rejilla{t: t, mayus: ui.Mayus}
	g.ExtendBaseWidget(g)
	return g
}

// Poner cambia lo que se enseña. El foco sigue al MISMO registro y al mismo campo si
// siguen ahí (un cambio de otra persona puede quitar o añadir filas por encima, y la
// celda que se edita no puede pasar a ser otra); si no, se recoloca dentro (una fila
// borrada, otra página).
func (g *rejilla) Poner(campos []api.BasesField, registros []api.BasesRecord) {
	if r, c, ok := g.actual(); ok {
		fila := slices.IndexFunc(registros, func(x api.BasesRecord) bool { return x.ID == r.ID })
		col := slices.IndexFunc(campos, func(x api.BasesField) bool { return x.ID == c.ID })
		if fila >= 0 {
			g.foco.fila = fila
		}
		if col >= 0 {
			g.foco.col = col
		}
		// Si otra persona borra el registro (o el campo) que se está editando, lo escrito
		// ya no tiene celda: confirmarlo lo guardaría en la que ha ocupado su sitio.
		if g.editando && (fila < 0 || col < 0) {
			conFoco := g.focoEditor
			g.resuelto, g.editando, g.editor = true, false, nil
			if conFoco {
				defer g.pedirFoco()
			}
		}
	}
	// Con otras filas u otras columnas, el rango ya no es el que se marcó.
	if len(campos) != len(g.Campos) || len(registros) != len(g.Registros) {
		g.ancla = nil
	}
	g.Campos, g.Registros = campos, registros
	g.foco.fila = min(g.foco.fila, max(len(registros)-1, 0))
	g.foco.col = min(g.foco.col, max(len(campos)-1, 0))
	g.version++
	g.Refresh()
}

// PonerPresentes cambia quién está en cada celda. Solo se vuelve a armar si ha cambiado.
func (g *rejilla) PonerPresentes(m map[string][]string) {
	if maps.EqualFunc(g.Presentes, m, slices.Equal) {
		return
	}
	g.Presentes = m
	g.version++
	g.Refresh()
}

// AccessibilityLabel es el `aria-label` de la tabla.
func (g *rejilla) AccessibilityLabel() string {
	return g.t("grid.label", i18n.Vars{"table": g.Tabla})
}

// altoCab es lo que mide la cabecera: la línea de texto con su relleno o, con el menú ▾
// de cada campo, el botón con el mismo relleno (la fila de la web crece igual hasta el
// IconButton).
func (g *rejilla) altoCab() float32 {
	if !g.conMenu() {
		return altoCabeza
	}
	return 2*margenCabeza + max(tema.TextoSM.Linea, ladoMenuCampo)
}

// menuCampo abre el menú ▾ de la cabecera de la columna `col`, colgado de su botón: el
// Dropdown de Rejilla.tsx, con «Eliminar campo» en rojo y separado de lo demás.
func (g *rejilla) menuCampo(col int) {
	if !g.conMenu() || g.r == nil || col < 0 || col >= len(g.Campos) || col >= len(g.r.menus) {
		return
	}
	c := g.Campos[col]
	grupos := [][]fyne.CanvasObject{g.menuDelEsquema(col, c)}
	if g.Ajustes != nil {
		grupos = append(grupos, g.Ajustes.menu(g, col, c))
	}
	if g.AlCampo != nil {
		borrar := ui.NuevoElementoMenu(g.t("field.delete"), iconos.Papelera, func() { g.AlCampo(accionBorrar, c) })
		borrar.Peligro = true
		grupos = append(grupos, []fyne.CanvasObject{borrar})
	}
	var elementos []fyne.CanvasObject
	for _, x := range grupos {
		if len(elementos) > 0 && len(x) > 0 {
			elementos = append(elementos, ui.NuevoSeparadorMenu())
		}
		elementos = append(elementos, x...)
	}
	g.mostrarMenu(col, g.t("field.actions", i18n.Vars{"name": c.Name}), elementos)
}

// mostrarMenu cuelga un menú del botón ▾ de una columna. Bajo un número se alinea por la
// derecha, como su cabecera (`align`).
func (g *rejilla) mostrarMenu(col int, rotulo string, elementos []fyne.CanvasObject) {
	m := ui.NuevoMenu(elementos...)
	m.Rotulo, m.AlInicio = rotulo, !alineaALaDerecha(g.Campos[col])
	m.Mostrar(g.r.menus[col])
}

// conMenu dice si las cabeceras llevan su menú ▾: el del esquema, los ajustes de cada cual
// o los dos.
func (g *rejilla) conMenu() bool { return g.AlCampo != nil || g.Ajustes != nil }

// menuDelEsquema es lo del menú ▾ que cambia el campo para todos.
func (g *rejilla) menuDelEsquema(col int, c api.BasesField) []fyne.CanvasObject {
	al := g.AlCampo
	if al == nil {
		return nil
	}
	elementos := []fyne.CanvasObject{ui.NuevoElementoMenu(g.t("field.rename"), iconos.Lapiz, func() { al(accionRenombrar, c) })}
	if c.Kind == api.BasesKindFormula {
		elementos = append(elementos, ui.NuevoElementoMenu(g.t("field.editFormula"), iconos.Codigo, func() { al(accionFormula, c) }))
	}
	if c.Kind == api.BasesKindSelect || c.Kind == api.BasesKindMultiselect {
		elementos = append(elementos, ui.NuevoElementoMenu(g.t("field.editChoices"), iconos.Lista, func() { al(accionOpciones, c) }))
	}
	if admiteDefecto(c) {
		elementos = append(elementos, ui.NuevoElementoMenu(g.t("field.default"), iconos.Etiqueta, func() { al(accionDefecto, c) }))
	}
	if g.AlMoverCampo != nil {
		izq := ui.NuevoElementoMenu(g.t("field.moveLeft"), iconos.ChevronIzquierda, func() { g.moverCampo(col, -1) })
		der := ui.NuevoElementoMenu(g.t("field.moveRight"), iconos.ChevronDerecha, func() { g.moverCampo(col, 1) })
		izq.Inerte, der.Inerte = col == 0, col == len(g.Campos)-1
		elementos = append(elementos, ui.NuevoSeparadorMenu(), izq, der)
	}
	return elementos
}

// moverCampo lleva la columna `col` un puesto hacia `paso` (-1 izquierda, +1 derecha).
func (g *rejilla) moverCampo(col, paso int) { g.llevarCampo(col, col+paso) }

// cabezaEn es la columna de la cabecera que hay en ese punto, si hay menú de campos.
func (g *rejilla) cabezaEn(p fyne.Position) (int, bool) {
	if !g.conMenu() || g.r == nil || p.Y < g.fijas.Y || p.Y >= g.fijas.Y+g.altoCab() {
		return 0, false
	}
	return g.r.columnaEn(p.X)
}

// actual es la celda con el foco, si existe.
func (g *rejilla) actual() (api.BasesRecord, api.BasesField, bool) {
	if g.foco.fila < 0 || g.foco.fila >= len(g.Registros) || g.foco.col < 0 || g.foco.col >= len(g.Campos) {
		return api.BasesRecord{}, api.BasesField{}, false
	}
	return g.Registros[g.foco.fila], g.Campos[g.foco.col], true
}

// textoCelda es lo que se lee en una celda que no es una casilla.
func (g *rejilla) textoCelda(r api.BasesRecord, campo api.BasesField) string {
	return textoDeCelda(r, campo, g.Etiquetas, g.idioma)
}

// pieza es un chip de una celda: lo que dice y su color.
type pieza struct {
	texto string
	tono  ui.Tono
}

// conChips dice si la celda se pinta con chips y no con texto: las elecciones (con el
// color de su opción), los enlaces y los adjuntos.
func conChips(campo api.BasesField) bool {
	switch campo.Kind {
	case api.BasesKindSelect, api.BasesKindMultiselect, api.BasesKindLink, api.BasesKindAttachment:
		return true
	}
	return false
}

// piezas son los chips de una celda: una opción, varias, los registros enlazados o los
// ficheros adjuntos.
func (g *rejilla) piezas(r api.BasesRecord, campo api.BasesField) []pieza {
	var out []pieza
	switch campo.Kind {
	case api.BasesKindSelect, api.BasesKindMultiselect:
		out = piezasDeOpciones(g.t, r, campo)
	case api.BasesKindLink:
		for _, e := range nombresDeEnlace(r, campo, g.Etiquetas) {
			out = append(out, pieza{e, ui.InsigniaPrimaria})
		}
	case api.BasesKindAttachment:
		for _, e := range nombresDeAdjuntos(r, campo) {
			out = append(out, pieza{e, ui.InsigniaNeutra})
		}
	}
	return out
}

// piezasDeOpciones son los chips de una elección, única o múltiple. Una opción que ya no es
// del campo (la retiraron) se conserva en el registro: va en gris y lo dice con texto, como
// InsigniaOpcion.tsx.
func piezasDeOpciones(t func(string, ...i18n.Vars) string, r api.BasesRecord, campo api.BasesField) []pieza {
	var elegidas []string
	switch campo.Kind {
	case api.BasesKindSelect:
		if v, _ := r.Data[campo.ID].(string); v != "" {
			elegidas = []string{v}
		}
	case api.BasesKindMultiselect:
		elegidas = copiatabla.Cadenas(r.Data[campo.ID])
	}
	out := make([]pieza, len(elegidas))
	for i, v := range elegidas {
		out[i] = pieza{v, tonoDeOpcion(campo, v)}
		if !slices.Contains(campo.Choices, v) {
			out[i] = pieza{v + " · " + t("field.retiredOption"), ui.InsigniaNeutra}
		}
	}
	return out
}

// enfocar mueve el foco a una celda y lo dice.
func (g *rejilla) enfocar(c celda) {
	g.foco, g.tocada = c, true
	g.Refresh()
	if g.AlMover != nil && g.r != nil {
		pos, tam := g.r.cajaDe(c)
		// Con su hueco para lo que se queda fijo encima: la cabecera y la primera columna.
		pos, tam = pos.SubtractXY(g.r.ancho0, g.altoCab()), tam.AddWidthHeight(g.r.ancho0, g.altoCab())
		if c.fila == 0 { // y con la primera fila, la cabecera de su grupo
			pos.Y, tam.Height = 0, tam.Height+pos.Y
		}
		g.AlMover(pos, tam)
	}
}

// pedirFoco le da el foco de la ventana a la rejilla.
func (g *rejilla) pedirFoco() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(g); c != nil {
		c.Focus(g)
	}
}

// empezarEdicion es Intro, F2, el doble clic o empezar a escribir sobre una celda.
func (g *rejilla) empezarEdicion(inicial string) {
	r, campo, ok := g.actual()
	if !ok {
		return
	}
	if campo.Kind == api.BasesKindAttachment {
		if g.AlAdjuntos != nil {
			g.AlAdjuntos(r, campo)
		}
		return
	}
	if !g.PuedeEditar {
		return
	}
	switch campo.Kind {
	case api.BasesKindFormula:
		// Lo calcula el servicio: no se edita, y se dice.
		g.Aviso = g.t("grid.formulaReadOnly")
	case api.BasesKindCheckbox:
		var valor any = true
		if r.Data[campo.ID] == true {
			valor = nil
		}
		g.guardar(r, campo, valor)
	case api.BasesKindMultiselect, api.BasesKindLink:
		if g.AlElegirVarios != nil {
			g.AlElegirVarios(r, campo)
		}
	case api.BasesKindSelect:
		g.elegirOpcion(r, campo)
	default:
		g.abrirEditor(r, campo, inicial)
	}
}

func (g *rejilla) guardar(r api.BasesRecord, campo api.BasesField, valor any) {
	g.Aviso = ""
	if g.AlCambiar != nil {
		g.AlCambiar(r, campo, valor)
	}
}

// elegirOpcion es el `<select>` de una celda de elección única: sus opciones cuelgan de
// la celda y elegir una la guarda. La primera, en blanco, la vacía.
func (g *rejilla) elegirOpcion(r api.BasesRecord, campo api.BasesField) {
	if g.r == nil {
		return
	}
	elementos := []fyne.CanvasObject{ui.NuevoElementoMenu("—", iconos.Ninguno, func() { g.guardar(r, campo, nil) })}
	for _, o := range campo.Choices {
		elementos = append(elementos, ui.NuevoElementoMenu(o, iconos.Ninguno, func() { g.guardar(r, campo, o) }))
	}
	m := ui.NuevoMenu(elementos...)
	m.Rotulo, m.AlInicio, m.Ancla = campo.Name, true, g.r.ancla
	m.Mostrar(g)
}

// abrirEditor pone el campo de texto encima de la celda, con lo que había o con la
// letra que lo ha abierto.
func (g *rejilla) abrirEditor(r api.BasesRecord, campo api.BasesField, inicial string) {
	texto := textoParaEditar(campo, r.Data[campo.ID])
	e := ui.NuevaEntrada("").Con(ui.CampoSM)
	if campo.Kind == api.BasesKindDate {
		e = ui.CampoFecha(ui.CampoSM)
	}
	if inicial != "" {
		texto = inicial
	}
	e.Rotulo = campo.Name
	e.PonerTextoAlFinal(texto)
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyEscape {
			g.cerrarEditor()
			g.pedirFoco()
			return true
		}
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		if g.confirmar(true) {
			if sig, ok := moverFoco(g.foco, "Down", false, len(g.Registros), len(g.Campos)); ok {
				g.mover(sig, false)
			}
		}
		return true
	}
	// Perder el foco confirma, como el `onBlur` de la web; salvo que ya esté resuelto.
	// Se mira DESPUÉS de que el suceso termine: pulsar dentro del campo pasa el foco de
	// la Entrada a su editor de dentro —pierde uno y gana el otro en el mismo clic—, y
	// eso no es salir del campo.
	e.AlEnfocar = func(con bool) {
		g.focoEditor = con
		if con {
			return
		}
		go fyne.Do(func() {
			if g.editando && g.editor == e && !g.resuelto && !g.focoEditor {
				g.confirmar(false)
			}
		})
	}
	g.editor, g.editando, g.abierto, g.resuelto, g.Aviso = e, true, r, false, ""
	g.Refresh()
	if c := fyne.CurrentApp().Driver().CanvasForObject(g); c != nil {
		c.Focus(e)
	}
}

// cerrarEditor quita el campo de encima de la celda.
func (g *rejilla) cerrarEditor() {
	g.resuelto, g.editando, g.editor = true, false, nil
	g.Refresh()
}

// confirmar guarda lo escrito si encaja en el tipo; si no, el campo sigue abierto y
// marcado. Devuelve si se ha cerrado. `devolver` deja el foco en la rejilla: no cuando
// se confirma porque el foco se ha ido a otro sitio.
func (g *rejilla) confirmar(devolver bool) bool {
	_, campo, ok := g.actual()
	r := g.abierto
	if !ok || g.editor == nil {
		g.cerrarEditor()
		return true
	}
	valor, vale := valorEscrito(campo, g.editor.Texto())
	if !vale {
		g.Aviso = g.t("grid.invalidValue")
		g.editor.Invalida = true
		g.editor.Refresh()
		return false
	}
	g.cerrarEditor()
	if devolver {
		g.pedirFoco()
	}
	if textoDeValor(r.Data[campo.ID]) != textoDeValor(valor) {
		g.guardar(r, campo, valor)
	}
	return true
}

// Tapped enfoca la celda pulsada (y confirma lo que se estuviera editando en otra). Un
// toque sobre la celda que ya tiene el foco la edita, como en una hoja de cálculo: en un
// teléfono el doble toque es torpe y además amplía.
func (g *rejilla) Tapped(ev *fyne.PointEvent) {
	c, ok := g.celdaEn(ev.Position)
	editaba := g.editando
	if editaba && !g.confirmar(true) {
		return
	}
	// Toda la cabecera abre su menú, no solo el ▾: es la diana grande en un teléfono.
	if col, enCabeza := g.cabezaEn(ev.Position); enCabeza {
		g.menuCampo(col)
		return
	}
	// Y toda la cabecera de un grupo lo pliega.
	if _, grupo := g.enY(ev.Position.Y); grupo >= 0 {
		g.AlPlegar(g.Grupos[grupo].valor)
		return
	}
	// El número de una fila es parte de su casilla, como el `<label>` de la web.
	if fila, _ := g.enY(ev.Position.Y); fila >= 0 && g.AlMarcar != nil && g.r != nil && ev.Position.X < g.fijas.X+g.r.ancho0 {
		g.AlMarcar(fila, g.mayus())
		return
	}
	extender := g.mayus()
	otraVez := ok && g.enfocada && c == g.foco && !editaba && !extender
	g.pedirFoco()
	if !ok {
		return
	}
	g.mover(c, extender)
	if campo, id, hay := g.enlaceEn(ev.Position, c); hay && !extender {
		g.AlAbrirEnlazado(campo, id)
		return
	}
	if otraVez {
		g.empezarEdicion("")
	}
}

// TappedSecondary es el clic derecho (o la pulsación larga): sobre una cabecera abre su
// menú de columna; sobre una fila de registros marca o desmarca esa fila para operar en lote.
func (g *rejilla) TappedSecondary(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	if col, ok := g.cabezaEn(ev.Position); ok && (!g.editando || g.confirmar(true)) {
		g.menuCampo(col)
		return
	}
	if g.AlMarcar != nil && !g.editando {
		if fila, _ := g.enY(ev.Position.Y); fila >= 0 {
			g.AlMarcar(fila, false)
		}
	}
}

// MantenerDisponible dice al filtro móvil si la rejilla admite selección de filas o menú de columna.
func (g *rejilla) MantenerDisponible() bool {
	return !g.editando && (g.AlMarcar != nil || g.conMenu())
}

// DoubleTapped edita la celda, como el `onDblClick` de la web.
func (g *rejilla) DoubleTapped(ev *fyne.PointEvent) {
	if c, ok := g.celdaEn(ev.Position); ok && !g.editando {
		g.pedirFoco()
		g.mover(c, false)
		g.empezarEdicion("")
	}
}

func (g *rejilla) celdaEn(p fyne.Position) (celda, bool) {
	if g.r == nil {
		return celda{}, false
	}
	return g.r.celdaEn(p)
}

func (g *rejilla) FocusGained() { g.enfocada, g.tocada = true, true; g.Refresh() }
func (g *rejilla) FocusLost()   { g.enfocada = false; g.Refresh() }

// MouseIn, MouseMoved y MouseOut son el `hover:` de la fila: solo se repintan los fondos
// de la fila que se deja y de la que se entra, no la rejilla entera (con trescientas
// filas, recolocar cada celda a cada movimiento del ratón se notaría).
func (g *rejilla) MouseIn(ev *desktop.MouseEvent)    { g.MouseMoved(ev) }
func (g *rejilla) MouseMoved(ev *desktop.MouseEvent) { g.ponerEncima(g.filaEn(ev.Position)) }
func (g *rejilla) MouseOut()                         { g.ponerEncima(-1) }

// filaEn es la fila de registros que hay a esa altura, o -1 (la cabecera, el vacío).
func (g *rejilla) filaEn(p fyne.Position) int {
	fila, _ := g.enY(p.Y)
	return fila
}

func (g *rejilla) ponerEncima(fila int) {
	antes := -1
	if g.hayEncima {
		antes = g.filaEncima
	}
	if fila == antes {
		return
	}
	g.filaEncima, g.hayEncima = fila, fila >= 0
	if g.r != nil {
		g.r.pintarFila(antes)
		g.r.pintarFila(fila)
	}
}

// TypedShortcut es copiar la celda, pegar un bloque desde ella, y Ctrl+Inicio y Ctrl+Fin
// (⌘ en un Mac): la primera y la última celda. Con un modificador pulsado el driver no
// manda la tecla por `TypedKey`, sino como atajo al objeto con el foco (visto en una
// ventana real: por `TypedKey` no llegaba nunca).
func (g *rejilla) TypedShortcut(s fyne.Shortcut) {
	if g.editando {
		return
	}
	switch x := s.(type) {
	case *fyne.ShortcutCopy:
		if _, _, ok := g.actual(); ok && x.Clipboard != nil {
			x.Clipboard.SetContent(g.textoMarcado())
		}
		return
	case *fyne.ShortcutUndo, *fyne.ShortcutRedo:
		if _, rehacer := s.(*fyne.ShortcutRedo); g.AlHistoria != nil {
			g.AlHistoria(rehacer)
		}
		return
	case *fyne.ShortcutPaste:
		if g.PuedeEditar && g.AlPegar != nil && x.Clipboard != nil {
			g.AlPegar(g.foco, x.Clipboard.Content())
		}
		return
	}
	a, ok := s.(*desktop.CustomShortcut)
	if ok && a.Modifier == fyne.KeyModifierAlt && (a.KeyName == fyne.KeyLeft || a.KeyName == fyne.KeyRight) {
		paso := -1
		if a.KeyName == fyne.KeyRight {
			paso = 1
		}
		g.moverCampo(g.foco.col, paso)
		return
	}
	if !ok || a.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) == 0 {
		return
	}
	g.atajoConCtrl(a.KeyName, a.Modifier&fyne.KeyModifierShift != 0)
}

func (g *rejilla) atajoConCtrl(tecla fyne.KeyName, conMayus bool) {
	switch {
	case tecla == fyne.KeyZ && conMayus: // sin Mayús llega como ShortcutUndo
		if g.AlHistoria != nil {
			g.AlHistoria(true)
		}
	case tecla == fyne.KeyD && !conMayus:
		g.escribirRango(planDeRelleno)
	case tecla == fyne.KeyHome || tecla == fyne.KeyEnd:
		if destino, mueve := moverFoco(g.foco, string(tecla), true, len(g.Registros), len(g.Campos)); mueve {
			g.mover(destino, conMayus)
		}
	}
}

// tecleable dice si la celda empieza a editarse al teclear (los demás tipos, con Intro).
func tecleable(kind string) bool {
	switch kind {
	case api.BasesKindText, api.BasesKindNumber, api.BasesKindDate, api.BasesKindURL,
		api.BasesKindEmail, api.BasesKindPhone, api.BasesKindCurrency, api.BasesKindRating:
		return true
	}
	return false
}

// TypedRune empieza a editar con esa letra en un campo de texto, número o fecha; y el
// espacio marca una casilla.
func (g *rejilla) TypedRune(ru rune) {
	_, campo, ok := g.actual()
	if !ok || g.editando {
		return
	}
	switch {
	case ru == ' ' && campo.Kind == api.BasesKindCheckbox:
		g.empezarEdicion("")
	case !unicode.IsSpace(ru) && tecleable(campo.Kind):
		g.empezarEdicion(string(ru))
	case ru == '?' && g.AlAyuda != nil:
		g.AlAyuda()
	}
}

// TypedKey mueve el foco, abre la edición o vacía la celda.
func (g *rejilla) TypedKey(k *fyne.KeyEvent) {
	if g.editando {
		return
	}
	if destino, mueve := moverFoco(g.foco, string(k.Name), false, len(g.Registros), len(g.Campos)); mueve {
		g.mover(destino, g.mayus())
		return
	}
	switch k.Name {
	case fyne.KeyEscape:
		if g.ancla != nil {
			g.mover(g.foco, false)
			return
		}
		ui.SubirEscape(g, k)
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeyF2:
		g.empezarEdicion("")
	case fyne.KeyDelete, fyne.KeyBackspace:
		if g.rango().celdas() > 1 {
			g.escribirRango(planDeVaciado)
			return
		}
		r, campo, ok := g.actual()
		if ok && g.PuedeEditar && campo.Kind != api.BasesKindLink && campo.Kind != api.BasesKindFormula && campo.Kind != api.BasesKindAttachment {
			g.guardar(r, campo, nil)
		}
	default:
		ui.SubirEscape(g, k)
	}
}

func (g *rejilla) CreateRenderer() fyne.WidgetRenderer {
	g.r = &rejillaRenderer{g: g, version: -1}
	g.r.Refresh()
	return g.r
}
