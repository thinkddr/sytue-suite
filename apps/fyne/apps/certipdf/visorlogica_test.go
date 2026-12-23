// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type casosDelVisor struct {
	Paginas []struct {
		Escritas string
		Total    int
		Son      []int
	}
	Rangos []struct {
		Paginas []int
		Son     string
	}
	Cada []struct {
		N     float64
		Total int
		Son   []string
	}
	Trozos []struct {
		Escritos string
		Total    int
		Son      []string
	}
	Cartas []struct {
		Que              string
		Mostradas, Total int
		Pasos            []struct {
			Mover, Duplicar, Quitar, Girar []int
			Hasta, Grados                  int
		}
		Cambia bool
		Campos map[string]any
	}
	Rastro []struct {
		Que    string
		Pagina int
		Pasos  []string
		Van    []*int
	}
	Sitios []struct {
		Que    string
		Lista  []sitio
		Nuevo  sitio
		Quedan []string
	}
	Frases []struct {
		Texto string
		Son   []string
	}
	Sellos []struct {
		Lista  []string
		Nuevo  string
		Quedan []string
	}
	TextoDeSello []struct {
		Partes []string
		Es     string
	}
	Margenes []struct {
		Caja, Zona [4]float64
		Son        string
	}
	Constantes struct {
		Bajada  []float32
		Voz     []float64
		PorHoja []int
		Papeles [][2]float64
	}
	Poster []struct {
		Pagina, Papel  [2]float64
		Escala, Solape float64
		Hojas          int
	}
	Capas []struct {
		Op          string
		Fichero     bool
		Posiciones  []string
		Campos, Van map[string]string
	}
	Imagenes []struct {
		Que, Svg string
		Son      []string
	}
	Sufijos []struct {
		N, Total   int
		Titulo, Es string
	}
	Hallazgos []struct {
		Paginas        []int
		Desde, Primero int
	}
	Tintas []struct{ Papel, Color, Es string }
}

func leerCasosDelVisor(t *testing.T) casosDelVisor {
	t.Helper()
	b, err := os.ReadFile("testdata/visor.json")
	if err != nil {
		t.Fatal(err)
	}
	var c casosDelVisor
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func deEstas(ids []int) elegidas {
	out := elegidas{}
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// Los casos de testdata/visor.json, los mismos que pasa la web (visor.test.ts).
func TestLoQueCalculaElVisorEsLoDeLaWeb(t *testing.T) {
	c := leerCasosDelVisor(t)
	igual := func(que string, sale, quiere any) {
		t.Helper()
		if !reflect.DeepEqual(sale, quiere) && fmt.Sprint(sale) != fmt.Sprint(quiere) {
			t.Errorf("%s: %v; quería %v", que, sale, quiere)
		}
	}
	for _, x := range c.Paginas {
		igual("páginas "+x.Escritas, paginasEscritas(x.Escritas, x.Total), x.Son)
	}
	for _, x := range c.Rangos {
		igual("rangos", comoRangos(x.Paginas), x.Son)
	}
	for _, x := range c.Cada {
		// Lo que aquí se escribe pasa antes por Atoi: medio número es ninguno.
		n, _ := strconv.Atoi(strconv.FormatFloat(x.N, 'f', -1, 64))
		igual("cada "+fmt.Sprint(x.N), trozosCada(n, x.Total), x.Son)
	}
	for _, x := range c.Trozos {
		igual("trozos "+x.Escritos, trozosEscritos(x.Escritos, x.Total), x.Son)
	}
	for _, x := range c.Cartas {
		cartas := cartasDe(x.Mostradas)
		for _, p := range x.Pasos {
			cartas = moverCartas(cartas, deEstas(p.Mover), p.Hasta)
			cartas = duplicarCartas(cartas, deEstas(p.Duplicar))
			cartas = quitarCartas(cartas, deEstas(p.Quitar))
			cartas = girarCartas(cartas, deEstas(p.Girar), p.Grados)
		}
		igual(x.Que, camposDeCartas(cartas, x.Mostradas, x.Total), x.Campos)
		igual(x.Que, cartasCambiadas(cartas, x.Mostradas), x.Cambia)
	}
	for _, x := range c.Rastro {
		var r rastro
		pagina := x.Pagina
		for i, paso := range x.Pasos {
			var sale int
			ok := true
			if a, es := strings.CutPrefix(paso, "ir "); es {
				sale, _ = strconv.Atoi(a)
				r = r.saltar(pagina, sale)
			} else {
				sale, r, ok = r.seguir(pagina, paso == "atras")
			}
			if ok != (x.Van[i] != nil) || ok && sale != *x.Van[i] {
				t.Errorf("%s, paso %d (%s): %d %v", x.Que, i, paso, sale, ok)
			}
			if ok {
				pagina = sale
			}
		}
	}
	for _, x := range c.Sitios {
		var quedan []string
		for _, s := range recordarSitio(x.Lista, x.Nuevo) {
			quedan = append(quedan, fmt.Sprint(s.Documento, " ", s.Pagina))
		}
		igual(x.Que, quedan, x.Quedan)
	}
	for _, x := range c.Frases {
		igual("frases", frasesDe(x.Texto), x.Son)
	}
	for _, x := range c.Sellos {
		igual("sellos", guardarSello(x.Lista, x.Nuevo), x.Quedan)
	}
	for _, x := range c.TextoDeSello {
		igual("sello", textoDeSello(x.Partes...), x.Es)
	}
	for _, x := range c.Margenes {
		igual("márgenes", margenesDe(x.Caja, x.Zona), x.Son)
	}
	igual("bajada", velocidadesDeBajada, c.Constantes.Bajada)
	igual("voz", velocidadesDeVoz, c.Constantes.Voz)
	igual("por hoja", paginasPorHoja, c.Constantes.PorHoja)
	for _, x := range c.Capas {
		igual("dónde va "+x.Op, posicionesDeCapa(x.Op, x.Fichero), x.Posiciones)
		igual("lo de "+x.Op, camposDeCapa(x.Op, x.Campos, x.Fichero), x.Van)
	}
	for _, x := range c.Imagenes {
		var son []string
		for _, i := range imagenesDelSVG(x.Svg) {
			son = append(son, i.tipo+" "+i.datos)
		}
		igual(x.Que, son, x.Son)
	}
	for _, x := range c.Sufijos {
		igual("nombre de "+x.Titulo, sufijoDeTrozo(x.N, x.Total, x.Titulo), x.Es)
	}
	for _, x := range c.Hallazgos {
		igual("hallazgos", primerHallazgo(x.Paginas, x.Desde), x.Primero)
	}
	papeles := map[string]papel{"normal": papelBlanco, "sepia": papelSepia, "noche": papelNoche}
	for _, x := range c.Tintas {
		igual(x.Color+" en "+x.Papel, papeles[x.Papel].tenir(colorDePapel(x.Color, color.NRGBA{})), colorDePapel(x.Es, color.NRGBA{}))
	}
}

// Lo que se guarda no crece sin fin, y lo que no se entiende no se lee.
func TestLoGuardadoDelVisorTieneTope(t *testing.T) {
	lista := make([]sitio, 0, 150)
	for i := range 150 {
		lista = append(lista, sitio{Documento: fmt.Sprint("/", i, ".pdf"), Pagina: 2, Ajuste: nombresDeAjuste[AjusteAncho], Zoom: 1})
	}
	if n := len(recordarSitio(lista, lista[149])); n != topeDeSitios {
		t.Errorf("se recuerdan %d sitios", n)
	}
	if n := len(guardarSello(slices.Repeat([]string{"a", "b"}, 20), "x")); n != topeDeSellos {
		t.Errorf("se guardan %d sellos", n)
	}
	if n := len([]rune(guardarSello(nil, strings.Repeat("ñ", 500))[0])); n != largoDeSello {
		t.Errorf("un sello de %d letras", n)
	}
	for _, malo := range []string{"", "nada", `[{"documento":"/a.pdf"}]`, `[{"documento":"/a.pdf","pagina":2,"ajuste":"ancho","zoom":1e9}]`} {
		if got := leerSitios(malo); len(got) != 0 {
			t.Errorf("%s: %v", malo, got)
		}
	}
	bien, _ := json.Marshal(lista[:2])
	if got := leerSitios(string(bien)); len(got) != 2 {
		t.Errorf("de dos sitios guardados se leen %d", len(got))
	}
}
