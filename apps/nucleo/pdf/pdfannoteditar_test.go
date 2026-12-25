// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
)

var (
	rojoDeComentario = [3]float64{0.8, 0, 0}
	azulDeComentario = [3]float64{0, 0.2, 0.8}
)

func comentado(t *testing.T, d *PDFDoc, anots ...Anotacion) *PDFDoc {
	t.Helper()
	out, err := AnadirAnotacionesPDF(d, anots)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

func cambiado(t *testing.T, d *PDFDoc, cambios ...ComentarioCambiado) *PDFDoc {
	t.Helper()
	out, err := CambiarComentariosPDF(d, cambios)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// tintaDe es la caja, en la página, de lo que se ve de ese color, y cuántos puntos son.
func tintaDe(t *testing.T, d *PDFDoc, c [3]float64) (caja image.Rectangle, puntos int) {
	t.Helper()
	img := pintadaRGBA(t, d.buf)
	alto := img.Bounds().Dy()
	for y := range alto {
		for x := range img.Bounds().Dx() {
			p := img.RGBAAt(x, y)
			if math.Abs(float64(p.R)-255*c[0]) < 40 && math.Abs(float64(p.G)-255*c[1]) < 40 && math.Abs(float64(p.B)-255*c[2]) < 40 {
				caja = caja.Union(image.Rect(x, alto-y-1, x+1, alto-y))
				puntos++
			}
		}
	}
	return caja, puntos
}

// Lo que un comentario enseña sale de su diccionario, que es con lo que lo redibuja otro
// lector al editarlo. El texto libre llevaba en /C, que es el fondo, el color de la letra, y
// salía tapado; la flecha, hueca; y la cota, sin su medida.
func TestUnComentarioSeRedibujaIgual(t *testing.T) {
	t.Parallel()
	for nombre, a := range map[string]Anotacion{
		"texto libre": {Tipo: AnotTextoLibre, Rect: [4]float64{40, 60, 240, 100}, Texto: "Hola mundo"},
		"flecha":      {Tipo: AnotFlecha, Puntos: [][2]float64{{40, 60}, {200, 90}}},
		"cota":        {Tipo: AnotMedida, Etiqueta: "72,4 mm", Puntos: [][2]float64{{40, 60}, {200, 90}}},
		"rectángulo":  {Tipo: AnotRectangulo, Rect: [4]float64{40, 60, 240, 100}},
		"elipse":      {Tipo: AnotElipse, Rect: [4]float64{40, 60, 240, 100}, Grosor: 4},
		"lápiz":       {Tipo: AnotTinta, Trazos: [][][2]float64{{{40, 60}, {90, 120}, {200, 90}}}},
		"polígono":    {Tipo: AnotPoligono, Puntos: [][2]float64{{40, 60}, {90, 120}, {200, 90}}},
		"nota":        {Tipo: AnotNota, Rect: [4]float64{40, 60, 60, 80}, Texto: "x"},
		"resaltado":   {Tipo: AnotResaltado, Rect: [4]float64{40, 60, 240, 80}},
		"subrayado":   {Tipo: AnotSubrayado, Rect: [4]float64{40, 60, 240, 80}},
		"ondulado":    {Tipo: AnotOndulado, Rect: [4]float64{40, 60, 240, 80}},
	} {
		a.Color = rojoDeComentario
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), a)
		if caja, hay := tintaEn(pintada(t, d, 0), nil); !hay || caja[2]-caja[0] < 10 {
			t.Errorf("%s: se ve en %v", nombre, caja)
		}
		e := NuevoEnsambladorPDF()
		dict := copiaLlana(d.comentariosEnumerados()[0].dict)
		delete(dict, "AP")
		if !e.dibujarComentario(d, dict, dict, 0) {
			t.Fatalf("%s: no se redibuja", nombre)
		}
		otro := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), a)
		num := numDeRef(dict["AP"].(pdfDict)["N"])
		propia, _ := otro.resolver(otro.comentariosEnumerados()[0].dict["AP"].(pdfDict)["N"]).(*pdfStream)
		datos, err := otro.datosDeFlujo(propia)
		if err != nil || !bytes.Equal(datos, e.cuerpos[num-1].flujo) {
			t.Errorf("%s: creado %q\nredibujado %q", nombre, datos, e.cuerpos[num-1].flujo)
		}
		// La punta, rellena; la cota, partida en dos para lo que mide; y el texto, a cuatro
		// puntos de su caja, como siempre.
		for de, tiene := range map[string]string{"flecha": "h\nB\n", "cota": " l S\n", "texto libre": "\n44 85 Td"} {
			if veces := map[bool]int{true: 2, false: 1}[de == "cota"]; de == nombre && bytes.Count(datos, []byte(tiene)) != veces {
				t.Errorf("%s: %q no tiene %d veces %q", nombre, datos, veces, tiene)
			}
		}
	}
}

// Lo que mide una cota se lee del derecho la dibuje como la dibuje, y las rayas de una nota
// se ven sobre un color oscuro.
func TestLoEscritoEnUnComentarioSeLee(t *testing.T) {
	t.Parallel()
	cota := func(a, b [2]float64) *image.RGBA {
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotMedida, Etiqueta: "72,4 mm", Puntos: [][2]float64{a, b}, Color: rojoDeComentario})
		return pintadaRGBA(t, d.buf)
	}
	mismaHoja(t, "de derecha a izquierda", cota([2]float64{240, 90}, [2]float64{40, 60}), cota([2]float64{40, 60}, [2]float64{240, 90}))
	mismaHoja(t, "de arriba abajo", cota([2]float64{100, 250}, [2]float64{100, 50}), cota([2]float64{100, 50}, [2]float64{100, 250}))

	nota := pintadaRGBA(t, comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotNota, Rect: [4]float64{40, 60, 60, 80}, Texto: "x", Color: azulDeComentario}).buf)
	claros := 0
	for y := 300 - 78; y < 300-66; y++ {
		if nota.RGBAAt(50, y).R > 100 {
			claros++
		}
	}
	if claros < 2 {
		t.Errorf("%d rayas claras sobre azul", claros)
	}
}

// Los textos libres que se escribieron con el color de la letra en /C se redibujan bien.
func TestUnTextoLibreDeAntesNoSeTapa(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{40, 60, 240, 100}, Texto: "Hola mundo", Color: rojoDeComentario})
	viejo := d.comentariosEnumerados()[0].dict
	delete(viejo, "BS")
	viejo["C"] = colorPDF(rojoDeComentario)
	texto := "Hola a todos"
	// Los que ya se llevaron en XFDF, igual al traerlos.
	traido, _, err := ImportarComentariosPDF(paginaEnBlanco(t, "0 0 400 300", 0), []byte(`<xfdf xmlns="http://ns.adobe.com/xfdf/"><annots><freetext page="0" rect="40,60,240,100" color="#CC0000"><contents>Hola</contents><defaultappearance>0.8 0 0 rg /SytueAnotF 11 Tf</defaultappearance></freetext></annots></xfdf>`))
	if err != nil {
		t.Fatal(err)
	}
	if _, puntos := tintaDe(t, reabrir(t, traido), rojoDeComentario); puntos < 5 || puntos > 1500 {
		t.Errorf("traído, %d puntos rojos", puntos)
	}
	d = cambiado(t, d, ComentarioCambiado{Texto: &texto})
	if _, puntos := tintaDe(t, d, rojoDeComentario); puntos < 10 || puntos > 1500 {
		t.Errorf("%d puntos rojos: ni un bloque de 8000 ni nada", puntos)
	}
	if ad := d.comentariosEnumerados()[0].dict; ad["C"] != nil {
		t.Errorf("sigue diciendo que el fondo es %v", ad["C"])
	}
}

func TestMoverYEstirarComentarios(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 120, 60}, Color: rojoDeComentario, Texto: "caja", Autor: "Ana"},
		Anotacion{Tipo: AnotSello, Rect: [4]float64{20, 100, 120, 140}, Color: azulDeComentario, Etiqueta: "VISTO"},
		Anotacion{Tipo: AnotNota, Rect: [4]float64{200, 20, 220, 40}, Texto: "nota"},
		Anotacion{Tipo: AnotTinta, Trazos: [][][2]float64{{{300, 20}, {340, 60}}}, Color: [3]float64{0, 0.6, 0}},
	)
	dibujo := d.comentariosEnumerados()[0].dict["AP"].(pdfDict)["N"]
	m := cambiado(t, d, ComentarioCambiado{Indice: 0, Rect: &[4]float64{220, 120, 320, 160}})
	if !bytes.HasPrefix(m.buf, d.buf) {
		t.Error("no va anexado")
	}
	ad := m.comentariosEnumerados()[0].dict
	if ad["AP"].(pdfDict)["N"] != dibujo {
		t.Error("moverlo no toca su dibujo")
	}
	if m.loQueDice(ad) != "caja" || decodificarTextoPDF(ad["T"].(pdfString)) != "Ana" {
		t.Errorf("pierde lo que decía: %v", ad)
	}
	if caja, _ := tintaDe(t, m, rojoDeComentario); caja != image.Rect(220, 120, 320, 160) {
		t.Errorf("se ve en %v", caja)
	}

	m = cambiado(
		t, d,
		ComentarioCambiado{Indice: 0, Rect: &[4]float64{20, 20, 320, 90}},
		ComentarioCambiado{Indice: 1, Rect: &[4]float64{20, 100, 220, 180}},
		ComentarioCambiado{Indice: 2, Rect: &[4]float64{100, 200, 160, 280}},
		ComentarioCambiado{Indice: 3, Rect: &[4]float64{300, 100, 396, 196}},
	)
	leidas := m.AnotacionesDelDocumento()
	if leidas[2].Rect != [4]float64{100, 260, 120, 280} {
		t.Errorf("una nota no se estira: %v", leidas[2].Rect)
	}
	if caja, _ := tintaDe(t, m, rojoDeComentario); caja != image.Rect(20, 20, 320, 90) {
		t.Errorf("estirado se ve en %v", caja)
	}
	// Redibujado y no estirado: el trazo sigue siendo de 2 puntos por los cuatro lados.
	img := pintadaRGBA(t, m.buf)
	for _, p := range [][2]int{{170, 300 - 24}, {24, 300 - 50}} {
		if c := img.RGBAAt(p[0], p[1]); c.G < 200 {
			t.Errorf("a cuatro puntos del borde ya no hay trazo: %v es %v", p, c)
		}
	}
	if caja, _ := tintaDe(t, m, azulDeComentario); caja.Dx() < 180 || caja.Dy() < 70 {
		t.Errorf("el sello no se estira: %v", caja)
	}
	if caja, _ := tintaDe(t, m, [3]float64{0, 0.6, 0}); caja.Dx() < 80 || !caja.In(image.Rect(300, 100, 397, 197)) {
		t.Errorf("el lápiz: %v", caja)
	}

	resaltado := comentado(t, docDePrueba(t, "x"), Anotacion{Tipo: AnotResaltado, Rect: [4]float64{20, 20, 60, 30}})
	if _, err := CambiarComentariosPDF(resaltado, []ComentarioCambiado{{Rect: &[4]float64{0, 0, 40, 10}}}); err == nil {
		t.Error("un resaltado va con su texto")
	}
}

// Estirar una cota cambia lo que mide, con sus unidades y sus decimales.
func TestUnaCotaDiceLoQueMide(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{
		Tipo: AnotMedida, Etiqueta: "72,4 mm", Puntos: [][2]float64{{20, 50}, {120, 50}}, Color: rojoDeComentario,
	})
	m := cambiado(t, d, ComentarioCambiado{Puntos: [][2]float64{{20, 50}, {20, 250}}})
	leida := m.AnotacionesDelDocumento()[0]
	if leida.Texto != "144,8 mm" || len(leida.Puntos) != 2 || leida.Puntos[1] != [2]float64{20, 250} {
		t.Errorf("%+v", leida)
	}
	if got := textoDeTodasLasPaginas(t, m.buf)[0]; !strings.Contains(got, "144,8 mm") {
		t.Errorf("en la página pone %q", got)
	}
	if m = cambiado(t, m, ComentarioCambiado{Color: &azulDeComentario}); m.AnotacionesDelDocumento()[0].Texto != "144,8 mm" {
		t.Error("cambiar el color no cambia la medida")
	}
	if _, puntos := tintaDe(t, m, rojoDeComentario); puntos > 0 {
		t.Errorf("quedan %d puntos del color de antes", puntos)
	}
	for texto, quiero := range map[string]string{"1.234,50 m": "2469,00 m", "3 in": "6 in", "0.35": "0.70", "sin medir": "sin medir", "R 2,5 cm": "R 5,0 cm"} {
		if got := medidaPorEscala(texto, 2); got != quiero {
			t.Errorf("%q al doble es %q; quería %q", texto, got, quiero)
		}
	}
}

func TestCambiarTextoColorYGrosor(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{20, 200, 200, 240}, Texto: "borrador", Color: rojoDeComentario, Tamano: 18},
		Anotacion{Tipo: AnotFlecha, Puntos: [][2]float64{{20, 50}, {200, 50}}, Color: rojoDeComentario},
		Anotacion{Tipo: AnotNota, Rect: [4]float64{300, 20, 320, 40}, Texto: "una", Color: rojoDeComentario},
	)
	definitivo, otra := "definitivo", "línea 1\nlínea 2"
	m := cambiado(
		t, d,
		ComentarioCambiado{Indice: 0, Texto: &definitivo, Color: &azulDeComentario},
		ComentarioCambiado{Indice: 1, Color: &azulDeComentario, Grosor: 8},
		ComentarioCambiado{Indice: 2, Texto: &otra, Color: &azulDeComentario},
	)
	leidas := m.AnotacionesDelDocumento()
	for i, texto := range []string{definitivo, "", otra} {
		if leidas[i].Texto != texto || leidas[i].Color == nil || *leidas[i].Color != azulDeComentario {
			t.Errorf("%d: %+v", i, leidas[i])
		}
	}
	if leidas[1].Grosor != 8 {
		t.Errorf("grosor %v", leidas[1].Grosor)
	}
	if got := textoDeTodasLasPaginas(t, m.buf)[0]; !strings.Contains(got, definitivo) || strings.Contains(got, "borrador") {
		t.Errorf("en la página pone %q", got)
	}
	if _, puntos := tintaDe(t, m, rojoDeComentario); puntos > 0 {
		t.Errorf("quedan %d puntos del color de antes", puntos)
	}
	if tam, _ := interpretarDA(string(m.comentariosEnumerados()[0].dict["DA"].(pdfString))); tam != 18 {
		t.Errorf("la letra pasa a %v", tam)
	}
	vacio := " "
	for _, x := range []ComentarioCambiado{
		{Indice: 9, Texto: &otra},
		{Indice: 0, Texto: &vacio},
		{Indice: 0, Grosor: 3},
		{Indice: 1, Grosor: -1},
		{Indice: 1, Puntos: [][2]float64{{1, 1}}},
		{Indice: 1, Color: &[3]float64{2, 0, 0}},
		{Indice: 0, Rect: &[4]float64{10, 10, 5, 5}},
	} {
		if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{x}); err == nil {
			t.Errorf("%+v se da por bueno", x)
		}
	}
}

// El texto con formato de Acrobat (/RC) dice lo de antes: se va, y su tamaño y su color
// quedan.
func TestCambiarUnTextoConFormato(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", `<< /Type /Annot /Subtype /FreeText /Rect [20 20 180 60] /F 4 /DA (0 0 0 rg /Helv 12 Tf) /BS << /W 0 >>
/DS (font: 12pt Helvetica) /Contents (antes) /RC (<?xml version="1.0"?><body xmlns="http://www.w3.org/1999/xhtml" style="color:#0033CC;font-size:20pt"><p>antes</p></body>) >>`))
	if err != nil {
		t.Fatal(err)
	}
	despues := "después"
	ad := cambiado(t, d, ComentarioCambiado{Texto: &despues}).comentariosEnumerados()[0].dict
	if tam, c := interpretarDA(string(ad["DA"].(pdfString))); ad["RC"] != nil || ad["DS"] != nil || tam != 20 || c[2] != 0.8 {
		t.Errorf("queda %v", ad)
	}
}

func TestUnComentarioBloqueadoNoSeCambia(t *testing.T) {
	t.Parallel()
	texto := "x"
	for bandera, casos := range map[string]struct{ mover, escribir bool }{"4": {true, true}, "68": {false, false}, "132": {false, true}, "516": {true, false}} {
		d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F "+bandera+" >>"))
		if err != nil {
			t.Fatal(err)
		}
		_, mover := CambiarComentariosPDF(d, []ComentarioCambiado{{Rect: &[4]float64{30, 30, 90, 70}}})
		_, escribir := CambiarComentariosPDF(d, []ComentarioCambiado{{Texto: &texto}})
		if (mover == nil) != casos.mover || (escribir == nil) != casos.escribir {
			t.Errorf("/F %s: mover %v, escribir %v", bandera, mover, escribir)
		}
		if mover != nil && !errors.Is(mover, ErrComentarioBloqueado) {
			t.Errorf("/F %s: %v", bandera, mover)
		}
		if got := d.AnotacionesDelDocumento()[0].Bloqueado; got == casos.mover {
			t.Errorf("/F %s: bloqueado %v", bandera, got)
		}
	}
}

func TestEditarEnUnaPaginaGirada(t *testing.T) {
	t.Parallel()
	texto := "Conforme"
	editada := func(giro int) *image.RGBA {
		d := paginaEnBlanco(t, hojasGiradas[giro], giro)
		linea := enPagina(t, d, [4]float64{40, 40, 240, 40})
		d = comentado(
			t, d,
			Anotacion{Tipo: AnotTextoLibre, Rect: enPagina(t, d, [4]float64{40, 90, 240, 150}), Texto: "x", Color: azulDeComentario},
			Anotacion{Tipo: AnotNota, Rect: enPagina(t, d, [4]float64{300, 200, 320, 220}), Texto: "x", Color: rojoDeComentario},
			Anotacion{Tipo: AnotMedida, Etiqueta: "12,4 m", Color: rojoDeComentario, Puntos: [][2]float64{{linea[2], linea[3]}, {linea[0], linea[1]}}},
		)
		caja := enPagina(t, d, [4]float64{40, 90, 140, 180})
		d = cambiado(
			t, d,
			ComentarioCambiado{Indice: 0, Rect: &caja, Texto: &texto},
			ComentarioCambiado{Indice: 1, Color: &azulDeComentario},
			ComentarioCambiado{Indice: 2, Color: &azulDeComentario},
		)
		return pintadaRGBA(t, d.buf)
	}
	quiero := editada(0)
	for _, giro := range []int{90, 180, 270} {
		mismaHoja(t, "girada", editada(giro), quiero)
	}
}

// Lo que se guarda encima del original no rompe una firma sin preguntarlo. Borrar un
// comentario y quitar un adjunto la dejaban inválida, y responder, revisar o adjuntar
// rompían una certificación.
func TestGuardarEncimaNoRompeFirmasEnSilencio(t *testing.T) {
	t.Parallel()
	certPEM, clavePEM := identidadDePrueba(t)
	d := comentado(t, conDosCapas(t), Anotacion{Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "hola"})
	base, err := AdjuntarFicheroPDF(d, "a.txt", []byte("uno"), "")
	if err != nil {
		t.Fatal(err)
	}
	texto, titulo := "otro", "Título"
	operaciones := map[string]func(*PDFDoc) ([]byte, error){
		"anotar": func(d *PDFDoc) ([]byte, error) {
			return AnadirAnotacionesPDF(d, []Anotacion{{Tipo: AnotNota, Rect: [4]float64{50, 10, 70, 30}, Texto: "x"}})
		},
		"cambiar": func(d *PDFDoc) ([]byte, error) {
			return CambiarComentariosPDF(d, []ComentarioCambiado{{Texto: &texto}})
		},
		"borrar":    func(d *PDFDoc) ([]byte, error) { return BorrarAnotacionesPDF(d, []int{0}) },
		"responder": func(d *PDFDoc) ([]byte, error) { return ResponderAAnotacionPDF(d, 0, "sí", "Ana") },
		"marcar":    func(d *PDFDoc) ([]byte, error) { return MarcarComentarioPDF(d, 0, "Accepted", "Ana") },
		"enlazar": func(d *PDFDoc) ([]byte, error) {
			return CambiarEnlacesPDF(d, CambiosDeEnlaces{Poner: []EnlaceNuevo{{Rect: [4]float64{10, 10, 60, 20}, AdondeLleva: AdondeLleva{Destino: 0}}}})
		},
		"propiedades": func(d *PDFDoc) ([]byte, error) {
			out, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: &titulo})
			return out, err
		},
		"adjuntar": func(d *PDFDoc) ([]byte, error) { return AdjuntarFicheroPDF(d, "b.txt", []byte("dos"), "") },
		"adjuntar en la página": func(d *PDFDoc) ([]byte, error) {
			return AdjuntarFicheroEnPaginaPDF(d, "b.txt", []byte("dos"), "", AdjuntoEnPagina{X: 50, Y: 50})
		},
		"quitar adjunto": func(d *PDFDoc) ([]byte, error) { return QuitarAdjuntoPDF(d, "a.txt", 0) },
		"capas": func(d *PDFDoc) ([]byte, error) {
			return CambiarCapasPDF(d, []int{d.CapasDelDocumento()[1].ID})
		},
	}
	hechas := 0
	for permisos := range 4 {
		firmado, err := FirmarIncrementalPDF(reabrir(t, base), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana", Bloquear: permisos > 0, permisos: permisos})
		if err != nil {
			t.Fatal(err)
		}
		for nombre, hacer := range operaciones {
			out, err := hacer(reabrir(t, firmado))
			if err != nil {
				if !errors.Is(err, ErrInvalidaFirmas) {
					t.Errorf("/P %d, %s: %v", permisos, nombre, err)
				}
				// Con el sí de la persona, se hace.
				d := reabrir(t, firmado)
				d.PermitirInvalidarFirmas()
				if _, err := hacer(d); err != nil {
					t.Errorf("/P %d, %s con permiso: %v", permisos, nombre, err)
				}
				continue
			}
			hechas++
			f := reabrir(t, out).VerificarFirmas(OpcionesVerificacion{})
			if !bytes.HasPrefix(out, firmado) || len(f) != 1 || !f[0].Integra || permisos > 0 && f[0].Cambios.Alcance != AlcancePermitidos {
				t.Errorf("/P %d, %s: no pregunta y deja %+v", permisos, nombre, f)
			}
		}
	}
	if hechas != 9+0+0+6 {
		t.Errorf("se hacen %d sin preguntar", hechas)
	}
}

// Uno puesto después de firmar se cambia sin preguntar: nadie lo firmó.
func TestCambiarLoPuestoTrasLaFirma(t *testing.T) {
	t.Parallel()
	d := comentado(t, reabrir(t, firmadoConFormulario(t)), Anotacion{Tipo: AnotNota, Rect: [4]float64{50, 10, 70, 30}, Texto: "nueva"})
	i := len(d.AnotacionesDelDocumento()) - 1
	texto := "corregida"
	m := cambiado(t, d, ComentarioCambiado{Indice: i, Texto: &texto, Rect: &[4]float64{80, 40, 100, 60}})
	if f := m.VerificarFirmas(OpcionesVerificacion{}); !f[0].Integra || m.AnotacionesDelDocumento()[i].Texto != texto {
		t.Errorf("%+v", f[0])
	}
}

// Uno escrito dentro de la lista de la página no tiene número con el que saber si estaba
// firmado: se pregunta.
func TestCambiarUnoEscritoEnLaPagina(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F 4 /C [0.8 0 0] >>]"))
	if err != nil {
		t.Fatal(err)
	}
	caja, texto := [4]float64{100, 100, 160, 140}, "x"
	// Dos cambios del mismo en una llamada: vale lo de los dos.
	m := cambiado(t, d, ComentarioCambiado{Rect: &caja}, ComentarioCambiado{Texto: &texto})
	if a := m.AnotacionesDelDocumento()[0]; a.Rect != caja || a.Texto != texto {
		t.Errorf("%+v", a)
	}
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CambiarComentariosPDF(reabrir(t, firmado), []ComentarioCambiado{{Texto: &texto}}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("firmado, no pregunta: %v", err)
	}
}

// Borrar anexando se lleva la ventana emergente y las marcas de revisión, como al
// reescribir.
func TestBorrarEnUnFirmadoSeLlevaLoSuyo(t *testing.T) {
	t.Parallel()
	d := reabrir(t, firmadoConFormulario(t))
	habia := len(arrayResuelto(d, d.paginas[0].dict["Annots"]))
	d = comentado(t, d, Anotacion{Tipo: AnotNota, Rect: [4]float64{50, 10, 70, 30}, Texto: "nueva"})
	i := len(d.AnotacionesDelDocumento()) - 1
	out, err := MarcarComentarioPDF(d, i, "Accepted", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if out, err = BorrarAnotacionesPDF(reabrir(t, out), []int{i}); err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	if quedan := len(arrayResuelto(d, d.paginas[0].dict["Annots"])); quedan != habia || !d.VerificarFirmas(OpcionesVerificacion{})[0].Integra {
		t.Errorf("quedan %d anotaciones, había %d", quedan, habia)
	}
}

func conDosCapas(t *testing.T) *PDFDoc {
	t.Helper()
	return reabrir(t, pdfConCapas(t))
}

// Encender y apagar capas toca solo eso: antes se perdían el orden, los grupos y las
// bloqueadas, y la que mandaba /BaseState u otra regla volvía a esconderse.
func TestCambiarCapasConservaSuPanel(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R 6 0 R] /D << /BaseState /OFF /ON [5 0 R] /Order [(Plano) [5 0 R 6 0 R]] /RBGroups [[5 0 R 6 0 R]] /Locked [6 0 R]
/AS [<< /Event /View /Category [/View] /OCGs [6 0 R] >> << /Event /Print /Category [/Print] /OCGs [5 0 R] >>] >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /Type /OCG /Name (Cotas) >>`,
		`<< /Type /OCG /Name (Agua) /Usage << /View << /ViewState /OFF >> >> >>`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	out, err := CambiarCapasPDF(d, []int{6})
	if err != nil {
		t.Fatal(err)
	}
	m := reabrir(t, out)
	if c := m.CapasDelDocumento(); c[0].Visible || !c[1].Visible || !bytes.HasPrefix(out, d.buf) {
		t.Errorf("%+v", c)
	}
	raiz, _ := m.resolver(m.trailer["Root"]).(pdfDict)
	def := raiz["OCProperties"].(pdfDict)["D"].(pdfDict)
	if orden := def["Order"].(pdfArray); len(orden) != 2 || def["RBGroups"] == nil || def["Locked"] == nil || len(def["AS"].(pdfArray)) != 1 {
		t.Errorf("queda %v", def)
	}
}

// Un comentario se queda donde se ve aunque sus puntos digan otro sitio.
func TestRedibujarDondeSeVe(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", `<< /Type /Annot /Subtype /Ink /Rect [20 20 120 70] /F 4 /C [0.8 0 0] /BS << /W 2 >> /InkList [[500 700 600 740]] /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [500 700 600 750] /Length 41 >>\nstream\n0.8 0 0 RG 2 w 500 700 m 600 740 l S      \nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	color := azulDeComentario
	caja, _ := tintaDe(t, cambiado(t, d, ComentarioCambiado{Color: &color}), color)
	if caja.Dx() < 75 || !caja.In(image.Rect(18, 18, 123, 73)) {
		t.Errorf("salta a %v", caja)
	}
}

// Vista Previa no dice en el diccionario ni el color ni el tamaño: están en su dibujo.
// Redibujado, el texto sigue como se veía y sin un borde que no tenía.
func TestElEstiloDeUnTextoSaleDeSuDibujo(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", `<< /Type /Annot /Subtype /FreeText /Rect [20 20 180 60] /F 4 /DA (//Helvetica 12 Tf 0 g) /Contents (antes) /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 320 80] /Resources << /Font << /F << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> /Length 57 >>\nstream\n0 0.2 0.8 rg BT /F 2 Tf 20 0 0 20 10 10 Tm (antes) Tj ET \nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	if c := d.AnotacionesDelDocumento()[0].Color; c == nil || *c != azulDeComentario {
		t.Errorf("se lee del color %v", c)
	}
	if ad := cambiado(t, d, ComentarioCambiado{Rect: &[4]float64{30, 30, 190, 70}}).comentariosEnumerados()[0].dict; string(ad["DA"].(pdfString)) != "//Helvetica 12 Tf 0 g" || ad["BS"] != nil {
		t.Errorf("moverlo cambia más cosas: %v", ad)
	}
	despues := "después"
	ad := cambiado(t, d, ComentarioCambiado{Texto: &despues}).comentariosEnumerados()[0].dict
	// Cuarenta puntos en una caja el doble de la suya: se ve de veinte.
	if tam, c := interpretarDA(string(ad["DA"].(pdfString))); tam != 20 || c != azulDeComentario {
		t.Errorf("queda %s", ad["DA"])
	}
	if bs, _ := ad["BS"].(pdfDict); bs == nil || comoReal(bs["W"]) != 0 {
		t.Errorf("le sale un borde: %v", ad["BS"])
	}
}

// Un texto en una escritura que no se sabe escribir no se queda sin letras: no se cambia, y
// al estirarlo sigue su dibujo.
func TestUnTextoQueNoSeSabeEscribir(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", `<< /Type /Annot /Subtype /FreeText /Rect [20 20 180 60] /F 4 /DA (0 g /Helv 12 Tf) /Contents (\376\377N\026u\114) /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 160 40] /Length 20 >>\nstream\n0 g 10 10 50 20 re f\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []ComentarioCambiado{{Color: &rojoDeComentario}, {Texto: new(string("你好"))}} {
		if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{x}); !errors.Is(err, ErrLetraSinSustituto) {
			t.Errorf("%+v: %v", x, err)
		}
	}
	if _, err := AnadirAnotacionesPDF(d, []Anotacion{{Tipo: AnotTextoLibre, Rect: [4]float64{20, 20, 80, 40}, Texto: "你好"}}); !errors.Is(err, ErrLetraSinSustituto) {
		t.Errorf("al ponerlo: %v", err)
	}
	dibujo := d.comentariosEnumerados()[0].dict["AP"].(pdfDict)["N"]
	m := cambiado(t, d, ComentarioCambiado{Rect: &[4]float64{20, 20, 340, 100}})
	if ad := m.comentariosEnumerados()[0].dict; ad["AP"].(pdfDict)["N"] != dibujo {
		t.Error("al estirarlo pierde su dibujo")
	}
}

// gruposDe dice de cada comentario con quién va, y con «r» si es que le contesta.
func gruposDe(d *PDFDoc) string {
	var b strings.Builder
	for _, a := range d.AnotacionesDelDocumento() {
		switch {
		case a.RespuestaA == nil:
			b.WriteString("- ")
		case a.Grupo:
			fmt.Fprintf(&b, "%d ", *a.RespuestaA)
		default:
			fmt.Fprintf(&b, "r%d ", *a.RespuestaA)
		}
	}
	return strings.TrimSpace(b.String())
}

func enGrupo(indice, con int) ComentarioCambiado {
	return ComentarioCambiado{Indice: indice, Grupo: &con}
}

func TestAgruparYDesagruparComentarios(t *testing.T) {
	t.Parallel()
	cuadro := func(x float64) Anotacion {
		return Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{x, 20, x + 30, 50}, Color: azulDeComentario}
	}
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), cuadro(20), cuadro(60), cuadro(100), cuadro(140))
	antes := pintadaRGBA(t, d.buf)
	d = cambiado(t, d, enGrupo(0, 1), enGrupo(2, 1))
	if g := gruposDe(d); g != "1 - 1 -" {
		t.Fatalf("van %q", g)
	}
	if !bytes.Equal(pintadaRGBA(t, d.buf).Pix, antes.Pix) {
		t.Error("agrupar cambia lo que se ve")
	}
	// Con otro más, y el principal pasa a ser él: los que iban con el de antes van con el nuevo.
	d = cambiado(t, d, enGrupo(0, 3), enGrupo(1, 3), enGrupo(2, 3))
	if g := gruposDe(d); g != "3 3 3 -" {
		t.Fatalf("van %q", g)
	}
	out, err := ResponderAAnotacionPDF(d, 1, "vale", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	if r := d.comentariosParaResumir(); len(r) != 1 || len(r[0].respuestas) != 1 || r[0].respuestas[0].hondo != 1 {
		t.Errorf("el resumen dice %+v", r)
	}
	m := cambiado(t, d, enGrupo(0, -1), enGrupo(1, -1), enGrupo(2, -1), enGrupo(3, -1))
	if g := gruposDe(m); g != "- - - - r1" {
		t.Errorf("sueltos van %q", g)
	}
	if ad := m.comentariosEnumerados()[0].dict; ad["RT"] != nil || ad["IRT"] != nil {
		t.Errorf("queda %v", ad)
	}
	for nombre, c := range map[string][]ComentarioCambiado{
		"consigo":                    {enGrupo(3, 3)},
		"con uno que no hay":         {enGrupo(3, 5)},
		"con uno que ya va con otro": {enGrupo(3, 0)},
		"una respuesta":              {enGrupo(4, 3)},
		"con una respuesta":          {enGrupo(3, 4)},
		"en redondo":                 {enGrupo(0, -1), enGrupo(3, 0), enGrupo(0, 3)},
	} {
		if _, err := CambiarComentariosPDF(d, c); err == nil {
			t.Errorf("se agrupa %s", nombre)
		}
	}
	otra := cuadro(20)
	otra.Pagina = 1
	if _, err := CambiarComentariosPDF(comentado(t, paginasDePrueba(t, 2), cuadro(20), otra), []ComentarioCambiado{enGrupo(0, 1)}); err == nil {
		t.Error("se agrupan de dos páginas")
	}
}

// A uno escrito dentro de la lista de la página no se le puede apuntar: pasa a ser un objeto. Si
// ya estaba firmado, eso es cambiarlo.
func TestAgruparConUnoEscritoEnLaPagina(t *testing.T) {
	t.Parallel()
	uno := "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F 4 /C [0.8 0 0] >>"
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots ["+uno+uno+"]"))
	if err != nil {
		t.Fatal(err)
	}
	verde := [3]float64{0, 0.6, 0}
	m := cambiado(t, d, enGrupo(1, 0), ComentarioCambiado{Color: &verde})
	if g := gruposDe(m); g != "- 0" {
		t.Errorf("van %q", g)
	}
	if a := m.AnotacionesDelDocumento(); a[0].Color == nil || *a[0].Color != verde || *a[1].Color == verde {
		t.Errorf("%+v", a)
	}
	// Y uno que es un objeto propio, con el que está escrito en la página.
	m, err = LeerPDF(pdfConContenido(t, "", "/Annots ["+uno+" 5 0 R]", uno))
	if err != nil {
		t.Fatal(err)
	}
	if g := gruposDe(cambiado(t, m, enGrupo(1, 0))); g != "- 0" {
		t.Errorf("van %q", g)
	}
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	f := comentado(t, reabrir(t, firmado), Anotacion{Tipo: AnotNota, Rect: [4]float64{50, 10, 70, 30}, Texto: "nueva"})
	i := slices.IndexFunc(f.AnotacionesDelDocumento(), func(a AnotacionLeida) bool { return a.Texto == "nueva" })
	if _, err := CambiarComentariosPDF(f, []ComentarioCambiado{enGrupo(i, 0)}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("firmado, no pregunta: %v", err)
	}
}

func TestLosBloqueadosNoSeAgrupan(t *testing.T) {
	t.Parallel()
	uno := "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F "
	for bandera, vale := range map[string]bool{"4": true, "68": false, "132": false, "516": true} {
		d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R 6 0 R]", uno+bandera+" >>", uno+"4 >>"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{enGrupo(0, 1)}); (err == nil) != vale {
			t.Errorf("/F %s: %v", bandera, err)
		}
	}
}

// Dos que se apuntan uno a otro: uno abre el hilo, o no se vería ninguno. Y el que dice ir en
// grupo con uno que no está va solo.
func TestLosQueSeApuntanEnRedondo(t *testing.T) {
	t.Parallel()
	uno := "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F 4 /RT /Group /IRT "
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R]",
		uno+"6 0 R >>", uno+"7 0 R >>", uno+"6 0 R >>", uno+"99 0 R >>", uno+"9 0 R >>"))
	if err != nil {
		t.Fatal(err)
	}
	if g := gruposDe(d); g != "1 - 1 - -" {
		t.Errorf("van %q", g)
	}
	for i, a := range d.AnotacionesDelDocumento() {
		if a.Grupo != (a.RespuestaA != nil) {
			t.Errorf("%d: %+v", i, a)
		}
	}
	if r := d.comentariosParaResumir(); len(r) != 3 {
		t.Errorf("el resumen cuenta %d", len(r))
	}
}
