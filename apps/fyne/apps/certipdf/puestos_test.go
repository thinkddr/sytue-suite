// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
)

// Lo elegido es lo que sigue ahí entero, y tras un cambio se vuelve a encontrar por su orden.
func TestLoElegidoSeVuelveAEncontrar(t *testing.T) {
	t.Parallel()
	v := puestosDelVisor[TextoPuesto]{de: map[int][]TextoPuesto{2: {{ID: "a"}, {ID: "b"}, {ID: "c"}}}}
	if suyos, puestos := v.ahora(elegidos{pagina: 2, ids: []string{"c", "a"}}); len(suyos) != 2 || suyos[0].ID != "c" || !slices.Equal(puestos, []int{2, 0}) {
		t.Errorf("son %+v, en %v", suyos, puestos)
	}
	if suyos, puestos := v.ahora(elegidos{pagina: 2, ids: []string{"a", "z"}}); suyos != nil || puestos != nil {
		t.Errorf("falta uno y aun así son %+v", suyos)
	}
	for _, c := range []struct {
		que    string
		x      porElegir
		quiero []string
		leida  bool
	}{
		{"por su orden", porElegir{pagina: 2, total: 3, puestos: []int{0, 2}}, []string{"a", "c"}, true},
		{"si no son los que tenían que ser, ninguno", porElegir{pagina: 2, total: 4, puestos: []int{0}}, nil, true},
		{"de una página aún sin leer", porElegir{pagina: 1, total: 3, puestos: []int{0}}, nil, false},
	} {
		v.alLeer = &c.x
		e, x, leida := v.reencontrar()
		if !slices.Equal(e.ids, c.quiero) || leida != c.leida || (v.alLeer == nil) != c.leida || leida && (e.pagina != 2 || x.total != c.x.total) {
			t.Errorf("%s: %+v, leída %v, y queda %v", c.que, e, leida, v.alLeer)
		}
	}
	v.alLeer = nil
	if _, _, leida := v.reencontrar(); leida {
		t.Error("sin nada que esperar, dice que se ha leído")
	}
}

// Mover lo que ya está no dibuja ningún recuadro; en lo vacío, sí, y es lo que se añade.
func TestMoverLoPuestoNoDibujaNada(t *testing.T) {
	mirar := func(p *Pantalla, h *Hoja, encima [2]float64) {
		t.Helper()
		arrastrar := func(q [2]float64) bool {
			a := fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom))
			var tapa interface {
				fyne.Draggable
				CancelarArrastre()
			} = h.r.tapa
			if p.barra.Herramienta == EditarImagenes {
				tapa = h.r.simple
			}
			tapa.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: a.AddXY(9, 7)}, Dragged: fyne.NewDelta(9, 7)})
			seVe := h.r.previa.Visible()
			tapa.CancelarArrastre()
			tapa.DragEnd()
			return seVe
		}
		if arrastrar(encima) {
			t.Errorf("con la herramienta %v, al moverlo se dibuja un recuadro", p.barra.Herramienta)
		}
		if !arrastrar([2]float64{3, 3}) {
			t.Errorf("con la herramienta %v, en lo vacío no se dibuja", p.barra.Herramienta)
		}
	}
	p, _, _, _ := conHerramientaDeCampos(t)
	s := p.Contenido.Campos[0].Sitios[0]
	mirar(p, p.hojas[s.Pagina], centroDe(p.hojas[s.Pagina], s))
	p, _, _, _ = conHerramientaDeImagenes(t)
	mirar(p, p.hojas[0], enHoja(p, 150, 720))
	p, _, _, _ = conHerramientaDeTexto(t)
	mirar(p, p.hojas[0], elMedio(p.hojas[0], p.bloques.de[0][0]))
}
