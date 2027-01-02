// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Los informes de Sytue Dashboards (ADR 0103): páginas con objetos visuales sobre un lienzo,
// y las preguntas que esos objetos le hacen a las tablas de la base.
//
// Un informe guarda QUÉ se quiere ver, nunca los datos ni una consulta escrita. Que un campo
// siga existiendo se mira al preguntar, no al guardar: borrar un campo deja un objeto que
// dice que le falta algo, no un informe que ya no se puede abrir ni guardar.

// Límites de los informes.
const (
	MaxInformesPorBase = 50
	MaxPaginasInforme  = 20
	MaxVisualesPagina  = 40
	MaxTamInforme      = 500_000 // bytes; el CHECK de la migración 0040 deja margen sobre esto
	MaxMedidas         = 10
	MaxColumnasInforme = 20
	MaxFiltrosInforme  = 20
	MaxValoresFiltro   = 500
	MaxPreguntas       = 40
	MaxTextoVisual     = 4000
	MaxFiltrosPregunta = 60 // los del objeto, los de la página, los segmentadores y lo pulsado
	MaxGrupos          = 1000
	MaxGruposConSerie  = 5000
	MaxFilasDeInforme  = 500
	ColumnasLienzo     = 64 // el lienzo es de 16:9 y se coloca sobre esta rejilla
	FilasLienzo        = 36
	MinColumnasVisual  = 4
	MinFilasVisual     = 3
	maxLongIDDeInforme = 40
	// MaxLongClave son los caracteres de un texto que cuentan para agrupar.
	MaxLongClave = 200
)

// TipoVisual es la clase de un objeto visual.
type TipoVisual string

// Tipos de objeto visual.
const (
	VisualColumnas    TipoVisual = "column"
	VisualBarras      TipoVisual = "bar"
	VisualLineas      TipoVisual = "line"
	VisualArea        TipoVisual = "area"
	VisualCircular    TipoVisual = "pie"
	VisualAnillo      TipoVisual = "donut"
	VisualDispersion  TipoVisual = "scatter"
	VisualTarjeta     TipoVisual = "card"
	VisualTabla       TipoVisual = "table"
	VisualMatriz      TipoVisual = "matrix"
	VisualSegmentador TipoVisual = "slicer"
	VisualTexto       TipoVisual = "text"
)

var tiposVisual = []TipoVisual{
	VisualColumnas, VisualBarras, VisualLineas, VisualArea, VisualCircular, VisualAnillo,
	VisualDispersion, VisualTarjeta, VisualTabla, VisualMatriz, VisualSegmentador, VisualTexto,
}

// Informe es el contenido de un informe.
type Informe struct {
	Pages []PaginaInforme `json:"pages"`
}

// PaginaInforme es una página. Sus filtros se aplican a los objetos de la misma tabla.
type PaginaInforme struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Filters []FiltroDePagina  `json:"filters,omitempty"`
	Visuals []VisualDeInforme `json:"visuals"`
}

// FiltroDePagina es un filtro con la tabla a la que se refiere.
type FiltroDePagina struct {
	Table string `json:"table"`
	FiltroInforme
}

// VisualDeInforme es un objeto del lienzo: dónde está, qué es y qué pregunta.
type VisualDeInforme struct {
	ID       string           `json:"id"`
	Type     TipoVisual       `json:"type"`
	X        int              `json:"x"`
	Y        int              `json:"y"`
	W        int              `json:"w"`
	H        int              `json:"h"`
	Title    string           `json:"title,omitempty"`
	Table    string           `json:"table,omitempty"`
	Category *Dimension       `json:"category,omitempty"`
	Series   *Dimension       `json:"series,omitempty"`
	Values   []Medida         `json:"values,omitempty"`
	Columns  []string         `json:"columns,omitempty"`
	Filters  []FiltroInforme  `json:"filters,omitempty"`
	Sort     *OrdenInforme    `json:"sort,omitempty"`
	Limit    int              `json:"limit,omitempty"`
	Options  OpcionesDeVisual `json:"options"`
}

// OpcionesDeVisual es el formato. Lista cerrada: el pintor no interpreta nada más.
type OpcionesDeVisual struct {
	Stack    string `json:"stack,omitempty"`  // "" agrupado | stacked | percent
	Labels   bool   `json:"labels,omitempty"` // el valor escrito sobre cada marca
	NoLegend bool   `json:"no_legend,omitempty"`
	Color    int    `json:"color,omitempty"` // color de la paleta, 1 a 8; 0 = el que toque
	Text     string `json:"text,omitempty"`  // solo en un cuadro de texto
	Size     string `json:"size,omitempty"`  // cuadro de texto: "" | large | title
	Align    string `json:"align,omitempty"` // cuadro de texto: "" | center | end
}

// Dimension es un campo por el que se agrupa; una fecha, además, por tramos.
type Dimension struct {
	Field  string `json:"field"`
	Bucket string `json:"bucket,omitempty"` // fechas: "" = día | month | quarter | year
}

// Medida es un número calculado sobre los registros de cada grupo. Sin campo, los cuenta.
type Medida struct {
	Field string `json:"field,omitempty"`
	Agg   string `json:"agg"` // count | distinct | sum | avg | min | max
}

// OrdenInforme ordena los grupos por su nombre o por la primera medida.
type OrdenInforme struct {
	By  string `json:"by"`  // category | value
	Dir string `json:"dir"` // asc | desc
}

// OpEnLista es el operador que solo tienen los informes: el valor del grupo está en la lista,
// tal como lo devuelve una pregunta (null = sin valor). Es lo que pulsa quien toca una barra o
// un segmentador, y por eso lleva también el tramo de la fecha.
const OpEnLista = "in"

// FiltroInforme es un filtro de vista más `in`.
type FiltroInforme struct {
	Filtro
	Bucket string `json:"bucket,omitempty"`
}

// FiltroEnLista es un `in` ya validado: vive en ConfigVista, para que lo lea la misma
// consulta que lee los demás filtros.
type FiltroEnLista struct {
	Dimension
	Values []string
	Vacio  bool // también los que no tienen valor
}

// Pregunta es lo que un objeto visual le pide a una tabla: o grupos con sus medidas, o
// registros con unas columnas.
type Pregunta struct {
	ID      string          `json:"id"`
	Table   string          `json:"table"`
	Group   []Dimension     `json:"group,omitempty"`
	Values  []Medida        `json:"values,omitempty"`
	Columns []string        `json:"columns,omitempty"`
	Filters []FiltroInforme `json:"filters,omitempty"`
	Sort    *OrdenInforme   `json:"sort,omitempty"`
	Limit   int             `json:"limit,omitempty"`
}

var (
	idDeInforme = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	idDeCampo   = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	tramos      = []string{"", "month", "quarter", "year"}
	agregados   = []string{"count", "distinct", "sum", "avg", "min", "max"}
)

// ValidarInforme comprueba la forma de un informe y limpia sus textos.
func ValidarInforme(inf Informe) (Informe, error) {
	if len(inf.Pages) == 0 || len(inf.Pages) > MaxPaginasInforme {
		return inf, fmt.Errorf("%w: un informe tiene entre 1 y %d páginas", ErrInvalido, MaxPaginasInforme)
	}
	vistos := map[string]bool{}
	nuevo := func(id string) bool {
		if len(id) > maxLongIDDeInforme || !idDeInforme.MatchString(id) || vistos[id] {
			return false
		}
		vistos[id] = true
		return true
	}
	for i := range inf.Pages {
		p := &inf.Pages[i]
		var err error
		if p.Name, err = LimpiarNombre(p.Name); err != nil || !nuevo(p.ID) {
			return inf, fmt.Errorf("%w: página %d", ErrInvalido, i+1)
		}
		if len(p.Visuals) > MaxVisualesPagina || len(p.Filters) > MaxFiltrosInforme {
			return inf, fmt.Errorf("%w: la página %d tiene demasiados objetos o filtros", ErrInvalido, i+1)
		}
		for _, f := range p.Filters {
			if !idDeCampo.MatchString(f.Table) || !f.bienEscrito() {
				return inf, fmt.Errorf("%w: filtros de la página %d", ErrInvalido, i+1)
			}
		}
		if p.Visuals == nil {
			p.Visuals = []VisualDeInforme{}
		}
		for j := range p.Visuals {
			if !nuevo(p.Visuals[j].ID) || !p.Visuals[j].limpiar() {
				return inf, fmt.Errorf("%w: objeto %d de la página %d", ErrInvalido, j+1, i+1)
			}
		}
	}
	if b, err := json.Marshal(inf); err != nil || len(b) > MaxTamInforme {
		return inf, fmt.Errorf("%w: el informe es demasiado grande", ErrInvalido)
	}
	return inf, nil
}

// limpiar comprueba un objeto y deja sus textos sin caracteres de control.
func (v *VisualDeInforme) limpiar() bool {
	if !slices.Contains(tiposVisual, v.Type) || (v.Table != "" && !idDeCampo.MatchString(v.Table)) {
		return false
	}
	if !v.enElLienzo() {
		return false
	}
	v.Title = strings.TrimSpace(sinControl(v.Title, false))
	v.Options.Text = sinControl(v.Options.Text, true)
	if utf8.RuneCountInString(v.Title) > MaxLongNombre || utf8.RuneCountInString(v.Options.Text) > MaxTextoVisual {
		return false
	}
	o := v.Options
	if !slices.Contains([]string{"", "stacked", "percent"}, o.Stack) || !slices.Contains([]string{"", "large", "title"}, o.Size) ||
		!slices.Contains([]string{"", "center", "end"}, o.Align) || o.Color < 0 || o.Color > 8 {
		return false
	}
	p := Pregunta{Values: v.Values, Columns: v.Columns, Filters: v.Filters, Sort: v.Sort, Limit: v.Limit}
	if v.Category != nil {
		p.Group = append(p.Group, *v.Category)
	}
	if v.Series != nil {
		p.Group = append(p.Group, *v.Series)
	}
	return len(v.Filters) <= MaxFiltrosInforme && p.bienEscrita()
}

func (v *VisualDeInforme) enElLienzo() bool {
	return v.X >= 0 && v.Y >= 0 && v.W >= MinColumnasVisual && v.H >= MinFilasVisual && v.W <= ColumnasLienzo && v.H <= FilasLienzo &&
		v.X <= ColumnasLienzo-v.W && v.Y <= FilasLienzo-v.H
}

func sinControl(s string, saltos bool) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' && saltos {
			return r
		}
		if r < ' ' || r == 0x7f || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
}

// bienEscrita comprueba la forma: todo id parece un id y todo lo demás sale de una lista.
func (p Pregunta) bienEscrita() bool {
	if len(p.Group) > 2 || len(p.Values) > MaxMedidas || len(p.Columns) > MaxColumnasInforme || len(p.Filters) > MaxFiltrosPregunta || p.Limit < 0 {
		return false
	}
	if o := p.Sort; o != nil && ((o.By != "category" && o.By != "value") || (o.Dir != "asc" && o.Dir != "desc")) {
		return false
	}
	return todos(p.Group, Dimension.bienEscrita) && todos(p.Values, Medida.bienEscrita) &&
		todos(p.Columns, idDeCampo.MatchString) && todos(p.Filters, FiltroInforme.bienEscrito)
}

func todos[T any](lista []T, vale func(T) bool) bool {
	return !slices.ContainsFunc(lista, func(x T) bool { return !vale(x) })
}

func (d Dimension) bienEscrita() bool {
	return idDeCampo.MatchString(d.Field) && slices.Contains(tramos, d.Bucket)
}

func (m Medida) bienEscrita() bool {
	if m.Field == "" {
		return m.Agg == "count"
	}
	return idDeCampo.MatchString(m.Field) && slices.Contains(agregados, m.Agg)
}

func (f FiltroInforme) bienEscrito() bool {
	return idDeCampo.MatchString(f.Field) && slices.Contains(tramos, f.Bucket) && len(f.Op) <= 20 && len(f.Value) <= 64_000
}

// ValidarPregunta comprueba una pregunta contra los campos de la tabla y separa sus filtros en
// los que ya sabe leer una vista y las listas de valores. ErrNoExiste: habla de un campo que
// ya no está.
func ValidarPregunta(p Pregunta, campos []Campo) (ConfigVista, error) {
	var cfg ConfigVista
	if !p.bienEscrita() || (len(p.Columns) == 0) == (len(p.Group)+len(p.Values) == 0) {
		return cfg, fmt.Errorf("%w: consulta", ErrInvalido)
	}
	porID := make(map[string]Campo, len(campos))
	for _, c := range campos {
		porID[c.ID] = c.Efectivo()
	}
	for _, d := range p.Group {
		if err := agrupable(porID, d); err != nil {
			return cfg, err
		}
	}
	for _, m := range p.Values {
		if err := medible(porID, m); err != nil {
			return cfg, err
		}
	}
	for _, c := range p.Columns {
		if _, ok := porID[c]; !ok {
			return cfg, ErrNoExiste
		}
	}
	for _, f := range p.Filters {
		if _, ok := porID[f.Field]; !ok {
			return cfg, ErrNoExiste
		}
		if f.Op == OpEnLista {
			l, err := enLista(porID, f)
			if err != nil {
				return cfg, err
			}
			cfg.EnLista = append(cfg.EnLista, l)
			continue
		}
		// De uno en uno: el tope de filtros de una vista no es el de un informe.
		v, err := ValidarConfig(VistaRejilla, ConfigVista{Filters: []Filtro{f.Filtro}}, campos)
		if err != nil {
			return cfg, err
		}
		cfg.Filters = append(cfg.Filters, v.Filters...)
	}
	return cfg, nil
}

func agrupable(porID map[string]Campo, d Dimension) error {
	c, ok := porID[d.Field]
	if !ok {
		return ErrNoExiste
	}
	if c.Kind == TipoAdjunto || (d.Bucket != "" && c.Kind != TipoFecha) {
		return fmt.Errorf("%w: ese campo no sirve para agrupar así", ErrInvalido)
	}
	return nil
}

func medible(porID map[string]Campo, m Medida) error {
	if m.Field == "" {
		return nil
	}
	c, ok := porID[m.Field]
	if !ok {
		return ErrNoExiste
	}
	numerica := m.Agg != "count" && m.Agg != "distinct"
	if c.Kind == TipoRelacion || c.Kind == TipoAdjunto || (numerica && c.Kind != TipoNumero) {
		return fmt.Errorf("%w: ese campo no admite esa medida", ErrInvalido)
	}
	return nil
}

func enLista(porID map[string]Campo, f FiltroInforme) (FiltroEnLista, error) {
	l := FiltroEnLista{Dimension: Dimension{Field: f.Field, Bucket: f.Bucket}, Values: []string{}}
	if err := agrupable(porID, l.Dimension); err != nil {
		return l, err
	}
	var valores []*string
	if json.Unmarshal(f.Value, &valores) != nil || len(valores) > MaxValoresFiltro {
		return l, fmt.Errorf("%w: lista de valores", ErrInvalido)
	}
	for _, v := range valores {
		if v == nil {
			l.Vacio = true
			continue
		}
		if strings.ContainsRune(*v, 0) || len(*v) > utf8.UTFMax*MaxLongClave {
			return l, fmt.Errorf("%w: lista de valores", ErrInvalido)
		}
		l.Values = append(l.Values, *v)
	}
	return l, nil
}

// LimiteDePregunta es cuántas filas se devuelven como mucho.
func LimiteDePregunta(p Pregunta) int {
	tope := MaxGrupos
	switch {
	case len(p.Columns) > 0:
		tope = MaxFilasDeInforme
	case len(p.Group) > 1:
		tope = MaxGruposConSerie
	}
	if p.Limit > 0 {
		return min(p.Limit, tope)
	}
	return tope
}
