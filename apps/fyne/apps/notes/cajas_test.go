// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"testing"
)

const panelUD = `<div data-panel="info"><p>uno</p><p>dos</p></div>`

// TestUnPanelQueEmpiezaPorUnaTabla: «En panel» envuelve cualquier bloque, y un panel cuyo primer
// bloque es una tabla se guarda entero.
//
// VISTO EN ROJO: la tabla se escribía fuera del panel y la nota quedaba en solo lectura.
func TestUnPanelQueEmpiezaPorUnaTabla(t *testing.T) {
	quiero(t, editar(t, `<div data-panel="info">`+tabla2+`<p>dos</p></div>`), `<div data-panel="info">`+tabla2+`<p>dos</p></div>`)
	quiero(t, editar(t, `<details data-expandir=""><summary>t</summary>`+tabla2+`</details>`), `<details data-expandir=""><summary>t</summary>`+tabla2+`</details>`)
}

// TestEnPanelConTablasYColumnas: poner en un panel una selección que toca una tabla la mete
// entera, y con unas columnas pone uno en cada sitio.
//
// VISTO EN ROJO: con las columnas, la nota guardada las llevaba dos veces.
func TestEnPanelConTablasYColumnas(t *testing.T) {
	d := editar(t, `<p>a</p>`+tabla2+`<p>b</p>`)
	d.PonerCaja(Pos{0, 0}, Pos{1, 0}, CajaPanel, "info")
	quiero(t, d, `<div data-panel="info"><p>a</p>`+tabla2+`</div><p>b</p>`)
	d = editar(t, `<p>a</p>`+columnasUD+`<p>b</p>`)
	d.PonerCaja(Pos{0, 0}, Pos{1, 0}, CajaPanel, "info")
	quiero(t, d, `<div data-panel="info"><p>a</p></div>`+strings.Replace(columnasUD, `<p>uno</p>`, `<div data-panel="info"><p>uno</p></div>`, 1)+`<p>b</p>`)
	// En una celda no hay paneles.
	d = editar(t, tabla2)
	d.PonerCaja(Pos{0, 0}, Pos{1, 0}, CajaPanel, "info")
	quiero(t, d, tabla2)
}

// TestPegarPanelesYTablas: lo que en ese sitio cabe se pega como es, y lo que no, entero.
//
// VISTO EN ROJO: un panel pegado en una celda dejaba la nota en solo lectura, y pegar en medio de
// un panel lo partía en dos.
func TestPegarPanelesYTablas(t *testing.T) {
	d := editar(t, tabla2)
	d.InsertarDocumento(Pos{1, 3}, Leer(panelUD))
	quiero(t, d, strings.Replace(tabla2, `uno`, `uno`+panelUD+`<div><br/></div>`, 1)) // y una línea para seguir
	d = editar(t, panelUD)
	d.InsertarDocumento(Pos{0, 3}, Leer(`<p>x</p><p>y</p>`))
	quiero(t, d, `<div data-panel="info"><p>unox</p><p>y</p><p>dos</p></div>`)
	d = editar(t, panelUD)
	d.InsertarDocumento(Pos{0, 3}, Leer(tabla2))
	quiero(t, d, `<div data-panel="info"><p>uno</p>`+tabla2+`<p>dos</p></div>`)
}

// TestMoverPorUnPanel: un bloque pasa de largo un panel de fuera, y el de dentro sale de él por el
// borde. Un panel nunca acaba en dos.
//
// VISTO EN ROJO: subir un bloque por encima de un panel lo metía en medio y lo partía.
func TestMoverPorUnPanel(t *testing.T) {
	d := editar(t, panelUD+`<p>x</p>`)
	p := d.MoverBloque(Pos{2, 1}, -1)
	quiero(t, d, `<p>x</p>`+panelUD)
	if p != (Pos{0, 1}) {
		t.Errorf("cursor en %v", p)
	}
	d.MoverBloque(p, 1)
	quiero(t, d, panelUD+`<p>x</p>`)

	d = editar(t, panelUD+`<p>x</p>`)
	p = d.MoverBloque(Pos{0, 0}, 1)
	quiero(t, d, `<div data-panel="info"><p>dos</p><p>uno</p></div><p>x</p>`)
	p = d.MoverBloque(p, 1)
	quiero(t, d, `<div data-panel="info"><p>dos</p></div><p>uno</p><p>x</p>`)
	if p != (Pos{1, 0}) {
		t.Errorf("cursor en %v", p)
	}
	// Lo único de un panel va con él.
	d.MoverBloque(Pos{0, 0}, 1)
	quiero(t, d, `<p>uno</p><div data-panel="info"><p>dos</p></div><p>x</p>`)
}

// TestArrastrarAUnPanel: una tabla soltada en un panel es del panel, y unas columnas, que no
// caben, caen detrás.
//
// VISTO EN ROJO: las dos lo partían.
func TestArrastrarAUnPanel(t *testing.T) {
	d := editar(t, panelUD+tabla2)
	d.LlevarBloque(2, 1)
	quiero(t, d, `<div data-panel="info"><p>uno</p>`+tabla2+`<p>dos</p></div>`)
	d = editar(t, columnasUD+panelUD)
	d.LlevarBloque(0, 3)
	quiero(t, d, panelUD+columnasUD)
}

// TestLaTablaDeUnPanelSigueEnEl: añadirle una fila o vaciar varias celdas no la saca de su panel.
//
// VISTO EN ROJO: la fila nueva y las celdas vaciadas quedaban fuera, y el panel, partido.
func TestLaTablaDeUnPanelSigueEnEl(t *testing.T) {
	const tabla = `<table><tbody><tr><td>a</td><td>b</td></tr></tbody></table>`
	d := editar(t, `<div data-panel="info"><p>uno</p>`+tabla+`</div>`)
	d.EditarTabla("filaDebajo", Pos{1, 0})
	if h := d.ParaGuardar(); !strings.HasPrefix(h, `<div data-panel="info"><p>uno</p>`+strings.TrimSuffix(tabla, `</tbody></table>`)) || !strings.HasSuffix(h, `</tr></tbody></table></div>`) || !Leer(h).Fiel() {
		t.Errorf("con una fila más queda %s", h)
	}
	d = editar(t, `<div data-panel="info"><p>uno</p>`+tabla+`</div>`)
	d.Borrar(Pos{1, 0}, Pos{2, 1})
	quiero(t, d, `<div data-panel="info"><p>uno</p><table><tbody><tr><td><br/></td><td><br/></td></tr></tbody></table></div>`)
	d = editar(t, panelUD)
	d.InsertarTabla(Pos{0, 3}, 1, 1)
	if n := strings.Count(d.ParaGuardar(), "data-panel"); n != 1 {
		t.Errorf("una tabla nueva deja %d paneles: %s", n, d.ParaGuardar())
	}
}
