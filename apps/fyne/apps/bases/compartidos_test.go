// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los casos que la web y esta app cumplen igual, leídos de `testdata/`: su espejo son
// `lib/vistas.test.ts` y `lib/mejoras.test.ts`. Si uno cambia aquí, cambia allí.

func leerCasos(t *testing.T, nombre string, x any) {
	t.Helper()
	crudo, err := os.ReadFile("testdata/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, x); err != nil {
		t.Fatal(err)
	}
}

// igual compara por su JSON: es como viajan y como están escritos los casos (un entero de
// Go y el 7.0 que sale de leer el fichero son el mismo valor).
func igual(t *testing.T, que string, got, quiero any) {
	t.Helper()
	normal := func(x any) (y any) {
		b, err := json.Marshal(x)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &y); err != nil {
			t.Fatal(err)
		}
		return y
	}
	if g, q := normal(got), normal(quiero); !reflect.DeepEqual(g, q) {
		t.Errorf("%s:\n  sale   %v\n  quiero %v", que, g, q)
	}
}

// Editar una vista no puede perder nada de lo que ya tenía: `configDeBorrador` se dejaba
// los campos y la agrupación de una rejilla, y guardar el nombre los borraba para todos.
func TestLasVistasSonLasDeLaWeb(t *testing.T) {
	var casos struct {
		Campos []api.BasesField
		Ida    []struct {
			Que, Tipo string
			Config    api.BasesViewConfig
		} `json:"ida_y_vuelta"`
		Visibles, Alternar, Mover []struct {
			Que, ID string
			Paso    int
			IDs     []string
			Quedan  []string
		}
	}
	leerCasos(t, "vistas.json", &casos)
	for _, c := range casos.Ida {
		v := api.BasesView{Name: "V", Kind: c.Tipo, Config: c.Config}
		got, vale := configDeBorrador(borradorDeVista(v, casos.Campos), casos.Campos)
		if !vale {
			t.Errorf("%s: no se puede guardar", c.Que)
		}
		igual(t, c.Que, got, c.Config)
	}
	// Una lista vacía es «todos», y viaja igual que ninguna.
	lista := func(x []string) []string { return append([]string{}, x...) }
	for _, c := range casos.Visibles {
		igual(t, c.Que, idsDe(camposVisibles(casos.Campos, c.IDs)), c.Quedan)
	}
	for _, c := range casos.Alternar {
		igual(t, c.Que, lista(alternarVisible(casos.Campos, c.IDs, c.ID)), c.Quedan)
	}
	for _, c := range casos.Mover {
		igual(t, c.Que, lista(moverVisible(casos.Campos, c.IDs, c.ID, c.Paso)), c.Quedan)
	}
	if len(casos.Ida)*len(casos.Visibles)*len(casos.Alternar)*len(casos.Mover) == 0 {
		t.Fatal("faltan casos en vistas.json")
	}
}

type casoLeido struct {
	Que   string
	Crudo string
	Queda any
}

type casoRelleno struct {
	Que          string
	Desde, Hasta [2]int
	Cambios      map[string]map[string]any
}

type casosCompartidos struct {
	Campos                   []api.BasesField
	Registros                []api.BasesRecord
	Generales, Bases, Tablas []casoLeido
	CSV                      []struct {
		Que, Texto string
		Cabecera   []string
		Filas      [][]string
	}
	Emparejar []struct {
		Que      string
		Cabecera []string
		Parejas  map[string]int
	}
	RegistrosCSV struct {
		Parejas  map[string]int
		Filas    [][]string
		Nuevos   []map[string]any
		Saltados int
	} `json:"registros_csv"`
	IDs      map[string]string
	Formulas []struct{ De, A string }
	Config   struct{ De, A api.BasesViewConfig }
	Creacion []struct {
		Que    string
		Campos []api.BasesField
		Orden  []string
	}
	Copias []struct {
		Registro         string
		Datos            map[string]any
		Enlaces, Propios map[string][]string
		Retirados        int
	}
	Barras []struct {
		Reparto, Suma string
		Barras        [][2]any
	}
	Rangos []struct {
		Que                string
		A, B, Desde, Hasta [2]int
		Celdas             int
	}
	Relleno, Vaciado []casoRelleno
	Calculos         []struct {
		Kind string
		Hay  []string
	}
	OrdenBases struct {
		Bases []api.BasesBase
		Casos []struct {
			Favoritas []string
			Orden     string
			Quedan    []string
		}
	} `json:"orden_bases"`
	Nombre []struct {
		Que, Nombre string
		Campos      []string
		Datos       map[string]any
	}
	Plantillas map[string][]struct {
		Tabla  string
		Campos [][2]string
		Vistas []string
	}
}

func (c casosCompartidos) campo(id string) api.BasesField {
	return c.Campos[indiceDe(c.Campos, id)]
}

func TestLoQueRecuerdaElDispositivoEsLoDeLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	for _, x := range c.Generales {
		igual(t, "generales, "+x.Que, generalesDe(x.Crudo), x.Queda)
	}
	for _, x := range c.Bases {
		igual(t, "base, "+x.Que, baseDe(x.Crudo), x.Queda)
	}
	for _, x := range c.Tablas {
		igual(t, "tabla, "+x.Que, tablaDe(x.Crudo), x.Queda)
	}
}

func TestUnCsvSeLeeComoEnLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	for _, x := range c.CSV {
		hoja, vale := leerCsv(x.Texto)
		if vale != (x.Cabecera != nil) {
			t.Errorf("%s: se lee %v", x.Que, vale)
			continue
		}
		if vale {
			igual(t, x.Que, []any{hoja.cabecera, hoja.filas}, []any{x.Cabecera, x.Filas})
		}
	}
	for _, x := range c.Emparejar {
		igual(t, x.Que, emparejar(c.Campos, x.Cabecera), x.Parejas)
	}
	r := c.RegistrosCSV
	nuevos, saltados := registrosDeCsv(c.Campos, r.Parejas, r.Filas)
	igual(t, "registros de un CSV", []any{nuevos, saltados}, []any{r.Nuevos, r.Saltados})
}

func TestCopiarReasignaLosIdsComoLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	ids := copiatabla.IDs(c.IDs)
	for _, x := range c.Formulas {
		if got := copiatabla.Formula(x.De, ids); got != x.A {
			t.Errorf("%s pasa a %s, y es %s", x.De, got, x.A)
		}
	}
	igual(t, "la configuración de una vista", copiatabla.Config(c.Config.De, ids), c.Config.A)
	for _, x := range c.Creacion {
		for i := range x.Campos {
			x.Campos[i].Kind = api.BasesKindText
			if x.Campos[i].Formula != "" {
				x.Campos[i].Kind = api.BasesKindFormula
			}
		}
		igual(t, x.Que, idsDe(copiatabla.Orden(x.Campos)), x.Orden)
	}
	for _, x := range c.Copias {
		i := slices.IndexFunc(c.Registros, func(r api.BasesRecord) bool { return r.ID == x.Registro })
		got := copiatabla.DeRegistro(c.Campos, c.Registros[i], ids)
		igual(t, "copia de "+x.Registro, []any{got.Datos, got.Enlaces, got.Propios, got.Retirados}, []any{x.Datos, x.Enlaces, x.Propios, x.Retirados})
	}
}

func TestElGraficoSumaComoLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	for _, x := range c.Barras {
		got := [][2]any{}
		for _, b := range barrasDe(c.campo(x.Reparto), x.Suma, c.Registros) {
			got = append(got, [2]any{b.valor, b.n})
		}
		igual(t, x.Reparto+" "+x.Suma, got, x.Barras)
	}
}

func TestUnRangoAbarcaLoQueEnLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	en := func(x [2]int) celda { return celda{x[0], x[1]} }
	for _, x := range c.Rangos {
		r := rangoEntre(en(x.A), en(x.B))
		if r != (rango{en(x.Desde), en(x.Hasta)}) || r.celdas() != x.Celdas {
			t.Errorf("%s: %+v, %d celdas", x.Que, r, r.celdas())
		}
	}
	comprobar := func(x casoRelleno, plan func([]api.BasesField, []api.BasesRecord, rango) []cambioDeFila) {
		got := map[string]map[string]any{}
		for _, y := range plan(c.Campos, c.Registros, rango{en(x.Desde), en(x.Hasta)}) {
			got[y.registro.ID] = y.datos
		}
		igual(t, x.Que, got, x.Cambios)
	}
	for _, x := range c.Relleno {
		comprobar(x, planDeRelleno)
	}
	for _, x := range c.Vaciado {
		comprobar(x, planDeVaciado)
	}
}

func TestElPieYLaListaSonLosDeLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	for _, x := range c.Calculos {
		igual(t, x.Kind, calculosDe(api.BasesField{Kind: x.Kind}), x.Hay)
	}
	for _, x := range c.OrdenBases.Casos {
		var ids []string
		for _, b := range ordenarBases(c.OrdenBases.Bases, x.Favoritas, x.Orden) {
			ids = append(ids, b.ID)
		}
		igual(t, x.Orden, ids, x.Quedan)
	}
	for _, x := range c.Nombre {
		campos := make([]api.BasesField, len(x.Campos))
		for i, id := range x.Campos {
			campos[i] = c.campo(id)
		}
		datos, vale := datosDeNombre(campos, x.Nombre)
		if vale != (x.Datos != nil) {
			t.Errorf("%s: %v", x.Que, vale)
		} else if vale {
			igual(t, x.Que, datos, x.Datos)
		}
	}
}

func TestLasPlantillasSonLasDeLaWeb(t *testing.T) {
	var c casosCompartidos
	leerCasos(t, "mejoras.json", &c)
	tr, err := Traductor("es")
	if err != nil {
		t.Fatal(err)
	}
	p := &Pantalla{tr: tr}
	if len(plantillas) != len(c.Plantillas) {
		t.Errorf("hay %d plantillas y %d casos", len(plantillas), len(c.Plantillas))
	}
	for _, cual := range plantillas {
		type una struct {
			Tabla  string
			Campos [][2]string
			Vistas []string
		}
		got := []una{}
		for _, x := range p.tablasDePlantilla(cual) {
			u := una{Tabla: x.tabla.Name, Campos: [][2]string{}, Vistas: []string{}}
			for _, f := range x.tabla.Fields {
				u.Campos = append(u.Campos, [2]string{f.Name, f.Kind})
			}
			for _, v := range x.vistas {
				u.Vistas = append(u.Vistas, v.Kind)
			}
			got = append(got, u)
		}
		quiero := []una{}
		for _, x := range c.Plantillas[cual] {
			quiero = append(quiero, una{x.Tabla, x.Campos, x.Vistas})
		}
		igual(t, cual, got, quiero)
	}
}

// En los 26 idiomas una plantilla trae los mismos nombres que espera el código: uno de
// menos en una lista y la plantilla crearía un campo sin nombre, que el servicio rechaza.
func TestLasPlantillasValenEnTodosLosIdiomas(t *testing.T) {
	for _, idioma := range i18n.Locales {
		tr, err := Traductor(idioma)
		if err != nil {
			t.Fatal(err)
		}
		for _, cual := range plantillas {
			for _, x := range (&Pantalla{tr: tr}).tablasDePlantilla(cual) {
				vistos := map[string]bool{"": true}
				for _, c := range x.tabla.Fields {
					if vistos[c.Name] {
						t.Errorf("%s, %s: el campo %q de %q está vacío o repetido", idioma, cual, c.Name, x.tabla.Name)
					}
					vistos[c.Name] = true
				}
			}
		}
	}
}

func TestHojasConComillas(t *testing.T) {
	if got := bloque("\uFEFF\"a\tb\"\t\"c\"\"d\r\ne\"\rf\tg\r"); !reflect.DeepEqual(got, [][]string{{"a\tb", "c\"d\ne"}, {"f", "g"}}) {
		t.Errorf("bloque = %q", got)
	}
	h, ok := leerCsv("\n\"a,b,c\";d\r1;2\r")
	if !ok || !slices.Equal(h.cabecera, []string{"a,b,c", "d"}) {
		t.Errorf("hoja = %v", h)
	}
	if !buscarPalabras("CAFE pedidos")("Pedidos de ayer", "Café") {
		t.Error("faltan palabras")
	}
}
