// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package arbol

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los casos son los mismos que pasa el navegador (editor/arbol.test.ts). En los de sitios las
// capas van por su nombre: `g[a b]` es un grupo, `+t[-r]` una capa de retoque, `%s[a]` una
// separación, `*c[@a !b]` una forma compuesta, `@a` una forma, `!b` una que resta, `-r` un retoque, `~l` uno
// de licuar y `.` un deslizador.

type orden []any

func (o orden) n(i int) int { return int(o[i].(float64)) }

func (o orden) enteros() (n []int) {
	for i := range o[1:] {
		n = append(n, o.n(i+1))
	}
	return n
}

func leida(escrito string) []model.Paso {
	fuera := [][]model.Paso{{}}
	nombres := []string{}
	for _, trozo := range strings.Fields(strings.NewReplacer("[", " [ ", "]", " ] ").Replace(escrito)) {
		lista := &fuera[len(fuera)-1]
		switch trozo {
		case "[":
			g := (*lista)[len(*lista)-1]
			*lista = (*lista)[:len(*lista)-1]
			nombres, fuera = append(nombres, g.Nombre), append(fuera, []model.Paso{})
		case "]":
			dentro := *lista
			fuera = fuera[:len(fuera)-1]
			lista = &fuera[len(fuera)-1]
			nombre := nombres[len(nombres)-1]
			tipo, otro := map[byte]model.TipoPaso{'+': model.PasoRetoque, '%': model.PasoSeparacion, '^': model.PasoProyeccion}[nombre[0]]
			if !otro {
				tipo = model.PasoGrupo
			}
			hecho := model.Paso{Tipo: tipo, Nombre: nombre, Pasos: dentro}
			if nombre[0] == '*' {
				hecho.Tipo, hecho.Figura = model.PasoTrazado, model.FiguraCompuesta
			}
			*lista = append(*lista, hecho)
			nombres = nombres[:len(nombres)-1]
		default:
			*lista = append(*lista, llamada(trozo))
		}
	}
	return fuera[0]
}

func llamada(nombre string) model.Paso {
	switch {
	case nombre == "_": // ninguna
		return model.Paso{}
	case nombre == ".":
		return model.Paso{Tipo: model.PasoExposicion, Params: map[string]float64{"valor": 1}}
	case nombre[0] == '-':
		return model.Paso{Tipo: model.PasoClonar, Nombre: nombre[1:]}
	case nombre[0] == '~':
		return model.Paso{Tipo: model.PasoLicuar, Nombre: nombre[1:]}
	case nombre[0] == '@':
		return model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraElipse, Nombre: nombre[1:]}
	case nombre[0] == '!':
		return model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraElipse, Nombre: nombre[1:], Params: map[string]float64{"op": model.JuntaResta}}
	}
	return model.Paso{Tipo: model.PasoInvertir, Nombre: nombre}
}

func escrita(pasos []model.Paso) string {
	trozos := make([]string, len(pasos))
	for i, p := range pasos {
		switch {
		case p.LlevaPasos():
			trozos[i] = p.Nombre + "[" + escrita(p.Pasos) + "]"
		case p.Tipo == model.PasoClonar:
			trozos[i] = "-" + p.Nombre
		case p.Tipo == model.PasoLicuar:
			trozos[i] = "~" + p.Nombre
		case p.Tipo == model.PasoTrazado && p.Params["op"] == model.JuntaResta:
			trozos[i] = "!" + p.Nombre
		case p.Tipo == model.PasoTrazado:
			trozos[i] = "@" + p.Nombre
		case EsAjuste(p):
			trozos[i] = "."
		default:
			trozos[i] = p.Nombre
		}
	}
	return strings.Join(trozos, " ")
}

func hecho(t *testing.T, r model.Receta, o orden) (model.Receta, int) {
	t.Helper()
	switch o[0] {
	case "mover":
		return Mover(r, o.n(1), o.n(2))
	case "llevar":
		return Llevar(r, o.n(1), o.n(2), Donde(o[3].(string)))
	case "sacar":
		return Sacar(r, o.n(1))
	case "agrupar":
		return Agrupar(r, o.enteros())
	case "desagrupar":
		return Desagrupar(r, o.n(1)), -1
	case "duplicar":
		return Duplicar(r, o.n(1))
	case "anyadir":
		return Anyadir(r, llamada(o[1].(string)), o.n(2))
	case "detras":
		return Detras(r, o.n(1), llamada(o[2].(string)))
	case "quitar":
		return Quitar(r, o.enteros()), -1
	case "enlazar":
		return Enlazar(r, o.enteros()), -1
	case "desenlazar":
		return Desenlazar(r, o.n(1)), -1
	case "aislar":
		return Aislar(r, o.n(1)), -1
	case "hasta":
		return Hasta(r, o.n(1), false), -1
	case "hastaella":
		return Hasta(r, o.n(1), true), -1
	case "conEstado":
		return ConEstado(r, o[1].(string), nil), -1
	case "sinEstado":
		return SinEstado(r, o[1].(string)), -1
	case "aplicar":
		return Aplicar(r, o[1].(string), func(p model.Paso) string { return p.Nombre }), -1
	case "cambiar":
		return Cambiar(r, []int{o.n(1)}, func(p *model.Paso) {
			crudo, _ := json.Marshal(o[2])
			if err := json.Unmarshal(crudo, p); err != nil {
				t.Fatal(err)
			}
		}), -1
	}
	t.Fatalf("no sé hacer %v", o[0])
	return r, -1
}

func TestLosCasosDelNavegador(t *testing.T) {
	var casos struct {
		Sitios []struct {
			Antes, Queda string
			Hace         orden
			Puestos      []int
		}
		Retoques []struct {
			Receta    string
			N         int
			Tanda     []int
			EnRetoque bool
		}
		Recetas []struct {
			Nombre          string
			Receta, Queda   []model.Paso
			Estados, Quedan []model.Estado
			Hace            orden
		}
	}
	crudo, err := os.ReadFile("testdata/arbol.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos.Sitios {
		r := model.Receta{Version: 1, Pasos: leida(c.Antes)}
		var sale model.Receta
		var n int
		if c.Puestos == nil {
			sale, n = hecho(t, r, c.Hace)
		} else {
			como := map[string]func(model.Receta, []int, []model.Paso) (model.Receta, []int){"sustituir": Sustituir, "reponer": Reponer}[c.Hace[0].(string)]
			var puestos []int
			if sale, puestos = como(r, c.Hace[1:].enteros(), leida(c.Hace[1].(string))); !slices.Equal(puestos, c.Puestos) {
				t.Errorf("%s, %v: han quedado en %v, y no en %v", c.Antes, c.Hace, puestos, c.Puestos)
			}
		}
		if queda := escrita(sale.Pasos); queda != c.Queda {
			t.Errorf("%s, %v: queda %s, y no %s", c.Antes, c.Hace, queda, c.Queda)
		}
		if antes := escrita(r.Pasos); antes != c.Antes {
			t.Errorf("%s, %v: ha tocado la de partida (%s)", c.Antes, c.Hace, antes)
		}
		// La que se mueve sigue siendo la elegida.
		switch c.Hace[0] {
		case "mover", "llevar", "sacar":
			if una := Sueltas(r)[c.Hace.n(1)].Paso.Nombre; Sueltas(sale)[n].Paso.Nombre != una {
				t.Errorf("%s, %v: «%s» no ha quedado en %d", c.Antes, c.Hace, una, n)
			}
		}
	}
	for _, c := range casos.Retoques {
		r := model.Receta{Version: 1, Pasos: leida(c.Receta)}
		if tanda := TandaDeLicuar(r, c.N); !slices.Equal(tanda, c.Tanda) {
			t.Errorf("%s, desde %d: la malla es de %v, y no de %v", c.Receta, c.N, tanda, c.Tanda)
		}
		if si := EnRetoque(r, c.N); si != c.EnRetoque {
			t.Errorf("%s: el %d va en una capa de retoque: %v", c.Receta, c.N, si)
		}
	}
	for _, c := range casos.Recetas {
		de := model.Receta{Version: 1, Pasos: c.Receta, Estados: c.Estados}
		antes := de.Canonica()
		sale, _ := hecho(t, de, c.Hace)
		if de.Canonica() != antes {
			t.Errorf("%s: ha tocado la de partida", c.Nombre)
		}
		if bien := (model.Receta{Version: 1, Pasos: c.Queda, Estados: c.Quedan}); sale.Canonica() != bien.Canonica() {
			t.Errorf("%s:\n  queda %s\n  y no  %s", c.Nombre, sale.Canonica(), bien.Canonica())
		}
	}
}

func TestLoHondoDeCadaCapa(t *testing.T) {
	sueltas := Sueltas(model.Receta{Version: 1, Pasos: leida(". a g[b h[c]] d")})
	niveles := make([]int, 0, len(sueltas))
	for _, s := range sueltas {
		niveles = append(niveles, s.Nivel)
	}
	if len(niveles) != 6 || niveles[3] != 1 || niveles[4] != 2 || niveles[5] != 0 {
		t.Errorf("salen %v", niveles)
	}
}

// TestLoQueNoSonCapasSigue: cambiar una no se lleva las selecciones guardadas, ni las ayudas, ni lo que
// haya seleccionado.
//
// VISTO EN ROJO (2026-12-29): la app nativa perdía las tres al tocar cualquier capa.
func TestLoQueNoSonCapasSigue(t *testing.T) {
	r := model.Receta{
		Version: model.VersionReceta, Pasos: leida("a b"),
		Estados:     []model.Estado{{Nombre: "uno"}},
		Selecciones: []model.Seleccion{{Nombre: "cielo", Mascara: model.Mascara{Tipo: model.MascaraPincel}}},
		Seleccion:   &model.Mascara{Tipo: model.MascaraPincel},
		Ayudas:      &model.Ayudas{Verticales: []float64{0.5}},
	}
	for que, sale := range map[string]model.Receta{
		"cambiar": Cambiar(r, []int{0}, func(p *model.Paso) { p.Bloqueo = true }),
		"quitar":  Quitar(r, []int{0}),
	} {
		sale.Pasos, r.Pasos = nil, nil
		if !reflect.DeepEqual(sale, r) {
			t.Errorf("al %s queda %+v, y no %+v", que, sale, r)
		}
	}
}
