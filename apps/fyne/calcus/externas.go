// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// # Las tablas de datos externos (`externalTables`)
//
// Una tabla traída de fuera —una API, una base de datos, Sytue Bases— es una tabla con
// formato como cualquier otra, con sus valores en `cells`. Lo que la hace externa es una
// segunda ficha, atada por el NOMBRE de la tabla, que dice de qué conexión salió, con qué
// consulta y qué pasos se le aplicaron: con eso se vuelve a traer. La credencial no está ahí
// ni en ningún otro sitio del documento; la guarda el servicio de documentos.

// CmdDatosExternos es `extdata`: escribir en la hoja lo que contesta un origen. No llega por
// la cinta ni se graba en una macro (tampoco en la web): es el nombre con el que la hoja
// protegida lo veta.
const CmdDatosExternos editor.Comando = "extdata"

// externasEntendidas dice si las tablas externas leídas salen igual al guardar.
func externasEntendidas(crudo json.RawMessage) bool {
	var antes, ahora any
	if len(crudo) == 0 {
		return true
	}
	b, err := json.Marshal(consulta.SanearExternas(crudo))
	if err != nil || json.Unmarshal(crudo, &antes) != nil || json.Unmarshal(b, &ahora) != nil {
		return false
	}
	if lista, ok := antes.([]any); ok && len(lista) == 0 {
		return true
	}
	return reflect.DeepEqual(antes, ahora)
}

// Externas son las tablas de datos externos de la hoja activa.
func (l *Libro) Externas() []consulta.TablaExterna { return l.h().externas }

// ExternaEn es la primera tabla externa que cubre la celda.
func (l *Libro) ExternaEn(c, f int) (consulta.TablaExterna, bool) {
	h := l.h()
	for _, e := range h.externas {
		if r, ok := h.rangoDeTabla(e.Tabla); ok && c >= r.C1 && c <= r.C2 && f >= r.R1 && f <= r.R2 {
			return e, true
		}
	}
	return consulta.TablaExterna{}, false
}

// externaDe es la consulta de la que sale esa tabla de la hoja activa.
func (l *Libro) externaDe(tabla string) (consulta.TablaExterna, bool) {
	i := slices.IndexFunc(l.h().externas, func(e consulta.TablaExterna) bool { return e.Tabla == tabla })
	if i < 0 {
		return consulta.TablaExterna{}, false
	}
	return l.h().externas[i], true
}

// rangoDeTabla es dónde está hoy la tabla con ese nombre.
func (h *hojaLibro) rangoDeTabla(nombre string) (formula.Rect, bool) {
	if i := indiceTabla(h.tablas, nombre); i >= 0 {
		return formula.ParseRangeRef(h.tablas[i].Range)
	}
	return formula.Rect{}, false
}

func indiceTabla(lista []TablaFmt, nombre string) int {
	return slices.IndexFunc(lista, func(t TablaFmt) bool { return t.Name == nombre })
}

func sinExterna(lista []consulta.TablaExterna, tabla string) []consulta.TablaExterna {
	return slices.DeleteFunc(slices.Clone(lista), func(e consulta.TablaExterna) bool { return e.Tabla == tabla })
}

// tablaLibre es un nombre para una tabla nueva. Cuentan también los de las consultas que se
// han quedado sin tabla: reutilizar uno ataría la tabla nueva a unos datos que no son suyos.
func (l *Libro) tablaLibre() string {
	nombres := l.NombresDeTabla()
	for _, h := range l.f.hojas {
		for _, e := range h.externas {
			nombres = append(nombres, e.Tabla)
		}
	}
	return nombreTablaLibre(nombres)
}

// seguirExternas pone cada consulta donde está ahora su tabla, y quita la de la tabla que ha
// desaparecido. La que ya estaba huérfana se queda como llegó. Con la hoja protegida no se
// toca ninguna: el servidor veta cualquier cambio en ellas y rechazaría el guardado entero
// (apps/nucleo/office/model/proteccion.go); al actualizar manda el rango de la tabla.
func seguirExternas(h *hojaLibro, antes []TablaFmt) {
	if h.proteccion != nil || len(h.externas) == 0 {
		return
	}
	var out []consulta.TablaExterna
	for _, e := range h.externas {
		r, sigue := h.rangoDeTabla(e.Tabla)
		if sigue {
			e.Ancla = Ref(r.C1, r.R1)
		} else if indiceTabla(antes, e.Tabla) >= 0 {
			continue
		}
		out = append(out, e)
	}
	h.externas = out
}

// llevarExternas es seguirExternas al cortar y pegar: la consulta se va con su tabla aunque
// cambie de hoja. `antes` son las tablas que tenía la hoja de origen.
func llevarExternas(s, d *hojaLibro, antes []TablaFmt, misma bool) {
	todas := s.externas
	seguirExternas(s, antes)
	if misma {
		return
	}
	for _, e := range todas {
		if indiceTabla(antes, e.Tabla) < 0 || indiceTabla(s.tablas, e.Tabla) >= 0 {
			continue
		}
		if r, ok := d.rangoDeTabla(e.Tabla); ok {
			e.Ancla = Ref(r.C1, r.R1)
			d.externas = append(slices.Clone(d.externas), e)
		}
	}
}

// DatosDeFuera es lo que se va a escribir en la hoja: la contestación de un origen y todo lo
// que hace falta para volver a pedirla.
type DatosDeFuera struct {
	// Tabla es la que se actualiza; "" (o una que no es externa) crea una nueva en Ancla.
	Tabla    string
	Ancla    Celda
	Estilo   string // "" conserva el que tuviera
	Conexion string
	Spec     consulta.Spec
	Pasos    []consulta.Paso
	Datos    consulta.Resultado
}

// Escrita es lo que ha quedado en la hoja.
type Escrita struct {
	Tabla     string
	Rango     formula.Rect
	Refresco  bool
	Recortada bool // no cabía entera en la hoja
}

// PonerExterna es el comando `extdata` sobre la hoja i: escribe la tabla, su formato, el
// autofiltro de la cabecera y su consulta, en un solo paso de deshacer. false si no hay nada
// que escribir.
//
// Si la tabla ya estaba, se escribe donde está HOY y no donde se dejó: la web usa la celda
// que guardó, y tras insertar una fila encima la escribe en otro sitio.
func (l *Libro) PonerExterna(i int, p DatosDeFuera) (Escrita, bool) {
	h := &l.f.hojas[i]
	previa := slices.IndexFunc(h.externas, func(e consulta.TablaExterna) bool { return p.Tabla != "" && e.Tabla == p.Tabla })
	out := Escrita{Tabla: p.Tabla, Refresco: previa >= 0}
	anterior, estaba := formula.Rect{}, false
	if out.Refresco {
		if anterior, estaba = h.rangoDeTabla(p.Tabla); estaba {
			p.Ancla = Celda{C: anterior.C1, F: anterior.R1}
		}
	} else {
		out.Tabla = l.tablaLibre()
	}
	motor := consulta.Motor{Region: region, Otra: l.otraExterna(i, p.Tabla)}
	rejilla := motor.Transformar(p.Datos.Tabla, p.Pasos).Rejilla()
	if p.Conexion == "" || len(rejilla) == 0 || len(rejilla[0]) == 0 || p.Ancla.C >= MaxColumnas || p.Ancla.F >= MaxFilas {
		return Escrita{}, false
	}
	ancho, alto := min(len(rejilla[0]), MaxColumnas-p.Ancla.C), min(len(rejilla), MaxFilas-p.Ancla.F)
	out.Recortada = ancho < len(rejilla[0]) || alto < len(rejilla)
	out.Rango = formula.Rect{C1: p.Ancla.C, R1: p.Ancla.F, C2: p.Ancla.C + ancho - 1, R2: p.Ancla.F + alto - 1}

	l.anotar()
	h = &l.f.hojas[i]
	if estaba { // la tabla ha podido encoger
		maps.DeleteFunc(h.celdas, func(k Celda, _ string) bool {
			return k.C >= anterior.C1 && k.C <= anterior.C2 && k.F >= anterior.R1 && k.F <= anterior.R2
		})
	}
	h.volcar(rejilla, out.Rango)
	h.tablas = conDatosDeFuera(h.tablas, out.Tabla, p.Estilo, out.Rango)

	ficha := consulta.TablaExterna{
		Tabla: out.Tabla, Conexion: p.Conexion, Ancla: Ref(p.Ancla.C, p.Ancla.F), Spec: p.Spec, Pasos: p.Pasos,
		Actualizada: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), Procedencia: p.Datos.Procedencia,
	}
	h.externas = slices.Clone(h.externas)
	if out.Refresco {
		h.externas[previa] = ficha
	} else {
		h.externas = append(h.externas, ficha)
	}
	h.filtro = &Autofiltro{Row: out.Rango.R1, C1: out.Rango.C1, C2: out.Rango.C2}
	l.rehacerMotor()
	return out, true
}

// volcar escribe esos textos en el rango. Un texto que empieza por «=» no es una fórmula: lo
// ha escrito quien está al otro lado (consulta.Literal).
func (h *hojaLibro) volcar(rejilla [][]string, r formula.Rect) {
	rango(r.C1, r.R1, r.C2, r.R2, func(k Celda) {
		if txt := rejilla[k.F-r.R1][k.C-r.C1]; txt == "" {
			delete(h.celdas, k)
		} else {
			h.celdas[k] = escaparHTML(consulta.Literal(txt))
		}
	})
}

// conDatosDeFuera son las tablas con la de ese nombre —nueva o la que había— sobre el rango.
// La fila de totales es de quien la puso: sigue debajo de los datos nuevos.
func conDatosDeFuera(lista []TablaFmt, nombre, estilo string, r formula.Rect) []TablaFmt {
	t := TablaFmt{Name: nombre, Range: textoDeRect(r)}
	lista = slices.Clone(lista)
	i := indiceTabla(lista, nombre)
	if i >= 0 {
		t.Style = lista[i].Style
		if lista[i].TotalsRow && r.R2+1 < MaxFilas {
			t.TotalsRow, t.Totals = true, lista[i].Totals
			r.R2++
			t.Range = textoDeRect(r)
		}
	}
	if estilo != "" {
		t.Style = estiloTablaDe(estilo).ID
	}
	if i < 0 {
		return append(lista, t)
	}
	lista[i] = t
	return lista
}

func textoDeRect(r formula.Rect) string { return Ref(r.C1, r.R1) + ":" + Ref(r.C2, r.R2) }

// otraExterna da lo que hay hoy en la hoja de otra tabla externa, para los pasos que anexan
// o combinan. No vuelve a consultar su origen, como la web; `propia` no se encuentra a sí
// misma, y el paso dice que no la hay.
func (l *Libro) otraExterna(i int, propia string) func(string) (consulta.Tabla, bool, error) {
	return func(nombre string) (consulta.Tabla, bool, error) {
		h := &l.f.hojas[i]
		r, ok := h.rangoDeTabla(nombre)
		if !ok || nombre == propia || !slices.ContainsFunc(h.externas, func(e consulta.TablaExterna) bool { return e.Tabla == nombre }) {
			return consulta.Tabla{}, false, nil
		}
		var g [][]string
		for f := r.R1; f <= min(r.R2, MaxFilas-1); f++ {
			var fila []string
			for c := r.C1; c <= min(r.C2, MaxColumnas-1); c++ {
				fila = append(fila, textoLiteral(h.celdas[Celda{C: c, F: f}]))
			}
			g = append(g, fila)
		}
		t, ok := consulta.DeRejilla(g)
		return t, ok, nil
	}
}

// ponerExterna escribe los datos en la hoja y lo cuenta. false si no se han escrito.
func (c *Lienzo) ponerExterna(hoja int, p DatosDeFuera) bool {
	l := c.Libro
	if c.Rejilla.SoloLectura || hoja < 0 || hoja >= len(l.f.hojas) {
		return false
	}
	if l.f.hojas[hoja].proteccion != nil {
		c.avisarProtegida(c.Rejilla.sel)
		return false
	}
	e, ok := l.PonerExterna(hoja, p)
	if !ok {
		return false
	}
	if hoja == l.Activa() && !c.Rejilla.Editando() {
		c.Rejilla.sel, c.Rejilla.rangoSel = Celda{C: e.Rango.C1, F: e.Rango.R1}, nil
		c.Rejilla.ext = &Celda{C: e.Rango.C2, F: e.Rango.R2}
	}
	c.trasCambio()
	// Un libro que con esto ya no se podría guardar se queda como estaba (siNoCabe), y eso ya
	// está dicho.
	if _, sigue := l.f.hojas[hoja].rangoDeTabla(e.Tabla); !sigue && !e.Refresco {
		return false
	}
	if c.AlAviso != nil {
		tono, titulo := ui.AvisoInfo, "sheet.msg.extImported"
		if e.Refresco {
			titulo = "sheet.msg.extRefreshed"
		}
		detalle := c.t("sheet.msg.extDetail", i18n.Vars{"name": e.Tabla, "count": e.Rango.R2 - e.Rango.R1, "range": textoDeRect(e.Rango)})
		if e.Recortada {
			tono = ui.AvisoAdvertencia
			detalle = strings.TrimSpace(detalle + " " + c.t("sheet.msg.extTruncated", nil))
		}
		c.AlAviso(tono, c.t(titulo, nil), detalle)
	}
	return true
}
