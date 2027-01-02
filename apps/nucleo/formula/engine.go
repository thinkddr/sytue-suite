// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Options son las opciones del motor. Reloj y azar inyectables para que NOW, TODAY y
// RAND sean deterministas en los tests.
type Options struct {
	Sheets       []string
	Now          func() time.Time
	Random       func() float64
	ResolveTable TableResolver
}

// clave identifica una celda.
type clave struct {
	hoja      string
	col, fila int
}

func celdaK(hoja string, col, fila int) clave { return clave{hoja, col, fila} }

// volatiles son las funciones VOLÁTILES: su valor puede cambiar sin que cambie ninguna
// celda que lean. NOW/TODAY/RAND/RANDBETWEEN/RANDARRAY dependen del reloj o del azar;
// OFFSET e INDIRECT construyen la referencia al evaluar, así que el motor no sabe de
// antemano de qué dependen. Una fórmula que llama a alguna, directa o por un nombre
// definido, se recalcula en cada edición. Es el `VOLATILES` de la web.
var volatiles = map[string]struct{}{
	"NOW": {}, "TODAY": {}, "RAND": {}, "RANDBETWEEN": {}, "RANDARRAY": {}, "OFFSET": {}, "INDIRECT": {},
}

// EsVolatil dice si `nombre` (en cualquier caja) es una función volátil.
func EsVolatil(nombre string) bool {
	_, ok := volatiles[strings.ToUpper(nombre)]
	return ok
}

type celda struct {
	hoja      string
	col, fila int
	raw       string
	ast       *nodo // nil si es un literal
	rota      bool  // la fórmula no parsea: vale #NAME?
	dependencias
	matriz bool // fórmula de matriz CSE `{=…}`: evalúa celda a celda
	seq    int  // orden de inserción: el de un Map de JavaScript
	// sub dice si lleva un SUBTOTAL o un AGGREGATE: 0 sin mirar, 1 sí, 2 no.
	sub uint8
	// volatil: llama a NOW, RAND, OFFSET… (ver volatiles): se reevalúa en cada edición.
	volatil bool
	// conMatriz: al calcularla, algo se hizo elemento a elemento (ver Extension).
	conMatriz bool
}

type entorno struct {
	hoja      string
	col, fila int
	ctx       *FnCtx
	locales   map[string]Matrix // variables de LET y parámetros de LAMBDA, en mayúsculas
	// matricial: quien pide el valor quiere una matriz —una fórmula CSE o un argumento que se
	// lee entero, `SUMPRODUCT(LEN(A:A))`—. Fuera de ahí, una columna entera es la celda de la
	// fila de la fórmula: `=A:A*2` en la fila 5 es A5*2, que es lo que dicen los libros de
	// toda la vida.
	matricial bool
	// omitidos son los parámetros del LAMBDA en curso que no recibieron argumento (ISOMITTED).
	omitidos map[string]bool
	// lambdas son las funciones (clausuras) ligadas en LET o pasadas como parámetro a un LAMBDA.
	lambdas map[string]*clausura
}

// clausura es un LAMBDA con el entorno léxico que ve al definirse (para invocación
// inmediata, currificación y funciones ligadas en LET).
type clausura struct {
	lam      *nodo
	hoja     string
	locales  map[string]Matrix
	omitidos map[string]bool
	lambdas  map[string]*clausura
}

// derrame es un array derramado: su rectángulo y la matriz que lo llena.
type derrame struct {
	hoja           string
	c1, r1, c2, r2 int
	matriz         Matrix
}

type ancla struct {
	hoja      string
	col, fila int
	seq       int
}

type nombreDef struct {
	ast  *nodo
	hoja string
}

type usado struct{ maxCol, maxFila int }

// profundidad son las fórmulas a medias, una dentro de otra, a partir de las que se deja de
// bajar por recursión y se calcula antes lo que falta (adelantar).
const profundidad = 200

// Engine mantiene el grid de una o varias hojas, parsea las celdas «=», resuelve
// referencias y rangos, evalúa por recursión memorizada recalculando solo lo sucio, y
// detecta ciclos (#CIRC!). No es seguro para uso concurrente: quien lo comparte entre
// gorrutinas lo guarda con su cerrojo.
type Engine struct {
	// elementos: la fórmula en curso ha hecho algo elemento a elemento (celda.conMatriz).
	elementos bool
	cells     map[clave]*celda
	cache     map[clave]Value
	revDeps   map[clave]map[clave]struct{}
	// rangos son los que leen las fórmulas, con sus valores mientras nada los cambie.
	rangos rangos
	// cambios sube con cada invalidación, derrame o ciclo: lo que se leía entretanto no se
	// guarda.
	cambios   int
	computing map[clave]struct{}
	names     []string
	// hojas es cada hoja por su nombre y por su nombre en minúsculas: `=ventas!B4` es
	// «Ventas», como en Excel, salvo que haya otra que se llame exactamente así.
	hojas         map[string]string
	clock         func() time.Time
	rng           func() float64
	tableResolver TableResolver
	definedNames  map[string]nombreDef
	spills        map[clave]*derrame
	coverage      map[clave]clave
	arrayAnchors  map[clave]ancla
	resolving     map[string]struct{}
	used          map[string]*usado
	seq           int
	// ocultas son las filas que no se ven, por hoja: 1 a mano (esquema), 2 por el
	// filtro. Ver SetHiddenRows.
	ocultas map[string]map[int]uint8
	// volatiles son las celdas volátiles, para invalidarlas en cada edición sin recorrer
	// todas. volatilesSucias dice que hubo una edición desde la última lectura.
	volatiles       map[clave]struct{}
	volatilesSucias bool
	// matricesSucias dice que hubo una edición con matrices en el libro: puede que ahora
	// derramen en otro sitio.
	matricesSucias bool
	// evaluadas cuenta las fórmulas evaluadas de verdad (no las servidas de la caché): la
	// medida de «una edición solo reevalúa a sus dependientes».
	evaluadas int
	// profundidadLambda cuenta las llamadas anidadas a LAMBDA: una con nombre puede
	// llamarse a sí misma, y sin tope colgaría la pestaña.
	profundidadLambda int
	// adelantado es la profundidad a la que ya se está calculando por adelantado (adelantar).
	adelantado int
}

// New crea un motor. Sin hojas, nace con «Hoja1».
func New(o Options) *Engine {
	e := &Engine{
		cells:         map[clave]*celda{},
		cache:         map[clave]Value{},
		revDeps:       map[clave]map[clave]struct{}{},
		rangos:        nuevosRangos(),
		computing:     map[clave]struct{}{},
		names:         []string{"Hoja1"},
		hojas:         map[string]string{},
		clock:         time.Now,
		rng:           rand.Float64,
		tableResolver: o.ResolveTable,
		definedNames:  map[string]nombreDef{},
		spills:        map[clave]*derrame{},
		coverage:      map[clave]clave{},
		arrayAnchors:  map[clave]ancla{},
		resolving:     map[string]struct{}{},
		used:          map[string]*usado{},
		volatiles:     map[clave]struct{}{},
	}
	if len(o.Sheets) > 0 {
		e.names = slices.Clone(o.Sheets)
	}
	for _, n := range e.names {
		e.anotarHoja(n)
	}
	if o.Now != nil {
		e.clock = o.Now
	}
	if o.Random != nil {
		e.rng = o.Random
	}
	return e
}

func (e *Engine) anotarHoja(n string) {
	if baja := jsLower(n); e.hojas[baja] == "" {
		e.hojas[baja] = n
	}
	e.hojas[n] = n
}

// SheetNames son los nombres de las hojas, en orden.
func (e *Engine) SheetNames() []string { return slices.Clone(e.names) }

// SetHiddenRows dice qué filas de la hoja no se ven: `filtradas`, las que esconde el
// autofiltro, y `manuales`, las del detalle de un grupo contraído. Solo lo leen
// SUBTOTAL y AGGREGATE; el resto de funciones cuenta todas las filas. Una fila en las
// dos listas cuenta como filtrada. Es el `setHiddenRows` de la web.
//
// ponytail: vacía la caché ENTERA en vez de solo las celdas con resumen, como la web.
// Se llama al contraer un grupo o filtrar, no al teclear.
func (e *Engine) SetHiddenRows(sheet string, filtradas, manuales []int) {
	m := map[int]uint8{}
	for _, r := range manuales {
		m[r] = 1
	}
	for _, r := range filtradas {
		m[r] = 2
	}
	if len(m) == 0 {
		delete(e.ocultas, sheet)
	} else {
		if e.ocultas == nil {
			e.ocultas = map[string]map[int]uint8{}
		}
		e.ocultas[sheet] = m
	}
	e.vaciarCache()
}

func (e *Engine) siguiente() int {
	e.seq++
	return e.seq
}

// SetCell escribe el texto crudo de una celda (fórmula o literal); "" la vacía. Falla
// solo si a1 no es una referencia.
func (e *Engine) SetCell(sheet, a1, raw string) error {
	r, err := ParseCellWord(a1, "")
	if err != nil {
		return err
	}
	e.SetCellAt(sheet, r.Col, r.Row, raw)
	return nil
}

// SetCellAt es SetCell por coordenadas 0-based.
func (e *Engine) SetCellAt(sheet string, col, row int, raw string) {
	if e.hojas[sheet] != sheet {
		e.names = append(e.names, sheet)
		e.anotarHoja(sheet)
	}
	k := celdaK(sheet, col, row)
	old := e.cells[k]
	if old != nil {
		for _, d := range old.sueltas {
			delete(e.revDeps[d], k)
		}
		for _, r := range old.rangos {
			e.rangos.soltar(r, k)
		}
	}
	delete(e.volatiles, k)
	hadArrays := len(e.arrayAnchors) > 0
	delete(e.arrayAnchors, k)
	if raw == "" {
		delete(e.cells, k)
	} else {
		e.growUsed(sheet, col, row)
		c := &celda{hoja: sheet, col: col, fila: row, raw: raw}
		if old != nil {
			c.seq = old.seq // un Map conserva la posición de una clave que ya existía
		} else {
			c.seq = e.siguiente()
		}
		e.prepararFormula(c, k)
		e.cells[k] = c
		e.anotarDeps(k, c.dependencias)
	}
	e.invalidate(k)
	// Las volátiles se reevalúan en cada edición, aunque no lean nada de lo editado. Se
	// invalidan al LEER, no aquí: cargar 100.000 celdas con 10.000 RAND() serían mil
	// millones de invalidaciones.
	if len(e.volatiles) > 0 {
		e.volatilesSucias = true
	}
	e.matricesSucias = e.matricesSucias || len(e.arrayAnchors) > 0
	switch {
	case !hadArrays && len(e.arrayAnchors) > 0:
		// Aparece el primer array: purga la caché por si algún "" vacío quedó cacheado y
		// ahora un derrame lo cubrirá.
		e.vaciarCache()
	case len(e.cache) > 0 && len(e.arrayAnchors) > 0:
		// Con arrays presentes, cualquier edición puede crear o romper una colisión de
		// derrame: revalida las anclas.
		// ponytail: revalida TODAS las anclas por edición; índice de solapamiento si algún
		// día hay muchísimos arrays en una misma hoja.
		for _, a := range e.anclasEnOrden() {
			ak := celdaK(a.hoja, a.col, a.fila)
			if _, ok := e.cache[ak]; ok {
				e.invalidate(ak)
			}
		}
	}
}

func (e *Engine) prepararFormula(c *celda, k clave) {
	// Fórmula normal «=…» o de matriz clásica CSE «{=…}» (se le quitan las llaves).
	c.matriz = strings.HasPrefix(c.raw, "{=") && strings.HasSuffix(c.raw, "}")
	if c.matriz || strings.HasPrefix(c.raw, "=") {
		src := c.raw
		if c.matriz {
			src = c.raw[1 : len(c.raw)-1]
		}
		if ast, err := parseFormula(src); err != nil {
			c.rota = true
		} else {
			c.ast = ast
			c.dependencias = e.collectDeps(ast, Here{c.hoja, c.col, c.fila})
			if c.volatil = e.esVolatil(ast, map[string]struct{}{}); c.volatil {
				e.volatiles[k] = struct{}{}
			}
			if c.matriz || mightSpill(ast) {
				e.arrayAnchors[k] = ancla{c.hoja, c.col, c.fila, e.siguiente()}
			}
		}
	}
}

func (e *Engine) anotarDeps(k clave, deps dependencias) {
	for _, r := range deps.rangos {
		r.lectoras[k] = struct{}{}
	}
	for _, d := range deps.sueltas {
		s := e.revDeps[d]
		if s == nil {
			s = map[clave]struct{}{}
			e.revDeps[d] = s
		}
		s[k] = struct{}{}
	}
}

func (e *Engine) anclasEnOrden() []ancla {
	out := make([]ancla, 0, len(e.arrayAnchors))
	for _, a := range e.arrayAnchors {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].seq < out[j].seq })
	return out
}

/* ---------- Nombres definidos ---------- */

var (
	reNombre  = expresion.Perezosa(`^[\p{L}_][\p{L}\p{M}\p{Nd}_.]*$`)
	reCeldoso = expresion.Perezosa(`^\$?[A-Za-z]{1,3}\$?\d+$`)
)

// NombreValido dice si el motor acepta `name` como nombre definido.
func NombreValido(name string) bool { return isValidName(name) }

func isValidName(name string) bool {
	if !reNombre.MatchString(name) || reCeldoso.MatchString(name) {
		return false
	}
	switch strings.ToUpper(name) {
	case "TRUE", "FALSE", "R", "C":
		return false
	}
	return true
}

// DefineName registra (o redefine) un nombre. definition es una expresión: un rango, un
// valor o una fórmula. scopeSheet es la hoja base de las referencias sin cualificar (por
// defecto, la primera). Falso si el nombre no es un identificador válido (o parece una
// referencia) o si la definición no parsea.
func (e *Engine) DefineName(name, definition, scopeSheet string) bool {
	return e.definir(name, definition, scopeSheet, false)
}

// DefineSheetName es DefineName con ámbito de HOJA (`defineName(…, true)` en la web): el
// nombre solo existe en las fórmulas de sheet y allí tapa al del libro que se llame igual.
func (e *Engine) DefineSheetName(name, definition, sheet string) bool {
	return slices.Contains(e.names, sheet) && e.definir(name, definition, sheet, true)
}

func (e *Engine) definir(name, definition, scopeSheet string, local bool) bool {
	if !isValidName(name) {
		return false
	}
	ast, err := parseFormula(definition)
	if err != nil {
		return false
	}
	hoja := e.names[0]
	if scopeSheet != "" && slices.Contains(e.names, scopeSheet) {
		hoja = scopeSheet
	}
	clave := strings.ToUpper(name)
	if local {
		clave = hoja + sepNombre + clave
	}
	e.definedNames[clave] = nombreDef{ast, hoja}
	e.rebuildAllDeps()
	return true
}

// sepNombre separa la hoja del nombre en la clave de un nombre de hoja.
const sepNombre = "\x00"

// nombre es el nombre up visto desde una fórmula de sheet: el de esa hoja gana al del libro.
func (e *Engine) nombre(up, sheet string) (string, nombreDef, bool) {
	if def, ok := e.definedNames[sheet+sepNombre+up]; ok {
		return sheet + sepNombre + up, def, true
	}
	def, ok := e.definedNames[up]
	return up, def, ok
}

// DeleteName borra un nombre definido y dice si existía.
func (e *Engine) DeleteName(name string) bool {
	up := strings.ToUpper(name)
	if _, ok := e.definedNames[up]; !ok {
		return false
	}
	delete(e.definedNames, up)
	e.rebuildAllDeps()
	return true
}

// DefinedNameList son los nombres definidos (en mayúsculas, sin repetir los de hoja),
// ordenados.
func (e *Engine) DefinedNameList() []string {
	out := make([]string, 0, len(e.definedNames))
	for n := range e.definedNames {
		if i := strings.LastIndex(n, sepNombre); i >= 0 {
			n = n[i+len(sepNombre):]
		}
		out = append(out, n)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

/* ---------- Lectura ---------- */

// GetRaw es el texto crudo tal cual se escribió; "" si la celda está vacía.
func (e *Engine) GetRaw(sheet, a1 string) (string, error) {
	r, err := ParseCellWord(a1, "")
	if err != nil {
		return "", err
	}
	return e.RawAt(sheet, r.Col, r.Row), nil
}

// RawAt es GetRaw por coordenadas.
func (e *Engine) RawAt(sheet string, col, row int) string {
	if c := e.cells[celdaK(sheet, col, row)]; c != nil {
		return c.raw
	}
	return ""
}

// GetValue es el valor calculado (número, texto, booleano o error); "" si está vacía.
func (e *Engine) GetValue(sheet, a1 string) (Value, error) {
	r, err := ParseCellWord(a1, "")
	if err != nil {
		return nil, err
	}
	e.ponerAlDia()
	return e.evalCell(sheet, r.Col, r.Row), nil
}

// ValueAt es GetValue por coordenadas.
func (e *Engine) ValueAt(sheet string, col, row int) Value {
	e.ponerAlDia()
	return e.evalCell(sheet, col, row)
}

// ponerAlDia, si hubo una edición desde la última lectura, descarta la caché de las volátiles
// y de lo que depende de ellas. Dentro de una misma lectura son consistentes: se calculan una
// vez y se cachean, como en un recálculo de Excel.
func (e *Engine) ponerAlDia() {
	if e.volatilesSucias {
		e.volatilesSucias = false
		for k := range e.volatiles {
			e.invalidate(k)
		}
	}
	// Las matrices, antes que nada: al derramar cambian celdas que otra fórmula ya leyó vacías.
	if e.matricesSucias {
		e.matricesSucias = false
		for _, a := range e.anclasEnOrden() {
			e.calcularAncla(a)
		}
	}
}

// calcularAncla calcula una fórmula que puede derramar, si no lo está ya.
func (e *Engine) calcularAncla(a ancla) {
	k := celdaK(a.hoja, a.col, a.fila)
	_, derramada := e.spills[k]
	_, calculando := e.computing[k]
	if !derramada && !calculando {
		e.evalCell(a.hoja, a.col, a.fila)
	}
}

// calcularAnclas calcula las matrices que podrían derramar hasta una celda: las de arriba a la
// izquierda en su hoja (memorizado: barato tras la primera vez).
func (e *Engine) calcularAnclas(sheet string, col, row int) {
	for a, hay := e.siguienteAncla(0); hay; a, hay = e.siguienteAncla(a.seq) {
		if a.hoja == sheet && a.col <= col && a.fila <= row {
			e.calcularAncla(a)
		}
	}
}

// GetDisplay es el texto a mostrar: errores como su código y números formateados.
func (e *Engine) GetDisplay(sheet, a1 string) (string, error) {
	v, err := e.GetValue(sheet, a1)
	if err != nil {
		return "", err
	}
	return Display(v), nil
}

// Display es el texto «General» de un valor.
func Display(v Value) string {
	switch x := v.(type) {
	case Error:
		return string(x)
	case bool:
		if x {
			return "TRUE"
		}
		return "FALSE"
	case float64:
		return FormatNumber(x)
	case string:
		return x
	}
	return ""
}

// Evaluaciones son las fórmulas que el motor ha evaluado de verdad desde que existe (las
// que sirve la caché no cuentan). Sirve para comprobar, y medir, que una edición solo
// reevalúa lo que depende de ella.
func (e *Engine) Evaluaciones() int { return e.evaluadas }

// esVolatil dice si el árbol llama a una función volátil, directamente o a través de un
// nombre definido. `vistos` corta los nombres que se referencian a sí mismos.
func (e *Engine) esVolatil(n *nodo, vistos map[string]struct{}) bool {
	if n == nil {
		return false
	}
	switch n.clase {
	case nCall:
		return EsVolatil(n.str) || e.algunoVolatil(n.args, vistos) || e.esNombreVolatil(n.str, vistos, true)
	case nApply:
		return e.esVolatil(n.izq, vistos) || e.algunoVolatil(n.args, vistos)
	case nName:
		return e.esNombreVolatil(n.str, vistos, false)
	case nUnary, nPercent, nImplicito, nDerrame:
		return e.esVolatil(n.izq, vistos)
	case nRefOp:
		// Un rango con un extremo calculado lee celdas que nadie puede saber de antemano.
		if n.str == ":" && e.rectanguloFijo(n) == nil {
			return true
		}
		return e.esVolatil(n.izq, vistos) || e.esVolatil(n.der, vistos)
	case nBinary:
		return e.esVolatil(n.izq, vistos) || e.esVolatil(n.der, vistos)
	default:
	}
	return false
}

func (e *Engine) algunoVolatil(args []*nodo, vistos map[string]struct{}) bool {
	for _, a := range args {
		if e.esVolatil(a, vistos) {
			return true
		}
	}
	return false
}

func (e *Engine) esNombreVolatil(nombre string, vistos map[string]struct{}, saltarRegistro bool) bool {
	up := strings.ToUpper(nombre)
	def, ok := e.definedNames[up]
	if _, visto := vistos[up]; !ok || visto || (saltarRegistro && registro[up] != nil) {
		return false
	}
	vistos[up] = struct{}{}
	return e.esVolatil(def.ast, vistos)
}

// Recalc fuerza el cálculo de todas las celdas de fórmula.
func (e *Engine) Recalc() {
	e.ponerAlDia()
	var fs []*celda
	for _, c := range e.cells {
		if c.ast != nil || c.rota {
			fs = append(fs, c)
		}
	}
	sort.Slice(fs, func(i, j int) bool { return fs[i].seq < fs[j].seq })
	for _, c := range fs {
		e.evalCell(c.hoja, c.col, c.fila)
	}
}

/* ---------- Interno ---------- */

// vaciarCache olvida todo lo calculado.
func (e *Engine) vaciarCache() {
	clear(e.cache)
	clear(e.spills)
	clear(e.coverage)
	e.rangos.olvidarTodos()
}

// sinCalcular es la fórmula de k si está sin calcular, y nil si no.
func (e *Engine) sinCalcular(k clave) *celda {
	c := e.cells[k]
	if c == nil || c.ast == nil {
		return nil
	}
	_, calculada := e.cache[k]
	_, calculando := e.computing[k]
	if calculada || calculando {
		return nil
	}
	return c
}

// desmontar quita el derrame de k, si lo hay, y da las celdas que cubría.
func (e *Engine) desmontar(k clave) []clave {
	sp := e.spills[k]
	if sp == nil {
		return nil
	}
	delete(e.spills, k)
	var libres []clave
	for _, ck := range celdasDe(RefRange{sp.hoja, sp.c1, sp.r1, sp.c2, sp.r2})[1:] {
		if e.coverage[ck] == k {
			delete(e.coverage, ck)
			libres = append(libres, ck)
		}
	}
	return libres
}

// lectorasDe son las fórmulas que leen la celda k, menos las de los rangos ya avisados.
func (e *Engine) lectorasDe(k clave) []clave {
	var out []clave
	for d := range e.revDeps[k] {
		out = append(out, d)
	}
	e.rangos.cada(k.hoja, k.col, k.fila, func(r *rangoLeido) {
		if !r.avisado {
			for d := range r.lectoras {
				out = append(out, d)
			}
		}
		r.avisado = true
		e.rangos.olvidar(r)
	})
	return out
}

// invalidate borra la caché de k y, recursivamente, la de todo lo que dependa de él.
func (e *Engine) invalidate(k clave) {
	if len(e.cache) == 0 && len(e.spills) == 0 && e.rangos.guardadas == 0 {
		return
	}
	e.cambios++
	pila := []clave{k}
	visto := map[clave]struct{}{}
	for len(pila) > 0 {
		cur := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		if _, ok := visto[cur]; ok {
			continue
		}
		visto[cur] = struct{}{}
		// Si una fórmula está sin calcular, nada de lo que cuelga de ella está calculado: ya se
		// avisó. Sin esto, insertar una fila en un saldo de 5.000 lo recorría 5.000 veces.
		if cur != k && e.sinCalcular(cur) != nil {
			continue
		}
		delete(e.cache, cur)
		pila = append(pila, e.desmontar(cur)...)
		pila = append(pila, e.lectorasDe(cur)...)
	}
}

// rebuildAllDeps recomputa las dependencias de todas las celdas (tras cambiar un
// nombre) y purga caché y derrames: los valores se recalculan perezosamente.
func (e *Engine) rebuildAllDeps() {
	clear(e.revDeps)
	clear(e.volatiles)
	e.rangos = nuevosRangos()
	for k, c := range e.cells {
		c.dependencias = dependencias{}
		if c.ast != nil {
			// Un nombre redefinido puede hacer volátil (o dejar de serlo) a quien lo usa.
			if c.volatil = e.esVolatil(c.ast, map[string]struct{}{}); c.volatil {
				e.volatiles[k] = struct{}{}
			}
			c.dependencias = e.collectDeps(c.ast, Here{c.hoja, c.col, c.fila})
			e.anotarDeps(k, c.dependencias)
		}
	}
	e.vaciarCache()
}

func (e *Engine) evalCell(sheet string, col, row int) Value {
	k := celdaK(sheet, col, row)
	if hit, ok := e.cache[k]; ok {
		return hit
	}
	if _, ok := e.computing[k]; ok {
		e.cambios++ // ciclo: no se cachea aquí, ni en el rango que se esté leyendo
		return ErrCirc
	}
	c := e.cells[k]
	switch {
	case c == nil:
		v := e.coveredValue(sheet, col, row, k)
		// Un "" vacío NO se cachea si hay arrays vivos: un derrame posterior podría cubrir
		// esta celda y el "" cacheado quedaría obsoleto.
		if v != "" || len(e.arrayAnchors) == 0 {
			e.cache[k] = v
		}
		return v
	case c.rota:
		e.cache[k] = ErrName
		return ErrName
	case c.ast == nil:
		v := ValorLiteral(c.raw)
		e.cache[k] = v
		return v
	}
	if v, ok := e.sinBajar(k); ok {
		return v
	}
	e.computing[k] = struct{}{}
	e.evaluadas++
	v := e.evaluar(c, k)
	delete(e.computing, k)
	e.cache[k] = v
	for _, r := range c.rangos {
		r.avisado = false
	}
	return v
}

// sinBajar, si ya hay muchas fórmulas a medias, calcula antes lo que k necesita. Da su valor
// si con eso ha quedado calculada.
func (e *Engine) sinBajar(k clave) (Value, bool) {
	hondo := len(e.computing)
	if hondo <= e.adelantado || hondo%profundidad != 0 {
		return nil, false
	}
	antes := e.adelantado
	e.adelantado = hondo
	defer func() { e.adelantado = antes }()
	e.adelantar(k)
	v, ok := e.cache[k]
	return v, ok
}

// adelantar calcula lo que k necesita de abajo arriba y sin recursión: en un saldo que se
// arrastra 50.000 filas (`=C1+B2`), pedir la última celda se comía la pila. Se fía de las
// dependencias escritas; lo que se decide al evaluar (OFFSET) se calculará a su hora.
func (e *Engine) adelantar(k clave) {
	pila := []clave{k}
	vistas := map[clave]struct{}{}
	vistos := map[*rangoLeido]struct{}{}
	apilar := func(d clave) {
		if _, vista := vistas[d]; !vista && e.sinCalcular(d) != nil {
			pila = append(pila, d)
		}
	}
	for len(pila) > 0 {
		cur := pila[len(pila)-1]
		c := e.sinCalcular(cur)
		if _, vista := vistas[cur]; c == nil || vista {
			pila = pila[:len(pila)-1]
			if c != nil {
				e.evalCell(c.hoja, c.col, c.fila)
			}
			continue
		}
		vistas[cur] = struct{}{}
		for _, d := range c.sueltas {
			apilar(d)
		}
		for _, r := range c.rangos {
			if _, visto := vistos[r]; visto {
				continue // lo suyo ya está calculado, o encima en la pila
			}
			vistos[r] = struct{}{}
			maxCol, maxFila := e.UsedRange(r.Sheet)
			for _, d := range celdasDe(RefRange{r.Sheet, r.C1, r.R1, min(r.C2, maxCol), min(r.R2, maxFila)}) {
				apilar(d)
			}
		}
	}
}

// sinRed hace que un pánico dentro de una función de librería se propague en vez de
// convertirse en #VALUE!. Solo para los tests, que quieren VER el pánico.
var sinRed bool

// evaluar calcula una celda de fórmula. Un pánico en una función —un índice fuera de
// rango con una entrada que nadie previó— se queda en #VALUE! en ESA celda: una hoja que
// no abre por una fórmula es peor que una celda con error. El original tampoco lo
// captura, y allí lo que cae es la pestaña.
func (e *Engine) evaluar(c *celda, k clave) (v Value) {
	if !sinRed {
		defer func() {
			if recover() != nil {
				v = ErrValue
			}
		}()
	}
	env := &entorno{hoja: c.hoja, col: c.col, fila: c.fila, ctx: &FnCtx{e, Here{c.hoja, c.col, c.fila}}, matricial: c.matriz}
	antes := e.elementos
	e.elementos = false
	defer func() { c.conMatriz, e.elementos = e.elementos, antes }()
	return e.finishCell(c.hoja, c.col, c.fila, k, e.evalNodeMatrix(c.ast, env))
}

// EvaluarMatriz es `evaluateMatrix`: evalúa una fórmula SIN escribirla, como si estuviera en
// (col, row) de la hoja, y da todos sus valores.
func (e *Engine) EvaluarMatriz(sheet, f string, col, row int) (m Matrix) {
	e.ponerAlDia()
	ast, err := parseFormula(f)
	if err != nil {
		return Matrix{{ErrName}}
	}
	if !sinRed {
		defer func() {
			if recover() != nil {
				m = Matrix{{ErrValue}}
			}
		}()
	}
	return sinVacias(e.evalNodeMatrix(ast, &entorno{hoja: sheet, col: col, fila: row, ctx: &FnCtx{e, Here{sheet, col, row}}}))
}

// finishCell da el resultado de nivel superior de una celda: un array 1×1 colapsa a su
// valor y uno de varias celdas se DERRAMA hacia abajo y a la derecha desde el ancla. Si
// el área destino choca con contenido u otro derrame → #SPILL!.
func (e *Engine) finishCell(sheet string, col, row int, k clave, m Matrix) Value {
	filas, cols := len(m), 0
	if filas > 0 {
		cols = len(m[0])
	}
	if filas <= 1 && cols <= 1 {
		delete(e.arrayAnchors, k)
		if filas == 0 || cols == 0 {
			return ""
		}
		return ceroSiVacia(m[0][0])
	}
	if _, ok := e.arrayAnchors[k]; !ok {
		e.arrayAnchors[k] = ancla{sheet, col, row, e.siguiente()}
	}
	c2, r2 := col+cols-1, row+filas-1
	cubiertas := celdasDe(RefRange{sheet, col, row, c2, r2})[1:] // sin el ancla
	for _, tk := range cubiertas {
		_, ocupada := e.cells[tk]
		cubre, cubierta := e.coverage[tk]
		_, derramada := e.spills[tk]
		if ocupada || (cubierta && cubre != k) || derramada {
			return ErrSpill
		}
	}
	for _, tk := range cubiertas {
		e.invalidate(tk) // alguien pudo leerla vacía antes de saber que esta fórmula derrama
	}
	e.cambios++
	e.spills[k] = &derrame{sheet, col, row, c2, r2, m}
	e.growUsed(sheet, c2, r2) // el derrame ocupa celdas: cuenta como rango usado
	for _, tk := range cubiertas {
		e.coverage[tk] = k
	}
	return ceroSiVacia(m[0][0])
}

// ceroSiVacia es lo que da una fórmula que devuelve una celda vacía: 0, como en Excel.
func ceroSiVacia(v Value) Value {
	if esVacia(v) {
		return 0.0
	}
	return v
}

// siguienteAncla emula el iterador VIVO de un Map: la primera ancla con seq mayor que
// el último visitado, exista desde antes o haya nacido durante el recorrido.
// ponytail: O(anclas) por paso; un índice ordenado si una hoja llega a miles de arrays.
func (e *Engine) siguienteAncla(tras int) (ancla, bool) {
	mejor, hay := ancla{}, false
	for _, a := range e.arrayAnchors {
		if a.seq > tras && (!hay || a.seq < mejor.seq) {
			mejor, hay = a, true
		}
	}
	return mejor, hay
}

// coveredValue es el valor de una celda SIN contenido propio: el de un array que la
// cubra, o "".
func (e *Engine) coveredValue(sheet string, col, row int, k clave) Value {
	anchor, ok := e.coverage[k]
	if !ok && len(e.arrayAnchors) > 0 {
		// Puede que un array aún no evaluado derrame aquí.
		e.calcularAnclas(sheet, col, row)
		anchor, ok = e.coverage[k]
	}
	if ok {
		if sp := e.spills[anchor]; sp != nil {
			if r, c := row-sp.r1, col-sp.c1; r >= 0 && r < len(sp.matriz) && c >= 0 && c < len(sp.matriz[r]) {
				return ceroSiVacia(sp.matriz[r][c])
			}
		}
	}
	return ""
}

// resolveTableRef resuelve `Tabla[Columna]` con el resolutor inyectado. Sin resolutor o
// si la tabla o la columna no existen → #REF!; otro error del resolutor se propaga.
func (e *Engine) resolveTableRef(n *nodo, here Here) (*RefRange, Error) {
	if e.tableResolver == nil {
		return nil, ErrRef
	}
	rr, err := e.tableResolver(n.tabla, here)
	if err != "" {
		return nil, err
	}
	if rr == nil {
		return nil, ErrRef
	}
	return rr, ""
}

// UsedRange es `usedRange` de la web: la última columna y la última fila usadas de una
// hoja —celdas con contenido y derrames—, o (-1, -1) si está vacía. Lo usa quien recorre
// «hasta donde hay datos» (el autofiltro): debajo todo está vacío.
//
// ponytail: aquí es una marca de agua que SOLO CRECE (growUsed), mientras que la web la
// recalcula al vaciar celdas. Techo: tras borrar las últimas filas sigue contando hasta
// la que hubo, hasta que el motor se rehace. Se releva recalculándola al borrar, como
// `usado()` en engine.ts.
func (e *Engine) UsedRange(sheet string) (maxCol, maxRow int) {
	if u := e.used[sheet]; u != nil {
		return u.maxCol, u.maxFila
	}
	return -1, -1
}

// growUsed amplía la marca de agua del rango usado de una hoja. Solo crece.
func (e *Engine) growUsed(sheet string, col, row int) {
	u := e.used[sheet]
	if u == nil {
		e.used[sheet] = &usado{col, row}
		return
	}
	u.maxCol, u.maxFila = max(u.maxCol, col), max(u.maxFila, row)
}

// rangeToRefRange traduce un nodo de rango a rectángulo. Una columna entera va de la
// fila 0 a la última USADA de la hoja (JAMÁS 1.048.575: invariante de escala) y una fila
// entera, igual con las columnas. En una hoja vacía el límite es -1: rango vacío.
func (e *Engine) rangeToRefRange(n *nodo, defSheet string) RefRange {
	s := e.hojaDe(n.a.Sheet, defSheet)
	rr := RefRange{s, min(n.a.Col, n.z.Col), min(n.a.Row, n.z.Row), max(n.a.Col, n.z.Col), max(n.a.Row, n.z.Row)}
	if n.eje == ejeNinguno {
		return rr
	}
	u := usado{-1, -1}
	tramo, ok := e.tramoDeHojas(s)
	if !ok {
		tramo = []string{s}
	}
	for _, h := range tramo {
		if x := e.used[h]; x != nil {
			u = usado{max(u.maxCol, x.maxCol), max(u.maxFila, x.maxFila)}
		}
	}
	switch n.eje {
	case ejeCol:
		rr.R1, rr.R2 = 0, u.maxFila
	case ejeFila:
		rr.C1, rr.C2 = 0, u.maxCol
	}
	return rr
}

// maxCeldasRango acota lo que se materializa de UN rango escrito con sus celdas
// (FYE-02): `A1:A99999999999999999999` llegaba a pedir una matriz de dos mil
// millones de filas. Los rangos de eje entero ya se acotan a lo usado.
const maxCeldasRango = 4_000_000

func dimensionRango(inicio, fin, tope int) (int, bool) {
	if tope <= 0 || fin < inicio {
		return 0, false
	}
	delta := fin - inicio
	// Con fin >= inicio, una diferencia negativa indica desbordamiento.
	// delta < tope garantiza que sumar la celda final tampoco desborda.
	if delta < 0 || delta >= tope {
		return 0, false
	}
	return delta + 1, true
}

func dimensionesRango(rr RefRange, tope int) (filas, cols int, ok bool) {
	filas, ok = dimensionRango(rr.R1, rr.R2, tope)
	if !ok {
		return 0, 0, false
	}
	cols, ok = dimensionRango(rr.C1, rr.C2, tope)
	if !ok || filas > tope/cols {
		return 0, 0, false
	}
	return filas, cols, true
}

// leer es lo que hay en una celda, distinguiendo la que no tiene nada de la que tiene un
// texto vacío.
func (e *Engine) leer(sheet string, col, row int) Value {
	v := e.evalCell(sheet, col, row)
	if v != "" {
		return v
	}
	k := celdaK(sheet, col, row)
	if _, ok := e.cells[k]; ok {
		return v
	}
	if _, ok := e.coverage[k]; ok {
		return v
	}
	return Vacia{}
}

// resolveRange son los valores de un rango, con las celdas vacías como Vacia.
func (e *Engine) resolveRange(rr RefRange) Matrix {
	if e.hojas[rr.Sheet] == "" {
		// Un tramo de hojas son sus valores uno debajo de otro: lo que suma `SUM(Ene:Dic!B5)`.
		tramo, _ := e.tramoDeHojas(rr.Sheet)
		if len(tramo) == 0 {
			return uno(ErrRef)
		}
		var out Matrix
		for _, h := range tramo {
			una := rr
			una.Sheet = h
			out = append(out, e.resolveRange(una)...)
		}
		return out
	}
	if rr.R2 < rr.R1 || rr.C2 < rr.C1 {
		return Matrix{}
	}
	filas, cols, ok := dimensionesRango(rr, maxCeldasRango)
	if !ok {
		// `A1:XFD1048576`: más allá de lo usado todo está vacío.
		maxCol, maxFila := e.UsedRange(rr.Sheet)
		rr.C2, rr.R2 = min(rr.C2, max(rr.C1, maxCol)), min(rr.R2, max(rr.R1, maxFila))
		filas, cols, ok = dimensionesRango(rr, maxCeldasRango)
	}
	if !ok {
		return Matrix{{ErrRef}}
	}
	// Lo que leen muchas fórmulas (la tabla de un BUSCARV) se lee una vez.
	var comun *rangoLeido
	if filas*cols > celdasSueltas {
		comun = e.rangos.de(rr)
		comun.lecturas++
		if comun.valores != nil {
			return comun.valores
		}
	}
	antes := e.cambios
	out := make(Matrix, 0, filas)
	for ri := range filas {
		r := rr.R1 + ri
		fila := make([]Value, 0, cols)
		for ci := range cols {
			c := rr.C1 + ci
			fila = append(fila, e.leer(rr.Sheet, c, r))
		}
		out = append(out, fila)
	}
	if comun != nil && antes == e.cambios {
		e.rangos.guardar(comun, out)
	}
	return out
}

// dependencias son las celdas y los rangos que lee una fórmula (para invalidar).
type dependencias struct {
	sueltas []clave
	rangos  []*rangoLeido
}

// collectDeps son las del AST. Un nombre son las de su definición, anclada en su hoja y con
// guarda de ciclos.
func (e *Engine) collectDeps(raiz *nodo, here Here) dependencias {
	d := buscaDeps{e: e, here: here, vistos: map[string]struct{}{}}
	d.andar(raiz, here.Sheet)
	return d.dependencias
}

type buscaDeps struct {
	dependencias
	e      *Engine
	here   Here
	vistos map[string]struct{}
}

func (d *buscaDeps) rango(rr RefRange) {
	_, _, ok := dimensionesRango(rr, celdasSueltas)
	switch {
	case rr.R2 < rr.R1 || rr.C2 < rr.C1:
	case !ok:
		if r := d.e.rangos.de(rr); !slices.Contains(d.rangos, r) {
			d.rangos = append(d.rangos, r)
		}
	default:
		d.sueltas = append(d.sueltas, celdasDe(rr)...)
	}
}

// nombre recorre la definición de un nombre (una sola vez: los recursivos no se cuelgan),
// resuelto desde la hoja `sheet`: un nombre de hoja manda sobre el del libro.
func (d *buscaDeps) nombre(up, sheet string) {
	clave, def, ok := d.e.nombre(up, sheet)
	if _, visto := d.vistos[clave]; ok && !visto {
		d.vistos[clave] = struct{}{}
		d.andar(def.ast, def.hoja)
	}
}

func (d *buscaDeps) andar(n *nodo, sheet string) {
	switch n.clase {
	case nRef, nRange:
		// Un tramo de hojas depende de lo mismo en cada una de ellas.
		hojas, ok := d.e.tramoDeHojas(n.a.Sheet)
		if !ok {
			d.celdas(n, sheet)
		}
		for _, h := range hojas {
			una := *n
			una.a.Sheet, una.z.Sheet = h, h
			d.celdas(&una, sheet)
		}
	case nRefOp:
		if fijo := d.e.rectanguloFijo(n); fijo != nil {
			if fijo.Sheet == "" {
				fijo.Sheet = sheet
			}
			d.rango(*fijo)
		}
		d.andar(n.izq, sheet)
		d.andar(n.der, sheet)
	case nStructured:
		// ponytail: si la tabla se REDIMENSIONA sin editar esta fórmula, el editor
		// (dueño del mapa) debe recalcular; el motor resuelve en cada evaluación.
		if rr, err := d.e.resolveTableRef(n, Here{sheet, d.here.Col, d.here.Row}); err == "" {
			d.rango(*rr)
		}
	case nName:
		d.nombre(strings.ToUpper(n.str), d.e.hojaDe(n.hoja, sheet))
	case nUnary, nPercent, nImplicito, nDerrame:
		d.andar(n.izq, sheet)
	case nBinary:
		d.andar(n.izq, sheet)
		d.andar(n.der, sheet)
	case nCall:
		for _, a := range n.args {
			d.andar(a, sheet)
		}
		// Una LAMBDA con nombre llamada como función: lo que lee su cuerpo también cuenta.
		if up := strings.ToUpper(n.str); registro[up] == nil {
			d.nombre(up, sheet)
		}
	case nApply:
		d.andar(n.izq, sheet)
		for _, a := range n.args {
			d.andar(a, sheet)
		}
	default: // una hoja del árbol (número, texto, booleano) no depende de nada
	}
}

// celdas son las claves de una celda o de un rango.
func (d *buscaDeps) celdas(n *nodo, sheet string) {
	if n.clase == nRef {
		d.sueltas = append(d.sueltas, celdaK(d.e.hojaDe(n.a.Sheet, sheet), n.a.Col, n.a.Row))
		return
	}
	rr := d.e.rangeToRefRange(n, sheet)
	// Un eje entero no acaba en lo usado hoy: el contenido puede crecer.
	switch n.eje {
	case ejeCol:
		rr.R2 = sinFin
	case ejeFila:
		rr.C2 = sinFin
	}
	d.rango(rr)
}

/* ---------- Evaluación del AST ---------- */

func (e *Engine) evalNode(n *nodo, env *entorno) Value {
	switch n.clase {
	case nNum:
		return n.num
	case nStr:
		return n.str
	case nBool:
		return n.b
	case nArray:
		return n.matriz[0][0]
	case nName:
		m := e.evalNameNode(n, env)
		if m == nil {
			return ErrName
		}
		return collapse(m)
	case nErr:
		return n.err
	case nRef, nRange, nStructured, nRefOp, nImplicito, nDerrame:
		return collapse(e.evalNodeMatrix(n, env))
	case nUnary, nPercent:
		v, err := CoerceNumber(e.evalNode(n.izq, env))
		if err != "" {
			return err
		}
		return unario(n, v)
	case nBinary:
		return applyBinary(n.str, e.evalNode(n.izq, env), e.evalNode(n.der, env))
	case nCall:
		return aEscalar(e.evalCall(n, env))
	case nApply:
		return aEscalar(e.evalApply(n, env))
	case nVacio:
		return Vacia{} // argumento omitido
	}
	return ErrValue
}

func unario(n *nodo, v float64) float64 {
	switch {
	case n.clase == nPercent:
		return v / 100
	case n.str == "-":
		return -v
	}
	return v
}

// evalBinaryMatrix aplica un operador con difusión (broadcast) celda a celda: un escalar
// se difunde, un vector fila o columna se estira contra una matriz, y las dimensiones
// incompatibles dan #N/A en esa celda. Es lo que permite «A1:A3*2» o «A1:A3>2».
func (e *Engine) evalBinaryMatrix(n *nodo, env *entorno) Matrix {
	izq := e.evalNodeMatrix(n.izq, env)
	der := e.evalNodeMatrix(n.der, env)
	lr, lc := dims(izq)
	rr, rc := dims(der)
	if lr <= 1 && lc <= 1 && rr <= 1 && rc <= 1 {
		return Matrix{{applyBinary(n.str, en(izq, 0, 0, Vacia{}), en(der, 0, 0, Vacia{}))}}
	}
	e.elementos = true
	filas, cols := max(lr, rr), max(lc, rc)
	out := make(Matrix, filas)
	for r := range out {
		out[r] = make([]Value, cols)
		for c := range out[r] {
			out[r][c] = applyBinary(n.str, difundido(izq, lr, lc, r, c), difundido(der, rr, rc, r, c))
		}
	}
	return out
}

// dims son las filas y las columnas (las de la primera fila) de una matriz.
func dims(m Matrix) (int, int) {
	if len(m) == 0 {
		return 0, 0
	}
	return len(m), len(m[0])
}

// en es `m[r]?.[c] ?? def`.
func en(m Matrix, r, c int, def Value) Value {
	if r < 0 || r >= len(m) || c < 0 || c >= len(m[r]) {
		return def
	}
	return m[r][c]
}

// difundido lee la celda (r, c) de una matriz estirando la dimensión que mida 1; lo que
// falta es #N/A.
func difundido(m Matrix, filas, cols, r, c int) Value {
	if filas == 1 {
		r = 0
	}
	if cols == 1 {
		c = 0
	}
	return en(m, r, c, ErrNA)
}

// agrupadoras son GROUPBY y PIVOTBY: reciben una función (un LAMBDA o el nombre de una).
var agrupadoras = map[string]bool{"GROUPBY": true, "PIVOTBY": true}

// esLambda dice si el nodo es una llamada a LAMBDA.
func esLambda(n *nodo) bool {
	return n != nil && n.clase == nCall && strings.EqualFold(n.str, "LAMBDA")
}

// aMatrizOError devuelve el resultado de aplicar una función como lo espera evalCall: la
// matriz, o el error como valor.
func aMatrizOError(m Matrix, err Error) any {
	if err != "" {
		return err
	}
	return m
}

// ordenSuperior son las que reciben un LAMBDA: no caben en el registro, que entrega
// valores ya evaluados, y se despachan en evalCall como LET.
var ordenSuperior = map[string]bool{"MAP": true, "REDUCE": true, "SCAN": true, "MAKEARRAY": true, "BYROW": true, "BYCOL": true}

func (e *Engine) evalCall(n *nodo, env *entorno) any {
	nombre := strings.ToUpper(n.str)
	switch {
	case nombre == "LET":
		return e.evalLet(n, env)
	case ordenSuperior[nombre]:
		return e.evalOrdenSuperior(nombre, n, env)
	case agrupadoras[nombre]:
		return e.evalAgrupar(nombre, n, env)
	case nombre == "ISOMITTED":
		return e.evalIsOmitted(n, env)
	case nombre == "LAMBDA":
		return ErrCalc // suelta no es un valor: sin función que la aplique no hay qué calcular
	}
	f := registro[nombre]
	if f == nil {
		if c, ok := env.lambdas[nombre]; ok {
			return aMatrizOError(e.llamarClausura(c, n.args, env))
		}
		// Un nombre definido que guarda un LAMBDA se llama como una función: =DOBLE(A1).
		if def, ok := e.definedNames[nombre]; ok && esLambda(def.ast) {
			return aMatrizOError(e.llamarClausura(&clausura{lam: def.ast, hoja: def.hoja}, n.args, env))
		}
		return ErrName
	}
	antes := e.elementos
	r := llamar(f, env.ctx, e.makeArgs(n.args, env))
	if leenMatrices[nombre] {
		e.elementos = antes
	}
	return r
}

// leenMatrices son las que calculan elemento a elemento lo que se les pasa sin que nadie se lo
// pida: `SUMPRODUCT(A1:A3*B1:B3)` no es una fórmula de matriz en ninguna hoja de cálculo.
var leenMatrices = map[string]bool{
	"SUMPRODUCT": true, "MMULT": true, "MDETERM": true, "MINVERSE": true, "LOOKUP": true, "SUMX2MY2": true, "SUMX2PY2": true, "SUMXMY2": true,
}

// Extension es cuántas columnas y filas ocupa el resultado de una fórmula, y si es una fórmula
// de matriz: si derrama o si algo se calculó elemento a elemento, como `=SUM(A1:A3*B1:B3)`. A
// un fichero de Excel hay que decírselo: si no, lee ahí una sola celda de cada rango.
func (e *Engine) Extension(sheet string, col, row int) (cols, filas int, matriz bool) {
	k := celdaK(e.hojaDe(sheet, sheet), col, row)
	c := e.cells[k]
	if c == nil || c.ast == nil {
		return 1, 1, false
	}
	e.ValueAt(sheet, col, row)
	if d := e.spills[k]; d != nil {
		return d.c2 - d.c1 + 1, d.r2 - d.r1 + 1, true
	}
	return 1, 1, c.conMatriz || c.matriz
}

func (e *Engine) makeArgs(nodos []*nodo, env *entorno) []*Arg {
	args := make([]*Arg, len(nodos))
	for i, a := range nodos {
		args[i] = &Arg{e: e, n: a, env: env}
	}
	return args
}

// enMatriz es el mismo entorno para quien lee una matriz entera.
func (env *entorno) enMatriz() *entorno {
	if env.matricial {
		return env
	}
	otro := *env
	otro.matricial = true
	return &otro
}

// llamar llama a una función de la librería. Si pidió un solo valor de un argumento que tiene
// varios (`LEN(A1:A3)`, `COUNTIF(A1:A9,C1:C3)`), se repite una vez por elemento y el resultado
// es una matriz: un vector fila o columna se estira y lo que falta es #N/A. Al ir por
// elementos puede pedir otro argumento más, y entonces se vuelve a empezar.
func llamar(f fn, ctx *FnCtx, args []*Arg) any {
	solo := f(ctx, args)
	elevados := elevadosDe(args)
	if elevados == 0 {
		return finitoDe(solo)
	}
	ctx.e.elementos = true
	for {
		out := porElementos(f, ctx, args)
		if n := elevadosDe(args); n != elevados {
			elevados = n
			continue
		}
		return out
	}
}

func elevadosDe(args []*Arg) int {
	n := 0
	for _, a := range args {
		if a.elevado {
			n++
		}
	}
	return n
}

// porElementos es una pasada de llamar: la función, una vez por elemento de los argumentos
// elevados. Se corta en cuanto pide otro más.
func porElementos(f fn, ctx *FnCtx, args []*Arg) Matrix {
	mats := make([]Matrix, len(args))
	filas, cols, antes := 1, 1, elevadosDe(args)
	for i, a := range args {
		if a.elevado {
			mats[i] = a.cruda()
			mr, mc := dims(mats[i])
			filas, cols = max(filas, mr), max(cols, mc)
		}
	}
	out := make(Matrix, 0, filas)
	for r := 0; r < filas && elevadosDe(args) == antes; r++ {
		fila := make([]Value, cols)
		for c := range fila {
			de := slices.Clone(args)
			for i, m := range mats {
				if m != nil {
					mr, mc := dims(m)
					de[i] = matrizArg(uno(difundido(m, mr, mc, r, c)))
				}
			}
			x := f(ctx, de)
			if m, ok := x.(Matrix); ok {
				x = en(m, 0, 0, ErrValue)
			}
			fila[c] = finitoDe(x)
		}
		out = append(out, fila)
	}
	return out
}

// finitoDe: un número infinito o indeterminado que devuelve una función es #NUM!.
func finitoDe(v any) any {
	if n, ok := v.(float64); ok {
		return finito(n)
	}
	return v
}

// aEscalar colapsa el resultado de una función a un valor.
func aEscalar(r any) Value {
	if m, ok := r.(Matrix); ok {
		return collapse(m)
	}
	return r
}

// aMatriz envuelve el resultado de una función como matriz.
func aMatriz(r any) Matrix {
	if m, ok := r.(Matrix); ok {
		return m
	}
	return Matrix{{r}}
}

// evalLet es LET(nombre1, valor1, [nombre2, valor2, …], cálculo): cada nombre ve los
// definidos antes. Los valores se guardan como matriz: una variable puede ser un array, o un
// LAMBDA que luego se llama o se pasa a MAP/REDUCE.
func (e *Engine) evalLet(n *nodo, env *entorno) any {
	cuerpo, hijo, err := e.ligarLet(n, env)
	if err != "" {
		return err
	}
	return e.evalNodeMatrix(cuerpo, hijo)
}

func (e *Engine) ligarLet(n *nodo, env *entorno) (*nodo, *entorno, Error) {
	a := n.args
	if len(a) < 3 || len(a)%2 == 0 {
		return nil, nil, ErrValue
	}
	hijo := *env
	hijo.locales = clonar(env.locales)
	hijo.lambdas = clonarMapa(env.lambdas)
	for i := 0; i+1 < len(a)-1; i += 2 {
		if a[i].clase != nName {
			return nil, nil, ErrValue // el nombre debe ser un identificador
		}
		clave := strings.ToUpper(a[i].str)
		m, cl := e.evalValorOLambda(a[i+1], hijo.enMatriz())
		hijo.locales[clave] = m
		if cl != nil {
			hijo.lambdas[clave] = cl
		} else {
			delete(hijo.lambdas, clave)
		}
	}
	return a[len(a)-1], &hijo, ""
}

func clonar[V any](m map[string]V) map[string]V {
	out := make(map[string]V, len(m))
	maps.Copy(out, m)
	return out
}

func clonarMapa[V any](m map[string]V) map[string]V {
	if len(m) == 0 {
		return map[string]V{}
	}
	return clonar(m)
}

func nuevaClausura(lam *nodo, env *entorno) *clausura {
	return &clausura{
		lam:      lam,
		hoja:     env.hoja,
		locales:  clonar(env.locales),
		omitidos: clonar(env.omitidos),
		lambdas:  clonarMapa(env.lambdas),
	}
}

// evalApply es una invocación inmediata `expr(args…)`: `LAMBDA(x,x*2)(5)`,
// `LAMBDA(x,LAMBDA(y,x+y))(2)(3)` o `IF(c,LAMBDA(…),LAMBDA(…))(5)`.
func (e *Engine) evalApply(n *nodo, env *entorno) any {
	m, cl := e.evalValorOLambda(n.izq, env)
	if cl == nil {
		if v := collapse(m); IsError(v) {
			return v
		}
		return ErrValue
	}
	return aMatrizOError(e.llamarClausura(cl, n.args, env))
}

// evalValorOLambda evalúa un nodo que puede devolver un valor normal O una clausura (sin
// evaluar dos veces los argumentos ni filtrar clausuras a Value).
func (e *Engine) evalValorOLambda(n *nodo, env *entorno) (Matrix, *clausura) {
	switch {
	case esLambda(n):
		return uno(ErrCalc), nuevaClausura(n, env)
	case n.clase == nName:
		up := strings.ToUpper(n.str)
		if cl, ok := env.lambdas[up]; ok {
			return uno(ErrCalc), cl
		}
		if def, ok := e.definedNames[up]; ok && esLambda(def.ast) {
			return uno(ErrCalc), &clausura{lam: def.ast, hoja: def.hoja}
		}
	case n.clase == nApply:
		m, cl := e.evalValorOLambda(n.izq, env)
		if cl == nil {
			if v := collapse(m); IsError(v) {
				return uno(v), nil
			}
			return uno(ErrValue), nil
		}
		return e.aplicarClausuraOLambda(cl, n.args, env)
	case n.clase == nCall:
		return e.evalCallOLambda(n, env)
	}
	return e.evalNodeMatrix(n, env), nil
}

// puedeSerLambda dice, sin evaluar el árbol, si `n` puede producir una clausura. Evita
// desviar `IF`/`CHOOSE` con matrices o reevaluar un argumento corriente dentro de MAP/BYROW.
func (e *Engine) puedeSerLambda(n *nodo, env *entorno) bool {
	if n == nil {
		return false
	}
	switch {
	case esLambda(n), n.clase == nApply:
		return true
	case n.clase == nName:
		up := strings.ToUpper(n.str)
		if env.lambdas[up] != nil {
			return true
		}
		def, ok := e.definedNames[up]
		return ok && esLambda(def.ast)
	case n.clase == nCall:
		up := strings.ToUpper(n.str)
		switch up {
		case "LET":
			return len(n.args) >= 3 && e.puedeSerLambda(n.args[len(n.args)-1], env)
		case "IF", "CHOOSE":
			return slices.ContainsFunc(n.args[1:], func(a *nodo) bool { return e.puedeSerLambda(a, env) })
		}
		if registro[up] == nil {
			if env.lambdas[up] != nil {
				return true
			}
			def, ok := e.definedNames[up]
			return ok && esLambda(def.ast)
		}
	}
	return false
}

func (e *Engine) evalCallOLambda(n *nodo, env *entorno) (Matrix, *clausura) {
	up := strings.ToUpper(n.str)
	if m, cl, ok := e.evalControlOLambda(up, n, env); ok {
		return m, cl
	}
	if registro[up] == nil {
		if cl, ok := env.lambdas[up]; ok {
			return e.aplicarClausuraOLambda(cl, n.args, env)
		}
		if def, ok := e.definedNames[up]; ok && esLambda(def.ast) {
			return e.aplicarClausuraOLambda(&clausura{lam: def.ast, hoja: def.hoja}, n.args, env)
		}
	}
	return e.evalNodeMatrix(n, env), nil
}

func (e *Engine) evalControlOLambda(up string, n *nodo, env *entorno) (Matrix, *clausura, bool) {
	switch up {
	case "LET":
		cuerpo, hijo, err := e.ligarLet(n, env)
		if err != "" {
			return uno(err), nil, true
		}
		m, cl := e.evalValorOLambda(cuerpo, hijo)
		return m, cl, true
	case "IF":
		if len(n.args) < 2 || len(n.args) > 3 || !slices.ContainsFunc(n.args[1:], func(a *nodo) bool { return e.puedeSerLambda(a, env) }) {
			return nil, nil, false
		}
		b, err := CoerceBoolean(e.evalNode(n.args[0], env))
		if err != "" {
			return uno(err), nil, true
		}
		if b {
			m, cl := e.evalValorOLambda(n.args[1], env)
			return m, cl, true
		}
		if len(n.args) == 3 {
			m, cl := e.evalValorOLambda(n.args[2], env)
			return m, cl, true
		}
		return uno(false), nil, true
	case "CHOOSE":
		if len(n.args) < 2 || !slices.ContainsFunc(n.args[1:], func(a *nodo) bool { return e.puedeSerLambda(a, env) }) {
			return nil, nil, false
		}
		idx, err := CoerceNumber(e.evalNode(n.args[0], env))
		if err != "" {
			return uno(err), nil, true
		}
		k := int(idx)
		if k < 1 || k >= len(n.args) {
			return uno(ErrValue), nil, true
		}
		m, cl := e.evalValorOLambda(n.args[k], env)
		return m, cl, true
	}
	return nil, nil, false
}

func (e *Engine) evaluarArgsLambda(args []*nodo, env *entorno) ([]Matrix, []bool, map[int]*clausura) {
	valores := make([]Matrix, len(args))
	omitidos := make([]bool, len(args))
	var lams map[int]*clausura
	mEnv := env.enMatriz()
	for i, a := range args {
		if a.clase == nVacio {
			omitidos[i] = true
			valores[i] = uno(Vacia{})
			continue
		}
		m, cl := e.evalValorOLambda(a, mEnv)
		valores[i] = m
		if cl != nil {
			if lams == nil {
				lams = map[int]*clausura{}
			}
			lams[i] = cl
		}
	}
	return valores, omitidos, lams
}

func (e *Engine) llamarClausura(cl *clausura, args []*nodo, env *entorno) (Matrix, Error) {
	valores, omitidos, lams := e.evaluarArgsLambda(args, env)
	cuerpo, hijo, err := e.ligarClausura(cl, valores, omitidos, lams, env)
	if err != "" {
		return nil, err
	}
	e.profundidadLambda++
	defer func() { e.profundidadLambda-- }()
	return e.evalNodeMatrix(cuerpo, hijo), ""
}

func (e *Engine) aplicarClausuraOLambda(cl *clausura, args []*nodo, env *entorno) (Matrix, *clausura) {
	valores, omitidos, lams := e.evaluarArgsLambda(args, env)
	cuerpo, hijo, err := e.ligarClausura(cl, valores, omitidos, lams, env)
	if err != "" {
		return uno(err), nil
	}
	e.profundidadLambda++
	defer func() { e.profundidadLambda-- }()
	return e.evalValorOLambda(cuerpo, hijo)
}

// aplicarLambda aplica una función a unos argumentos ya evaluados: un LAMBDA literal
// (cierra sobre las variables de su sitio), el nombre de un LAMBDA definido o de LET, o el de
// una función de la librería (`BYROW(A1:C3, SUM)`). #VALUE! si el nodo no es nada de eso o la
// aridad no cuadra; #NAME? si el nombre no existe.
func (e *Engine) aplicarLambda(lam *nodo, valores []Matrix, env *entorno) (Matrix, Error) {
	if lam.clase == nName {
		return e.aplicarPorNombre(lam.str, valores, env)
	}
	if esLambda(lam) {
		return e.ejecutarClausura(nuevaClausura(lam, env), valores, env)
	}
	if e.puedeSerLambda(lam, env) {
		if _, cl := e.evalValorOLambda(lam, env); cl != nil {
			return e.ejecutarClausura(cl, valores, env)
		}
	}
	return nil, ErrValue
}

func (e *Engine) aplicarPorNombre(nombre string, valores []Matrix, env *entorno) (Matrix, Error) {
	up := strings.ToUpper(nombre)
	if cl, ok := env.lambdas[up]; ok {
		return e.ejecutarClausura(cl, valores, env)
	}
	if def, ok := e.definedNames[up]; ok && esLambda(def.ast) {
		return e.ejecutarClausura(&clausura{lam: def.ast, hoja: def.hoja}, valores, env)
	}
	f := registro[up]
	if f == nil {
		return nil, ErrName
	}
	args := make([]*Arg, len(valores))
	for i, m := range valores {
		args[i] = matrizArg(m)
	}
	r := llamar(f, env.ctx, args)
	if err, ok := r.(Error); ok {
		return nil, err
	}
	return aMatriz(r), ""
}

// matrizArg es una matriz de valores como Arg: llamar a una función de la librería por su nombre.
func matrizArg(m Matrix) *Arg {
	return &Arg{mv: m, mvOK: true, uv: m, uvOK: true, refOK: true}
}

// parametroLambda es un parámetro de LAMBDA: su nombre en mayúsculas y si es opcional (`[x]`).
type parametroLambda struct {
	nombre   string
	opcional bool
}

// ligarClausura liga los argumentos a los parámetros del LAMBDA de `cl`. Un parámetro entre
// corchetes, `[x]`, es opcional: si falta el argumento (o llega omitido, `F(1,,3)`) vale en
// blanco y ISOMITTED(x) da VERDADERO. Los opcionales van al final; faltar uno obligatorio o
// sobrar argumentos es #VALUE!.
func (e *Engine) ligarClausura(cl *clausura, valores []Matrix, omitidosPorPosicion []bool, lams map[int]*clausura, env *entorno) (*nodo, *entorno, Error) {
	lam := cl.lam
	if len(lam.args) < 1 {
		return nil, nil, ErrValue
	}
	params, cuerpo := lam.args[:len(lam.args)-1], lam.args[len(lam.args)-1]
	if len(valores) > len(params) {
		return nil, nil, ErrValue // sobran argumentos
	}
	nombres := make([]parametroLambda, 0, len(params))
	for _, p := range params {
		switch {
		case p.clase == nName:
			nombres = append(nombres, parametroLambda{strings.ToUpper(p.str), false})
		case p.clase == nStructured && p.tabla.Table == "" && p.tabla.HasColumn:
			nombres = append(nombres, parametroLambda{strings.ToUpper(p.tabla.Column), true})
		default:
			return nil, nil, ErrValue // el parámetro debe ser un identificador
		}
	}
	// Un opcional no puede ir antes de uno obligatorio.
	if i := slices.IndexFunc(nombres, func(p parametroLambda) bool { return p.opcional }); i >= 0 {
		if slices.ContainsFunc(nombres[i:], func(p parametroLambda) bool { return !p.opcional }) {
			return nil, nil, ErrValue
		}
	}
	if e.profundidadLambda >= 256 {
		return nil, nil, ErrNum
	}
	hijo := *env
	hijo.hoja = cl.hoja
	hijo.locales = clonar(cl.locales)
	hijo.omitidos = clonar(cl.omitidos)
	hijo.lambdas = clonarMapa(cl.lambdas)
	for i, p := range nombres {
		falta := i >= len(valores) || (i < len(omitidosPorPosicion) && omitidosPorPosicion[i])
		switch {
		case falta && !p.opcional:
			return nil, nil, ErrValue
		case falta:
			hijo.locales[p.nombre] = uno(Vacia{})
			hijo.omitidos[p.nombre] = true
			delete(hijo.lambdas, p.nombre)
		default:
			hijo.locales[p.nombre] = valores[i]
			delete(hijo.omitidos, p.nombre)
			if argCl := lams[i]; argCl != nil {
				hijo.lambdas[p.nombre] = argCl
			} else {
				delete(hijo.lambdas, p.nombre)
			}
		}
	}
	return cuerpo, &hijo, ""
}

func (e *Engine) ejecutarClausura(cl *clausura, valores []Matrix, env *entorno) (Matrix, Error) {
	cuerpo, hijo, err := e.ligarClausura(cl, valores, nil, nil, env)
	if err != "" {
		return nil, err
	}
	e.profundidadLambda++
	defer func() { e.profundidadLambda-- }()
	return e.evalNodeMatrix(cuerpo, hijo), ""
}

// evalIsOmitted es ISOMITTED(parámetro): ¿el LAMBDA en curso recibió ese parámetro? Solo
// vale con un nombre que sea parámetro del LAMBDA (o variable de LET): otra cosa es #NAME?.
func (e *Engine) evalIsOmitted(n *nodo, env *entorno) any {
	if len(n.args) != 1 || n.args[0].clase != nName {
		return ErrValue
	}
	up := strings.ToUpper(n.args[0].str)
	if _, ok := env.locales[up]; !ok {
		return ErrName
	}
	return env.omitidos[up]
}

// escalarDe es el primer escalar de lo que devolvió una lambda.
func escalarDe(m Matrix, err Error) Value {
	if err != "" {
		return err
	}
	return en(m, 0, 0, ErrValue)
}

func uno(v Value) Matrix { return Matrix{{v}} }

// evalOrdenSuperior son MAP, REDUCE, SCAN, MAKEARRAY, BYROW y BYCOL: recorren algo
// aplicando un LAMBDA y se diferencian en QUÉ recorren y qué hacen con el resultado.
func (e *Engine) evalOrdenSuperior(nombre string, n *nodo, env *entorno) any {
	a := n.args
	quiere := map[string]int{"MAP": 2, "REDUCE": 3, "SCAN": 3, "MAKEARRAY": 3, "BYROW": 2, "BYCOL": 2}[nombre]
	if len(a) != quiere {
		return ErrValue
	}
	env = env.enMatriz()
	switch nombre {
	case "MAP":
		m := e.evalNodeMatrix(a[0], env)
		out := make(Matrix, len(m))
		for r, fila := range m {
			out[r] = make([]Value, len(fila))
			for c, v := range fila {
				out[r][c] = escalarDe(e.aplicarLambda(a[1], []Matrix{uno(v)}, env))
			}
		}
		return out
	case "REDUCE", "SCAN":
		return e.reducir(nombre == "SCAN", a, env)
	case "MAKEARRAY":
		return e.makeArray(a, env)
	}
	m := e.evalNodeMatrix(a[0], env)
	if nombre == "BYROW" {
		// Cada fila entra ENTERA en la lambda y sale un valor: el resultado es una COLUMNA.
		out := make(Matrix, len(m))
		for r, fila := range m {
			out[r] = []Value{escalarDe(e.aplicarLambda(a[1], []Matrix{{fila}}, env))}
		}
		return out
	}
	_, ancho := dims(m)
	salida := make([]Value, ancho)
	for c := range salida {
		columna := make([]Value, len(m))
		for r := range m {
			columna[r] = en(m, r, c, ErrNA)
		}
		salida[c] = escalarDe(e.aplicarLambda(a[1], []Matrix{{columna}}, env))
	}
	return Matrix{salida} // BYCOL devuelve una FILA
}

// reducir es REDUCE (solo el acumulado final) y SCAN (el rastro entero).
func (e *Engine) reducir(rastro bool, a []*nodo, env *entorno) any {
	acc := e.evalNodeMatrix(a[0], env)
	m := e.evalNodeMatrix(a[1], env)
	parciales := make(Matrix, 0, len(m))
	for _, fila := range m {
		linea := make([]Value, 0, len(fila))
		for _, v := range fila {
			r, err := e.aplicarLambda(a[2], []Matrix{acc, uno(v)}, env)
			if err != "" {
				return err
			}
			acc = r
			linea = append(linea, escalarDe(r, ""))
		}
		parciales = append(parciales, linea)
	}
	if rastro {
		return parciales
	}
	return escalarDe(acc, "")
}

func (e *Engine) makeArray(a []*nodo, env *entorno) any {
	const tope = 1_000_000 // el mismo de SEQUENCE: una lambda de un millón de celdas cuelga la hoja
	filas, err := CoerceNumber(e.evalNode(a[0], env))
	if err != "" {
		return err
	}
	cols, err := CoerceNumber(e.evalNode(a[1], env))
	if err != "" {
		return err
	}
	nf, nc := math.Trunc(filas), math.Trunc(cols)
	if nf < 1 || nc < 1 {
		return ErrValue
	}
	if nf*nc > tope {
		return ErrNum
	}
	if math.IsNaN(nf * nc) {
		return Matrix{} // con NaN ninguna comparación del original corta, y sus bucles no giran
	}
	out := make(Matrix, int(nf))
	for r := range out {
		out[r] = make([]Value, int(nc))
		for c := range out[r] {
			// Los índices que ve la lambda son 1-based, como los de una hoja.
			out[r][c] = escalarDe(e.aplicarLambda(a[2], []Matrix{uno(float64(r + 1)), uno(float64(c + 1))}, env))
		}
	}
	return out
}

// evalNameNode resuelve un nombre a una matriz: primero variable local de LET, luego
// nombre definido (evaluado anclado en su hoja base). nil si el nombre no existe.
func (e *Engine) evalNameNode(n *nodo, env *entorno) Matrix {
	if n.hoja == "" {
		if local, ok := env.locales[strings.ToUpper(n.str)]; ok {
			return local
		}
	}
	var m Matrix
	if err := e.conNombre(n, env, func(ast *nodo, env *entorno) { m = e.evalNodeMatrix(ast, env) }); err != "" {
		return uno(err)
	}
	return m
}

// conNombre hace algo con la definición de un nombre, anclada en su hoja. No hace nada si no
// existe (o si es una variable de LET), y es #CIRC! si se nombra a sí mismo.
func (e *Engine) conNombre(n *nodo, env *entorno, hacer func(ast *nodo, env *entorno)) Error {
	up := strings.ToUpper(n.str)
	if _, local := env.locales[up]; local && n.hoja == "" {
		return ""
	}
	// `Hoja2!Total` es el nombre visto desde Hoja2: el suyo, si lo tiene.
	clave, def, ok := e.nombre(up, e.hojaDe(n.hoja, env.hoja))
	if !ok {
		return ""
	}
	if _, ok := e.resolving[clave]; ok {
		return ErrCirc // nombre recursivo
	}
	e.resolving[clave] = struct{}{}
	defer delete(e.resolving, clave)
	hacer(def.ast, &entorno{hoja: def.hoja, col: env.col, fila: env.fila, ctx: env.ctx, matricial: env.matricial})
	return ""
}

func (e *Engine) evalNodeMatrix(n *nodo, env *entorno) Matrix {
	switch n.clase {
	case nArray:
		out := make(Matrix, len(n.matriz))
		for i, f := range n.matriz {
			out[i] = slices.Clone(f)
		}
		return out
	case nRange:
		if fila := ejeEnLaFila(n, env); fila != nil {
			return e.evalNodeMatrix(fila, env)
		}
		return e.resolveRange(e.rangeToRefRange(n, env.hoja))
	case nStructured:
		rr, err := e.resolveTableRef(n, Here{env.hoja, env.col, env.fila})
		if err != "" {
			return uno(err)
		}
		return e.resolveRange(*rr)
	case nRef:
		rr := e.toRefRange(n.a, env.hoja)
		if e.hojas[rr.Sheet] == "" {
			return e.resolveRange(rr)
		}
		return uno(e.leer(rr.Sheet, rr.C1, rr.R1))
	case nRefOp, nImplicito, nDerrame:
		return e.evalNodoRef(n, env)
	case nCall:
		return aMatriz(e.evalCall(n, env))
	case nApply:
		return aMatriz(e.evalApply(n, env))
	case nName:
		if m := e.evalNameNode(n, env); m != nil {
			return m
		}
		return uno(ErrName)
	case nBinary:
		return e.evalBinaryMatrix(n, env)
	case nUnary, nPercent:
		return e.evalUnaryMatrix(n, env)
	default: // un escalar: por el camino de siempre
	}
	return uno(e.evalNode(n, env))
}

func (e *Engine) evalUnaryMatrix(n *nodo, env *entorno) Matrix {
	m := e.evalNodeMatrix(n.izq, env)
	if mr, mc := dims(m); mr <= 1 && mc <= 1 {
		// El original vuelve a evaluar el operando por el camino escalar; con RAND()
		// dentro se nota, y las trazas cuentan cuántas veces se pidió azar.
		return uno(e.evalNode(n, env))
	}
	out := make(Matrix, len(m))
	for r, fila := range m {
		out[r] = make([]Value, len(fila))
		for c, v := range fila {
			if x, err := CoerceNumber(v); err != "" {
				out[r][c] = err
			} else {
				out[r][c] = unario(n, x)
			}
		}
	}
	return out
}

// applyBinary es un operador binario sobre dos valores ya evaluados (ECMA-376).
func applyBinary(op string, lv, rv Value) Value {
	switch op {
	case "&":
		l, err := CoerceText(lv)
		if err != "" {
			return err
		}
		r, err := CoerceText(rv)
		if err != "" {
			return err
		}
		return l + r
	case "=", "<>", "<", ">", "<=", ">=":
		var cmp int
		ln, lok := lv.(float64)
		rn, rok := rv.(float64)
		if !lok || !rok || !mismoA15(ln, rn) {
			var err Error
			if cmp, err = CompareValues(lv, rv); err != "" {
				return err
			}
		}
		return map[string]bool{"=": cmp == 0, "<>": cmp != 0, "<": cmp < 0, ">": cmp > 0, "<=": cmp <= 0, ">=": cmp >= 0}[op]
	}
	l, err := operando(lv)
	if err != "" {
		return err
	}
	r, err := operando(rv)
	if err != "" {
		return err
	}
	switch op {
	case "+":
		if casiIguales(l, -r) {
			return 0.0
		}
		return finito(l + r)
	case "-":
		if casiIguales(l, r) {
			return 0.0
		}
		return finito(l - r)
	case "*":
		return finito(l * r)
	case "/":
		if r == 0 {
			return ErrDiv0
		}
		return finito(l / r)
	case "^":
		return finito(jsPow(l, r))
	}
	return ErrValue
}

// operando es un lado de una cuenta: el texto vacío no es un número; una celda vacía sí, un 0.
func operando(v Value) (float64, Error) {
	if v == "" {
		return 0, ErrValue
	}
	return CoerceNumber(v)
}

// casiIguales dice si la resta de los dos es solo el error de redondeo de haberlos calculado
// (0,3−0,2−0,1). Los enteros son exactos: su resta siempre cuenta.
func casiIguales(a, b float64) bool {
	if a == b {
		return true
	}
	const tope = 1.0 / (1 << 48)
	if d := math.Abs(a - b); !(d < math.Abs(a)*tope && d < math.Abs(b)*tope) { //nolint:staticcheck // así NaN tampoco lo es
		return false
	}
	return a != math.Trunc(a) || b != math.Trunc(b)
}

// mismoA15 dice si dos números coinciden en 15 cifras significativas (0,1+0,2 = 0,3), como
// en Excel. El atajo descarta casi todo sin formatear.
func mismoA15(a, b float64) bool {
	if a == b {
		return true
	}
	if math.Abs(a-b) > 1e-10*math.Max(math.Abs(a), math.Abs(b)) {
		return false
	}
	pa, _ := strconv.ParseFloat(strconv.FormatFloat(a, 'g', 15, 64), 64)
	pb, _ := strconv.ParseFloat(strconv.FormatFloat(b, 'g', 15, 64), 64)
	return pa == pb
}

// finito es `Number.isFinite(p) ? p : #NUM!`.
func finito(p float64) Value {
	if math.IsNaN(p) || math.IsInf(p, 0) {
		return ErrNum
	}
	return p
}

// collapse colapsa una matriz a escalar: 1×1 → su valor; otra cosa → #VALUE!.
func collapse(m Matrix) Value {
	if len(m) == 1 && len(m[0]) == 1 {
		return m[0][0]
	}
	return ErrValue
}

// ejeAncho dice si son varias columnas (o filas) enteras, `A:C`.
func ejeAncho(n *nodo) bool {
	if n.eje == ejeCol {
		return n.a.Col != n.z.Col
	}
	return n.a.Row != n.z.Row
}

// ejeEnLaFila es `A:A` o `3:3` leídas donde se quiere un valor: la celda de la fila (o la
// columna) de la fórmula. nil si el rango no es un eje, si es de varias columnas o filas, o
// si se quiere entero.
func ejeEnLaFila(n *nodo, env *entorno) *nodo {
	if env.matricial || n.eje == ejeNinguno || ejeAncho(n) {
		return nil
	}
	ref := n.a
	if n.eje == ejeCol {
		ref.Row = env.fila
	} else {
		ref.Col = env.col
	}
	return &nodo{clase: nRef, a: ref}
}

// llevaEje dice si hay en el nodo una columna o una fila entera, que se lee distinto según
// quién pregunta.
func llevaEje(n *nodo) bool {
	if n == nil {
		return false
	}
	switch n.clase {
	case nRange:
		return n.eje != ejeNinguno
	case nName:
		return true // puede serlo
	default:
	}
	return llevaEje(n.izq) || llevaEje(n.der) || slices.ContainsFunc(n.args, llevaEje)
}

// mightSpill «ceba» el ancla de derrame antes de su primera evaluación, para poder resolver
// referencias a celdas derramadas sin haber evaluado antes el ancla: dice si la fórmula puede
// dar varias celdas, sin evaluarla. Los falsos positivos se limpian solos al evaluar, y a los
// falsos negativos los cubre finishCell, que al derramar invalida lo que ya se hubiera leído.
func mightSpill(n *nodo) bool {
	switch n.clase {
	case nRange:
		return n.eje == ejeNinguno || ejeAncho(n)
	case nName, nStructured, nRefOp, nDerrame, nApply:
		return true
	case nRef: // un tramo de hojas
		return strings.Contains(n.a.Sheet, ":")
	case nArray:
		return len(n.matriz) > 1 || len(n.matriz[0]) > 1
	case nBinary:
		return mightSpill(n.izq) || mightSpill(n.der)
	case nUnary, nPercent:
		return mightSpill(n.izq)
	case nCall:
		f := strings.ToUpper(n.str)
		if funcionesArray[f] {
			return true
		}
		if elementwise[f] {
			return slices.ContainsFunc(n.args, mightSpill)
		}
		return slices.ContainsFunc(escalares[f], func(i int) bool { return i < len(n.args) && mightSpill(n.args[i]) })
	default: // un escalar nunca derrama
	}
	return false
}

func conjunto(nombres string) map[string]bool {
	out := map[string]bool{}
	for n := range strings.FieldsSeq(nombres) {
		out[n] = true
	}
	return out
}

var funcionesArray = conjunto(`SEQUENCE RANDARRAY FILTER SORT SORTBY UNIQUE TRANSPOSE XLOOKUP INDEX OFFSET
	CHOOSE MMULT LET TEXTSPLIT INDIRECT MINVERSE MUNIT TREND GROWTH LINEST LOGEST FREQUENCY MODE.MULT HSTACK
	VSTACK TOROW TOCOL WRAPROWS WRAPCOLS TAKE DROP EXPAND CHOOSEROWS CHOOSECOLS TRIMRANGE MAP SCAN MAKEARRAY
	BYROW BYCOL GROUPBY PIVOTBY`)

// elementwise son las funciones de un solo valor: con una matriz en cualquier argumento dan
// otra matriz.
var elementwise = conjunto(`IF IFS IFERROR IFNA NOT SWITCH ABS SIGN SQRT POWER MOD QUOTIENT INT TRUNC ROUND
	ROUNDUP ROUNDDOWN MROUND CEILING FLOOR EXP LN LOG LOG10 FACT SIN COS TAN ASIN ACOS ATAN ATAN2 SINH COSH
	TANH DEGREES RADIANS COMBIN PERMUT LEN LEFT RIGHT MID UPPER LOWER PROPER TRIM TEXT VALUE CHAR CODE
	UNICHAR UNICODE EXACT CLEAN REPT SUBSTITUTE REPLACE FIND SEARCH NUMBERVALUE T N ISEVEN ISODD YEAR MONTH
	DAY HOUR MINUTE SECOND WEEKDAY WEEKNUM DATE TIME EDATE EOMONTH DATEVALUE TIMEVALUE ISOWEEKNUM DATESTR
	ISNUMBER ISTEXT ISNONTEXT ISLOGICAL ISBLANK ISERROR ISERR ISNA GCD LCM DOLLAR FIXED BASE DECIMAL ROMAN
	ARABIC NETWORKDAYS WORKDAY DATEDIF YEARFRAC DAYS EVEN ODD SEC CSC COT COMBINA GAMMALN LENB TEXTBEFORE
	TEXTAFTER`)

// escalares son las que leen matrices pero piden un solo valor en estos argumentos: una
// matriz ahí da un resultado por elemento (`VLOOKUP(A1:A3,…)`, `SMALL(B:B,{1,2,3})`).
var escalares = map[string][]int{
	"VLOOKUP": {0, 2}, "HLOOKUP": {0, 2}, "LOOKUP": {0}, "MATCH": {0}, "XMATCH": {0},
	"COUNTIF": {1}, "SUMIF": {1}, "AVERAGEIF": {1}, "COUNTIFS": {1, 3, 5, 7},
	"SUMIFS": {2, 4, 6, 8}, "AVERAGEIFS": {2, 4, 6, 8}, "MAXIFS": {2, 4, 6, 8}, "MINIFS": {2, 4, 6, 8},
	"LARGE": {1}, "SMALL": {1}, "PERCENTILE": {1}, "QUARTILE": {1}, "RANK": {0}, "RANK.EQ": {0},
}
