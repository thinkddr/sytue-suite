// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func objetosDe(raiz fyne.CanvasObject) (objs []fyne.CanvasObject) {
	todos(raiz, func(o fyne.CanvasObject) { objs = append(objs, o) })
	return objs
}

// Los casos de testdata/visor.json, los mismos que pasa la web.
func TestLasHojasDelPoster(t *testing.T) {
	casos := leerCasosDelVisor(t)
	papeles := make([][2]float64, 0, len(papelesDePagina))
	for _, x := range papelesDePagina[:len(papelesDePagina)-2] {
		papeles = append(papeles, x.mide)
	}
	if !slices.Equal(papeles, casos.Constantes.Papeles) {
		t.Errorf("los papeles son %v; en la web, %v", papeles, casos.Constantes.Papeles)
	}
	for _, x := range papelesDePoster[:len(papelesDePoster)-1] {
		if !slices.Contains(papeles, x.mide) {
			t.Errorf("el póster ofrece un papel %v que no mide como en la web", x.mide)
		}
	}
	for _, x := range casos.Poster {
		columnas, filas, _ := motor.CuadriculaDePoster(x.Pagina[0], x.Pagina[1], motor.OpcionesPoster{Escala: x.Escala, Papel: x.Papel, Solape: x.Solape})
		if columnas*filas != x.Hojas {
			t.Errorf("%+v: %d hojas", x, columnas*filas)
		}
	}
}

func TestElPosterSaleConLoElegido(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	a := abrirElDeVista(t, p, DialogoRecomponer)
	r := nuevoDialogoRecomponer(a)
	r.cual = slices.IndexFunc(recomposiciones, func(x recomposicion) bool { return x.op == motor.PagePoster })
	a.pintar = r.vista
	a.rehacer()
	if dice := textoDe(a.cuerpo); !strings.Contains(dice, "Hojas: 24") || !strings.Contains(dice, p.t("pdf.recompose.flattens")) {
		t.Errorf("dice %q", dice)
	}
	r.paginas.entrada.PonerTexto("2")
	r.poster.escala.PonerTexto("9")
	pulsarDelPie(t, a)
	if len(d.nombres()) != 1 || !r.poster.escala.Invalida || r.poster.escala.Texto() != "10" {
		t.Fatalf("se manda con una escala de %q", r.poster.escala.Texto())
	}
	r.poster.escala.PonerTexto("150")
	if dice := textoDe(a.cuerpo); !strings.Contains(dice, "Hojas: 4") {
		t.Errorf("al 150 %% dice %q", dice)
	}
	// Mientras se escribe la escala, o si no se sabe cómo es la página, no se dice ninguna.
	r.poster.escala.PonerTexto("")
	if n := r.poster.hojas([]int{2}, p.Contenido); n != 0 {
		t.Errorf("sin escala, %d hojas", n)
	}
	r.poster.escala.PonerTexto("150")
	if n := r.poster.hojas([]int{2}, &Contenido{}); n != 0 {
		t.Errorf("de una página que no está, %d hojas", n)
	}
	// Con más solape hacen falta más; en un A3, menos.
	r.poster.solape.PonerTexto("30")
	r.poster.escala.PonerTexto("250")
	enA4 := textoDe(a.cuerpo)
	r.poster.papel = 1
	a.rehacer()
	if dice := textoDe(a.cuerpo); !strings.Contains(enA4, "Hojas: 9") || !strings.Contains(dice, "Hojas: 4") || selectorDe(t, a, p.t("pdf.poster.paper")).Valor() != "A3" {
		t.Errorf("dice %q y, en un A3, %q", enA4, dice)
	}
	r.poster.papel = 0
	r.poster.solape.PonerTexto("5")
	r.poster.escala.PonerTexto("150")
	c := r.cambio()
	rotulo := "Contrato · página {pagina} · fila {fila}, columna {columna}"
	if c.Campos["papel"] != "595.28,841.89" || c.Campos["marcas"] != "1" || c.Campos["rotulo"] != rotulo || c.Campos["anotaciones"] != "" {
		t.Errorf("manda %v", c.Campos)
	}
	pulsarDelPie(t, a)
	nombre, doc := guardadoCon(t, p, d, 2)
	if texto, _ := doc.TextoPlano(1); nombre != "Contrato (póster).pdf" || doc.NumPaginas() != 4 || !strings.Contains(texto, "Contrato · página 2 · fila 1, columna 2") {
		t.Errorf("%s, de %d: %q", nombre, doc.NumPaginas(), texto)
	}

	// Sin nada de lo que lleva puesto.
	r.poster.papel, r.poster.marcas, r.poster.rotulo, r.que.cual = len(papelesDePoster)-1, false, false, 1
	r.poster.solape.PonerTexto("0")
	c = r.cambio()
	if len(c.Campos) != 5 || c.Campos["solape"] != "0" || c.Campos["anotaciones"] != string(motor.SinComentarios) || c.Campos["paginas"] != "2" {
		t.Errorf("manda %v", c.Campos)
	}
	// El folleto y las varias por hoja también pueden ir sin comentarios.
	for _, op := range []string{"varias", "folleto"} {
		r.cual = slices.IndexFunc(recomposiciones, func(x recomposicion) bool { return x.op == op })
		if c = r.cambio(); c.Campos["anotaciones"] != string(motor.SinComentarios) {
			t.Errorf("%s manda %v", op, c.Campos)
		}
	}
}

func TestImprimirPaginasSinLosComentarios(t *testing.T) {
	doc, err := motor.LeerPDF(paginasDeTexto(3, "texto"))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := motor.AnadirAnotacionesPDF(doc, []motor.Anotacion{{Tipo: motor.AnotRectangulo, Rect: [4]float64{40, 40, 90, 90}, Pagina: 1}})
	if err != nil {
		t.Fatal(err)
	}
	var al []byte
	imprimirPDF = func(_ string, b []byte) error { al = b; return nil }
	antes := sinImpresion
	sinImpresion = func() bool { return false }
	defer func() { imprimirPDF, sinImpresion = ficheros.ImprimirDatos, antes }()
	p, _, w := abrirDeVerdad(t, datos)
	p.PaginaActual = 2
	p.barra.Elegir(PestOrganizar)
	for i, que := range []string{"El documento y los comentarios", "El documento sin comentarios"} {
		accionesDe(objetosDe(w.Content()))[p.t("pdf.print.some")][0].AlPulsar()
		s := selectorDe(t, p.dialogo, p.t("pdf.print.what"))
		if s.Opciones[i] != que {
			t.Fatalf("se ofrece %q", s.Opciones)
		}
		s.AlElegir(i)
		p.dialogo.rehacer()
		if s = selectorDe(t, p.dialogo, s.Rotulo); s.Valor() != que {
			t.Errorf("se ha elegido %q y se ve %q", que, s.Valor())
		}
		for _, o := range objetosDe(p.dialogo.cuerpo) {
			if e, ok := o.(*ui.Entrada); ok {
				e.PonerTexto("9")
				if !p.dialogo.botonAplicar.Inerte {
					t.Error("deja imprimir una página que no está")
				}
				e.PonerTexto("2")
			}
		}
		pulsarDelPie(t, p.dialogo)
		hasta(t, func() bool { return !p.Trabajando })
		if p.dialogo != nil {
			t.Fatal("el diálogo sigue abierto")
		}
		r, err := motor.LeerPDF(al)
		if err != nil {
			t.Fatal(err)
		}
		if got, hay := hojasDe(t, r), len(r.AnotacionesDelDocumento()) > 0; got != "2" || hay != (i == 0) {
			t.Errorf("%s: van las hojas %s, con comentarios %v", que, got, hay)
		}
	}
}
