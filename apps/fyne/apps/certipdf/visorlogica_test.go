// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/lectura"
)

type casosDelVisor struct {
	Paginas []struct {
		Escritas string
		Total    int
		Son      []int
	}
	Pedidas []struct {
		Texto    string
		Total    int
		SinHojas bool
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
			Mover, Duplicar, Invertir, Quitar, Girar []int
			Hasta, Grados                            int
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
	SellosGuardados []struct {
		De  json.RawMessage
		Son []selloPropio
	}
	Sellos []struct {
		Lista  []string
		Nuevo  string
		Quedan []string
	}
	TextoDeSello []struct {
		Texto            string
		Pregunta, Debajo []string
		Datos            map[string]string
		Es               string
	}
	Margenes []struct {
		Caja, Zona Rect
		Rotacion   int
		Son        string
	}
	Recuadros []struct {
		Zoom  float64
		De, A [2]float32
		Es    [4]float32
		Queda float64
	}
	Constantes struct {
		Bajada  []float32
		Voz     []float64
		PorHoja []int
		Papeles [][2]float64
		Zooms   []int
		Paso    float64
	}
	Anchos []struct {
		Caja   [4]float64
		Pagina [2]float64
		Giro   int
		Va     [2]float64
	}
	Zooms  []struct{ PorCiento, Zoom, Acotado float64 }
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
	Indice struct {
		Cambios []struct {
			Hacer, Lista string
			I            int
			Queda        *string
			Va           int
		}
		Soltar []struct {
			Lista, Parte string
			I, En, Nivel int
			Queda        *string
			Va           int
		}
		SeVen []struct {
			Lista string
			Son   []int
		}
		Pagina []struct {
			Lista      string
			Pagina, Es int
		}
	}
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

// Lo que ocupa de ancho lo que tiene una página girada, y el tanto por ciento de un zoom.
func TestElZoomSeCuentaComoEnLaWeb(t *testing.T) {
	c := leerCasosDelVisor(t)
	for _, x := range c.Anchos {
		k := x.Caja
		if a, b := aLoAncho(CajaSVG{X: k[0], Y: k[1], Ancho: k[2], Alto: k[3]}, Pagina{Ancho: x.Pagina[0], Alto: x.Pagina[1]}, x.Giro); [2]float64{a, b} != x.Va {
			t.Errorf("%v con giro %d va de %v a %v; quería %v", k, x.Giro, a, b, x.Va)
		}
	}
	for _, x := range c.Zooms {
		if z := zoomDe(x.PorCiento); math.Abs(z-x.Zoom) > 1e-6 || porCiento(x.Zoom) != int(x.PorCiento) || math.Abs(acotarZoom(z)-x.Acotado) > 1e-6 {
			t.Errorf("al %v %% el zoom es %v, y acotado, %v; %v es el %d %%", x.PorCiento, z, acotarZoom(z), x.Zoom, porCiento(x.Zoom))
		}
	}
	if len(c.Anchos) < 4 || len(c.Zooms) < 4 || !slices.Equal(zoomsOfrecidos, c.Constantes.Zooms) || math.Abs(porCientoDe(pasoZoom)-c.Constantes.Paso) > 1e-9 {
		t.Errorf("se ofrecen %v, de %v en %v", zoomsOfrecidos, porCientoDe(pasoZoom), c.Constantes)
	}
}

func porCientoDe(zoom float64) float64 { return zoom / zoomDe(1) }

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
	// La segunda y la tercera están apaisadas, y la última es cuadrada.
	hojas := []Pagina{{Ancho: 1, Alto: 2}, {Ancho: 2, Alto: 1}, {Ancho: 2, Alto: 1}, {Ancho: 1, Alto: 2}, {Ancho: 1, Alto: 1}}
	for _, x := range c.Pedidas {
		suyas := hojas
		if x.SinHojas {
			suyas = nil
		}
		salen := paginasPedidas(x.Texto, x.Total, suyas)
		igual("pedidas "+x.Texto, salen, x.Son)
		if (salen == nil) != (x.Son == nil) {
			t.Errorf("pedidas %q: %#v; quería %#v", x.Texto, salen, x.Son)
		}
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
			cartas = invertirCartas(cartas, deEstas(p.Invertir))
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
		var son []string
		for _, y := range lectura.Trozos(x.Texto) {
			son = append(son, y.Texto)
		}
		igual("frases", son, x.Son)
	}
	for _, x := range c.SellosGuardados {
		igual("sellos guardados", append([]selloPropio{}, sellosGuardados(string(x.De))...), x.Son)
	}
	for _, x := range c.Sellos {
		lista := make([]selloPropio, 0, len(x.Lista))
		for _, s := range x.Lista {
			lista = append(lista, selloPropio{Texto: s, Hora: true})
		}
		var quedan []string
		for _, s := range guardarSello(lista, selloPropio{Texto: x.Nuevo, Fecha: true}) {
			quedan = append(quedan, s.Texto)
			if s.Fecha == s.Hora || s.Fecha != (s.Texto == renglonesDeSello(x.Nuevo)) {
				t.Errorf("%q se guarda como %+v", x.Nuevo, s)
			}
		}
		igual("sellos", quedan, x.Quedan)
	}
	for _, x := range c.TextoDeSello {
		igual("lo que pregunta un sello", huecosDeSello(x.Texto), x.Pregunta)
		igual("sello", textoDeSello(x.Texto, x.Datos, x.Debajo...), x.Es)
	}
	for _, x := range c.Margenes {
		p := Pagina{Caja: x.Caja, Rotacion: x.Rotacion, Ancho: x.Caja[2] - x.Caja[0], Alto: x.Caja[3] - x.Caja[1]}
		if x.Rotacion%180 != 0 {
			p.Ancho, p.Alto = p.Alto, p.Ancho
		}
		igual("márgenes", margenesDe(p, x.Zona), x.Son)
	}
	for _, x := range c.Recuadros {
		ve := fyne.NewSize(800, 600)
		r := recuadroEntre(ve, fyne.NewPos(x.De[0], x.De[1]), fyne.NewPos(x.A[0], x.A[1]))
		igual("recuadro", [4]float32{r.en.X, r.en.Y, r.mide.Width, r.mide.Height}, x.Es)
		igual("zoom del recuadro", r.zoom(x.Zoom, ve), x.Queda)
	}
	igual("bajada", velocidadesDeBajada, c.Constantes.Bajada)
	igual("voz", lectura.Velocidades, c.Constantes.Voz)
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
	if n := len(guardarSello(slices.Repeat([]selloPropio{{Texto: "a"}, {Texto: "b"}}, 20), selloPropio{Texto: "x"})); n != topeDeSellos {
		t.Errorf("se guardan %d sellos", n)
	}
	if n := len([]rune(guardarSello(nil, selloPropio{Texto: strings.Repeat("ñ", 500)})[0].Texto)); n != largoDeSello {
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
