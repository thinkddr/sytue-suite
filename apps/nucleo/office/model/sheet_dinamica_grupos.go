// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// # Agrupar fechas y números en una tabla dinámica, hacia Excel y Calc y de vuelta
//
// En Sytue la agrupación es de cada uso del campo: `{field, date}` o `{field, bin}`, y el mismo
// campo puede ir dos veces (por años y por meses). En Excel es de la CACHÉ (ECMA-376 Parte 1,
// §18.10.1.30, `fieldGroup`): el campo del origen lleva la agrupación más fina y cada una de las
// otras es un campo más, detrás de los del origen (`databaseField="0"`), que cita al suyo con
// `base`. Un elemento agrupado se cita por su sitio en `groupItems`, que empieza por el «<inicio»
// y acaba en el «>final». En OpenDocument (§9.6.7, `table:data-pilot-groups`) es igual.
//
// Significan lo mismo en los tres: «meses» junta los eneros de todos los años.
//
// ponytail: agrupar por días cambia de sentido. En Sytue un día es una fecha y en Excel es «1-ene»
// de cualquier año, así que solo sale agrupado si además se agrupa por meses, trimestres o años
// (sin eso, el campo suelto ya va por fechas), y sus días ocultos no viajan.

// pivotBin es la agrupación de números: desde `Start`, hasta `End`, de `Step` en `Step`.
type pivotBin struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Step  float64 `json:"step"`
}

// maxGrupos es cuántos intervalos salen a un fichero, como mucho.
const maxGrupos = 10_000

// nivelesXlsx son las agrupaciones de fechas, de la más fina a la más gruesa, con el nombre de
// su campo cuando es uno más. nivelIntervalo es la de números.
var nivelesXlsx = []struct{ nivel, nombre string }{
	{"days", "Días"}, {"months", "Meses"}, {"quarters", "Trimestres"}, {"years", "Años"},
}

const nivelIntervalo = "range"

var mesesXlsx = []string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}

// campoXlsx es un campo de la caché: uno del origen, agrupado o no, u otra agrupación de uno.
type campoXlsx struct {
	nombre string
	base   int       // el del origen
	nivel  string    // cómo agrupa; vacío, sus valores
	bin    *pivotBin // con nivelIntervalo
	// par es, en un campo del origen que tiene más agrupaciones, el último de esos campos.
	par          int
	desde, hasta float64 // las fechas que agrupa
	claves       []string
	rotulos      []string // de sus grupos, si agrupa
	conDatos     []bool   // y cuáles tienen algún valor
	// Con nivelAMano: el valor de cada elemento, los que junta (ninguno, si está suelto) y a cuál va
	// cada uno de los del campo del origen.
	items    []pivotItem
	miembros [][]string
	deGrupo  []int
	formula  string // la de un campo calculado, como la escribe Excel
	// calculados son sus elementos calculados, que en `claves` van los últimos.
	calculados []elementoXlsx
}

// camposDeCache pasa una dinámica de los campos de Sytue a los de la caché: sus ejes citan los
// campos de la lista que devuelve. Un campo repetido con la misma agrupación se queda en el
// primer sitio: Excel no lo admite en dos.
func camposDeCache(p pivotSpec, names []string, cols [][]pivotItem) (pivotSpec, []campoXlsx) {
	campos := make([]campoXlsx, len(names))
	for f, n := range names {
		_, claves := distinctItems(cols[f])
		campos[f] = campoXlsx{nombre: n, base: f, claves: claves}
	}
	usos := make([][]*pivotFieldSpec, len(names))
	listas := []*[]pivotFieldSpec{&p.Rows, &p.Cols, &p.Filters, &p.HiddenFilters}
	for _, l := range listas {
		*l = slices.Clone(*l)
		for i := range *l {
			f := &(*l)[i]
			usos[f.Field] = append(usos[f.Field], f)
		}
	}
	bases := p.usosDeBase()
	for f, refs := range usos {
		items, _ := distinctItems(cols[f])
		if campos, refs = agruparAMano(campos, refs, items); len(refs) == 0 {
			continue
		}
		desde, hasta, fechas := limitesDeFechas(cols[f])
		if niveles := nivelesDeFecha(refs); fechas && len(niveles) > 0 {
			campos = agruparFechas(campos, refs, niveles, f, cols[f], desde, hasta)
			continue
		}
		if b := refs[0].Bin; b != nil && refs[0].Date == "" && b.grupos() > 0 && !slices.ContainsFunc(cols[f], func(it pivotItem) bool { return !it.isNum && it.text != "" }) {
			campos[f].agrupar(nivelIntervalo, b, cols[f], 0, 0)
			continue
		}
		for _, r := range refs {
			r.Hidden = diasSueltos(r.Hidden, cols[f])
			campos[f].calcular(r.Calc)
		}
	}
	p.Values = conBases(p.Values, bases, campos, cols) // antes de quitar repetidos, que mueve los campos
	vistos := map[int]bool{}
	for _, l := range listas {
		*l = slices.DeleteFunc(*l, func(f pivotFieldSpec) bool {
			ya := vistos[f.Field]
			vistos[f.Field] = true
			return ya || f.Field < 0
		})
	}
	return p, campos
}

// nivelesDeFecha son los índices de nivelesXlsx que usan esos campos, si alguno agrupa por más que
// días. Uno sin agrupar cuenta como por días.
func nivelesDeFecha(refs []*pivotFieldSpec) []int {
	var out []int
	for _, r := range refs {
		if k := max(nivelXlsx(r.Date), 0); !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	if out[len(out)-1] == 0 {
		return nil
	}
	return out
}

func nivelXlsx(nivel string) int {
	return slices.IndexFunc(nivelesXlsx, func(n struct{ nivel, nombre string }) bool { return n.nivel == nivel })
}

// agruparFechas reparte las agrupaciones de un campo de fechas: la más fina, en él; las demás, en
// campos nuevos.
func agruparFechas(campos []campoXlsx, refs []*pivotFieldSpec, niveles []int, f int, col []pivotItem, desde, hasta float64) []campoXlsx {
	donde := map[int]int{}
	for i, k := range niveles {
		c := campoXlsx{nombre: campos[f].nombre, base: f}
		destino := f
		if i > 0 {
			destino = len(campos)
			c.nombre = nombreLibre(nivelesXlsx[k].nombre, campos)
			campos = append(campos, c)
		}
		c.agrupar(nivelesXlsx[k].nivel, nil, col, desde, hasta)
		campos[destino], donde[k] = c, destino
	}
	if len(niveles) > 1 {
		campos[f].par = len(campos) - 1
	}
	for _, r := range refs {
		r.Field = donde[max(nivelXlsx(r.Date), 0)]
	}
	return campos
}

// nombreLibre es `nombre` o, si otro campo se llama así, con un número detrás.
func nombreLibre(nombre string, campos []campoXlsx) string {
	vistos := map[string]bool{}
	for _, c := range campos {
		vistos[strings.ToUpper(c.nombre)] = true
	}
	return unico(nombre, vistos, "")
}

// agrupar le da al campo sus grupos, con la clave de Sytue de cada uno («» si no la tiene).
func (c *campoXlsx) agrupar(nivel string, bin *pivotBin, col []pivotItem, desde, hasta float64) {
	c.nivel, c.bin, c.desde, c.hasta = nivel, bin, desde, hasta
	c.claves, c.rotulos = []string{"<"}, []string{"<" + rotuloDia(desde)}
	fin := ">" + rotuloDia(finDeFechas(hasta))
	pon := func(clave, rotulo string) { c.claves, c.rotulos = append(c.claves, clave), append(c.rotulos, rotulo) }
	switch nivel {
	case nivelIntervalo:
		c.rotulos[0], fin = "<"+formula.FormatNumber(bin.Start), ">"+formula.FormatNumber(bin.End)
		for i := range bin.grupos() {
			pon("b"+strconv.Itoa(i), bin.rotulo(i))
		}
	case "days":
		for d := range 366 { // los de un año bisiesto
			pon("", time.Date(2008, 1, 1+d, 0, 0, 0, 0, time.UTC).Format("02-")+mesesXlsx[time.Date(2008, 1, 1+d, 0, 0, 0, 0, time.UTC).Month()-1])
		}
	case "months":
		for i, m := range mesesXlsx {
			pon("m"+strconv.Itoa(i+1), m)
		}
	case "quarters":
		for q := 1; q <= 4; q++ {
			pon("q"+strconv.Itoa(q), "Trim."+strconv.Itoa(q))
		}
	case "years":
		a, _ := fechaDeSerial(desde)
		b, _ := fechaDeSerial(hasta)
		for y := a.Year(); y <= b.Year(); y++ {
			pon("y"+strconv.Itoa(y), strconv.Itoa(y))
		}
	}
	pon(">", fin)
	c.conDatos = make([]bool, len(c.claves))
	for _, it := range col {
		if i := c.grupoDe(it); i >= 0 {
			c.conDatos[i] = true
		}
	}
}

// grupoDe es el sitio de un valor en los grupos del campo; -1 si no va en ninguno.
func (c *campoXlsx) grupoDe(it pivotItem) int {
	if !it.isNum {
		return -1
	}
	if c.nivel == nivelIntervalo {
		switch {
		case it.num < c.bin.Start:
			return 0
		case it.num > c.bin.End:
			return len(c.claves) - 1
		}
		return min(int(math.Floor((it.num-c.bin.Start)/c.bin.Step)), c.bin.grupos()-1) + 1
	}
	t, ok := fechaDeSerial(it.num)
	if !ok {
		return -1
	}
	switch c.nivel {
	case "months":
		return int(t.Month())
	case "quarters":
		return (int(t.Month())-1)/3 + 1
	case "years":
		a, _ := fechaDeSerial(c.desde)
		return t.Year() - a.Year() + 1
	}
	return time.Date(2008, t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).YearDay()
}

// grupos es en cuántos intervalos parte; 0 si no vale o son demasiados.
func (b *pivotBin) grupos() int {
	n := math.Ceil((b.End - b.Start) / b.Step)
	if !(b.Step > 0) || !(n <= maxGrupos) || b.End < b.Start {
		return 0
	}
	return max(int(n), 1)
}

// rotulo es el de un intervalo, «0-9» entre enteros y «0-0,5» si no.
func (b *pivotBin) rotulo(i int) string {
	lo := b.Start + float64(float64(i)*b.Step)
	hi := lo + b.Step
	if isIntegral(b.Start) && isIntegral(b.Step) && i < b.grupos()-1 {
		hi--
	}
	return formula.FormatNumber(lo) + "-" + formula.FormatNumber(min(hi, b.End))
}

// finDeFechas es el final de una agrupación de fechas: el día siguiente al último.
func finDeFechas(hasta float64) float64 { return min(math.Floor(hasta)+1, 2_958_465) }

func rotuloDia(n float64) string {
	t, _ := fechaDeSerial(n)
	return t.Format("02/01/2006")
}

// diasSueltos pasa las claves de un campo agrupado solo por días («d46023») a las de sus valores,
// que es como sale.
func diasSueltos(hidden []string, col []pivotItem) []string {
	if !slices.ContainsFunc(hidden, func(k string) bool { return strings.HasPrefix(k, "d") }) {
		return hidden
	}
	out := slices.Clone(hidden)
	items, claves := distinctItems(col)
	for i, it := range items {
		if it.isNum && slices.Contains(hidden, "d"+formula.FormatNumber(math.Floor(it.num))) {
			out = append(out, claves[i])
		}
	}
	return out
}

// ---- OOXML ----

// grupoXlsx es el `<fieldGroup>` de un campo de la caché; vacío si no agrupa.
func (c *campoXlsx) grupoXlsx(fechas bool) string {
	switch {
	case c.nivel == nivelAMano:
		return c.aManoXlsx(fechas)
	case c.nivel == "" && c.par > 0: // lo agrupa a mano otro campo
		return `<fieldGroup par="` + strconv.Itoa(c.par) + `"/>`
	case c.nivel == "":
		return ""
	}
	var b strings.Builder
	b.WriteString(`<fieldGroup`)
	if c.par > 0 {
		b.WriteString(` par="` + strconv.Itoa(c.par) + `"`)
	}
	b.WriteString(` base="` + strconv.Itoa(c.base) + `"><rangePr`)
	if c.nivel == nivelIntervalo {
		num := func(n float64) string { return strconv.FormatFloat(n, 'g', -1, 64) }
		b.WriteString(` autoStart="0" autoEnd="0" startNum="` + num(c.bin.Start) + `" endNum="` + num(c.bin.End) + `" groupInterval="` + num(c.bin.Step) + `"`)
	} else {
		b.WriteString(` groupBy="` + c.nivel + `" startDate="` + fechaXlsx(math.Floor(c.desde)) + `" endDate="` + fechaXlsx(finDeFechas(c.hasta)) + `"`)
	}
	b.WriteString(`/><groupItems count="` + strconv.Itoa(len(c.rotulos)) + `">`)
	for _, r := range c.rotulos {
		b.WriteString(`<s v="` + xmlEscape(r) + `"/>`)
	}
	b.WriteString(`</groupItems></fieldGroup>`)
	return b.String()
}

// rangoGrupoXML es el `<rangePr>` de una agrupación.
type rangoGrupoXML struct {
	GroupBy  string   `xml:"groupBy,attr"`
	StartNum *float64 `xml:"startNum,attr"`
	EndNum   *float64 `xml:"endNum,attr"`
	Interval *float64 `xml:"groupInterval,attr"`
}

// campoDe es el uso de un campo de la caché: el del origen, cómo lo agrupa y sus ocultos. false si
// no es uno: un campo calculado o una agrupación que Sytue no tiene.
func (c xlsxCacheXML) campoDe(f int, ocultos []int) (pivotFieldSpec, bool) {
	if f < 0 || f >= len(c.Fields) {
		return pivotFieldSpec{}, false
	}
	x := c.Fields[f]
	if len(x.Group.Discretos) > 0 {
		return c.campoAMano(f, ocultos)
	}
	items := x.Shared.Items
	out := pivotFieldSpec{Field: c.delOrigen(f)}
	if x.Group.Range != nil {
		items = x.Group.Lista.Items
		if x.Group.Base != nil {
			out.Field = c.delOrigen(*x.Group.Base)
		}
		out.Date, out.Bin = x.Group.Range.agrupacion()
	}
	if out.Field < 0 {
		return pivotFieldSpec{}, false
	}
	for _, i := range ocultos {
		if i < 0 || i >= len(items) {
			continue
		}
		if k, ok := claveDeGrupo(out, i, len(items), items[i].V); ok {
			out.Hidden = append(out.Hidden, k)
		} else if out.Date == "" && out.Bin == nil {
			out.Hidden = append(out.Hidden, items[i].clave())
		}
	}
	return out, true
}

// delOrigen es el sitio de un campo de la caché entre los del origen; -1 si no es uno de ellos.
func (c xlsxCacheXML) delOrigen(f int) int {
	if f < 0 || f >= len(c.Fields) || c.Fields[f].Database == "0" {
		return -1
	}
	n := 0
	for _, x := range c.Fields[:f] {
		if x.Database != "0" {
			n++
		}
	}
	return n
}

// agrupacion es la de Sytue: por días si es por horas o menos, o de varios días en varios.
func (r rangoGrupoXML) agrupacion() (string, *pivotBin) {
	switch r.GroupBy {
	case "", nivelIntervalo:
		valor := func(p *float64, si float64) float64 {
			if p != nil {
				return *p
			}
			return si
		}
		b := &pivotBin{Start: valor(r.StartNum, 0), End: valor(r.EndNum, 0), Step: valor(r.Interval, 1)}
		if b.grupos() == 0 {
			return "", nil
		}
		return "", b
	case "months", "quarters", "years":
		return r.GroupBy, nil
	}
	return "days", nil
}

// claveDeGrupo es la clave de Sytue del grupo i de los n de un campo; false si no la tiene.
func claveDeGrupo(f pivotFieldSpec, i, n int, rotulo string) (string, bool) {
	dentro := i > 0 && i < n-1
	switch {
	case f.Bin != nil && i == 0:
		return "<", true
	case f.Bin != nil && i == n-1:
		return ">", true
	case f.Bin != nil:
		return "b" + strconv.Itoa(i-1), true
	case f.Date == "months" && dentro:
		return "m" + strconv.Itoa(i), true
	case f.Date == "quarters" && dentro:
		return "q" + strconv.Itoa(i), true
	case f.Date == "years" && dentro:
		return "y" + rotulo, true
	}
	return "", false
}

// anadirCampo pone un campo en un eje, si no está ya con esa agrupación.
func anadirCampo(l []pivotFieldSpec, f pivotFieldSpec) []pivotFieldSpec {
	if slices.ContainsFunc(l, f.mismoUso) {
		return l
	}
	return append(l, f)
}

// ---- ODF ----

// gruposOds es el `<table:data-pilot-groups>` de un campo; vacío si no agrupa. El del origen no
// se cita a sí mismo, como lo escribe LibreOffice.
func (c *campoXlsx) gruposOds(names []string, propio bool) string {
	if c.nivel == "" {
		return ""
	}
	out := `<table:data-pilot-groups`
	if !propio {
		out += ` table:source-field-name="` + xmlEscape(names[c.base]) + `"`
	}
	switch c.nivel {
	case nivelAMano:
		return out + `>` + c.aManoOds() + `</table:data-pilot-groups>`
	case nivelIntervalo:
	default:
		return out + ` table:date-start="auto" table:date-end="auto" table:step="1" table:grouped-by="` + c.nivel + `"/>`
	}
	num := func(n float64) string { return strconv.FormatFloat(n, 'g', -1, 64) }
	return out + ` table:start="` + num(c.bin.Start) + `" table:end="` + num(c.bin.End) + `" table:step="` + num(c.bin.Step) + `"/>`
}

// agruparOds lee un `<table:data-pilot-groups>`, con sus grupos hechos a mano si los tiene, y pasa los ocultos, que van por su rótulo, a las
// claves de sus grupos.
func (f *pivotFieldSpec) agruparOds(e xml.StartElement, aMano []analisis.GrupoDinamica) {
	num := func(attr string) *float64 {
		n, err := strconv.ParseFloat(attrLocal(e, attr), 64)
		if err != nil {
			return nil
		}
		return &n
	}
	if f.Groups = aMano; len(aMano) == 0 {
		r := rangoGrupoXML{GroupBy: attrLocal(e, "grouped-by"), StartNum: num("start"), EndNum: num("end"), Interval: num("step")}
		if f.Date, f.Bin = r.agrupacion(); f.Date == "" && f.Bin == nil {
			return
		}
	}
	var claves []string
	for _, rotulo := range f.Hidden {
		if k := f.claveDeRotulo(rotulo); k != "" {
			claves = append(claves, k)
		}
	}
	f.Hidden = claves
}

// claveDeRotulo es la clave del grupo con ese rótulo, si es uno de los que escribe Sytue.
func (f *pivotFieldSpec) claveDeRotulo(rotulo string) string {
	switch {
	case len(f.Groups) > 0:
		if slices.ContainsFunc(f.Groups, func(g analisis.GrupoDinamica) bool { return g.Name == rotulo }) {
			return "g:" + rotulo
		}
		return rotulo
	case f.Bin != nil:
		for i := range f.Bin.grupos() {
			if f.Bin.rotulo(i) == rotulo {
				return "b" + strconv.Itoa(i)
			}
		}
		if strings.HasPrefix(rotulo, "<") || strings.HasPrefix(rotulo, ">") {
			return rotulo[:1]
		}
	case f.Date == "months":
		if i := slices.Index(mesesXlsx, rotulo); i >= 0 {
			return "m" + strconv.Itoa(i+1)
		}
	case f.Date == "quarters":
		if q, ok := strings.CutPrefix(rotulo, "Trim."); ok {
			return "q" + q
		}
	case f.Date == "years":
		if _, err := strconv.Atoi(rotulo); err == nil {
			return "y" + rotulo
		}
	}
	return ""
}
