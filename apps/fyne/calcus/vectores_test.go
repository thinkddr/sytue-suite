// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// Los VECTORES COMPARTIDOS con la web: `packages/office/test/vectores/calcus.json`, que
// calculan las funciones puras de la web (`vectores/calcus.ts`) y que su propio test
// comprueba. Aquí se exige que el puerto dé EXACTAMENTE lo mismo con las mismas
// entradas: el mismo caso, el mismo resultado en los dos lados.
const rutaVectores = "../../frontend/packages/office/test/vectores/calcus.json"

type vectores struct {
	Tablas struct {
		Cabeceras []struct {
			Entrada []string
			Sale    []string
		}
		NombreLibre []struct {
			Existentes []string
			Sale       string
		} `json:"nombreLibre"` //nolint:tagliatelle // el nombre lo fija la web
		Crecer []struct {
			Tabla TablaFmt
			C, F  int
			Sale  *struct{ C1, R1, C2, R2 int }
		}
		Resolver struct {
			Hojas []struct {
				Name   string
				Tables []TablaFmt
			}
			Cabeceras map[string]string
			Casos     []struct {
				Q struct {
					Table    string
					Column   *string
					ColumnTo string `json:"columnTo"` //nolint:tagliatelle // el nombre lo fija la web
					Area     string
					ThisRow  bool `json:"thisRow"` //nolint:tagliatelle // el nombre lo fija la web
				}
				Aqui struct {
					Sheet    string
					Col, Row int
				}
				Sale json.RawMessage
			}
		}
		Corchetes []struct {
			Texto  string
			Cursor int
			Sale   *struct {
				Table, Prefix string
				Start, End    int
				ThisRow       bool `json:"thisRow"` //nolint:tagliatelle // el nombre lo fija la web
			}
		}
		Refs []struct {
			Texto string
			Sale  []struct {
				Text       string
				Start, End int
				Sheet      string
				Rect       struct{ C1, R1, C2, R2 int }
				ColorIndex int `json:"colorIndex"` //nolint:tagliatelle // el nombre lo fija la web
			}
		}
	}
	Funciones struct {
		Datos map[string]float64
		Casos []struct {
			F    string
			Sale json.RawMessage
		}
	}
	MoverObjetos struct {
		Hoja  json.RawMessage
		Casos []struct {
			D struct {
				Eje             string
				Desde, Cantidad int
				Tope            int
			}
			Sale json.RawMessage
		}
	} `json:"moverObjetos"` //nolint:tagliatelle // el nombre lo fija la web
	DinamicasProtegidas struct {
		Hoja  json.RawMessage
		Casos []struct {
			D struct {
				Eje             string
				Desde, Cantidad int
				Tope            int
			}
			Sale json.RawMessage
		}
	} `json:"dinamicasProtegidas"` //nolint:tagliatelle // el nombre lo fija la web
	ReferenciasAjenas struct {
		Hojas []json.RawMessage
		Casos []struct {
			Hoja int
			D    struct {
				Eje             string
				Desde, Cantidad int
				Tope            int
				Hoja            string
			}
			Sale json.RawMessage
		}
	} `json:"referenciasAjenas"` //nolint:tagliatelle // el nombre lo fija la web
	RenombrarHoja struct {
		Libro json.RawMessage
		Casos []struct {
			Nuevo string
			Sale  json.RawMessage
		}
	} `json:"renombrarHoja"` //nolint:tagliatelle // el nombre lo fija la web
}

func leerVectores(t *testing.T) vectores {
	t.Helper()
	b, err := os.ReadFile(rutaVectores)
	if err != nil {
		t.Fatalf("no se leen los vectores de la web: %v", err)
	}
	var v vectores
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("los vectores no se entienden: %v", err)
	}
	return v
}

// comoJSON normaliza para comparar: lo que sale en Go, pasado por JSON y leído a `any`.
func comoJSON(t *testing.T, x any) any {
	t.Helper()
	b, err := json.Marshal(x)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func crudoJSON(raw json.RawMessage) any {
	var out any
	_ = json.Unmarshal(raw, &out)
	return out
}

// valorDe lee un valor de celda de los vectores: número, texto, booleano o {error}.
func valorDe(raw json.RawMessage) formula.Value {
	var x any
	_ = json.Unmarshal(raw, &x)
	if m, ok := x.(map[string]any); ok {
		code, _ := m["error"].(string)
		return formula.Error(code)
	}
	return x
}

func TestVectoresDeTablas(t *testing.T) {
	v := leerVectores(t)
	for _, c := range v.Tablas.Cabeceras {
		if got := nombresCabecera(c.Entrada); !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("uniqueHeaderNames(%q) = %q, la web dice %q", c.Entrada, got, c.Sale)
		}
	}
	for _, c := range v.Tablas.NombreLibre {
		if got := nombreTablaLibre(c.Existentes); got != c.Sale {
			t.Errorf("uniqueTableName(%q) = %q, la web dice %q", c.Existentes, got, c.Sale)
		}
	}
	for _, c := range v.Tablas.Crecer {
		ct, _ := aspecto.CompilarTabla(c.Tabla)
		r, ok := crecerPorEdicion(ct, c.C, c.F, MinColumnas-1, MinFilas-1) // los topes con los que calcus.ts saca los vectores (25, 99)
		if ok != (c.Sale != nil) || (ok && (r.C1 != c.Sale.C1 || r.R1 != c.Sale.R1 || r.C2 != c.Sale.C2 || r.R2 != c.Sale.R2)) {
			t.Errorf("expandRangeForEdit(%s, %d, %d) = %v %v, la web dice %v", c.Tabla.Range, c.C, c.F, r, ok, c.Sale)
		}
	}
}

// libroDeVectores monta las hojas del libro de las estructuradas.
func libroDeVectores(v vectores) []tablaResoluble {
	hojas := make([]hojaLibro, len(v.Tablas.Resolver.Hojas))
	for i, h := range v.Tablas.Resolver.Hojas {
		hojas[i] = hojaLibro{nombre: h.Name, tablas: h.Tables}
	}
	return tablasResolubles(hojas, func(hoja, c, f int) string {
		return v.Tablas.Resolver.Cabeceras[hojas[hoja].nombre+"!"+strconv.Itoa(c)+","+strconv.Itoa(f)]
	})
}

func TestVectoresDeEstructuradas(t *testing.T) {
	v := leerVectores(t)
	libro := libroDeVectores(v)
	for _, c := range v.Tablas.Resolver.Casos {
		q := formula.TableQuery{
			Table: c.Q.Table, Area: formula.TableArea(c.Q.Area), ThisRow: c.Q.ThisRow, ColumnTo: c.Q.ColumnTo,
		}
		if c.Q.Column != nil {
			q.Column, q.HasColumn = *c.Q.Column, true
		}
		rr, err := resolverEstructurada(libro, q, formula.Here{Sheet: c.Aqui.Sheet, Col: c.Aqui.Col, Row: c.Aqui.Row})
		var got any
		switch {
		case err != "":
			got = map[string]any{"error": string(err)}
		case rr != nil:
			got = map[string]any{"sheet": rr.Sheet, "c1": rr.C1, "r1": rr.R1, "c2": rr.C2, "r2": rr.R2}
		}
		if !reflect.DeepEqual(comoJSON(t, got), crudoJSON(c.Sale)) {
			t.Errorf("resolveStructuredRef(%+v, %+v) = %v, la web dice %s", c.Q, c.Aqui, comoJSON(t, got), c.Sale)
		}
	}
	for _, c := range v.Tablas.Corchetes {
		b, ok := formula.TableBracketAt(c.Texto, c.Cursor)
		if ok != (c.Sale != nil) || (ok && (b.Tabla != c.Sale.Table || b.Prefijo != c.Sale.Prefix ||
			b.Inicio != c.Sale.Start || b.Fin != c.Sale.End || b.EstaFila != c.Sale.ThisRow)) {
			t.Errorf("tableBracketAt(%q, %d) = %+v %v, la web dice %+v", c.Texto, c.Cursor, b, ok, c.Sale)
		}
	}
	resolver := func(q formula.TableQuery) (string, formula.Rect, bool) {
		rr, err := resolverEstructurada(libro, q, formula.Here{Sheet: "Hoja1", Col: 1, Row: 2})
		if err != "" || rr == nil {
			return "", formula.Rect{}, false
		}
		return rr.Sheet, formula.Rect{C1: rr.C1, R1: rr.R1, C2: rr.C2, R2: rr.R2}, true
	}
	for _, c := range v.Tablas.Refs {
		got := formula.ExtractRefsCon(c.Texto, resolver)
		if len(got) != len(c.Sale) {
			t.Errorf("extractRefs(%q) da %d referencias, la web %d: %+v", c.Texto, len(got), len(c.Sale), got)
			continue
		}
		for i, r := range got {
			w := c.Sale[i]
			// Aquí las posiciones son de bytes; en la web, de unidades UTF-16.
			r.Fin = r.Inicio + utf8.RuneCountInString(r.Texto)
			if r.Texto != w.Text || r.Inicio != w.Start || r.Fin != w.End || r.Hoja != w.Sheet || r.Color != w.ColorIndex ||
				r.Rect != (formula.Rect{C1: w.Rect.C1, R1: w.Rect.R1, C2: w.Rect.C2, R2: w.Rect.R2}) {
				t.Errorf("extractRefs(%q)[%d] = %+v, la web dice %+v", c.Texto, i, r, w)
			}
		}
	}
}

// textosDePrueba son los `TEXTOS_GRAFICO` de la web.
var textosDePrueba = textosGrafico{Otros: "Otros", Sube: "Sube", Baja: "Baja", Total: "Total", Acumulado: "Acumulado"}

func TestVectoresDeMoverObjetos(t *testing.T) {
	v := leerVectores(t)
	for _, c := range v.MoverObjetos.Casos {
		var leida hojaLeida
		if err := json.Unmarshal(v.MoverObjetos.Hoja, &leida); err != nil {
			t.Fatal(err)
		}
		h := nuevaHoja(leida.Name)
		cargarObjetos(&h, leida)
		cargarAnalisis(&h, leida)
		h.filtro = leida.Autofilter.sanear()
		for _, cr := range leida.CondFormats {
			if r, ok := cr.Sanear(); ok {
				h.condiciones = append(h.condiciones, r)
			}
		}
		for _, vc := range leida.Validations {
			if v, ok := vc.sanear(); ok {
				h.validaciones = append(h.validaciones, v)
			}
		}
		d := formula.Desplazamiento{Filas: c.D.Eje == "fila", Desde: c.D.Desde, Cantidad: c.D.Cantidad, Tope: c.D.Tope}
		moverObjetos(&h, d)
		got := hoja{
			Tables: h.tablas, Sparklines: h.minis, Charts: h.graficos, Slicers: h.segs, Autofilter: h.filtro,
			CondFormats: h.condiciones, Validations: h.validaciones, RowGroups: h.grupFilas, ColGroups: h.grupCols,
			Merges: h.fusiones, ColWidths: h.anchos, RowHeights: h.altos, Pivots: h.dinamicas,
		}
		m, _ := comoJSON(t, got).(map[string]any)
		delete(m, "name")
		delete(m, "cells")
		if want := crudoJSON(c.Sale); !reflect.DeepEqual(m, want) {
			t.Errorf("moverObjetos(%+v):\n  aquí:   %v\n  la web: %v", c.D, m, want)
		}
	}
}

// TestVectoresDeDinamicasProtegidas: con la hoja protegida, las tablas dinámicas siguen
// a sus datos igual que la web (el servidor acepta exactamente ese desplazamiento,
// apps/nucleo/office/model/proteccion_dinamicas.go). VISTO EN ROJO con la hoja protegida
// dejándolas quietas: los nueve casos.
func TestVectoresDeDinamicasProtegidas(t *testing.T) {
	v := leerVectores(t).DinamicasProtegidas
	if len(v.Casos) == 0 {
		t.Fatal("calcus.json no trae la sección «dinamicasProtegidas»")
	}
	for _, c := range v.Casos {
		l := libroDePrueba(t, `{"active":0,"sheets":[`+string(v.Hoja)+`]}`).Libro
		if l.f.hojas[0].proteccion == nil {
			t.Fatal("la hoja de los vectores tiene que llegar protegida")
		}
		d := formula.Desplazamiento{Filas: c.D.Eje == "fila", Desde: c.D.Desde, Cantidad: c.D.Cantidad, Tope: c.D.Tope}
		moverObjetos(&l.f.hojas[0], d)
		var got any
		if p := l.f.hojas[0].serializar().Pivots; len(p) > 0 {
			got = comoJSON(t, p)
		}
		if want := crudoJSON(c.Sale); !reflect.DeepEqual(got, want) {
			t.Errorf("moverObjetos protegida (%+v):\n  aquí:   %v\n  la web: %v", c.D, got, want)
		}
	}
}

// TestVectoresDeReferenciasAjenas: insertar o borrar filas y columnas en una hoja
// reescribe las fórmulas de las OTRAS que la citan —celdas, formato condicional y
// validaciones, respetando la protección— igual que la web.
func TestVectoresDeReferenciasAjenas(t *testing.T) {
	v := leerVectores(t)
	if len(v.ReferenciasAjenas.Casos) == 0 {
		t.Fatal("calcus.json no trae la sección «referenciasAjenas»")
	}
	for _, c := range v.ReferenciasAjenas.Casos {
		// La hoja del desplazamiento delante, para que el libro sea de verdad.
		contenido := `{"active":0,"sheets":[{"name":"Otra hoja","cells":{}},` +
			string(v.ReferenciasAjenas.Hojas[c.Hoja]) + `]}`
		l := libroDePrueba(t, contenido).Libro
		d := formula.Desplazamiento{
			Filas: c.D.Eje == "fila", Desde: c.D.Desde, Cantidad: c.D.Cantidad, Tope: c.D.Tope, Hoja: c.D.Hoja,
		}
		moverReferenciasAjenas(&l.f.hojas[1], d)
		h := l.f.hojas[1].serializar()
		got := hoja{Cells: h.Cells, CondFormats: h.CondFormats, Validations: h.Validations, Pivots: h.Pivots, Charts: h.Charts}
		m, _ := comoJSON(t, got).(map[string]any)
		delete(m, "name")
		if want := crudoJSON(c.Sale); !reflect.DeepEqual(m, want) {
			t.Errorf("moverReferenciasAjenas(hoja %d, %+v):\n  aquí:   %v\n  la web: %v", c.Hoja, c.D, m, want)
		}
	}
}

// TestVectoresDeRenombrarHoja: lo que cita a una hoja por su nombre —las fórmulas de las
// celdas, del formato condicional y de las validaciones, las tablas dinámicas y los nombres
// definidos— sigue a la hoja al renombrarla, igual que en la web.
func TestVectoresDeRenombrarHoja(t *testing.T) {
	v := leerVectores(t).RenombrarHoja
	if len(v.Casos) == 0 {
		t.Fatal("calcus.json no trae la sección «renombrarHoja»")
	}
	for _, c := range v.Casos {
		lz := libroDePrueba(t, string(v.Libro))
		lz.Libro.Renombrar(0, c.Nuevo)
		quiere, _ := crudoJSON(c.Sale).(map[string]any)
		got, _ := crudoJSON(json.RawMessage(lz.Serializar())).(map[string]any)
		for _, h := range got["sheets"].([]any) {
			delete(h.(map[string]any), "forma") // la pone el guardado (forma.ts), no `renombrarHoja`
		}
		if !reflect.DeepEqual(got, quiere) {
			t.Errorf("Renombrar a %q:\n  aquí:   %v\n  la web: %v", c.Nuevo, got, quiere)
		}
	}
}

// TestVectoresDeFunciones: las fórmulas de hoja que la web calcula (cupones irregulares,
// BESSELK, el suavizado exponencial…) dan lo mismo en el motor de Go, a 1e-9 relativo: son
// dos implementaciones del mismo algoritmo, no una misma ejecución.
func TestVectoresDeFunciones(t *testing.T) {
	v := leerVectores(t).Funciones
	if len(v.Casos) < 20 {
		t.Fatalf("solo %d vectores de funciones", len(v.Casos))
	}
	e := formula.New(formula.Options{
		Now:    func() time.Time { return time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC) },
		Random: func() float64 { return 0.5 },
	})
	for ref, n := range v.Datos {
		if err := e.SetCell("Hoja1", ref, strconv.FormatFloat(n, 'g', -1, 64)); err != nil {
			t.Fatal(err)
		}
	}
	for i, c := range v.Casos {
		if err := e.SetCell("Hoja1", "Z"+strconv.Itoa(i+1), c.F); err != nil {
			t.Fatalf("%s: %v", c.F, err)
		}
	}
	for i, c := range v.Casos {
		got, _ := e.GetValue("Hoja1", "Z"+strconv.Itoa(i+1))
		var want any
		if err := json.Unmarshal(c.Sale, &want); err != nil {
			t.Fatal(err)
		}
		switch w := want.(type) {
		case float64:
			n, ok := got.(float64)
			if !ok || math.Abs(n-w) > 1e-9*math.Max(1e-3, math.Abs(w)) {
				t.Errorf("%s = %v, y la web da %v", c.F, got, w)
			}
		case map[string]any:
			if got != formula.Error(w["error"].(string)) {
				t.Errorf("%s = %v, y la web da %v", c.F, got, w["error"])
			}
		default:
			if !reflect.DeepEqual(got, w) {
				t.Errorf("%s = %v, y la web da %v", c.F, got, w)
			}
		}
	}
}
