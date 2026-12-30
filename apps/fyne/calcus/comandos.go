// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los comandos de la hoja: los `SheetCommand` de SheetCanvas.tsx que este lienzo sabe
// hacer, con el MISMO nombre y el mismo valor que la web —el mismo documento se edita
// en las dos, y dos vocabularios son dos comportamientos—. Llegan por Mandar, que es
// por donde la cinta del cromo los manda. `bold` e `italic` son los de la cinta genérica
// (`editor.Negrita` y `editor.Cursiva`): se llaman igual en la web.
const (
	CmdAlinear       editor.Comando = "align"      // "left", "center" o "right"
	CmdFormatoNum    editor.Comando = "numfmt"     // un preset, o "custom:<máscara>"
	CmdDecimales     editor.Comando = "decimals"   // "+1" o "-1"
	CmdEstilo        editor.Comando = "style"      // JSON de un Partial<CellStyle>; null quita
	CmdBordes        editor.Comando = "border"     // "all", "outer", "bottom" o "none"
	CmdQuitarEstil   editor.Comando = "clearstyle" // el formato visual fuera
	CmdCombinar      editor.Comando = "merge"      // "center" (o vacío), "merge", "unmerge" o "content"
	CmdFijar         editor.Comando = "freeze"     // "cols,filas"; "0,0" descongela
	CmdDividir       editor.Comando = "split"      // sin valor conmuta; JSON {x|y: px} mueve un corte
	CmdCopiar        editor.Comando = "copy"       // "cut" corta
	CmdPegar         editor.Comando = "paste"      // "values" pega solo valores
	CmdOrdenar       editor.Comando = "sort"       // "asc" o "desc"
	CmdDuplicados    editor.Comando = "dedupe"     // quita las filas repetidas del rango
	CmdTextoCols     editor.Comando = "text2cols"  // el valor es el separador
	CmdInsFila       editor.Comando = "insrow"     // "above" o "below"
	CmdInsCol        editor.Comando = "inscol"     // "left" o "right"
	CmdBorrarFilas   editor.Comando = "delrow"
	CmdBorrarCols    editor.Comando = "delcol"
	CmdCondAnadir    editor.Comando = "condadd"    // JSON de una CondRule
	CmdCondQuitar    editor.Comando = "conddel"    // índice de la regla
	CmdCondMover     editor.Comando = "condmove"   // "i,dir": dir −1 sube, +1 baja
	CmdValAnadir     editor.Comando = "validadd"   // JSON de una DataValidation
	CmdValQuitar     editor.Comando = "validdel"   // índice de la validación
	CmdBloque        editor.Comando = "bloquehoja" // JSON de un bloque reutilizable {cells, formats, styles, charts}
	CmdNombrePoner   editor.Comando = "nameset"    // JSON de una PeticionNombre: crea o edita
	CmdNombreQuitar  editor.Comando = "namedel"    // JSON {name, sheet}
	CmdAutofiltro    editor.Comando = "autofilter" // lo pone sobre el rango, o lo quita
	CmdFiltrar       editor.Comando = "filterset"  // JSON {col, value, hidden}; value, uno o varios
	CmdCondFiltro    editor.Comando = "filtercond" // JSON {col, cond}: cond null la quita
	CmdOrdenarFiltro editor.Comando = "filtersort" // JSON {col, dir}: dir "asc" o "desc"
)

// Mandar ejecuta un comando de la cinta sobre la selección. El cortafuegos de solo
// lectura está en el cromo (`Contexto.Mandar`) y otra vez aquí: la rejilla también
// manda comandos con el teclado.
func (c *Lienzo) Mandar(cmd editor.Comando, valor string) {
	c.guardarEdicion()
	r := c.Rejilla
	switch cmd {
	case editor.Deshacer, editor.Rehacer:
		c.Deshacer(cmd == editor.Rehacer)
		return
	case CmdCopiar:
		r.Copiar(fyne.CurrentApp().Clipboard(), valor == "cut")
		return
	default: // el resto escribe: se mira abajo
	}
	if c.mandarMirar(cmd, valor) || r.SoloLectura || c.mandarProteccion(cmd, valor) {
		return
	}
	// La hoja protegida veta lo que edita celdas, el formato sin su permiso y lo que
	// tiene permiso propio sin él.
	if c.Libro.vetado(cmd) {
		c.avisarProtegida(r.sel)
		return
	}
	if cmd == CmdPegar {
		r.Pegar(fyne.CurrentApp().Clipboard().Content(), valor == "values")
		return // Pegar ya avisa
	}
	if c.mandarHoja(cmd, valor) {
		return // cada una avisa de lo suyo
	}
	c1, f1, c2, f2 := r.Rango()
	if c.mandarFormato(cmd, valor, c1, f1, c2, f2) || c.mandarDatos(cmd, valor, c1, f1, c2, f2) ||
		c.mandarHerramientas(cmd, valor, c1, f1, c2, f2) ||
		c.mandarEsquema(cmd, valor, c1, f1, c2, f2) || c.mandarDinamica(cmd, valor) ||
		c.mandarHipotesis(cmd, valor) || c.mandarRelleno(cmd, valor) ||
		c.mandarMedida(cmd, valor, c1, f1, c2, f2) {
		c.trasCambio()
	}
}

// mandarFormato son los comandos de formato de la pestaña Inicio. Devuelve false si
// no es uno de ellos.
func (c *Lienzo) mandarFormato(cmd editor.Comando, valor string, c1, f1, c2, f2 int) bool {
	r, l := c.Rejilla, c.Libro
	switch cmd {
	case editor.Negrita, editor.Cursiva:
		if !r.mandarTrozo(cmd == editor.Negrita, cmd == editor.Cursiva, nil) {
			l.NegritaOCursiva(cmd == editor.Negrita, r.sel.C, r.sel.F, c1, f1, c2, f2)
		}
	case CmdAlinear:
		l.Alinear(valor, c1, f1, c2, f2)
	case editor.AlinearIzq, editor.AlinearCen, editor.AlinearDer:
		l.Alinear(map[editor.Comando]string{editor.AlinearCen: "center", editor.AlinearDer: "right"}[cmd], c1, f1, c2, f2)
	case CmdFormatoNum:
		if mascara, ok := strings.CutPrefix(valor, "custom:"); ok {
			l.PonerFormatoNumero("custom", mascara, c1, f1, c2, f2)
		} else {
			l.PonerFormatoNumero(valor, "", c1, f1, c2, f2)
		}
	case CmdDecimales:
		l.Decimales(map[bool]int{true: -1, false: 1}[valor == "-1"], c1, f1, c2, f2)
	case CmdEstilo:
		p, ok := parcheJSON(valor)
		if !ok {
			return false
		}
		if !r.mandarTrozo(false, false, p) {
			l.CambiarEstilo(p, c1, f1, c2, f2)
		}
		if strings.Contains(valor, `"rot"`) || strings.Contains(valor, `"wrap"`) || strings.Contains(valor, `"size"`) {
			l.crecerPorTexto(c1, f1, c2, f2)
		}
	case editor.Subrayado, editor.Tachado, editor.Superindice, editor.Subindice:
		c.conmutarFormatoCinta(cmd, c1, f1, c2, f2)
	case CmdBordes:
		l.PonerBordes(valor, c1, f1, c2, f2)
	case CmdQuitarEstil, editor.SinFormato:
		l.QuitarEstilo(c1, f1, c2, f2)
	case CmdCombinar:
		return c.combinar(valor, c1, f1, c2, f2)
	case CmdFijar:
		cols, filas, _ := strings.Cut(valor, ",")
		l.Fijar(enteroJS(cols), enteroJS(filas))
	case CmdDividir:
		return c.dividir(valor)
	default:
		return false // un comando que este lienzo no conoce: el contrato es ignorarlo
	}
	return true
}

// conmutarFormatoCinta conmuta subrayado, tachado, superíndice o subíndice según la celda ancla.
func (c *Lienzo) conmutarFormatoCinta(cmd editor.Comando, c1, f1, c2, f2 int) {
	e := c.Libro.Estilo(c.Rejilla.sel.C, c.Rejilla.sel.F)
	switch cmd {
	case editor.Subrayado:
		c.Libro.CambiarEstilo(conSubraya(!e.Subraya), c1, f1, c2, f2)
	case editor.Tachado:
		c.Libro.CambiarEstilo(conTacha(!e.Tacha), c1, f1, c2, f2)
	case editor.Superindice:
		c.Libro.CambiarEstilo(conSuperindice(!e.Superindice), c1, f1, c2, f2)
	case editor.Subindice:
		c.Libro.CambiarEstilo(conSubindice(!e.Subindice), c1, f1, c2, f2)
	default:
	}
}

// combinar es `merge`: `center` (el botón, y lo que reciben sin valor los scripts y las
// macros) combina y centra, `merge` combina, `unmerge` separa y `content` es la
// combinación de contenido de antes. Si combinar vaciaría celdas escritas, se pregunta
// ANTES, como Excel y Sheets, y lo que se combina es lo que haya al confirmar.
func (c *Lienzo) combinar(valor string, c1, f1, c2, f2 int) bool {
	r, l := c.Rejilla, c.Libro
	switch valor {
	case "unmerge":
		return l.Separar(c1, f1, c2, f2)
	case "content":
		if !l.CombinarContenido(c1, f1, c2, f2) {
			return false
		}
		r.sel, r.ext, r.rangoSel = Celda{C: c1, F: f1}, nil, nil
		return true
	}
	centrar := valor != "merge"
	u, pierde := l.CombinarPierdeDatos(c1, f1, c2, f2)
	if !pierde {
		return c.hacerCombinar(c1, f1, c2, f2, centrar)
	}
	hoja, nombre := l.Activa(), l.Hoja()
	var d *ui.Dialogo
	c.combinarPendiente = func() {
		c.combinarPendiente = nil
		if d != nil {
			d.Cerrar()
		}
		// Entre la pregunta y la respuesta la hoja ha podido cambiar (otra persona, un
		// script, la pestaña): si ya no es la misma, no se combina nada a ciegas.
		if r.SoloLectura || l.Activa() != hoja || l.Hoja() != nombre {
			return
		}
		if l.vetado(CmdCombinar) {
			c.avisarProtegida(u.ancla())
			return
		}
		if c.hacerCombinar(c1, f1, c2, f2, centrar) {
			c.trasCambio()
		}
	}
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(c)
	if lienzo == nil {
		return false // sin ventana no hay a quién preguntar; `combinarPendiente` espera
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relajado := tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.625 * tema.TextoSM.Tam}
	cuerpo := ui.NuevoParrafo(c.t("dialog.sheet.mergeLoses", i18n.Vars{"ref": Ref(u.C1, u.F1)}),
		relajado, ui.Normal, "text", v)
	confirmar := c.combinarPendiente
	d = ui.Confirmacion(c.t("sheet.merge", nil), c.t("ui.cancel", nil), c.t("sheet.merge", nil), true, cuerpo,
		func() { c.combinarPendiente = nil; d.Cerrar() }, confirmar)
	d.RotuloCerrar = c.t("ui.close", nil)
	d.Mostrar(lienzo)
	return false
}

// hacerCombinar combina de verdad y deja la selección en el ancla, sin rango.
func (c *Lienzo) hacerCombinar(c1, f1, c2, f2 int, centrar bool) bool {
	u, ok := c.Libro.Combinar(c1, f1, c2, f2, centrar)
	if !ok {
		return false
	}
	c.Rejilla.sel, c.Rejilla.ext = u.ancla(), nil
	return true
}

// mandarHerramientas son Σ (`autosum`) y «Limpiar texto» (`cleantext`). Devuelve false si
// no es uno de ellos o si no ha cambiado nada.
func (c *Lienzo) mandarHerramientas(cmd editor.Comando, valor string, c1, f1, c2, f2 int) bool {
	switch cmd {
	case CmdLimpiarTexto:
		return c.Libro.LimpiarTexto(valor, c1, f1, c2, f2)
	case CmdAutosuma:
		if c.Libro.Autosuma(valor, c1, f1, c2, f2) {
			return true
		}
		// Sin números al lado, como Excel: la celda se abre con la función para que el
		// rango se elija con el ratón o se teclee.
		fn := valor
		if !slices.Contains(FuncionesAutosuma, fn) {
			fn = "SUM"
		}
		c.Rejilla.Editar("=" + fn + "(")
	default: // los demás comandos los atienden las otras ramas de Mandar
	}
	return false
}

// hastaElFin es el final de lo elegido, con las filas y las columnas enteras hasta el de la hoja:
// su cabecera elige solo hasta donde se ve.
func (r *Rejilla) hastaElFin(c1, f1, c2, f2 int) (c, f int) {
	if f1 == 0 && f2 >= r.Fils-1 {
		f2 = MaxFilas - 1
	}
	if c1 == 0 && c2 >= r.Cols-1 {
		c2 = MaxColumnas - 1
	}
	return c2, f2
}

// mandarDatos son los comandos de la pestaña Datos. Devuelve false si no es uno de
// ellos.
func (c *Lienzo) mandarDatos(cmd editor.Comando, valor string, c1, f1, c2, f2 int) bool {
	r, l := c.Rejilla, c.Libro
	switch cmd {
	case CmdOrdenar:
		l.Ordenar(valor == "desc", r.sel, c1, f1, c2, f2)
	case CmdDuplicados:
		n := l.QuitarDuplicados(c1, f1, c2, f2)
		if n == 0 {
			return true
		}
		r.sel, r.ext, r.rangoSel = Celda{C: c1, F: f1}, &Celda{C: c2, F: f2 - n}, nil
		if c.AlAviso != nil {
			c.AlAviso(ui.AvisoInfo, c.t("sheet.msg.dupesRemoved", nil), c.t("sheet.msg.dupesRemoved.detail", i18n.Vars{"count": n}))
		}
	case CmdTextoCols:
		l.TextoEnColumnas(valor, c1, f1, f2)
	case CmdInsFila, CmdInsCol, CmdBorrarFilas, CmdBorrarCols:
		c2, f2 = r.hastaElFin(c1, f1, c2, f2)
		l.Estructura(string(cmd), valor, c1, f1, c2, f2)
		r.ext, r.rangoSel = nil, nil
	case CmdAutofiltro:
		return l.AlternarAutofiltro(c1, f1, c2, f2)
	case CmdFiltrar:
		var req struct {
			Col    any  `json:"col"`
			Value  any  `json:"value"`
			Hidden bool `json:"hidden"`
		}
		if json.Unmarshal([]byte(valor), &req) != nil {
			return false
		}
		return l.Filtrar(enteroJS(req.Col), textosJS(req.Value), req.Hidden)
	case CmdCondFiltro:
		var req struct {
			Col  any             `json:"col"`
			Cond json.RawMessage `json:"cond"`
		}
		if json.Unmarshal([]byte(valor), &req) != nil {
			return false
		}
		// Solo un `null` explícito quita la condición; una que no vale no toca nada.
		if strings.TrimSpace(string(req.Cond)) == "null" {
			return l.PonerCondicionFiltro(enteroJS(req.Col), nil)
		}
		var crudo any
		if json.Unmarshal(req.Cond, &crudo) != nil {
			return false
		}
		cond, ok := sanearCondFiltro(crudo)
		return ok && l.PonerCondicionFiltro(enteroJS(req.Col), &cond)
	case CmdOrdenarFiltro:
		var req struct {
			Col any    `json:"col"`
			Dir string `json:"dir"`
		}
		if json.Unmarshal([]byte(valor), &req) != nil {
			return false
		}
		return l.OrdenarFiltro(enteroJS(req.Col), req.Dir == "desc")
	default:
		return c.mandarReglas(cmd, valor) || c.mandarObjetos(cmd, valor)
	}
	return true
}

// textosJS es el `value` de `filterset`: un texto, o varios; otra cosa es el texto vacío.
func textosJS(v any) []string {
	lista, varios := v.([]any)
	if !varios {
		s, _ := v.(string)
		return []string{s}
	}
	out := make([]string, 0, len(lista))
	for _, x := range lista {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// mandarReglas son los comandos de las reglas de la hoja: formato condicional y
// validaciones de datos.
func (c *Lienzo) mandarReglas(cmd editor.Comando, valor string) bool {
	l := c.Libro
	switch cmd {
	case CmdCondAnadir:
		var crudo reglaCruda
		if json.Unmarshal([]byte(valor), &crudo) == nil {
			l.AnadirCondicion(crudo)
		}
	case CmdValAnadir:
		var crudo validacionCruda
		if json.Unmarshal([]byte(valor), &crudo) == nil {
			l.AnadirValidacion(crudo)
		}
	case CmdValQuitar:
		l.QuitarValidacion(enteroJS(valor))
	case CmdBloque:
		c1, f1, _, _ := c.Rejilla.Rango()
		l.ColocarBloque(valor, c1, f1)
	case CmdNombrePoner, CmdNombreQuitar:
		if codigo := l.MandarNombre(string(cmd), valor); codigo != "" && c.AlAviso != nil {
			c.AlAviso(ui.AvisoAdvertencia, c.t("names.title", nil), c.t(ClaveErrorNombre[codigo], nil))
		}
	case CmdCondQuitar:
		l.QuitarCondicion(enteroJS(valor))
	case CmdCondMover:
		i, dir, _ := strings.Cut(valor, ",")
		l.MoverCondicion(enteroJS(i), enteroJS(dir))
	default:
		return false
	}
	return true
}

// trasCambio es lo que sigue a cualquier cambio del libro: la rejilla se repinta, la
// barra de fórmulas y la de hojas se enteran, y el cromo también.
func (c *Lienzo) trasCambio() {
	c.sincronizar()
	c.Rejilla.Refresh()
	c.avisar()
}

// campoDeEstilo copia, por su nombre en la web, un campo de un estilo crudo a otro.
var campoDeEstilo = map[string]func(c, p *estiloCrudo){
	"font":   func(c, p *estiloCrudo) { c.Fuente = p.Fuente },
	"size":   func(c, p *estiloCrudo) { c.Tam = p.Tam },
	"color":  func(c, p *estiloCrudo) { c.Tinta = p.Tinta },
	"fill":   func(c, p *estiloCrudo) { c.Relleno = p.Relleno },
	"u":      func(c, p *estiloCrudo) { c.Subraya = p.Subraya },
	"ul":     func(c, p *estiloCrudo) { c.Raya = p.Raya },
	"s":      func(c, p *estiloCrudo) { c.Tacha = p.Tacha },
	"sup":    func(c, p *estiloCrudo) { c.Superindice = p.Superindice },
	"sub":    func(c, p *estiloCrudo) { c.Subindice = p.Subindice },
	"valign": func(c, p *estiloCrudo) { c.Vertical = p.Vertical },
	"wrap":   func(c, p *estiloCrudo) { c.Ajustar = p.Ajustar },
	"rot":    func(c, p *estiloCrudo) { c.Giro = p.Giro },
	"indent": func(c, p *estiloCrudo) { c.Sangria = p.Sangria },
	"shrink": func(c, p *estiloCrudo) { c.Reducir = p.Reducir },
	"border": func(c, p *estiloCrudo) { c.Bordes = p.Bordes },
	"locked": func(c, p *estiloCrudo) { c.Bloq = p.Bloq },
	"hidden": func(c, p *estiloCrudo) { c.Oculta = p.Oculta },
}

// parcheJSON lee el valor del comando `style`: cada clave presente sustituye a la del
// estilo, y `null` la quita (`mergeCellStyle`).
func parcheJSON(valor string) (Parche, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(valor), &m) != nil {
		return nil, false
	}
	var p estiloCrudo
	if json.Unmarshal([]byte(valor), &p) != nil {
		return nil, false
	}
	return func(c *estiloCrudo) {
		for k := range m {
			if copiar := campoDeEstilo[k]; copiar != nil {
				copiar(c, &p)
			}
		}
	}, true
}

// EstadoCinta es el `SheetRibbonState` que la cinta pinta: el formato de número y el
// visual de la celda ancla, y los paneles inmovilizados de la hoja.
type EstadoCinta struct {
	Numero     FormatoNum
	Estilo     Estilo
	Fijas      Fijas
	Autofiltro bool
	// Protegida y ProtegidoLibro, con si piden contraseña para quitarlas.
	Protegida, ProtegidoLibro bool
	ConClave, ConClaveLibro   bool
	// Rangos son las referencias de los rangos editables de la hoja protegida
	// (`protectRanges`), que el panel de la protección enseña.
	Rangos []string
	// Tabla es la tabla con formato que cubre la celda ancla (`table`), o nil.
	Tabla *TablaFmt
	// Seleccion es el rango en A1 (`selection`), con el que se prellenan los paneles.
	Seleccion string
}

// Estado es el estado de la celda ancla para la cinta.
func (c *Lienzo) Estado() EstadoCinta {
	s := c.Rejilla.sel
	e := EstadoCinta{
		Numero: c.Libro.FormatoNumero(s.C, s.F), Estilo: c.Libro.Estilo(s.C, s.F), Fijas: c.Libro.Fijas(),
		Autofiltro: c.Libro.Autofiltro() != nil,
	}
	if p := c.Libro.Proteccion(); p != nil {
		e.Protegida, e.ConClave = true, p.HasPassword
		for _, g := range p.Ranges {
			e.Rangos = append(e.Rangos, g.Ref)
		}
	}
	if p := c.Libro.ProteccionLibro(); p != nil {
		e.ProtegidoLibro, e.ConClaveLibro = true, p.HasPassword
	}
	if t, i := c.Libro.TablaEn(s.C, s.F); i >= 0 {
		e.Tabla = &t
	}
	e.Seleccion = rangoTexto(c.Rejilla)
	return e
}

// Formato es el `FormatState` de la celda ancla: negrita, cursiva y alineación del
// envoltorio, subrayado y tachado del estilo, y si se puede deshacer.
func (c *Lienzo) Formato() editor.Formato {
	s := c.Rejilla.sel
	b, i, a := c.Libro.Formato(s.C, s.F)
	e := c.Libro.Estilo(s.C, s.F)
	tam := ""
	if e.Tam > 0 {
		tam = strconv.Itoa(e.Tam)
	}
	f := editor.Formato{
		Negrita: b, Cursiva: i, Subrayado: e.Subraya, Tachado: e.Tacha,
		Fuente: e.Fuente, Tamano: tam, ColorTexto: e.Tinta, ColorFondo: e.Relleno,
		AlineacionVertical: e.Vertical, AjustarTexto: e.Ajustar,
		PuedeDeshacer: c.Libro.PuedeDeshacer(), PuedeRehacer: c.Libro.PuedeRehacer(),
	}
	if t := c.Rejilla.trozoVivo(); t != nil { // lo que se va a cambiar es el trozo elegido
		x := c.Libro.letraDelTrozo(t)
		f.Negrita, f.Cursiva, f.Subrayado, f.Tachado = x.Negrita, x.Cursiva, x.Subraya, x.Tacha
	}
	switch a {
	case "center":
		f.Alineacion = editor.Centro
	case "right":
		f.Alineacion = editor.Derecha
	}
	return f
}
