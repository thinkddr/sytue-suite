// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestElCatalogoDeFormasDibujaComoLaWeb: los vectores los escribe
// `packages/escena/src/catalogo.test.ts`.
func TestElCatalogoDeFormasDibujaComoLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/formas-vectores.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		ID             string
		W, H           float64
		Cuerpo, Lineas string
		Clic           struct{ W, H float64 }
		Icono          string
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) != 3*len(catalogo()) || len(casos) == 0 {
		t.Fatalf("%d casos para %d formas", len(casos), len(catalogo()))
	}
	for _, c := range casos {
		if cuerpo, lineas, ok := TrazadoDeForma(c.ID, c.W, c.H); !ok || cuerpo != c.Cuerpo || lineas != c.Lineas {
			t.Errorf("%s a %v×%v:\n%s | %s\ny la web\n%s | %s", c.ID, c.W, c.H, cuerpo, lineas, c.Cuerpo, c.Lineas)
		}
		if w, h := CajaDeForma(c.ID, c.W, c.H); w != c.Clic.W || h != c.Clic.H {
			t.Errorf("%s de un clic en %v×%v mide %v×%v y en la web %v", c.ID, c.W, c.H, w, h, c.Clic)
		}
		if icono := IconoDeForma(c.ID); icono != c.Icono {
			t.Errorf("el icono de %s es\n%s\ny en la web\n%s", c.ID, icono, c.Icono)
		}
	}
}

// TestLosAjustesSonLosDeLaWeb: los vectores son de la misma prueba.
func TestLosAjustesSonLosDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/ajustes-vectores.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		ID             string
		W, H           float64
		Cuerpo, Lineas string
		Tiradores      []struct {
			N    int
			X, Y float64
			Eje  string
		}
		Movidas []string
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) != 12*len(leida().ajustables) || len(casos) == 0 {
		t.Fatalf("%d casos para %d formas", len(casos), len(leida().ajustables))
	}
	for _, c := range casos {
		if EsAjustada(c.ID) {
			if cuerpo, lineas, ok := TrazadoDeForma(c.ID, c.W, c.H); !ok || cuerpo != c.Cuerpo || lineas != c.Lineas {
				t.Errorf("%s a %v×%v:\n%s | %s\ny la web\n%s | %s", c.ID, c.W, c.H, cuerpo, lineas, c.Cuerpo, c.Lineas)
			}
			if otra := ConAjustes(SinAjustes(c.ID), AjustesDe(c.ID)); otra != c.ID {
				t.Errorf("%s se vuelve a escribir %s", c.ID, otra)
			}
		}
		suyos := TiradoresDe(c.ID, c.W, c.H)
		if len(suyos) != len(c.Tiradores) || len(suyos) == 0 {
			t.Fatalf("%s: %d tiradores y en la web %d", c.ID, len(suyos), len(c.Tiradores))
		}
		for i, w := range c.Tiradores {
			if g := suyos[i]; g != (Tirador{w.N, w.X, w.Y, w.Eje == "y"}) {
				t.Errorf("%s a %v×%v: el tirador %d es %v y en la web %v", c.ID, c.W, c.H, i, g, w)
			}
			if m := MoverTirador(c.ID, w.N, c.W, c.H, c.W/3); m != c.Movidas[i] {
				t.Errorf("%s a %v×%v: al mover el %d sale %s y en la web %s", c.ID, c.W, c.H, w.N, m, c.Movidas[i])
			}
		}
	}
}

func TestElNombreDeUnaRetocada(t *testing.T) {
	for _, x := range []string{"roundRect:", "roundRect:1,2", "heart:3", "nada:3", "roundRect:-3", `roundRect:3"`, "roundRect", "triangle", "rect:3"} {
		if EsAjustada(x) || ConTrazado(x) && !DeCatalogo(x) {
			t.Errorf("%q no es una retocada", x)
		}
	}
	if ConAjustes("roundRect", []int{16667}) != "roundRect" || ConAjustes("heart", []int{3}) != "heart" ||
		SinAjustes("triangle:20000") != "triangle" || !ConTrazado("triangle:20000") || MoverTirador("heart", 0, 9, 9, 3) != "heart" {
		t.Error("los nombres no salen como en la web")
	}
}

func TestLaGaleriaTraeTodasLasFormas(t *testing.T) {
	n := 0
	for _, g := range FormasPorGrupo() {
		if len(g.Formas) == 0 {
			t.Errorf("el grupo %s está vacío", g.Grupo)
		}
		n += len(g.Formas)
	}
	if n != len(catalogo())+11 {
		t.Errorf("%d formas y hay %d", n, len(catalogo())+11)
	}
	if !SoloLineas("bracePair") || SoloLineas("heart") || SoloLineas("rect") {
		t.Error("solo los corchetes y las llaves van sin relleno")
	}
	if IconoDeForma("rect") != "" {
		t.Error("las de siempre llevan su propio icono")
	}
}

func TestLasFormasDelCatalogoEnUnaEscena(t *testing.T) {
	e, err := Leer(`{"v":1,"ancho":300,"alto":200,"capas":[{"id":"c","nombre":"Capa","visible":true,"bloqueada":false,"nodos":[` +
		`{"id":"a","tipo":"forma","forma":"donut","x":0,"y":0,"w":100,"h":100},` +
		`{"id":"b","tipo":"forma","forma":"cube","x":150,"y":0,"w":100,"h":100}]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(SVG(e, Opciones{}), "<path "); n != 3 {
		t.Errorf("%d trazados, quería 3", n)
	}
	for _, x := range []struct {
		p   Punto
		que string
	}{{Punto{12, 50}, "a"}, {Punto{50, 50}, ""}, {Punto{200, 50}, "b"}} {
		id := ""
		if n, _ := Golpear(e, x.p, 3); n != nil {
			id = n.ID
		}
		if id != x.que {
			t.Errorf("en %v toca %q, quería %q", x.p, id, x.que)
		}
	}
	// Con un borde grueso el dibujo se mete hacia dentro, sin deformarse.
	fina, gruesa := PiezasDeForma("cube", 100, 60, 2, ""), PiezasDeForma("cube", 100, 60, 10, "")
	if len(fina) != 2 || !fina[1].Abierta || !strings.HasPrefix(fina[0].D, "M 2 ") || !strings.HasPrefix(gruesa[0].D, "M 6 ") {
		t.Errorf("piezas %v y %v", fina, gruesa)
	}
}
