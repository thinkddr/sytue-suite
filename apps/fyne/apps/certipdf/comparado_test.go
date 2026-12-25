// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Lo que dice el motor que cambia, puesto para la pantalla. Son los casos de
// `comparado.test.ts`: las dos tienen que decir lo mismo.

func enSitio(pagina int, zonas ...[4]float64) motor.SitioDelCambio {
	if len(zonas) == 0 {
		zonas = [][4]float64{{10, 700, 60, 712}}
	}
	return motor.SitioDelCambio{Pagina: pagina, Zonas: zonas}
}

func alLadoDe(texto string, sitios ...motor.SitioDelCambio) motor.LadoDelCambio {
	return motor.LadoDelCambio{Texto: texto, Sitios: sitios}
}

// deEjemplo: al segundo le han puesto una página en medio, y otra en blanco al final.
func deEjemplo() motor.ComparacionLado {
	return motor.ComparacionLado{
		PaginasA: 2, PaginasB: 4,
		Filas: []motor.FilaComparada{{A: 1, B: 1, Cambios: 2}, {B: 2, Nueva: true, Cambios: 1}, {A: 2, B: 3}, {B: 4, Nueva: true}},
		Cambios: []motor.CambioComparado{
			{Tipo: "texto", Hace: seCambia, A: alLadoDe("2025", enSitio(1)), B: alLadoDe("2026", enSitio(1))},
			{Tipo: "texto", Hace: seQuita, A: alLadoDe("sin recargo", enSitio(1)), B: alLadoDe("", enSitio(1, [4]float64{80, 700, 80, 712}))},
			{Tipo: "imagen", Hace: seAnade, B: alLadoDe("", enSitio(2))},
			{Tipo: "texto", Hace: seCambia, Adorno: true, A: alLadoDe("v1", enSitio(1), enSitio(2)), B: alLadoDe("v2", enSitio(1), enSitio(2), enSitio(3))},
		},
		SinTextoB: []int{2},
	}
}

// resumido es «filtro hace fila-fila» de cada cambio.
func resumido(k *cotejado) string {
	out := make([]string, len(k.cambios))
	for i, c := range k.cambios {
		out[i] = fmt.Sprintf("%s %s %d-%d", c.filtro, c.Hace, c.filas[0], c.filas[1])
	}
	return strings.Join(out, ", ")
}

func TestCadaCambioSabeSuFilaYCadaPaginaLoSuyo(t *testing.T) {
	k := cotejar(deEjemplo(), false)
	if got := resumido(k); got != "texto cambiado 0-0, texto quitado 0-0, imagen anadido -1-1, adorno cambiado 0-0, pagina anadido -1-3" {
		t.Error(got)
	}
	cuales := func(l ladoComparado, n int) (out []int) {
		for _, m := range k.enPagina[l][n] {
			out = append(out, m.cual)
		}
		return out
	}
	if a, b := cuales(elPrimero, 2), cuales(elSegundo, 2); !slices.Equal(a, []int{3}) || !slices.Equal(b, []int{2, 3}) {
		t.Errorf("en la página 2: %v y %v", a, b)
	}
	if got := k.cambios[3].paginas(elSegundo); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("lo del pie está en %v", got)
	}
}

func TestUnaPaginaEnBlancoQueEstaSoloEnUnoSeDiceEnSuOrden(t *testing.T) {
	texto := func(a, b int) motor.CambioComparado {
		return motor.CambioComparado{Tipo: "texto", Hace: seCambia, A: alLadoDe("x", enSitio(a)), B: alLadoDe("y", enSitio(b))}
	}
	r := deEjemplo()
	r.Filas = []motor.FilaComparada{{B: 1, Nueva: true}, {A: 1, B: 2}, {B: 3, Nueva: true}, {A: 2, B: 4}}
	r.Cambios = []motor.CambioComparado{texto(1, 2), texto(2, 4)}
	k := cotejar(r, false)
	if got := resumido(k); got != "pagina anadido -1-0, texto cambiado 1-1, pagina anadido -1-2, texto cambiado 3-3" {
		t.Error(got)
	}
	if s := k.cambios[0].B.Sitios; len(s) != 1 || s[0].Pagina != 1 {
		t.Errorf("su sitio es %v", s)
	}
	// Si lo que tiene ya se dice, no se repite; y si el texto ocupa más, no es una página nueva.
	r = deEjemplo()
	r.Filas = []motor.FilaComparada{{A: 1, B: 1}, {B: 2}, {B: 3, Nueva: true, Cambios: 1}}
	if got := len(cotejar(r, false).cambios); got != 4 {
		t.Errorf("salen %d cambios", got)
	}
}

func TestAlRevesLoAnadidoEsQuitado(t *testing.T) {
	r := deEjemplo()
	k := cotejar(r, true)
	if got := resumido(k); got != "texto cambiado 0-0, texto anadido 0-0, imagen quitado 1--1, adorno cambiado 0-0, pagina quitado 3--1" {
		t.Error(got)
	}
	if k.Filas[1] != (motor.FilaComparada{A: 2, Nueva: true, Cambios: 1}) || k.PaginasA != 4 || k.PaginasB != 2 || !slices.Equal(k.SinTextoA, []int{2}) || k.SinTextoB != nil {
		t.Errorf("no se han cambiado de sitio: %+v", k.ComparacionLado)
	}
	if c := k.cambios[0]; c.A.Texto != "2026" || c.B.Texto != "2025" {
		t.Errorf("dice %q → %q", c.A.Texto, c.B.Texto)
	}
	if r.Filas[1].A != 0 || r.Cambios[0].A.Texto != "2025" {
		t.Error("ha tocado lo que dijo el motor")
	}
}

func TestSeMiraDondeEstaLoQueSeDice(t *testing.T) {
	k := cotejar(deEjemplo(), false)
	if a, b, c := k.cambios[0].principal(), k.cambios[1].principal(), k.cambios[2].principal(); a != elSegundo || b != elPrimero || c != elSegundo {
		t.Errorf("%d %d %d", a, b, c)
	}
	// Una imagen que se quitó no tiene sitio en el otro.
	if cotejar(deEjemplo(), true).cambios[2].principal() != elPrimero {
		t.Error("lleva a donde no está")
	}
	soloAntes := cambioVisto{filas: [2]int{3, -1}}
	if soloAntes.Hace = seCambia; soloAntes.principal() != elPrimero {
		t.Error("lleva al que no tiene esa página")
	}
}

func TestLoMovidoDeUnaFilaAOtraEstaEnDos(t *testing.T) {
	r := deEjemplo()
	movido := motor.CambioComparado{Tipo: "texto", Hace: seMueve, A: alLadoDe("x", enSitio(1)), B: alLadoDe("x", enSitio(3))}
	igual := movido
	igual.B = alLadoDe("x", enSitio(1))
	r.Cambios = []motor.CambioComparado{movido, igual}
	k := cotejar(r, false)
	if !k.cambios[0].enDosFilas() || k.cambios[1].enDosFilas() || k.cambios[0].filtro != seMueve {
		t.Errorf("%s: %v %v", resumido(k), k.cambios[0].enDosFilas(), k.cambios[1].enDosFilas())
	}
}

func TestUnCambioEnUnaFrase(t *testing.T) {
	tr := NuevaPantalla(traductorES(t)).t
	for quiero, c := range map[string]motor.CambioComparado{
		"Cambiado: uno → dos":            {Tipo: "texto", Hace: seCambia, A: alLadoDe("uno"), B: alLadoDe("dos")},
		"Quitado: uno":                   {Tipo: "texto", Hace: seQuita, A: alLadoDe("uno")},
		"Movido: uno":                    {Tipo: "texto", Hace: seMueve, A: alLadoDe("uno"), B: alLadoDe("uno")},
		"Añadido · Encabezado y pie: v2": {Tipo: "texto", Hace: seAnade, Adorno: true, B: alLadoDe("v2")},
		"Cambiado · Campo: Importe: 7":   {Tipo: "campo", Hace: seCambia, Campo: "Importe", B: alLadoDe("7")},
		// El valor de uno de contraseña no llega.
		"Cambiado · Campo: Clave":      {Tipo: "campo", Hace: seCambia, Campo: "Clave"},
		"Añadido · Imagen":             {Tipo: "imagen", Hace: seAnade},
		"Añadido · Resaltado":          {Tipo: "comentario", Hace: seAnade, Clase: "Highlight"},
		"Cambiado · Dibujos y formato": {Tipo: "dibujo", Hace: seCambia},
	} {
		x := cambioVisto{CambioComparado: c}
		if got := x.enUnaFrase(tr); got != quiero {
			t.Errorf("%q; quiero %q", got, quiero)
		}
	}
	for alReves, quiero := range map[bool]string{false: "Página añadida", true: "Página quitada"} {
		k := cotejar(deEjemplo(), alReves)
		if got := k.cambios[len(k.cambios)-1].enUnaFrase(tr); got != quiero {
			t.Errorf("%q; quiero %q", got, quiero)
		}
	}
}

func TestLasParejasSePidenComoEstanLasFilas(t *testing.T) {
	for alReves, quiero := range map[bool]string{false: "1-1 0-2 2-3 0-4", true: "1-1 2-0 3-2 4-0"} {
		if got := parejasDe(cotejar(deEjemplo(), alReves).Filas); got != quiero {
			t.Errorf("%q; quiero %q", got, quiero)
		}
	}
}

func TestDondeCaeCadaFila(t *testing.T) {
	hoja, apaisada := Pagina{Ancho: 600, Alto: 800}, Pagina{Ancho: 1200, Alto: 600}
	paginas := [2][]Pagina{{hoja, hoja}, {hoja, apaisada, hoja, hoja}}
	const fijo = altoDelNombre + huecoDeFilas // 48
	m := medirFilas(deEjemplo().Filas, paginas, 300)
	if !slices.Equal(m.escalas, []float32{0.5, 0.25, 0.5, 0.5}) || !slices.Equal(m.cimas, []float32{0, 400 + fijo, 550 + 2*fijo, 950 + 3*fijo, 1350 + 4*fijo}) {
		t.Errorf("%+v", m)
	}
	// Las dos de una fila van a la misma escala, y la más ancha la llena.
	if juntas := medirFilas([]motor.FilaComparada{{A: 1, B: 2}}, paginas, 300); juntas.escalas[0] != 0.25 || juntas.alto() != 200+fijo {
		t.Errorf("juntas: %+v", juntas)
	}
	segunda := float32(400 + fijo)
	for _, c := range []struct {
		desde, hasta float32
		ini, fin     int
	}{{0, segunda, 0, 1}, {segunda, 550 + 2*fijo + 1, 1, 3}, {-200, 5000, 0, 4}, {9000, 9100, 3, 4}} {
		if ini, fin := m.entre(c.desde, c.hasta); ini != c.ini || fin != c.fin {
			t.Errorf("entre %g y %g: %d a %d", c.desde, c.hasta, ini, fin)
		}
	}
	// Un punto del documento es el mismo a otro tamaño, y el nombre mide siempre lo mismo.
	doble := medirFilas(deEjemplo().Filas, paginas, 600)
	q := m.puntoEn(segunda + altoDelNombre + 75)
	if q != (puntoQuieto{fila: 1, delNombre: altoDelNombre, puntos: 300}) {
		t.Errorf("%+v", q)
	}
	if got := doble.alturaDe(q); got != 800+fijo+altoDelNombre+150 {
		t.Errorf("al doble está en %g", got)
	}
	if got := doble.alturaDe(m.puntoEn(segunda + 15)); got != 800+fijo+15 {
		t.Errorf("en el nombre, en %g", got)
	}
	if got := (medidasComparadas{}).puntoEn(40); got != (puntoQuieto{}) {
		t.Errorf("sin filas: %+v", got)
	}
}

func TestLaCajaDeVariasZonasDesdeArriba(t *testing.T) {
	p := Pagina{Ancho: 600, Alto: 800, Caja: [4]float64{0, 0, 600, 800}}
	if got := cajaDeZonas(p, [][4]float64{{10, 700, 60, 712}, {200, 650, 240, 662}}); got != (CajaSVG{10, 88, 230, 62}) {
		t.Errorf("%+v", got)
	}
}
