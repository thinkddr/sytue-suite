// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los casos comunes de juntar, dividir, comparar, filtrar, calcular, el índice, las casillas, el
// reemplazo y los datos de una plantilla: los mismos JSON que `client/casos-comunes.test.ts`.

// mismoHTML iguala lo que cada analizador escribe a su manera y significa lo mismo.
func mismoHTML(a, b string) bool {
	n := strings.NewReplacer(` checked=""`, ` checked`, `/>`, `>`, `&#34;`, `"`, `&quot;`, `"`, `&#39;`, `'`, "\u00a0", `&nbsp;`)
	return n.Replace(a) == n.Replace(b)
}

func TestCasosJuntar(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre string
		Notas  []notaAJuntar
		Quiere struct{ Title, Content string }
	}](t, "juntar")
	if len(casos) < 5 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		if titulo, contenido := juntarNotas(x.Notas); titulo != x.Quiere.Title || !mismoHTML(contenido, x.Quiere.Content) {
			t.Errorf("%s:\n%q %s\nquiero\n%q %s", x.Nombre, titulo, contenido, x.Quiere.Title, x.Quiere.Content)
		}
	}
}

func mismasPartes(a, b []parteNota) bool {
	return slices.EqualFunc(a, b, func(x, y parteNota) bool { return x.Titulo == y.Titulo && mismoHTML(x.Contenido, y.Contenido) })
}

func TestCasosDividir(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre, Titulo, HTML string
		Quiere               *division
	}](t, "dividir")
	if len(casos) < 5 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		got, ok := dividirNota(x.Titulo, x.HTML)
		if ok != (x.Quiere != nil) {
			t.Errorf("%s: se divide = %v", x.Nombre, ok)
			continue
		}
		if ok && (got.Titulo != x.Quiere.Titulo || !mismoHTML(got.Contenido, x.Quiere.Contenido) || !mismasPartes(got.Partes, x.Quiere.Partes)) {
			t.Errorf("%s:\n%+v\nquiero\n%+v", x.Nombre, got, *x.Quiere)
		}
	}
}

func TestCasosCasillas(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre, HTML string
		Quiere       struct {
			Contenido string
			Tareas    []parteNota
		}
	}](t, "casillas")
	if len(casos) < 5 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		if contenido, tareas := casillasATareas(x.HTML); !mismoHTML(contenido, x.Quiere.Contenido) || !mismasPartes(tareas, x.Quiere.Tareas) {
			t.Errorf("%s:\n%s %+v\nquiero\n%s %+v", x.Nombre, contenido, tareas, x.Quiere.Contenido, x.Quiere.Tareas)
		}
	}
}

func TestCasosDiferencias(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre           string
		Antes, Ahora     []string
		Quiere, Plegadas []lineaDif
	}](t, "diferencias")
	if len(casos) < 4 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		d := diferencias(x.Antes, x.Ahora)
		if !slices.Equal(d, x.Quiere) {
			t.Errorf("%s: %v, quiero %v", x.Nombre, d, x.Quiere)
		}
		if p := plegarIguales(d); x.Plegadas != nil && !slices.Equal(p, x.Plegadas) {
			t.Errorf("%s, plegadas: %v, quiero %v", x.Nombre, p, x.Plegadas)
		}
	}
}

func TestCasosFiltroBusqueda(t *testing.T) {
	c := casosDe[struct {
		Ahora time.Time
		Hits  []api.NoteHit
		Casos []struct {
			filtroBusqueda
			Quiere []string
		}
	}](t, "filtro_busqueda")
	if len(c.Casos) < 4 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range c.Casos {
		var ids []string
		for _, h := range filtrarHits(c.Hits, x.filtroBusqueda, c.Ahora) {
			ids = append(ids, h.ID)
		}
		if !slices.Equal(ids, x.Quiere) {
			t.Errorf("%+v: %v, quiero %v", x.filtroBusqueda, ids, x.Quiere)
		}
	}
}

func TestCasosCalculo(t *testing.T) {
	casos := casosDe[[]struct {
		Antes, Decimal string
		Quiere         *string
	}](t, "calculo")
	if len(casos) < 15 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		got, ok := calcular(x.Antes, x.Decimal)
		if ok != (x.Quiere != nil) || ok && got != *x.Quiere {
			t.Errorf("calcular(%q, %q) = %q, %v", x.Antes, x.Decimal, got, ok)
		}
	}
}

// TestCalculoLoQueNoSeDebeEscribir: los enteros largos llevan todas sus cifras, el final de una
// operación que no se entiende no se calcula y una fecha tiene los dos separadores iguales.
// VISTO EN ROJO (2026-12-24) sin mirar de qué cuelga la operación: «x * 3 + 4» daba 7.
func TestCalculoLoQueNoSeDebeEscribir(t *testing.T) {
	for antes, quiere := range map[string]string{
		"1234567890123+1": "1234567890124", "x * 3 + 4": "", "f( 3 + 4": "", "a − 3 + 4": "", "- 3 + 2": "5", "* 3 + 2": "5",
		"+3 + 2": "5", "++3 + 2": "", "24/12/2026": "", "24-12-2026": "", "(24/12/2026)": "", "10/5-2000": "-1998",
	} {
		if got, _ := calcular(antes, ","); got != quiere {
			t.Errorf("calcular(%q) = %q, quiero %q", antes, got, quiere)
		}
	}
}

func TestCasosIndice(t *testing.T) {
	c := casosDe[struct {
		URL   string
		Casos []struct{ Nombre, HTML, Quiere string }
	}](t, "indice")
	if len(c.Casos) < 4 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range c.Casos {
		if got := indiceHTML(x.HTML, c.URL); !mismoHTML(got, x.Quiere) {
			t.Errorf("%s:\n%s\nquiero\n%s", x.Nombre, got, x.Quiere)
		}
	}
}

func TestCasosReemplazo(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre, HTML, Buscar, Por, Quiere string
		Mayus                             bool
		Veces                             int
	}](t, "reemplazo")
	if len(casos) < 5 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		if got, veces := reemplazarEnHTML(x.HTML, x.Buscar, x.Por, x.Mayus); veces != x.Veces || !mismoHTML(got, x.Quiere) {
			t.Errorf("%s: %d\n%s\nquiero %d\n%s", x.Nombre, veces, got, x.Veces, x.Quiere)
		}
	}
}

func TestCasosPlantillaDatos(t *testing.T) {
	c := casosDe[struct {
		Datos map[string]string
		Casos []struct {
			Nombre, Texto, Quiere string
			HTML                  bool
		}
	}](t, "plantilla_datos")
	if len(c.Casos) < 4 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range c.Casos {
		if got := rellenarPlantilla(x.Texto, c.Datos, x.HTML); got != x.Quiere {
			t.Errorf("%s: %q, quiero %q", x.Nombre, got, x.Quiere)
		}
	}
	// El día de la semana sale del idioma, y no del reloj del equipo.
	p, _ := pantallaConServicio(t, nil)
	d := p.datosDePlantilla(time.Date(2026, 12, 24, 9, 5, 0, 0, time.Local))
	if d["weekday"] != "jueves" || d["time"] != "09:05" || d["date"] != "24 de diciembre de 2026" {
		t.Errorf("los datos de ahora: %v", d)
	}
}
