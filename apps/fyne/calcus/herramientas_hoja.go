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
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # Las herramientas de la hoja (`herramienta` de SheetCanvas.tsx)
//
// La brocha, los estilos con nombre, el pegado especial, ordenar por varias columnas, las
// series, las estadísticas, las casillas, las hojas ocultas, el rastreo, «Ir a especial» y
// lo que se ve de la hoja. Las que tienen cuadro (`dialogos_hoja.go`) lo abren si llegan sin
// valor y actúan si lo traen: la cinta, el menú contextual y el teléfono dan el mismo.

// Los comandos, con el nombre y el valor de la web.
const (
	CmdPegadoEspecial   editor.Comando = "pastespecial" // JSON {what, op?, transpose?}
	CmdEstiloCelda      editor.Comando = "cellstyle"    // uno de EstilosCelda
	CmdOrdenVarias      editor.Comando = "sortmulti"    // JSON {header, keys: [{col, desc?}]}
	CmdSerie            editor.Comando = "series"       // JSON {type, step, stop?}
	CmdEstadisticas     editor.Comando = "colstats"
	CmdCasilla          editor.Comando = "checkbox"
	CmdOcultarHoja      editor.Comando = "hidesheet" // el índice, o nada: la activa
	CmdMostrarHoja      editor.Comando = "showsheet" // el índice, o nada: se pregunta si hay varias
	CmdPrecedentes      editor.Comando = "traceprec"
	CmdDependientes     editor.Comando = "tracedep"
	CmdQuitarRastreo    editor.Comando = "traceclear"
	CmdIrAEspecial      editor.Comando = "gotospecial" // una de ClasesEspecial
	CmdMostrarFormulas  editor.Comando = "showformulas"
	CmdCruz             editor.Comando = "crosshair"
	CmdCuadricula       editor.Comando = "gridlines"
	CmdImpresion        editor.Comando = "pagesetup"    // JSON de analisis.Impresion
	CmdEncabezadoYPie   editor.Comando = "headerfooter" // JSON de analisis.EncabezadoHoja; null, los de serie
	CmdSaltoFila        editor.Comando = "rowbreak"
	CmdSaltoColumna     editor.Comando = "colbreak"
	CmdQuitarSaltos     editor.Comando = "clearbreaks"
	CmdVerSaltos        editor.Comando = "breakview"
	CmdEncabezadosDeVer editor.Comando = "headings"
	CmdImprimirRango    editor.Comando = "printselection"
)

// vistaPersonal es `VistaHoja`: lo que cada cual ve de la hoja, en su dispositivo. No es del
// documento, así que ni se guarda en él ni se deshace.
type vistaPersonal struct {
	Formulas bool `json:"formulas,omitempty"`
	Cruz     bool `json:"cruz,omitempty"`
	Saltos   bool `json:"saltos,omitempty"`
}

// claveVista es su clave en el almacén de la persona.
const claveVista = "sytue-calcus-vista"

func leerVistaPersonal() vistaPersonal {
	var v vistaPersonal
	if editor.Personal != nil && json.Unmarshal([]byte(editor.Personal.Leer(claveVista)), &v) != nil {
		return vistaPersonal{}
	}
	return v
}

func (v vistaPersonal) guardar() {
	if editor.Personal == nil {
		return
	}
	texto := ""
	if v != (vistaPersonal{}) {
		b, _ := json.Marshal(v)
		texto = string(b)
	}
	editor.Personal.Poner(claveVista, texto)
}

// rastreoVivo son las marcas de rastreo, con el libro al que corresponden: al cambiar algo,
// se quitan.
type rastreoVivo struct {
	rastro
	hoja    int
	version uint64
}

// Rastreo son las marcas que valen ahora, o nil.
func (r *Rejilla) Rastreo() *rastro {
	if r.rastreo == nil || r.rastreo.hoja != r.L.Activa() || r.rastreo.version != r.L.version {
		return nil
	}
	return &r.rastreo.rastro
}

// rect es la selección como rectángulo, sin la cola vacía de una columna entera.
func (r *Rejilla) rect() formula.Rect {
	c1, f1, c2, f2 := r.Rango()
	uc, uf := r.L.Usado()
	return sinCola(formula.Rect{C1: c1, R1: f1, C2: c2, R2: f2}, uc, uf)
}

// elegir deja seleccionado un rectángulo.
func (r *Rejilla) elegir(rc formula.Rect) { r.SeleccionarDestino(rc.C1, rc.R1, rc.C2, rc.R2) }

// texto traduce con la del lienzo, o devuelve la clave.
func (r *Rejilla) texto(clave string) string {
	if r.T == nil {
		return clave
	}
	return r.T(clave, nil)
}

// pintarBrocha aplica la brocha cargada a lo que se acaba de elegir en esa zona.
func (r *Rejilla) pintarBrocha(zona int) {
	if r.brocha != nil && r.AlBrocha != nil && (zona == zonaCelda || zona == zonaCabCol || zona == zonaCabFila || zona == zonaEsquina) {
		r.AlBrocha()
	}
}

// soltarAMedias suelta lo que esté a medio hacer (Esc): la brocha y, si no, el mensaje de
// entrada de la celda.
func (r *Rejilla) soltarAMedias() bool {
	switch {
	case r.brocha != nil:
		r.brocha = nil
		if r.AlMoverse != nil {
			r.AlMoverse() // la cinta apaga su botón
		}
	case r.MensajeEntrada() != nil:
		k := r.sel
		r.avisoCerrado = &k
	default:
		return false
	}
	r.Refresh()
	return true
}

// MensajeEntrada es la validación de la celda activa si tiene algo que decir y no se ha
// cerrado, o nil.
func (r *Rejilla) MensajeEntrada() *Validacion {
	if r.editando || (r.avisoCerrado != nil && *r.avisoCerrado == r.sel) {
		return nil
	}
	if v := r.L.validacionEn(r.sel.C, r.sel.F); v != nil && (v.Aviso != "" || v.TituloAviso != "") {
		return v
	}
	return nil
}

// mensajeEntrada es lo que lee el lector de pantalla del mensaje de una celda.
func (l *Libro) mensajeEntrada(k Celda) string {
	v := l.validacionEn(k.C, k.F)
	if v == nil {
		return ""
	}
	return strings.Join(slices.DeleteFunc([]string{v.TituloAviso, v.Aviso}, func(s string) bool { return s == "" }), ". ")
}

// casillaPintada dice si en esa celda se pinta una casilla y si está marcada: con un texto o
// un número escritos se ve lo escrito, y con «Mostrar fórmulas», la fórmula.
func (l *Libro) casillaPintada(c, f int, formulas bool) (marcada, si bool) {
	if !l.esCasilla(c, f) || (formulas && esFormula(l.HTML(c, f)) && !l.FormulaOculta(c, f)) {
		return false, false
	}
	switch v := l.Valor(c, f).(type) {
	case bool:
		return v, true
	case string:
		return false, v == ""
	}
	return false, false
}

func claveCasilla(marcada bool) string {
	if marcada {
		return "sheet.checkbox.on"
	}
	return "sheet.checkbox.off"
}

// LadoCasilla es el `width="16"` del dibujo de la casilla.
const LadoCasilla float32 = 16

// enCasilla dice si un punto cae en el dibujo de la casilla de esa celda; con el dedo, que no
// apunta a 16 px, vale toda la celda.
func (r *Rejilla) enCasilla(p fyne.Position, c Celda) bool {
	if u, ok := r.L.FusionEn(c.C, c.F); ok {
		c = u.ancla()
	}
	if _, si := r.L.casillaPintada(c.C, c.F, r.personal.Formulas); !si || r.SoloLectura {
		return false
	}
	if esMovil() {
		return true
	}
	vw := r.vista()
	w, h, _ := vw.caja(c.C, c.F)
	lado := LadoCasilla * vw.z
	return dentro(p, fyne.NewPos(vw.x(c.C)+(w-lado)/2, vw.y(c.F)+(h-lado)/2), fyne.NewSize(lado, lado))
}

// casillasElegidas son las de la selección, sin lo que no se ve.
func (r *Rejilla) casillasElegidas() []Celda {
	rc := r.rect()
	// Una columna entera elegida llega al final de la hoja: solo hay casillas donde haya una
	// validación, y de ahí no se pasa.
	fin := -1
	for _, v := range r.L.Validaciones() {
		if a, ok := formula.ParseRangeRef(v.Rango); ok && v.Tipo == "checkbox" {
			fin = max(fin, a.R2)
		}
	}
	rc.R2 = min(rc.R2, fin)
	filaOculta, colOculta := dentroDe(r.L.FilasOcultas()), dentroDe(r.L.ColumnasOcultas())
	var out []Celda
	for f := rc.R1; f <= rc.R2; f++ {
		if filaOculta(f) {
			continue
		}
		for c := rc.C1; c <= rc.C2; c++ {
			if !colOculta(c) && r.L.esCasilla(c, f) {
				out = append(out, Celda{C: c, F: f})
			}
		}
	}
	return out
}

// alternarCasillas marca o desmarca esas casillas en un paso, sin tocar las bloqueadas ni las
// que calcula una fórmula.
func (c *Lienzo) alternarCasillas(celdas []Celda) {
	if c.Rejilla.SoloLectura || len(celdas) == 0 {
		return
	}
	libres := slices.DeleteFunc(slices.Clone(celdas), func(k Celda) bool {
		return !c.Libro.Editable(k.C, k.F) || esFormula(c.Libro.HTML(k.C, k.F))
	})
	if len(libres) == 0 {
		if k := celdas[0]; !c.Libro.Editable(k.C, k.F) {
			c.avisarProtegida(k)
		}
		return
	}
	c.Libro.AlternarCasillas(libres)
	c.trasCambio()
}

// advertir y contar son los avisos de estas herramientas: la primera, de lo que no se puede
// hacer; la segunda, de lo que ha pasado.
func (c *Lienzo) advertir(titulo, detalle string) {
	if c.AlAviso != nil {
		if detalle != "" {
			detalle = c.t(detalle, nil)
		}
		c.AlAviso(ui.AvisoAdvertencia, c.t(titulo, nil), detalle)
	}
}

func (c *Lienzo) contar(titulo, detalle string, vars i18n.Vars) {
	if c.AlAviso != nil {
		if detalle != "" {
			detalle = c.t(detalle, vars)
		}
		c.AlAviso(ui.AvisoInfo, c.t(titulo, vars), detalle)
	}
}

// filasQueNoSeVen y colsQueNoSeVen son lo oculto de la hoja activa: el filtro, el esquema
// plegado y lo oculto a mano.
func (c *Lienzo) filasQueNoSeVen() func(int) bool { return dentroDe(c.Libro.FilasOcultas()) }
func (c *Lienzo) colsQueNoSeVen() func(int) bool  { return dentroDe(c.Libro.ColumnasOcultas()) }

// mandarMirar son las que solo miran: valen también en un documento de solo lectura y con la
// hoja protegida. false si no es una de ellas.
func (c *Lienzo) mandarMirar(cmd editor.Comando, valor string) bool {
	r := c.Rejilla
	switch cmd {
	case CmdEstadisticas:
		c.estadisticasDeColumna()
	case CmdPrecedentes, CmdDependientes:
		c.rastrear(cmd == CmdDependientes)
	case CmdQuitarRastreo:
		r.rastreo = nil
	case CmdEvaluarFormula:
		c.evaluarFormula()
	case CmdIrAEspecial:
		c.irAEspecial(valor)
	case CmdInspeccion:
		c.alternarInspeccion()
	case CmdMostrarFormulas:
		r.personal.Formulas = !r.personal.Formulas
		r.personal.guardar()
	case CmdCruz:
		r.personal.Cruz = !r.personal.Cruz
		r.personal.guardar()
	case CmdImprimirRango:
		if c.AlImprimirSeleccion != nil {
			c.AlImprimirSeleccion(model.SeleccionImpresa{Hoja: c.Libro.Activa(), Rango: r.seleccionParaImprimir()})
		}
	case CmdVerSaltos:
		r.personal.Saltos = !r.personal.Saltos
		r.personal.guardar()
	default:
		return false
	}
	r.Refresh()
	if c.AlSeleccionar != nil {
		c.AlSeleccionar() // la cinta enciende o apaga su botón
	}
	return true
}

// mandarHoja son las que cambian el documento. Cada una avisa de lo suyo y deja UN paso de
// deshacer. false si no es una de ellas; llega ya pasada la protección de la hoja.
func (c *Lienzo) mandarHoja(cmd editor.Comando, valor string) bool {
	r, l := c.Rejilla, c.Libro
	rc := r.rect()
	switch cmd {
	case editor.CopiarFormato:
		c.cargarBrocha()
	case CmdEstiloCelda:
		if slices.Contains(EstilosCelda, valor) {
			l.aplicar(l.ponerEstiloDeCelda(rc, valor, c.filasQueNoSeVen()))
			c.trasCambio()
		}
	case CmdBordes:
		o, ok := saneaBorde(valor)
		if !ok {
			return false // los de siempre: "all", "outer", "bottom" y "none"
		}
		l.aplicar(l.ponerBordes(rc, o))
		c.trasCambio()
	case CmdPegadoEspecial:
		if o, ok := saneaPegado(valor); ok {
			c.pegarComo(o)
		} else if valor == "" {
			c.cuadroPegado()
		}
	case CmdOrdenVarias:
		c.ordenarVarias(valor)
	case CmdDinamicaDetalle:
		c.pedirDetalle()
	case CmdCasilla:
		l.PonerCasillas(rc, r.sel)
		c.trasCambio()
	case CmdOcultarHoja, CmdMostrarHoja:
		c.mandarVisibilidad(cmd == CmdOcultarHoja, valor)
	case CmdCuadricula:
		l.AlternarCuadricula()
		c.trasCambio()
	case CmdEncabezadosDeVer:
		l.AlternarEncabezados()
		r.desX, r.desY = clampF(r.desX, 0, r.maxDesX()), clampF(r.desY, 0, r.maxDesY())
		c.trasCambio()
	default:
		return c.mandarCalculos(cmd, valor) || c.mandarPapel(cmd, valor)
	}
	return true
}

// mandarCalculos son las que sacan datos de otros: con `valor`, lo hacen; sin él, preguntan.
func (c *Lienzo) mandarCalculos(cmd editor.Comando, valor string) bool {
	switch cmd {
	case CmdSerie:
		c.serie(valor)
	case CmdRellenoRapido:
		c.rellenoRapido()
	case CmdAnalisisRapido:
		c.analizar(valor)
	case CmdConsolidar:
		c.consolidar(valor)
	case CmdPrevision:
		c.prevision(valor)
	case CmdFiltroAvanzado:
		c.filtrarAvanzado(valor)
	case CmdNombresDeSeleccion:
		c.nombrarSeleccion(valor)
	default:
		return false
	}
	return true
}

// cargarBrocha se queda con el formato de lo elegido; pulsada otra vez, lo suelta. No cambia nada.
func (c *Lienzo) cargarBrocha() {
	r := c.Rejilla
	if r.brocha == nil {
		r.brocha = c.Libro.FormatoDe(r.rect())
	} else {
		r.brocha = nil
	}
	r.Refresh()
	if c.AlSeleccionar != nil {
		c.AlSeleccionar()
	}
}

// aplicarBrocha pinta lo elegido y suelta la brocha: vale para una vez, como en Docus.
func (c *Lienzo) aplicarBrocha() {
	r, l := c.Rejilla, c.Libro
	o := r.brocha
	r.brocha = nil
	if o == nil || r.SoloLectura {
		return
	}
	if l.vetado(editor.CopiarFormato) {
		c.avisarProtegida(r.sel)
		r.Refresh()
		return
	}
	b, rc := l.pintarFormato(o, r.rect(), c.filasQueNoSeVen(), c.colsQueNoSeVen())
	l.aplicar(b)
	r.elegir(rc)
	c.trasCambio()
}

// pegarComo pega del portapapeles como pide la orden (el cuadro «Pegado especial»).
func (c *Lienzo) pegarComo(o ordenPegado) {
	r, l := c.Rejilla, c.Libro
	texto := fyne.CurrentApp().Clipboard().Content()
	if texto == "" {
		c.advertir("sheet.msg.pasteFailed", "sheet.msg.clipboardEmpty")
		return
	}
	rc := r.rect()
	ancla := Celda{C: rc.C1, F: rc.R1}
	origen := ancla
	var copiado [][]celdaCopia
	if cp := r.loCopiado(texto); cp != nil {
		copiado, origen = cp.celdas, Celda{C: cp.c0, F: cp.filas[0]}
	} else {
		copiado = mapa(leerTSV(texto), tecleada)
	}
	b, pegado, saltadas, codigo := l.pegarEspecial(copiado, origen, ancla, o, c.filasQueNoSeVen())
	switch {
	case codigo == errCombinadas:
		c.advertir("sheet.msg.pasteFailed", "sheet.msg.mergedCells")
		return
	case codigo != "":
		return
	}
	l.aplicar(b)
	r.elegir(pegado)
	c.trasCambio()
	if saltadas > 0 {
		c.contar("sheet.paste.skipped", "", i18n.Vars{"n": saltadas})
	}
	r.recuperarFoco()
}

// ordenarVarias ordena lo elegido —sin las filas y columnas vacías de más allá de los datos—
// o, con una celda suelta, todo lo usado; sin valor abre su cuadro.
func (c *Lienzo) ordenarVarias(valor string) {
	r, l := c.Rejilla, c.Libro
	c1, f1, c2, f2, hay := l.usado()
	rc := formula.Rect{C1: c1, R1: f1, C2: c2, R2: f2}
	if r.ext != nil {
		sel := r.rect()
		sel.C2, sel.R2 = min(sel.C2, c2), min(sel.R2, f2)
		rc = sel
	}
	switch {
	case !hay || rc.R2 <= rc.R1 || rc.C2 < rc.C1:
		c.advertir("sheet.sortMulti", "sheet.sort.nothing")
		return
	case l.hayCombinadas(rc):
		c.advertir("sheet.sortMulti", "sheet.msg.mergedCells")
		return
	case valor == "":
		c.cuadroOrden(rc)
		return
	}
	o, ok := saneaOrden(valor, rc)
	if !ok {
		return
	}
	estilo, cabeza := l.estiloVisto(l.h()), 0
	if o.Cabecera {
		cabeza = 1
	}
	if o.Columnas {
		cols := visiblesEntre(rc.C1+cabeza, rc.C2, c.colsQueNoSeVen())
		nuevas := filasOrdenadas(cols, o.Claves, func(f, c int) formula.Value { return l.Valor(c, f) }, func(f, c int) estiloVisto { return estilo(c, f) })
		if !slices.Equal(cols, nuevas) {
			l.aplicar(l.moverColumnas(rc, nuevas, cols))
		}
	} else {
		// Lo oculto a mano no se mueve de su sitio; lo que esconde un filtro, sí: el filtro va
		// por valor y sigue ocultándolo donde caiga (como «Ordenar» de su desplegable).
		filas := visiblesEntre(rc.R1+cabeza, rc.R2, dentroDe(l.filasPlegadas()))
		nuevas := filasOrdenadas(filas, o.Claves, l.Valor, estilo)
		if !slices.Equal(filas, nuevas) {
			l.aplicar(l.moverFilas(rc, nuevas, filas))
		}
	}
	r.elegir(rc)
	c.trasCambio()
}

// serie rellena una serie desde la primera celda de lo elegido; sin valor abre su cuadro con
// la que sugieren las dos primeras.
func (c *Lienzo) serie(valor string) {
	r, l := c.Rejilla, c.Libro
	rc := r.rect()
	if valor == "" {
		suelta := r.ext == nil
		a := l.Valor(rc.C1, rc.R1)
		if a == "" || a == nil {
			c.advertir("sheet.series", "sheet.series.noSeed")
			return
		}
		if _, mal := a.(formula.Error); mal {
			c.advertir("sheet.series", "sheet.series.noSeed")
			return
		}
		var b any
		switch {
		case suelta:
		case rc.R1 == rc.R2:
			b = semilla(l.Valor(rc.C1+1, rc.R1))
		default:
			b = semilla(l.Valor(rc.C1, rc.R1+1))
		}
		esFecha := esFormatoDeFecha(l.formatoDe(Celda{C: rc.C1, F: rc.R1}))
		if s, ok := a.(string); ok {
			_, tecleada := fechaTecleada(s)
			esFecha = esFecha || tecleada
		}
		c.cuadroSerie(serieSugerida(semilla(a), b, esFecha), suelta)
		return
	}
	o, ok := saneaSerie(valor)
	if !ok {
		return
	}
	b, hecho, codigo := l.rellenarSerie(rc, o, r.listasDeSeries(), c.filasQueNoSeVen(), c.colsQueNoSeVen())
	switch codigo {
	case errCombinadas:
		c.advertir("sheet.series", "sheet.msg.mergedCells")
		return
	case errSinSemilla:
		c.advertir("sheet.series", "sheet.series.noSeed")
		return
	case errSinRango:
		c.advertir("sheet.series", "sheet.series.stopNeeded")
		return
	}
	l.aplicar(b)
	r.elegir(hecho)
	c.trasCambio()
}

// semilla es lo que cuenta de una celda para sugerir una serie: su número (o su fecha), su
// texto, o nil.
func semilla(v formula.Value) any {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		if x == "" {
			return nil
		}
		if n, ok := fechaTecleada(x); ok {
			return n
		}
		return x
	}
	return nil
}

// estadisticasDeColumna abre el resumen de una columna, o del trozo de ella que se haya
// elegido, sin lo que esconde el filtro.
func (c *Lienzo) estadisticasDeColumna() {
	r, l := c.Rejilla, c.Libro
	rc := r.rect()
	col := r.sel.C
	r1, r2 := 0, MaxFilas-1
	if r.ext != nil && rc.C1 == rc.C2 {
		r1, r2 = rc.R1, rc.R2
	}
	_, ultima := l.Usado()
	// Lo que derrama una fórmula llega más abajo que lo escrito. La marca del motor solo
	// crece, así que se vuelve atrás hasta el último valor.
	_, marca := l.motor.UsedRange(l.Hoja())
	for marca > ultima && l.Valor(col, marca) == "" {
		marca--
	}
	r2 = min(r2, max(ultima, marca))
	desde, titulo := r1, ""
	if pareceCabecera(formula.Rect{C1: col, R1: r1, C2: col, R2: r2}, l.Valor) {
		desde, titulo = r1+1, formula.Display(l.Valor(col, r1))
	}
	valores := mapear(visiblesEntre(desde, r2, c.filasQueNoSeVen()), func(f int) formula.Value { return l.Valor(col, f) })
	c.cuadroEstadisticas(col, titulo, estadisticasDeColumna(valores), l.h().formatoDe(Celda{C: col, F: desde}))
}

// mandarVisibilidad oculta o enseña una hoja. Es estructura del libro: con él protegido, no.
func (c *Lienzo) mandarVisibilidad(ocultar bool, valor string) {
	l := c.Libro
	i, err := strconv.Atoi(valor)
	if valor != "" && err != nil {
		return
	}
	if !ocultar && valor == "" {
		ocultas := l.HojasOcultas()
		if len(ocultas) == 0 || !c.estructura() {
			return
		}
		if len(ocultas) > 1 {
			c.cuadroMostrarHojas(ocultas)
			return
		}
		i = ocultas[0]
	} else if valor == "" {
		i = l.Activa()
	}
	if ocultar {
		c.OcultarHoja(i)
	} else {
		c.MostrarHoja(i)
	}
}

// OcultarHoja quita la hoja i de la barra; la última a la vista no se puede. MostrarHoja la
// devuelve y va a ella.
func (c *Lienzo) OcultarHoja(i int) {
	if c.Rejilla.SoloLectura || !c.estructura() {
		return
	}
	antes := c.Libro.Activa()
	if !c.Libro.OcultarHoja(i) {
		return
	}
	if c.Libro.Activa() != antes {
		c.trasCambiarHoja()
	}
	c.trasCambio()
}

func (c *Lienzo) MostrarHoja(i int) {
	if c.Rejilla.SoloLectura || !c.estructura() || !c.Libro.MostrarHoja(i) {
		return
	}
	c.trasCambiarHoja()
	c.trasCambio()
}

// rastrear marca de qué celdas sale la fórmula activa o qué fórmulas usan la celda activa.
func (c *Lienzo) rastrear(deps bool) {
	r, l := c.Rejilla, c.Libro
	libro := libroIrA{hojas: l.Hojas(), activa: l.Activa(), nombres: l.Nombres()}
	oculta := func(h int, k Celda) bool {
		return l.f.hojas[h].proteccion != nil && l.f.hojas[h].estilos[k].Oculta
	}
	var ra rastro
	titulo := "sheet.trace.precedents"
	if deps {
		titulo = "sheet.trace.dependents"
		hojas := make([]map[Celda]string, len(l.f.hojas))
		for i := range l.f.hojas {
			hojas[i] = l.f.hojas[i].celdas
		}
		ra = dependientes(hojas, r.sel, libro, oculta, l.tablasDesde)
	} else {
		// De una fórmula oculta no se dice nada que no diga ya la barra: como si no la hubiera.
		f := l.Crudo(r.sel.C, r.sel.F)
		if !strings.HasPrefix(f, "=") || oculta(l.Activa(), r.sel) {
			f = ""
		}
		ra = precedentes(f, r.sel, libro, l.tablasDesde(l.Activa(), r.sel))
	}
	r.rastreo = nil
	if len(ra.aqui)+ra.fuera == 0 {
		if deps {
			c.advertir("sheet.trace.noDependents", "")
		} else {
			c.advertir("sheet.trace.noPrecedents", "")
		}
		return
	}
	r.rastreo = &rastreoVivo{rastro: ra, hoja: l.Activa(), version: l.version}
	// Las flechas solo las ve quien mira, y las de otras hojas no las ve nadie.
	c.contar(titulo, "sheet.trace.count", i18n.Vars{"n": len(ra.aqui), "m": ra.fuera})
}

// crecerPorTexto es `conAltoDeTexto`: da a las filas del rango el alto que piden sus textos
// girados y los que ocupan varias líneas, en el mismo paso de deshacer que los puso: solo
// crece, y solo donde hay texto.
func (l *Libro) crecerPorTexto(c1, f1, c2, f2 int) {
	h, rejilla, crecen := l.h(), l.rejillaDe(), false
	for f, alto := range l.altosDeTexto(formula.Rect{C1: c1, R1: f1, C2: c2, R2: f2}) {
		if alto > l.MedidaDe(false, f) {
			px := float64(min(AltoMax, alto))
			h.altos = conMedidas(h.altos, []int{f}, &px, AltoCelda, AltoMax)
			l.version++
			crecen = true
		}
	}
	if crecen {
		l.seguirCeldas(rejilla, nil)
	}
}

// altosDeTexto es lo que piden de alto los textos girados y los de varias líneas de cada fila
// del rango.
func (l *Libro) altosDeTexto(rc formula.Rect) map[int]float32 {
	h, pide := l.h(), map[int]float32{}
	for k, html := range h.celdas {
		if html == "" || k.C < rc.C1 || k.C > rc.C2 || k.F < rc.R1 || k.F > rc.R2 {
			continue
		}
		e := h.estilos[k]
		medir := l.medidorDe(k)
		texto, _ := l.Pintura(k.C, k.F)
		px := escalonCelda(e, 1).Tam
		switch {
		case texto == "":
		case e.Giro != 0:
			pide[k.F] = max(pide[k.F], float32(altoGirado(float64(medir(texto)), float64(px)+4, e.Giro)+6))
		case e.Ajustar:
			u, combinada := l.FusionEn(k.C, k.F)
			if combinada && u.F1 != u.F2 {
				continue
			}
			ancho := -AireAjuste - float32(e.Sangria)*pasoSangria
			for c := k.C; c <= max(k.C, u.C2); c++ {
				ancho += l.MedidaDe(true, c)
			}
			pide[k.F] = max(pide[k.F], altoDeLineas(len(lineasAjustadas(texto, ancho, medir)), px))
		}
	}
	return pide
}

// filasPlegadas son las que no se ven por el esquema o a mano, sin las que esconde el filtro.
func (l *Libro) filasPlegadas() []bool {
	_, ultima := l.Usado()
	out := make([]bool, ultima+1)
	for f := range analisis.Ocultas(l.h().grupFilas) {
		if f < len(out) {
			out[f] = true
		}
	}
	for _, t := range l.h().ocultFilas {
		for f := max(t.Start, 0); f <= t.End && f < len(out); f++ {
			out[f] = true
		}
	}
	return out
}
