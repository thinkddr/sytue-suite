// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"math"
	"strings"
	"testing"
)

func lienzoDePrueba() *Doc {
	d := Nuevo(Opciones{Titulo: "Lienzo"})
	d.Pagina(Folio{Ancho: 200, Alto: 100}, false)
	return d
}

// TestElEnlaceGiraConSuGrupo: el rectángulo de una anotación va en coordenadas de la página, que no
// sabe de transformaciones.
func TestElEnlaceGiraConSuGrupo(t *testing.T) {
	d := lienzoDePrueba()
	d.Grupo(Grupo{Matriz: Matriz{0, -1, 1, 0, 0, 0}.Sobre(100, 50), Opacidad: 1}, func() { // 90° en sentido horario
		d.Enlazar("https://sytue.eu", "Sytue", 80, 60, 40, 20)
	})
	if len(d.cur.anots) != 1 {
		t.Fatal("no hay enlace")
	}
	for i, quiero := range [4]float64{90, 30, 110, 70} {
		if r := d.cur.anots[0].rect; math.Abs(r[i]-quiero) > 1e-9 {
			t.Fatalf("el enlace ocupa %v", r)
		}
	}
	d.Grupo(Grupo{Opacidad: 1}, func() {
		d.Adorno(func() { d.Enlazar("https://sytue.eu", "Sytue", 0, 10, 10, 10) })
		d.Enlazar("javascript:alert(1)", "x", 0, 10, 10, 10)
	})
	if len(d.cur.anots) != 1 {
		t.Error("un adorno o una dirección que no es de la web llevan enlace")
	}
}

// TestLaOpacidadDeUnGrupoSeMultiplica: con la del grupo de fuera y con la de lo que se pinta.
func TestLaOpacidadDeUnGrupoSeMultiplica(t *testing.T) {
	d := lienzoDePrueba()
	if d.Estado(1, 1) != "" {
		t.Error("lo opaco no necesita estado")
	}
	d.Grupo(Grupo{Opacidad: 0.5}, func() {
		d.Grupo(Grupo{Opacidad: 0.5}, func() { d.Estado(0.4, 1) })
	})
	if d.Estado(1, 1) != "" {
		t.Error("la opacidad se queda puesta fuera del grupo")
	}
	if got := strings.Join(d.estados, " "); got != "<< /ca 0.500 /CA 0.500 >> << /ca 0.250 /CA 0.250 >> << /ca 0.100 /CA 0.250 >>" {
		t.Errorf("estados = %s", got)
	}
}

func parrafoDePrueba(texto string) BloqueCuadro {
	return BloqueCuadro{Parrafo: Parrafo{Fragmentos: []Fragmento{{Texto: texto}}, Tam: 10}, Interlinea: 1.2}
}

// TestUnaLineaMideSuInterlineado: el alto es el cuerpo por el interlineado, el de su tramo más grande
// si lo hay, y los márgenes de dos párrafos seguidos se funden.
func TestUnaLineaMideSuInterlineado(t *testing.T) {
	d := lienzoDePrueba()
	uno := parrafoDePrueba("Uno")
	uno.Despues = 6
	dos := parrafoDePrueba("Dos")
	dos.Antes = 4
	grande := parrafoDePrueba("Tres")
	grande.Fragmentos[0].Tam = 20
	for _, c := range []struct {
		que    string
		bs     []BloqueCuadro
		quiero float64
	}{
		{"una línea", []BloqueCuadro{parrafoDePrueba("Uno")}, 12},
		{"dos párrafos", []BloqueCuadro{uno, dos}, 12 + 6 + 12},
		{"una vacía", []BloqueCuadro{parrafoDePrueba("")}, 12},
		{"dos con un salto", []BloqueCuadro{parrafoDePrueba("Uno\nDos")}, 24},
	} {
		if got := d.colocar(d.raiz, c.bs, 0, 100).alto; math.Abs(got-c.quiero) > 1e-6 {
			t.Errorf("%s mide %v y son %v", c.que, got, c.quiero)
		}
	}
	if got := d.colocar(d.raiz, []BloqueCuadro{grande}, 0, 100).alto; got < 24 || got > 26 {
		t.Errorf("con un tramo del doble mide %v", got)
	}
}

// TestJustificarLlegaAlBorde: lo que sobra de una línea se reparte entre sus espacios.
func TestJustificarLlegaAlBorde(t *testing.T) {
	d := lienzoDePrueba()
	l := d.romper(d.piezas([]Fragmento{{Texto: "tres palabras cortas"}}, 10, d.raiz), 10, 500)[0]
	j := l.justificada(30)
	total := 0.0
	for _, p := range j.piezas {
		total += p.ancho + p.extra
	}
	if math.Abs(total-l.ancho-30) > 1e-9 {
		t.Errorf("la línea crece %v", total-l.ancho)
	}
}

// TestLaTablaFundeSusBordes: el lado que comparten dos celdas sale una vez, con el más grueso, y la
// celda de varias filas estira la última.
func TestLaTablaFundeSusBordes(t *testing.T) {
	d := lienzoDePrueba()
	fino, grueso := Borde{Grosor: 1, Color: "000000", Opacidad: 1}, Borde{Grosor: 3, Color: "FF0000", Opacidad: 1}
	celda := func(texto string, der Borde) CeldaCuadro {
		return CeldaCuadro{Bloques: []BloqueCuadro{parrafoDePrueba(texto)}, Bordes: [4]Borde{fino, der, fino, fino}}
	}
	alta := celda("a\nb\nc", grueso)
	alta.RowSpan = 2
	c := d.colocarTabla(d.raiz, &TablaCuadro{Columnas: []float64{1, 1}, Filas: [][]CeldaCuadro{
		{alta, celda("d", fino)}, {{Cubierta: true}, celda("e", fino)},
	}}, 0, 100)
	if math.Abs(c.alto-(3*12+1)) > 1e-6 {
		t.Errorf("la tabla mide %v", c.alto)
	}
	c.pintar(100)
	out := d.cur.contenido.String()
	// 3 rayas horizontales de 2 tramos, menos el que tapa la celda alta, y 3 verticales de 2.
	if n := strings.Count(out, " l S Q"); n != 3*2-1+3*2 {
		t.Errorf("salen %d tramos de borde", n)
	}
	if n := strings.Count(out, "1.000 0.000 0.000 RG 3.00 w 50.00 "); n != 2 {
		t.Errorf("el borde grueso sale en %d tramos y son 2:\n%s", n, out)
	}
}
