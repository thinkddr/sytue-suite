// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// TestLoQueFlotaSigueASuCeldaComoEnLaWeb: los casos `seguir` de `calcus-funciones.json`.
func TestLoQueFlotaSigueASuCeldaComoEnLaWeb(t *testing.T) {
	type rejilla struct {
		Medidas map[string]float64 `json:"medidas"`
		Ocultas []int              `json:"ocultas"`
	}
	var v struct {
		Seguir []struct {
			Nota    string  `json:"nota"`
			P       float64 `json:"p"`
			Origen  float64 `json:"origen"`
			Serie   float64 `json:"serie"`
			Antes   rejilla `json:"antes"`
			Despues rejilla `json:"despues"`
			D       *struct {
				Desde    int `json:"desde"`
				Cantidad int `json:"cantidad"`
			} `json:"d"`
			Sale float64 `json:"sale"`
		} `json:"seguir"`
	}
	b, err := os.ReadFile(vectoresFuncionesWeb)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &v); err != nil || len(v.Seguir) == 0 {
		t.Fatalf("los vectores no traen casos: %v", err)
	}
	for _, x := range v.Seguir {
		eje := func(r rejilla) ejeHoja {
			return ejeHoja{origen: x.Origen, mide: func(i int) float64 {
				if slices.Contains(r.Ocultas, i) {
					return 0
				}
				if m, ok := r.Medidas[strconv.Itoa(i)]; ok {
					return m
				}
				return x.Serie
			}}
		}
		var d *formula.Desplazamiento
		if x.D != nil {
			d = &formula.Desplazamiento{Desde: x.D.Desde, Cantidad: x.D.Cantidad}
		}
		if p := posicionTras(x.P, eje(x.Antes), eje(x.Despues), d); p != x.Sale {
			t.Errorf("%s: queda en %v y debe quedar en %v", x.Nota, p, x.Sale)
		}
	}
}

// libroConObjetos tiene un gráfico, una segmentación y una forma que empiezan en C6.
const libroConObjetos = `{"active":0,"sheets":[{"name":"Hoja1","cells":{"A1":"Zona","B1":"Total","A2":"Norte","B2":"1","A3":"Sur","B3":"2"},` +
	`"autofilter":{"row":0,"c1":0,"c2":1},"charts":[{"id":"g","type":"bar","range":"A1:B3","x":240,"y":150}],` +
	`"slicers":[{"id":"s","col":0,"x":240,"y":150}],"figures":[{"id":"f","kind":"shape","shape":"rect","x":240,"y":150,"w":80,"h":40}]`

func TestLoQueFlotaSigueALaRejilla(t *testing.T) {
	c := lienzoDePrueba()
	if !c.Cargar(libroConObjetos + `}]}`) {
		t.Fatal("no se abrió el libro")
	}
	l := c.Libro
	espera := func(que string, x, y float64) {
		t.Helper()
		gx, gy := l.Graficos()[0].Posicion()
		sx, sy := l.Segmentaciones()[0].Posicion()
		f := l.h().figuras[0]
		if gx != x || gy != y || float64(sx) != x || float64(sy) != y || f.X != x || f.Y != y {
			t.Errorf("%s: el gráfico en %v,%v, la segmentación en %v,%v y la forma en %v,%v; deben estar en %v,%v", que, gx, gy, sx, sy, f.X, f.Y, x, y)
		}
	}
	c.Rejilla.Seleccionar(0, 0, false)
	c.Mandar(CmdInsFila, "above")
	espera("con una fila más encima", 240, 174)
	c.Mandar(CmdInsCol, "left")
	espera("y una columna a la izquierda", 336, 174)
	c.Mandar(CmdBorrarFilas, "")
	c.Mandar(CmdBorrarCols, "")
	espera("sin ellas", 240, 150)
	c.Mandar(CmdAnchoCol, "200")
	espera("con la A más ancha", 344, 150)
	c.Mandar(CmdOcultar, `{"axis":"row","op":"hide"}`)
	espera("con la fila 1 oculta", 344, 126)
	c.Mandar(CmdOcultar, `{"axis":"row","op":"show"}`)
	espera("y otra vez a la vista", 344, 150)
	l.Deshacer()
	espera("al deshacer", 344, 126)
}

func TestLoQueFlotaNoSeMueveEnUnaHojaProtegida(t *testing.T) {
	c := lienzoDePrueba()
	if !c.Cargar(libroConObjetos + `,"protect":{"insertRows":true,"formatCells":true}}]}`) {
		t.Fatal("no se abrió el libro")
	}
	c.Mandar(CmdInsFila, "above")
	c.Mandar(CmdAltoFila, "60")
	if _, y := c.Libro.Graficos()[0].Posicion(); y != 150 || c.Libro.HTML(0, 1) != "Zona" {
		t.Errorf("el gráfico está en y = %v y A2 dice %q", y, c.Libro.HTML(0, 1))
	}
}
