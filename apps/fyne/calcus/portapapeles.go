// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Copiar, cortar y pegar: `doClipboard` y `applyPaste` de SheetCanvas.tsx.
//
// # Lo que sale al portapapeles del sistema es TSV de lo que se VE
//
// Como en la web (`buildClipboardPayload`): el valor calculado de cada fórmula, no su
// texto, porque es lo que espera cualquier otra aplicación donde se pegue.
//
// # Y lo que se pega DENTRO conserva las fórmulas
//
// La web guarda además una tabla HTML con el texto crudo de cada celda y, al pegar, la
// reconoce como suya y desplaza las referencias relativas (`shiftCellHtml`). Aquí al
// portapapeles van el texto y una tabla con lo que se ve, para las demás aplicaciones; la
// copia de alta fidelidad va aparte y se reconoce porque el texto sigue siendo el que se
// escribió. Si otra aplicación lo pisa entre copiar y pegar, se pega su texto.
//
// Aparte es en memoria y, además, en la carpeta que comparte la suite
// (`ajustes.Carpeta`): así una ventana de Calcus pega las fórmulas que copió OTRA —dos
// procesos—, como la web entre dos pestañas. Lo que viene de otro proceso se pega como
// copia aunque fuera un corte: vaciar el origen es cosa de su ventana, como en la web.
//
// ponytail: si otra aplicación copia EXACTAMENTE el texto de lo último que copió Calcus,
// se pegan las celdas de Calcus (las fórmulas de lo que se veía igual). Es el mismo
// techo que ya tenía la copia en memoria; se cierra con un portapapeles de varios tipos
// cuando Fyne lo tenga.
type copia struct {
	bloqueCopiado
	tsv   string
	corte bool
	rango formula.Rect
	hoja  string // la identidad de la hoja, que sobrevive a que la muevan o la renombren
}

// Copiar lleva el rango seleccionado al portapapeles; con `corte`, al pegar se mueve.
func (r *Rejilla) Copiar(p fyne.Clipboard, corte bool) {
	rc := r.rect()
	if corte && (r.SoloLectura || r.bloqueado(rc.C1, rc.R1, rc.C2, rc.R2)) {
		return
	}
	r.copiado = r.L.copiar(rc, corte)
	if p != nil {
		// Con formato va una tabla de verdad, que Word y Gmail pegan como tabla. Si el sistema
		// no la admite, el texto, por el portapapeles que nos han dado.
		if copiarConFormato(tablaHTML(leerTSV(r.copiado.tsv)), r.copiado.tsv) != nil {
			p.SetContent(r.copiado.tsv)
		}
		guardarCopia(r.copiado)
	}
}

// copiarConFormato es la puerta al portapapeles del sistema; las pruebas la cambian para no
// pisar lo que tenga copiado quien las corre.
var copiarConFormato = portapapeles.CopiarConFormato

// tablaHTML son las celdas tal como se VEN, en una tabla: ni la fórmula ni el formato de
// dentro, que otra aplicación no entendería.
func tablaHTML(filas [][]string) string {
	var b strings.Builder
	b.WriteString("<table>")
	for _, fila := range filas {
		b.WriteString("<tr>")
		for _, v := range fila {
			b.WriteString("<td>" + strings.ReplaceAll(escaparHTML(v), "\n", "<br>") + "</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</table>")
	return b.String()
}

// copiar es `buildClipboardPayload`. Lo que esconde un filtro no se copia: no se ve que esté
// ahí.
func (l *Libro) copiar(rc formula.Rect, corte bool) *copia {
	oculta := nadie
	if !corte && l.h().filtro != nil {
		oculta = dentroDe(l.FilasOcultas())
	}
	cp := &copia{corte: corte, rango: rc, hoja: l.h().id}
	cp.c0, cp.filas = rc.C1, visiblesEntre(rc.R1, rc.R2, oculta)
	cp.celdas = l.copiarFilas(cp.filas, rc.C1, rc.C2)
	if len(cp.filas) == rc.R2-rc.R1+1 { // con filas que faltan, no sabría cuántas ocupa
		for _, u := range l.Fusiones() {
			if u.C1 >= rc.C1 && u.F1 >= rc.R1 && u.C2 <= rc.C2 && u.F2 <= rc.R2 {
				cp.fusiones = append(cp.fusiones, Fusion{C1: u.C1 - rc.C1, F1: u.F1 - rc.R1, C2: u.C2 - rc.C1, F2: u.F2 - rc.R1})
			}
		}
	}
	visto := make([][]string, len(cp.filas))
	for i, f := range cp.filas {
		for c := rc.C1; c <= rc.C2; c++ {
			visto[i] = append(visto[i], l.Texto(c, f))
		}
	}
	cp.tsv = serializarTSV(visto)
	return cp
}

// copiarRango son las celdas de un rango con lo que vale cada una.
func (l *Libro) copiarRango(rc formula.Rect) [][]celdaCopia {
	return l.copiarFilas(visiblesEntre(rc.R1, rc.R2, nadie), rc.C1, rc.C2)
}

// copiarFilas son las celdas de unas filas. De una fórmula oculta sale su VALOR, nunca el
// «=…».
func (l *Libro) copiarFilas(filas []int, c1, c2 int) [][]celdaCopia {
	out := make([][]celdaCopia, len(filas))
	for i, f := range filas {
		for c := c1; c <= c2; c++ {
			cc := l.celdaCopia(c, f)
			switch v := l.Valor(c, f).(type) {
			case float64:
				cc.valor, cc.vale = &v, formula.FormatNumber(v)
			case string:
				cc.vale = formula.TextoForzado(v)
			default:
				cc.vale = formula.Display(v)
			}
			if l.FormulaOculta(c, f) {
				cc.html = escaparHTML(cc.vale)
			}
			out[i] = append(out[i], cc)
		}
	}
	return out
}

// copiaCompartida es la copia de alta fidelidad en disco, para otra ventana de Calcus.
type copiaCompartida struct {
	TSV      string            `json:"tsv"`
	C0       int               `json:"c0"`
	Filas    []int             `json:"filas"`
	Celdas   [][]celdaGuardada `json:"celdas"`
	Fusiones []Fusion          `json:"fusiones,omitempty"`
}

type celdaGuardada struct {
	HTML  string      `json:"html,omitempty"`
	Num   *FormatoNum `json:"num,omitempty"`
	Est   *Estilo     `json:"est,omitempty"`
	Vale  string      `json:"vale,omitempty"`
	Valor *float64    `json:"valor,omitempty"`
}

// carpetaCopia es dónde va; las pruebas la cambian por una temporal.
var carpetaCopia = ajustes.Carpeta

const ficheroCopia = "calcus-copia.json"

// guardarCopia la deja para las otras ventanas. Es lo mejor que se puede hacer: si no se
// puede escribir, se pega igual dentro de esta ventana y las otras pegan valores.
func guardarCopia(cp *copia) {
	dir, err := carpetaCopia()
	if err != nil {
		return
	}
	g := copiaCompartida{
		TSV: cp.tsv, C0: cp.c0, Filas: cp.filas, Fusiones: cp.fusiones,
		Celdas: mapa(cp.celdas, func(c celdaCopia) celdaGuardada { return celdaGuardada{c.html, c.num, c.est, c.vale, c.valor} }),
	}
	datos, err := json.Marshal(g)
	if err != nil {
		return
	}
	// Se escribe al lado y se renombra: la otra ventana nunca lee media copia. El
	// temporal nace con 0600: son celdas de un documento.
	tmp, err := os.CreateTemp(dir, ficheroCopia+".*")
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(datos)
	if cerr := tmp.Close(); err != nil || cerr != nil {
		return
	}
	_ = os.Rename(tmp.Name(), filepath.Join(dir, ficheroCopia))
}

// copiaDeOtra es la copia que dejó otra ventana, si es la de este texto.
func copiaDeOtra(texto string) *copia {
	dir, err := carpetaCopia()
	if err != nil {
		return nil
	}
	datos, err := os.ReadFile(filepath.Join(dir, ficheroCopia))
	if err != nil {
		return nil
	}
	var g copiaCompartida
	if json.Unmarshal(datos, &g) != nil || g.TSV != texto || len(g.Filas) != len(g.Celdas) {
		return nil
	}
	return &copia{tsv: g.TSV, bloqueCopiado: bloqueCopiado{
		c0: g.C0, filas: g.Filas, fusiones: g.Fusiones,
		celdas: mapa(g.Celdas, func(c celdaGuardada) celdaCopia { return celdaCopia{c.HTML, c.Num, c.Est, c.Vale, c.Valor} }),
	}}
}

// loCopiado es la copia de alta fidelidad de `texto`, de esta ventana o de otra; nil si lo
// que hay en el portapapeles es de otra aplicación.
func (r *Rejilla) loCopiado(texto string) *copia {
	if cp := r.copiado; cp != nil && cp.tsv == texto {
		return cp
	}
	return copiaDeOtra(texto)
}

// Pegar es `applyPaste`: `texto` —lo que hay en el portapapeles— en la selección, y deja
// seleccionado lo pegado. Lo cortado aquí se MUEVE. `soloValores` es el pegado especial
// (Ctrl+Mayús+V): sin fórmulas y con el formato de cada celda.
func (r *Rejilla) Pegar(texto string, soloValores bool) {
	if r.SoloLectura {
		return
	}
	l, rc := r.L, r.rect()
	cp := r.loCopiado(texto)
	if cp != nil && cp.corte && !soloValores {
		r.copiado = nil
		de := slices.IndexFunc(l.f.hojas, func(h hojaLibro) bool { return h.id == cp.hoja })
		a := formula.Rect{C1: rc.C1, R1: rc.R1, C2: rc.C1 + cp.rango.C2 - cp.rango.C1, R2: rc.R1 + cp.rango.R2 - cp.rango.R1}
		if r.bloqueado(a.C1, a.R1, a.C2, a.R2) {
			return
		}
		if !l.MoverRango(de, cp.rango, Celda{C: rc.C1, F: rc.R1}) {
			if r.AlNoCaber != nil {
				r.AlNoCaber()
			}
			return
		}
		r.trasPegar(a)
		return
	}
	var q bloqueCopiado
	switch {
	case cp == nil:
		q.celdas = mapa(leerTSV(texto), tecleada)
	case soloValores:
		q = cp.bloqueCopiado
		q.celdas = mapa(cp.celdas, func(cc celdaCopia) celdaCopia { return celdaCopia{html: escaparHTML(cc.vale)} })
	default:
		q = cp.bloqueCopiado
	}
	b, fusiones, pegado := l.pegarBloque(q, rc, cp != nil && !soloValores)
	if r.bloqueado(pegado.C1, pegado.R1, pegado.C2, pegado.R2) {
		return
	}
	l.aplicar(b)
	if fusiones != nil {
		l.h().fusiones = fusiones
	}
	r.trasPegar(pegado)
}

func (r *Rejilla) trasPegar(rc formula.Rect) {
	r.elegir(rc)
	r.aLaVista(rc.C1, rc.R1)
	if r.AlEditar != nil {
		r.AlEditar()
	}
	r.Refresh()
}

// desplazarCelda es `shiftCellHtml`: una fórmula se pega con sus referencias
// relativas movidas y su negrita, cursiva y alineación intactas; un literal, tal cual.
func desplazarCelda(html string, dc, df int) string {
	if html == "" || !esFormula(html) {
		return html
	}
	p := leerCelda(html)
	p.dentro = escaparHTML(formula.ShiftRefs(textoPlano(html), dc, df))
	return p.html()
}

func mapa[A, B any](filas [][]A, f func(A) B) [][]B {
	out := make([][]B, len(filas))
	for i, fila := range filas {
		out[i] = make([]B, len(fila))
		for j, v := range fila {
			out[i][j] = f(v)
		}
	}
	return out
}

// celdaTSV es una celda en el portapapeles: con un salto o un tabulador dentro va entre
// comillas, como en Excel.
func celdaTSV(v string) string {
	if !strings.ContainsAny(v, "\t\r\n") {
		return v
	}
	return `"` + strings.ReplaceAll(saltosLF.Replace(v), `"`, `""`) + `"`
}

var saltosLF = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// serializarTSV es `serializeTsv`: filas por «\n», columnas por «\t».
func serializarTSV(filas [][]string) string {
	lineas := make([]string, len(filas))
	for i, fila := range filas {
		lineas[i] = strings.Join(mapear(fila, celdaTSV), "\t")
	}
	return strings.Join(lineas, "\n")
}

// leerTSV es `parseTsv`: ignora UN salto final, que los portapapeles añaden. Una celda entre
// comillas solo se abre si lleva un salto o un tabulador dentro, que es cuando las ponen
// Excel, LibreOffice y Google: «"hola"» es un texto con sus comillas.
func leerTSV(texto string) [][]string {
	t := strings.TrimSuffix(saltosLF.Replace(texto), "\n")
	out := [][]string{nil}
	for {
		celda, resto := t, ""
		if i := finDeCeldaTSV(t); i >= 0 {
			celda, resto = t[:i], t[i:]
		}
		if dentro, ok := strings.CutPrefix(celda, `"`); ok && strings.ContainsAny(celda, "\t\n") {
			celda = strings.ReplaceAll(strings.TrimSuffix(dentro, `"`), `""`, `"`)
		}
		u := len(out) - 1
		out[u] = append(out[u], celda)
		if resto == "" {
			return out
		}
		if resto[0] == '\n' {
			out = append(out, nil)
		}
		t = resto[1:]
	}
}

// finDeCeldaTSV es dónde acaba la primera celda de `t`; -1 si es la última.
func finDeCeldaTSV(t string) int {
	if strings.HasPrefix(t, `"`) {
		for i := 1; i < len(t); i++ {
			if t[i] != '"' {
				continue
			}
			if i+1 < len(t) && t[i+1] == '"' {
				i++
				continue
			}
			if i+1 == len(t) {
				return -1
			}
			if t[i+1] == '\t' || t[i+1] == '\n' {
				return i + 1
			}
			break
		}
	}
	return strings.IndexAny(t, "\t\n")
}
