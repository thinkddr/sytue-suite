// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// anotado es el documento con esos comentarios y esos marcadores.
func anotado(t *testing.T, datos []byte, comentarios []motor.Anotacion, marcadores []motor.Marcador) []byte {
	t.Helper()
	for _, paso := range []func(*motor.PDFDoc) ([]byte, error){
		func(d *motor.PDFDoc) ([]byte, error) { return motor.AnadirAnotacionesPDF(d, comentarios) },
		func(d *motor.PDFDoc) ([]byte, error) { return motor.EscribirIndicePDF(d, marcadores) },
	} {
		d, err := motor.LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		if datos, err = paso(d); err != nil {
			t.Fatal(err)
		}
	}
	return datos
}

func filasDe(p *Pantalla) string {
	out := make([]string, 0, len(p.panel.buscarP.filas))
	for _, f := range p.panel.buscarP.filas {
		s := f.Nombre
		if f.actual {
			s = "*" + s
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// La lista es la del motor: con las casillas, lo que rodea a cada uno y en qué está. Antes
// salía de otra cuenta, que no las miraba.
func TestLaListaDeResultadosEsLoQueSeMarca(t *testing.T) {
	antes := esperaAlEscribir
	esperaAlEscribir = 0
	defer func() { esperaAlEscribir = antes }()
	p, _, w := abrirDeVerdad(t, anotado(
		t, paginasDeTexto(3, "Vence el PLAZO de entrega"),
		[]motor.Anotacion{{Tipo: motor.AnotNota, Pagina: 1, Rect: [4]float64{300, 300, 320, 320}, Texto: "¿Qué plazo?"}},
		[]motor.Marcador{{Titulo: "Inicio", Pagina: 0}, {Titulo: "Plazos", Pagina: 2}},
	))
	p.panel.Abrir(PanelBuscar)
	b := p.panel.buscarP
	b.campo.PonerTexto("plazo")
	listo := func(n int) func() bool {
		return func() bool { return !p.halla.buscando && len(p.halla.lista) == n && len(b.filas) == n }
	}
	hasta(t, listo(3))
	if got := filasDe(p); got != "*Página 1. Hoja 1 Vence el PLAZO de entrega; Página 2. Hoja 2 Vence el PLAZO de entrega; Página 3. Hoja 3 Vence el PLAZO de entrega" {
		t.Errorf("la lista dice %s", got)
	}
	marcar := func(rotulo string) {
		t.Helper()
		var casilla *casillaNativa
		todos(w.Content(), func(o fyne.CanvasObject) {
			if c, ok := o.(*casillaNativa); ok && c.Nombre == rotulo {
				casilla = c
			}
		})
		if casilla == nil {
			t.Fatalf("no está la casilla %q", rotulo)
		}
		casilla.AlPulsar()
	}
	marcar("Incluir comentarios")
	hasta(t, listo(4))
	marcar("Incluir marcadores")
	hasta(t, listo(5))
	marcar("Coincidir mayúsculas y minúsculas")
	hasta(t, listo(1))
	marcar("Coincidir mayúsculas y minúsculas")
	hasta(t, listo(5))
	quiero := "Página 1. Hoja 1 Vence el PLAZO de entrega; Página 2. Hoja 2 Vence el PLAZO de entrega; Página 2 · Comentario. ¿Qué plazo?; " +
		"Página 3. Hoja 3 Vence el PLAZO de entrega; *Página 3 · Índice. Plazos"
	filas := slices.Clone(b.filas)
	filas[4].AlPulsar()
	if got := filasDe(p); got != quiero || p.PaginaActual != 3 {
		t.Errorf("en la página %d, la lista dice\n%s\nquería\n%s", p.PaginaActual, got, quiero)
	}
	filas[2].AlPulsar()
	if m := p.marcasDe(p.Contenido.Paginas[1]); p.PaginaActual != 2 || !slices.ContainsFunc(m, func(m Marca) bool { return m.Clase == MarcaHallazgoActual && m.Rect[0] > 250 }) {
		t.Errorf("al ir al comentario se queda en la %d con %+v", p.PaginaActual, m)
	}
	if !slices.Equal(filas, b.filas) {
		t.Error("ir a uno rehace la lista: se pierde el foco")
	}
	if !strings.Contains(textoDe(w.Content()), "3 de 5") {
		t.Error("la cuenta no va por el que se mira")
	}
}

func TestLaListaVaPorTramos(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "nada"))
	p.panel.Abrir(PanelBuscar)
	b := p.panel.buscarP
	p.halla.consulta = "nada"
	for i := range 2*maxResultados + 5 {
		p.halla.lista = append(p.halla.lista, ZonaEncontrada{Pagina: 1, Texto: fmt.Sprint(i), Zonas: []Rect{{10, 10, 20, 20}}})
	}
	b.rehacer()
	if len(b.filas) != maxResultados || !b.filas[0].actual {
		t.Fatalf("salen %d", len(b.filas))
	}
	p.moverHallazgo(-1)
	if len(b.filas) != 5 || !b.filas[4].actual || !strings.HasSuffix(b.filas[4].Nombre, fmt.Sprint(2*maxResultados+4)) {
		t.Errorf("en el último tramo salen %d", len(b.filas))
	}
	b.filas[1].AlPulsar()
	if p.halla.cual != 2*maxResultados+1 {
		t.Errorf("va al %d", p.halla.cual)
	}
}

// Un marcador que no lleva a ninguna página no mueve nada; lo que hay antes de lo encontrado
// se acorta por una palabra, para que se vea en el primer renglón.
func TestUnMarcadorSinDestinoYLoDeAntes(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "nada"))
	p.IrA(3)
	cero := 0
	p.halla.lista = []ZonaEncontrada{{Pagina: -1, Marcador: &cero}}
	p.verHallazgo(true)
	if p.PaginaActual != 3 {
		t.Errorf("va a la %d", p.PaginaActual)
	}
	for antes, quiero := range map[string]string{
		"corto ": "corto X",
		"una frase bastante larga que va por aquí ": "…larga que va por aquí X",
		strings.Repeat("字", 40):                     "…" + strings.Repeat("字", letrasPorDelante) + "X",
	} {
		if got := nuevaFilaResultado("", ZonaEncontrada{Antes: antes, Texto: "X"}, 200, nil).parr.Texto; got != quiero {
			t.Errorf("%q se queda en %q", antes, got)
		}
	}
}
