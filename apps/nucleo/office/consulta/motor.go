// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// Motor aplica los pasos. Es el puerto de `sheets/querytransform.ts`.
type Motor struct {
	// Region da la forma de las fechas al cambiar una columna a fecha; nil es la española.
	Region *formula.RegionHoja
	// Otra da la tabla de otra consulta, para anexar y combinar: false si no está en la
	// hoja. Nil es que no hay de dónde sacarla.
	Otra func(nombre string) (Tabla, bool, error)
}

// ErrorPaso es por qué no se puede aplicar un paso, con las palabras de la web (que las
// tiene escritas en español en el propio motor, sin clave de catálogo).
type ErrorPaso string

func (e ErrorPaso) Error() string { return string(e) }

func errorPaso(formato string, args ...any) error { return ErrorPaso(fmt.Sprintf(formato, args...)) }

// Fallo dice qué paso no se pudo aplicar, contando desde 0.
type Fallo struct {
	Paso int
	Err  error
}

// Correr es `runPipeline`: los pasos en orden. Si uno falla se para y devuelve la tabla
// como quedó tras el anterior.
func (m Motor) Correr(t Tabla, pasos []Paso) (Tabla, *Fallo) {
	for i := range pasos {
		n, err := m.Aplicar(t, pasos[i])
		if err != nil {
			return t, &Fallo{Paso: i, Err: err}
		}
		t = n
	}
	return t, nil
}

// Transformar es `applyTransform`: la tabla con todos los pasos o, si alguno falla, la de
// entrada. Un refresco nunca deja la hoja a medias.
func (m Motor) Transformar(t Tabla, pasos []Paso) Tabla {
	if out, fallo := m.Correr(t, pasos); fallo == nil {
		return out
	}
	return t
}

// Aplicar es `applyStep`: la tabla con un paso más. No cambia la de entrada.
//
//nolint:gocyclo // una rama por clase de paso
func (m Motor) Aplicar(t Tabla, p Paso) (Tabla, error) {
	switch p.Clase {
	case PasoFiltrar:
		return filtrar(t, p)
	case PasoElegir:
		idx, err := t.columnas(p.Columnas)
		return t.proyectar(idx), err
	case PasoQuitar:
		idx, err := t.columnas(p.Columnas)
		return t.proyectar(t.resto(idx)), err
	case PasoReordenar:
		idx, err := t.columnas(p.Columnas)
		var delante []int
		for _, i := range idx {
			if !slices.Contains(delante, i) {
				delante = append(delante, i)
			}
		}
		return t.proyectar(append(delante, t.resto(delante)...)), err
	case PasoRenombrar:
		i, err := t.columna(p.Columna)
		if err != nil {
			return t, err
		}
		if blanco(p.Nombre) {
			return t, errorPaso("El nuevo nombre de columna está vacío.")
		}
		cols := slices.Clone(t.Columnas)
		cols[i].Nombre = p.Nombre
		return Tabla{Columnas: cols, Filas: t.Filas}, nil
	case PasoTipo:
		i, err := t.columna(p.Columna)
		if err != nil {
			return t, err
		}
		return t.cambiar(i, p.Tipo, func(v any) any { return m.convertir(v, p.Tipo) }), nil
	case PasoOrdenar:
		return ordenar(t, p)
	case PasoAgrupar:
		return agrupar(t, p)
	case PasoAnadir:
		return anadir(t, p)
	case PasoReemplazar:
		i, err := t.columna(p.Columna)
		if err != nil || p.Buscar == "" {
			return t, err
		}
		return t.cambiar(i, "text", func(v any) any { return strings.ReplaceAll(Texto(v), p.Buscar, p.Reemplazo) }), nil
	case PasoDuplicados:
		return sinRepetir(t, p)
	case PasoMantener, PasoQuitarFilas:
		return Tabla{Columnas: t.Columnas, Filas: tramo(t.Filas, p)}, nil
	case PasoDespivotar:
		return despivotar(t, p)
	case PasoPivotar:
		return pivotar(t, p)
	case PasoAnexar:
		return m.anexar(t, p)
	case PasoCombinar:
		return m.combinar(t, p)
	}
	return t, errorPaso("Paso no válido.")
}

// ---- columnas ----

// columna es `requireCol`: la primera con ese nombre.
func (t Tabla) columna(nombre string) (int, error) {
	i := slices.IndexFunc(t.Columnas, func(c Columna) bool { return c.Nombre == nombre })
	if i < 0 {
		return 0, errorPaso("La columna «%s» no existe.", nombre)
	}
	return i, nil
}

func (t Tabla) columnas(nombres []string) ([]int, error) {
	out := make([]int, 0, len(nombres))
	for _, n := range nombres {
		i, err := t.columna(n)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, nil
}

// resto son las demás columnas, en su orden.
func (t Tabla) resto(idx []int) []int {
	out := make([]int, 0, len(t.Columnas))
	for i := range t.Columnas {
		if !slices.Contains(idx, i) {
			out = append(out, i)
		}
	}
	return out
}

func (t Tabla) proyectar(idx []int) Tabla {
	out := Tabla{Columnas: make([]Columna, len(idx)), Filas: make([][]any, len(t.Filas))}
	for j, i := range idx {
		out.Columnas[j] = t.Columnas[i]
	}
	for r, f := range t.Filas {
		out.Filas[r] = escoger(f, idx)
	}
	return out
}

func escoger(fila []any, idx []int) []any {
	out := make([]any, len(idx))
	for j, i := range idx {
		out[j] = valorEn(fila, i)
	}
	return out
}

// cambiar pasa una columna por fn y le pone otro tipo.
func (t Tabla) cambiar(col int, tipo string, fn func(any) any) Tabla {
	out := Tabla{Columnas: slices.Clone(t.Columnas), Filas: make([][]any, len(t.Filas))}
	out.Columnas[col].Tipo = tipo
	for r, f := range t.Filas {
		n := slices.Clone(f)
		n[col] = fn(f[col])
		out.Filas[r] = n
	}
	return out
}

// clave junta los textos de esas columnas en una clave que no se confunde: «x»+«y z» no
// es «x y»+«z».
func clave(fila []any, idx []int) string {
	var b strings.Builder
	for _, i := range idx {
		s := Texto(valorEn(fila, i))
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte(':')
		b.WriteString(s)
	}
	return b.String()
}

// ---- valores ----

// numeroDe es `toNumeric`: el número de una celda según el tipo de su columna.
func numeroDe(v any, tipo string) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, !math.IsInf(x, 0) && !math.IsNaN(x)
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	}
	return operando(Texto(v), tipo)
}

func operando(s, tipo string) (float64, bool) {
	if tipo == "date" {
		return Fecha(s)
	}
	return Numero(s)
}

// cotejo es `localeCompare(…, 'es')`. collate no admite dos usos a la vez, y se compara
// tanto al pintar la vista previa como al traer los datos.
var cotejo = struct {
	sync.Mutex
	c *collate.Collator
}{c: collate.New(language.Spanish)}

func compararTexto(a, b string) int {
	cotejo.Lock()
	defer cotejo.Unlock()
	return cotejo.c.CompareString(a, b)
}

// compararCon es `cmpCellOperand`: con lo escrito en el filtro.
func compararCon(v any, escrito, tipo string) int {
	a, ok1 := numeroDe(v, tipo)
	b, ok2 := operando(escrito, tipo)
	if ok1 && ok2 {
		return cmp.Compare(a, b)
	}
	return compararTexto(Texto(v), escrito)
}

// compararCeldas es `cmpCells`: los números van antes que el texto.
func compararCeldas(a, b any, tipo string) int {
	na, ok1 := numeroDe(a, tipo)
	nb, ok2 := numeroDe(b, tipo)
	switch {
	case ok1 && ok2:
		return cmp.Compare(na, nb)
	case ok1:
		return -1
	case ok2:
		return 1
	}
	return compararTexto(Texto(a), Texto(b))
}

func igualA(v any, escrito, tipo string) bool {
	a, ok1 := numeroDe(v, tipo)
	b, ok2 := operando(escrito, tipo)
	if ok1 && ok2 {
		return a == b
	}
	return Texto(v) == escrito
}

var (
	palabrasSi = []string{"true", "verdadero", "sí", "si", "yes", "1", "x"}
	palabrasNo = []string{"false", "falso", "no", "0"}
)

// convertir es `convertValue`: nil si el valor no se puede leer como ese tipo.
func (m Motor) convertir(v any, tipo string) any {
	switch tipo {
	case "text":
		return Texto(v)
	case "number":
		if n, ok := v.(float64); ok {
			return n
		}
		if n, ok := Numero(Texto(v)); ok {
			return n
		}
	case "boolean":
		if b, ok := v.(bool); ok {
			return b
		}
		s := strings.ToLower(strings.TrimSpace(Texto(v)))
		if slices.Contains(palabrasSi, s) {
			return true
		}
		if slices.Contains(palabrasNo, s) {
			return false
		}
	case "date":
		if serial, ok := Fecha(Texto(v)); ok {
			r := m.Region
			if r == nil {
				r = formula.RegionDe("es")
			}
			s, _ := numfmt.AplicarEn(r, "date", 0, "", serial)
			return s
		}
	}
	return nil
}

// ---- filas ----

func filtrar(t Tabla, p Paso) (Tabla, error) {
	i, err := t.columna(p.Columna)
	if err != nil {
		return t, err
	}
	valor, valor2 := deref(p.Valor), deref(p.Valor2)
	tipo := t.Columnas[i].Tipo
	pasa := func(v any) bool {
		switch p.Op {
		case "empty":
			return Texto(v) == ""
		case "nonempty":
			return Texto(v) != ""
		case "contains":
			return strings.Contains(strings.ToLower(Texto(v)), strings.ToLower(valor))
		case "eq":
			return igualA(v, valor, tipo)
		case "neq":
			return !igualA(v, valor, tipo)
		case "gt":
			return compararCon(v, valor, tipo) > 0
		case "lt":
			return compararCon(v, valor, tipo) < 0
		case "between":
			return compararCon(v, valor, tipo) >= 0 && compararCon(v, valor2, tipo) <= 0
		}
		return false
	}
	out := Tabla{Columnas: t.Columnas, Filas: [][]any{}}
	for _, f := range t.Filas {
		if pasa(f[i]) {
			out.Filas = append(out.Filas, f)
		}
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ordenar(t Tabla, p Paso) (Tabla, error) {
	idx := make([]int, len(p.Por))
	for j, o := range p.Por {
		i, err := t.columna(o.Columna)
		if err != nil {
			return t, err
		}
		idx[j] = i
	}
	filas := slices.Clone(t.Filas)
	sort.SliceStable(filas, func(a, b int) bool {
		for j, i := range idx {
			c := compararCeldas(filas[a][i], filas[b][i], t.Columnas[i].Tipo)
			if c != 0 {
				return (c < 0) == (p.Por[j].Dir == "asc")
			}
		}
		return false
	})
	return Tabla{Columnas: t.Columnas, Filas: filas}, nil
}

func sinRepetir(t Tabla, p Paso) (Tabla, error) {
	idx, err := t.columnas(p.Columnas)
	if err != nil {
		return t, err
	}
	if len(idx) == 0 {
		idx = t.resto(nil)
	}
	vistas := map[string]bool{}
	out := Tabla{Columnas: t.Columnas, Filas: [][]any{}}
	for _, f := range t.Filas {
		k := clave(f, idx)
		if !vistas[k] {
			vistas[k] = true
			out.Filas = append(out.Filas, f)
		}
	}
	return out, nil
}

// tramo son las filas que quedan al mantener o quitar las primeras o las últimas.
func tramo(filas [][]any, p Paso) [][]any {
	n := min(max(0, p.Cuenta), len(filas))
	switch {
	case p.Clase == PasoMantener && p.Extremo == "last":
		return filas[len(filas)-n:]
	case p.Clase == PasoMantener:
		return filas[:n]
	case p.Extremo == "last":
		return filas[:len(filas)-n]
	}
	return filas[n:]
}

// ---- agrupar y pivotar ----

// agregar es `aggregate` sobre los valores de un grupo. El mínimo, el máximo y el primero
// devuelven el valor tal cual estaba: así una fecha sigue siéndolo.
func agregar(fn string, vals []any, tipo string) any {
	if fn == "count" {
		return float64(len(vals))
	}
	if fn == "first" {
		if len(vals) == 0 {
			return nil
		}
		return vals[0]
	}
	var mejor any
	extremo, suma, cuenta := 0.0, 0.0, 0
	for _, v := range vals {
		n, ok := numeroDe(v, tipo)
		if !ok {
			continue
		}
		if cuenta == 0 || fn == "min" && n < extremo || fn == "max" && n > extremo {
			extremo, mejor = n, v
		}
		suma += n
		cuenta++
	}
	switch {
	case fn == "min" || fn == "max":
		return mejor
	case fn == "sum":
		return suma
	case cuenta == 0:
		return nil
	}
	return suma / float64(cuenta) // avg
}

// tipoAgregado es `aggColType`.
func tipoAgregado(fn, origen string) string {
	if fn == "min" || fn == "max" || fn == "first" {
		return origen
	}
	return "number"
}

// grupo son las filas que comparten clave, con los valores que se van a agregar.
type grupo struct {
	clave []any
	filas [][]any
}

// grupos es un grupo por clave, en el orden en que aparecen.
func grupos(filas [][]any, idx []int) []*grupo {
	var out []*grupo
	por := map[string]*grupo{}
	for _, f := range filas {
		k := clave(f, idx)
		g := por[k]
		if g == nil {
			g = &grupo{clave: escoger(f, idx)}
			por[k] = g
			out = append(out, g)
		}
		g.filas = append(g.filas, f)
	}
	return out
}

// columnaDe son los valores de una columna; la -1 es «ninguna» (contar filas).
func columnaDe(filas [][]any, i int) []any {
	out := make([]any, len(filas))
	for r, f := range filas {
		out[r] = valorEn(f, i)
	}
	return out
}

func agrupar(t Tabla, p Paso) (Tabla, error) {
	idx, err := t.columnas(p.Columnas)
	if err != nil {
		return t, err
	}
	out := Tabla{Columnas: t.proyectar(idx).Columnas, Filas: [][]any{}}
	origen, tipos := make([]int, len(p.Agregados)), make([]string, len(p.Agregados))
	for j, a := range p.Agregados {
		origen[j], tipos[j] = -1, "number"
		if a.Funcion != "count" || a.Columna != "" {
			if origen[j], err = t.columna(a.Columna); err != nil {
				return t, err
			}
			tipos[j] = t.Columnas[origen[j]].Tipo
		}
		out.Columnas = append(out.Columnas, Columna{Nombre: a.Como, Tipo: tipoAgregado(a.Funcion, tipos[j])})
	}
	for _, g := range grupos(t.Filas, idx) {
		fila := g.clave
		for j, a := range p.Agregados {
			fila = append(fila, agregar(a.Funcion, columnaDe(g.filas, origen[j]), tipos[j]))
		}
		out.Filas = append(out.Filas, fila)
	}
	return out, nil
}

// pivotar es `pivotStep`: los valores de la columna clave pasan a ser columnas.
func pivotar(t Tabla, p Paso) (Tabla, error) {
	k, err := t.columna(p.Clave)
	if err != nil {
		return t, err
	}
	v, err := t.columna(p.Valores)
	if err != nil {
		return t, err
	}
	if k == v {
		return t, errorPaso("La columna clave y la de valor deben ser distintas.")
	}
	resto, tipo := t.resto([]int{k, v}), t.Columnas[v].Tipo
	out := Tabla{Columnas: t.proyectar(resto).Columnas, Filas: [][]any{}}
	puesto := map[string]int{}
	for _, f := range t.Filas {
		n := Texto(f[k])
		if _, ya := puesto[n]; !ya {
			puesto[n] = len(puesto)
			out.Columnas = append(out.Columnas, Columna{Nombre: n, Tipo: tipoAgregado(p.Funcion, tipo)})
		}
	}
	for _, g := range grupos(t.Filas, resto) {
		cubos := make([][]any, len(puesto))
		for _, f := range g.filas {
			i := puesto[Texto(f[k])]
			cubos[i] = append(cubos[i], f[v])
		}
		fila := g.clave
		for _, c := range cubos {
			if len(c) == 0 {
				fila = append(fila, nil)
			} else {
				fila = append(fila, agregar(p.Funcion, c, tipo))
			}
		}
		out.Filas = append(out.Filas, fila)
	}
	return out, nil
}

// despivotar es `unpivotStep`: varias columnas pasan a ser dos, el nombre y el valor. Se
// conservan los vacíos, para que se pueda volver a pivotar.
func despivotar(t Tabla, p Paso) (Tabla, error) {
	if len(p.Columnas) == 0 {
		return t, errorPaso("Elige al menos una columna para despivotar.")
	}
	atributo, valor := strings.TrimSpace(p.Atributo), strings.TrimSpace(p.Valores)
	if atributo == "" || valor == "" {
		return t, errorPaso("Los nombres de las columnas atributo y valor no pueden estar vacíos.")
	}
	idx, err := t.columnas(p.Columnas)
	if err != nil {
		return t, err
	}
	tipo := t.Columnas[idx[0]].Tipo
	for _, i := range idx {
		if t.Columnas[i].Tipo != tipo {
			tipo = "text"
		}
	}
	ancla := t.resto(idx)
	out := Tabla{
		Columnas: append(t.proyectar(ancla).Columnas, Columna{Nombre: atributo, Tipo: "text"}, Columna{Nombre: valor, Tipo: tipo}),
		Filas:    make([][]any, 0, len(t.Filas)*len(idx)),
	}
	for _, f := range t.Filas {
		for _, i := range idx {
			out.Filas = append(out.Filas, append(escoger(f, ancla), t.Columnas[i].Nombre, f[i]))
		}
	}
	return out, nil
}

// ---- anexar y combinar ----

func (m Motor) otra(ref string) (Tabla, error) {
	n := strings.TrimSpace(ref)
	if n == "" {
		return Tabla{}, errorPaso("No se ha indicado la otra tabla.")
	}
	if m.Otra == nil {
		return Tabla{}, errorPaso("No se puede resolver la tabla «%s» (falta el resolutor).", n)
	}
	t, ok, err := m.Otra(n)
	if err != nil {
		return Tabla{}, err
	}
	if !ok {
		return Tabla{}, errorPaso("La tabla «%s» no existe o no está materializada.", n)
	}
	return t, nil
}

// anexar es `appendStep`: las filas de la otra debajo, cuadradas por el nombre de la
// columna; lo que una de las dos no tiene queda vacío.
func (m Motor) anexar(t Tabla, p Paso) (Tabla, error) {
	otra, err := m.otra(p.De)
	if err != nil {
		return t, err
	}
	cols := slices.Clone(t.Columnas)
	puesto := map[string]int{}
	for i, c := range cols {
		if _, ya := puesto[c.Nombre]; !ya {
			puesto[c.Nombre] = i
		}
	}
	for _, c := range otra.Columnas {
		if _, ya := puesto[c.Nombre]; !ya {
			puesto[c.Nombre] = len(cols)
			cols = append(cols, c)
		}
	}
	filas := make([][]any, 0, len(t.Filas)+len(otra.Filas))
	for _, f := range t.Filas {
		n := make([]any, len(cols))
		copy(n, f)
		filas = append(filas, n)
	}
	for _, f := range otra.Filas {
		n := make([]any, len(cols))
		for j, c := range otra.Columnas {
			n[puesto[c.Nombre]] = valorEn(f, j)
		}
		filas = append(filas, n)
	}
	return Tabla{Columnas: cols, Filas: filas}, nil
}

// nombreLibre es `uniqueName`: con el prefijo si choca y, si aún choca, con « (2)», « (3)»… detrás.
func nombreLibre(nombre string, usados map[string]bool, prefijo string) string {
	base := nombre
	if usados[nombre] {
		base = prefijo + nombre
	}
	out := base
	for n := 2; usados[out]; n++ {
		out = base + " (" + strconv.Itoa(n) + ")"
	}
	return out
}

// combinar es `mergeStep`: empareja con otra tabla por el texto de las columnas clave
// («5» casa con 5). Si una fila casa con varias, sale una por pareja.
func (m Motor) combinar(t Tabla, p Paso) (Tabla, error) {
	der, err := m.otra(p.De)
	if err != nil {
		return t, err
	}
	if len(p.Pares) == 0 {
		return t, errorPaso("La combinación necesita al menos un par de columnas clave.")
	}
	izqK, derK := make([]int, len(p.Pares)), make([]int, len(p.Pares))
	for j, par := range p.Pares {
		if izqK[j], err = t.columna(par.Izquierda); err != nil {
			return t, err
		}
	}
	for j, par := range p.Pares {
		if derK[j], err = der.columnaDeLaOtra(par.Derecha); err != nil {
			return t, err
		}
	}
	solas := p.Union == combinaSinPareja // filtra la izquierda y no trae columnas
	var traer []int
	switch {
	case solas:
	case len(p.Traer) == 0:
		traer = der.resto(derK)
	default:
		for _, n := range p.Traer {
			i, err := der.columnaDeLaOtra(n)
			if err != nil {
				return t, err
			}
			traer = append(traer, i)
		}
	}
	out := Tabla{Columnas: slices.Clone(t.Columnas), Filas: [][]any{}}
	usados := map[string]bool{}
	for _, c := range t.Columnas {
		usados[c.Nombre] = true
	}
	for _, i := range traer {
		n := nombreLibre(der.Columnas[i].Nombre, usados, p.Prefijo)
		usados[n] = true
		out.Columnas = append(out.Columnas, Columna{Nombre: n, Tipo: der.Columnas[i].Tipo})
	}
	out.Filas = emparejar(t, der, izqK, derK, traer, p.Union)
	return out, nil
}

func (t Tabla) columnaDeLaOtra(nombre string) (int, error) {
	i, err := t.columna(nombre)
	if err != nil {
		return 0, errorPaso("La columna «%s» no existe en la otra tabla.", nombre)
	}
	return i, nil
}

func emparejar(izq, der Tabla, izqK, derK, traer []int, union string) [][]any {
	porClave := map[string][][]any{}
	for _, f := range der.Filas {
		k := clave(f, derK)
		porClave[k] = append(porClave[k], f)
	}
	casadas := map[string]bool{}
	filas := [][]any{}
	for _, f := range izq.Filas {
		k := clave(f, izqK)
		parejas := porClave[k]
		switch {
		case len(parejas) > 0:
			casadas[k] = true
			if union == combinaSinPareja {
				continue
			}
			for _, d := range parejas {
				filas = append(filas, slices.Concat(f, escoger(d, traer)))
			}
		case union == combinaSinPareja, union == "left", union == "full":
			filas = append(filas, slices.Concat(f, make([]any, len(traer))))
		}
	}
	if union == "right" || union == "full" {
		for _, f := range der.Filas {
			if !casadas[clave(f, derK)] {
				filas = append(filas, slices.Concat(make([]any, len(izq.Columnas)), escoger(f, traer)))
			}
		}
	}
	return filas
}

// ---- columna nueva ----

var (
	reReferencia  = expresion.Perezosa(`\{([^{}]+)\}`)
	reConstante   = expresion.Perezosa(`^[+-]?[\d.,]+$`)
	reOperador    = expresion.Perezosa(`[-+*/]`)
	reAritmetica  = expresion.Perezosa(`^[\s\d.,+\-*/()]*$`)
	reNumeroExpre = expresion.Perezosa(`^[\d.,]+`)
)

// anadir es `addColumnStep`: una constante, una cuenta con columnas («{precio} * 1,21») o
// un texto con ellas dentro («{nombre} {apellido}»).
func anadir(t Tabla, p Paso) (Tabla, error) {
	if blanco(p.Nombre) {
		return t, errorPaso("El nombre de la columna nueva está vacío.")
	}
	tipo, valor, err := compilar(strings.TrimSpace(p.Expresion), t)
	if err != nil {
		return t, err
	}
	out := Tabla{Columnas: append(slices.Clone(t.Columnas), Columna{Nombre: p.Nombre, Tipo: tipo}), Filas: make([][]any, len(t.Filas))}
	for r, f := range t.Filas {
		out.Filas[r] = append(slices.Clone(f), valor(f))
	}
	return out, nil
}

// compilar es `compileExpr`: el tipo de la columna y cómo se saca su valor de una fila.
func compilar(expr string, t Tabla) (string, func([]any) any, error) {
	esqueleto := reReferencia.ReplaceAllString(expr, " 0 ")
	_, numero := Numero(expr)
	constante := reConstante.MatchString(expr) && numero
	if constante || reOperador.MatchString(esqueleto) && reAritmetica.MatchString(esqueleto) {
		a := &analizador{}
		if err := a.trocear(expr, t); err != nil {
			return "", nil, err
		}
		n, err := a.leer()
		if err != nil {
			return "", nil, err
		}
		return "number", func(f []any) any {
			if v, ok := n.valor(f); ok {
				return v
			}
			return nil
		}, nil
	}
	type trozo struct {
		texto string
		col   int // -1: es texto fijo
	}
	var trozos []trozo
	ultimo := 0
	for _, m := range reReferencia.FindAllStringSubmatchIndex(expr, -1) {
		if m[0] > ultimo {
			trozos = append(trozos, trozo{texto: expr[ultimo:m[0]], col: -1})
		}
		i, err := t.columna(expr[m[2]:m[3]])
		if err != nil {
			return "", nil, err
		}
		trozos = append(trozos, trozo{col: i})
		ultimo = m[1]
	}
	trozos = append(trozos, trozo{texto: expr[ultimo:], col: -1})
	return "text", func(f []any) any {
		var b strings.Builder
		for _, z := range trozos {
			if z.col < 0 {
				b.WriteString(z.texto)
			} else {
				b.WriteString(Texto(valorEn(f, z.col)))
			}
		}
		return b.String()
	}, nil
}

// nodo es una cuenta: un número ('n'), una columna ('c'), un cambio de signo ('s') o una
// operación entre dos.
type nodo struct {
	op       byte
	num      float64
	col      int
	tipo     string
	izq, der *nodo
}

// valor es `evalNode`: false si alguna columna no trae un número o se divide entre cero.
func (n *nodo) valor(f []any) (float64, bool) {
	switch n.op {
	case 'n':
		return n.num, true
	case 'c':
		return numeroDe(valorEn(f, n.col), n.tipo)
	case 's':
		v, ok := n.izq.valor(f)
		return -v, ok
	}
	a, ok1 := n.izq.valor(f)
	b, ok2 := n.der.valor(f)
	if !ok1 || !ok2 {
		return 0, false
	}
	var out float64
	switch n.op {
	case '+':
		out = a + b
	case '-':
		out = a - b
	case '*':
		out = a * b
	case '/':
		out = a / b
	}
	return out, !math.IsNaN(out) && !math.IsInf(out, 0)
}

// analizador lee la cuenta por descenso recursivo, con la precedencia de siempre.
type analizador struct {
	fichas []nodo // 'n', 'c' o el propio operador o paréntesis
	pos    int
}

func (a *analizador) trocear(expr string, t Tabla) error {
	for i := 0; i < len(expr); {
		ch := expr[i]
		switch {
		case ch == ' ' || ch == '\t':
			i++
		case ch == '{':
			fin := strings.IndexByte(expr[i:], '}')
			if fin < 0 {
				return errorPaso("La expresión tiene un «{» sin cerrar.")
			}
			c, err := t.columna(expr[i+1 : i+fin])
			if err != nil {
				return err
			}
			a.fichas = append(a.fichas, nodo{op: 'c', col: c, tipo: t.Columnas[c].Tipo})
			i += fin + 1
		case strings.IndexByte("+-*/()", ch) >= 0:
			a.fichas = append(a.fichas, nodo{op: ch})
			i++
		default:
			cifras := reNumeroExpre.FindString(expr[i:])
			if cifras == "" {
				r, _ := utf8.DecodeRuneInString(expr[i:])
				return errorPaso("La expresión tiene un carácter no válido: «%c».", r)
			}
			n, ok := Numero(cifras)
			if !ok {
				return errorPaso("La expresión tiene un número no válido.")
			}
			a.fichas = append(a.fichas, nodo{op: 'n', num: n})
			i += len(cifras)
		}
	}
	return nil
}

func (a *analizador) leer() (*nodo, error) {
	n, err := a.suma()
	if err == nil && a.pos != len(a.fichas) {
		err = errorPaso("La expresión tiene tokens sobrantes.")
	}
	return n, err
}

// come avanza si la siguiente ficha es una de esas y dice cuál.
func (a *analizador) come(ops string) byte {
	if a.pos < len(a.fichas) && strings.IndexByte(ops, a.fichas[a.pos].op) >= 0 {
		a.pos++
		return a.fichas[a.pos-1].op
	}
	return 0
}

func (a *analizador) suma() (*nodo, error)     { return a.cadena("+-", a.producto) }
func (a *analizador) producto() (*nodo, error) { return a.cadena("*/", a.signo) }

func (a *analizador) cadena(ops string, sig func() (*nodo, error)) (*nodo, error) {
	n, err := sig()
	for err == nil {
		op := a.come(ops)
		if op == 0 {
			break
		}
		var d *nodo
		if d, err = sig(); err == nil {
			n = &nodo{op: op, izq: n, der: d}
		}
	}
	return n, err
}

func (a *analizador) signo() (*nodo, error) {
	switch a.come("+-") {
	case '-':
		n, err := a.signo()
		return &nodo{op: 's', izq: n}, err
	case '+':
		return a.signo()
	}
	if a.pos >= len(a.fichas) {
		return nil, errorPaso("La expresión está incompleta.")
	}
	if a.come("(") != 0 {
		n, err := a.suma()
		if err == nil && a.come(")") == 0 {
			err = errorPaso("Falta un «)» en la expresión.")
		}
		return n, err
	}
	f := a.fichas[a.pos]
	if f.op != 'n' && f.op != 'c' {
		return nil, errorPaso("La expresión no es válida.")
	}
	a.pos++
	return &f, nil
}
