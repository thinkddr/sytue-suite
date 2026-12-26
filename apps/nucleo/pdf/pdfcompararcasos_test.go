// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Qué comentario es cuál cuando hay varios, y en qué se nota que ha cambiado.
func TestCompararQueComentarioEsCual(t *testing.T) {
	t.Parallel()
	texto := func(raiz string) string { return lineas("F1", 10, 50, 600, 12, palabrasSueltas(raiz, 8)...) }
	base := variasHojas(t, texto("uno"), texto("dos"))
	con := func(d *PDFDoc, as ...Anotacion) *PDFDoc {
		datos, err := AnadirAnotacionesPDF(d, as)
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	nota := func(pagina int, x float64, dice string, cambia func(*Anotacion)) Anotacion {
		a := Anotacion{Pagina: pagina, Tipo: AnotRectangulo, Rect: [4]float64{x, 100, x + 100, 200}, Color: [3]float64{1, 0, 0}, Grosor: 2, Opacidad: 1, Texto: dice, Autor: "Ana"}
		if cambia != nil {
			cambia(&a)
		}
		return a
	}
	original := con(base, nota(1, 100, "", nil))
	for nombre, c := range map[string]struct {
		b    *PDFDoc
		sale string
	}{
		"más gruesa":              {con(base, nota(1, 100, "", func(a *Anotacion) { a.Grosor = 5 })), "1-1 2-2(1) | comentario cambiado Square"},
		"de otra persona":         {con(base, nota(1, 100, "", func(a *Anotacion) { a.Autor = "Eva" })), "1-1 2-2(1) | comentario cambiado Square"},
		"corrida un poco":         {con(base, nota(1, 110, "", nil)), "1-1 2-2(1) | comentario cambiado Square"},
		"muy corrida y sin texto": {con(base, nota(1, 180, "", nil)), "1-1 2-2(2) | comentario quitado Square | comentario anadido Square"},
		"de otra clase":           {con(base, nota(1, 100, "", func(a *Anotacion) { a.Tipo = AnotElipse })), "1-1 2-2(2) | comentario quitado Square | comentario anadido Circle"},
		"en otra página":          {con(base, nota(0, 100, "", nil)), "1-1 2-2"},
	} {
		if s := resumenDe(ladoALado(t, original, c.b)); s != c.sale {
			t.Errorf("%s: sale\n%s\ny se esperaba\n%s", nombre, s, c.sale)
		}
	}
	// Dos en el mismo sitio: cada una con la suya, en el orden que estén.
	sale(t, con(base, nota(1, 100, "Uno", nil), nota(1, 100, "Dos", nil)), con(base, nota(1, 100, "Dos", nil), nota(1, 100, "Uno", nil)), "1-1 2-2")
	// La que sigue en su página gana a la que dice lo mismo en otra.
	c := ladoALado(t, con(base, nota(0, 100, "Ver", nil), nota(1, 100, "Ver", nil)), con(base, nota(1, 100, "Ver", nil)))
	if s := resumenDe(c); s != "1-1(1) 2-2 | comentario quitado Square «Ver»→«»" {
		t.Error(s)
	}
}

// Los que se rellenan; una firma o un pulsador no llevan un valor que comparar.
func TestCompararQueCamposCuentan(t *testing.T) {
	t.Parallel()
	doc := func(cs ...CampoNuevo) *PDFDoc {
		datos, err := AnadirCamposPDF(variasHojas(t, "", ""), cs)
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	nombre := CampoNuevo{Tipo: CampoTexto, Nombre: "nombre", Rect: [4]float64{50, 700, 250, 720}, Valor: "Ana"}
	blanco := CampoNuevo{Tipo: CampoTexto, Nombre: "nota", Rect: [4]float64{50, 660, 250, 680}}
	firma := CampoNuevo{Tipo: CampoFirma, Nombre: "firma", Rect: [4]float64{50, 500, 250, 550}}
	casilla := CampoNuevo{Tipo: CampoCasilla, Nombre: "acepta", Rect: [4]float64{50, 640, 70, 660}}
	marcada := casilla
	marcada.Valor = "si"
	clave := CampoNuevo{Tipo: CampoTexto, Nombre: "clave", Rect: [4]float64{50, 600, 250, 620}, Valor: "secreta", Contrasena: true}
	for como, c := range map[string]struct {
		a, b []CampoNuevo
		sale string
	}{
		"una casilla":              {[]CampoNuevo{nombre, casilla}, []CampoNuevo{nombre, marcada}, "1-1(1) 2-2 | campo anadido acepta «»→«Yes»"},
		"una firma vacía":          {[]CampoNuevo{nombre, firma}, []CampoNuevo{nombre}, "1-1 2-2"},
		"uno que se quita":         {[]CampoNuevo{nombre, blanco}, []CampoNuevo{blanco}, "1-1(1) 2-2 | campo quitado nombre «Ana»→«»"},
		"uno que se pone":          {[]CampoNuevo{nombre}, []CampoNuevo{nombre, blanco}, "1-1(1) 2-2 | campo anadido nota"},
		"el único":                 {[]CampoNuevo{nombre}, []CampoNuevo{firma}, "1-1(1) 2-2 | campo quitado nombre «Ana»→«»"},
		"una contraseña que falta": {[]CampoNuevo{nombre, clave}, []CampoNuevo{nombre}, "1-1(1) 2-2 | campo quitado clave"},
	} {
		if s := resumenDe(ladoALado(t, doc(c.a...), doc(c.b...))); s != c.sale {
			t.Errorf("%s: sale\n%s\ny se esperaba\n%s", como, s, c.sale)
		}
	}
	// En la segunda página, el cambio es de la segunda.
	nombre.Pagina = 1
	otro := nombre
	otro.Valor = "Eva"
	c := sale(t, doc(nombre), doc(otro), "1-1 2-2(1) | campo cambiado nombre «Ana»→«Eva»")
	if s := c.Cambios[0].B.Sitios; len(s) != 1 || s[0].Pagina != 2 || !cajasIguales(s[0].Zonas[0], nombre.Rect) {
		t.Errorf("sitios %+v", s)
	}
}

// Un formulario y el mismo aplanado dicen lo mismo, aunque en uno sean campos y en el otro texto.
func TestCompararUnFormularioAplanado(t *testing.T) {
	t.Parallel()
	igual := func([]CampoNuevo) {}
	campos := func(cambia func([]CampoNuevo)) *PDFDoc {
		cs := []CampoNuevo{
			{Tipo: CampoTexto, Nombre: "nombre", Rect: [4]float64{100, 700, 280, 720}, Valor: "Ana María Ruiz"},
			{Tipo: CampoTexto, Nombre: "ciudad", Rect: [4]float64{350, 700, 500, 720}, Valor: "Soria"},
			{Tipo: CampoTexto, Nombre: "nota", Rect: [4]float64{50, 660, 250, 680}},
			{Tipo: CampoCasilla, Nombre: "acepta", Rect: [4]float64{50, 620, 70, 640}, Valor: "si"},
			{Tipo: CampoCasilla, Nombre: "copia", Rect: [4]float64{90, 620, 110, 640}},
			{Tipo: CampoOpcion, Nombre: "pago", Opcion: "mes", Rect: [4]float64{130, 620, 150, 640}, Valor: "mes"},
			{Tipo: CampoOpcion, Nombre: "pago", Opcion: "año", Rect: [4]float64{170, 620, 190, 640}},
			{Tipo: CampoLista, Nombre: "pisos", Rect: [4]float64{300, 600, 400, 660}, Opciones: []string{"Bajo", "Primero", "Segundo"}, Valor: "Primero"},
			{Tipo: CampoTexto, Nombre: "fila", Rect: [4]float64{50, 560, 250, 580}, Valor: "La renta"},
			// Lo que se ve en estos no es su valor.
			{Tipo: CampoTexto, Nombre: "importe", Rect: [4]float64{300, 560, 400, 580}, Valor: "1234.5", Formato: &FormatoPuesto{Clase: "numero", Decimales: 2, Moneda: "€"}},
			{Tipo: CampoTexto, Nombre: "clave", Rect: [4]float64{420, 560, 540, 580}, Valor: "secreto", Contrasena: true},
			{Tipo: CampoTexto, Nombre: "apellido", Rect: [4]float64{300, 530, 340, 550}, Valor: "Fernández de Velasco"},
			{Tipo: CampoTexto, Nombre: "hebreo", Rect: [4]float64{420, 530, 540, 550}, Valor: "שלום לכולם"},
			{Tipo: CampoBoton, Nombre: "envia", Rect: [4]float64{50, 530, 150, 550}, Etiqueta: "Enviar la solicitud"},
			{Tipo: CampoFirma, Nombre: "firma", Rect: [4]float64{170, 530, 270, 550}},
		}
		cambia(cs)
		hoja := lineas("F1", 10, 50, 706, 12, "Nombre:") + lineas("F1", 10, 300, 706, 12, "Ciudad:") +
			lineas("F1", 10, 60, 666, 12, "............") + lineas("F1", 10, 50, 500, 12, "La renta mensual asciende a mil doscientos euros", "y se paga por adelantado")
		datos, err := AnadirCamposPDF(variasHojas(t, hoja), cs)
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	aplanado := func(cambia func([]CampoNuevo)) *PDFDoc {
		datos, err := AplanarFormularioPDF(campos(cambia))
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	for como, c := range map[string]struct {
		cambia      func([]CampoNuevo)
		ida, vuelta string
	}{
		"igual":              {igual, "1-1", "1-1"},
		"sin una marca":      {func(cs []CampoNuevo) { cs[3].Valor = "" }, "1-1(1) | campo quitado acepta «Yes»→«»", "1-1(1) | campo anadido acepta «»→«Yes»"},
		"con una marca más":  {func(cs []CampoNuevo) { cs[4].Valor = "si" }, "1-1(1) | campo quitado copia", "1-1(1) | campo anadido copia"},
		"con la otra opción": {func(cs []CampoNuevo) { cs[5].Valor, cs[6].Valor = "", "año" }, "1-1(1) | campo quitado pago «mes»→«»", "1-1(1) | campo anadido pago «»→«mes»"},
		"con otro texto": {
			func(cs []CampoNuevo) { cs[1].Valor = "Burgos" },
			"1-1(2) | texto anadido «»→«Burgos» | campo quitado ciudad «Soria»→«»", "1-1(2) | texto quitado «Burgos»→«» | campo anadido ciudad «»→«Soria»",
		},
	} {
		if s := resumenDe(ladoALado(t, campos(igual), aplanado(c.cambia))); s != c.ida {
			t.Errorf("%s: sale\n%s\ny se esperaba\n%s", como, s, c.ida)
		}
		if s := resumenDe(ladoALado(t, aplanado(c.cambia), campos(igual))); s != c.vuelta {
			t.Errorf("%s, al revés: sale\n%s\ny se esperaba\n%s", como, s, c.vuelta)
		}
	}
	// Se señala la opción que está elegida, no la primera.
	c := ladoALado(t, campos(func(cs []CampoNuevo) { cs[5].Valor, cs[6].Valor = "", "año" }), campos(igual))
	if len(c.Cambios) != 1 || !cajasIguales(c.Cambios[0].A.Sitios[0].Zonas[0], [4]float64{170, 620, 190, 640}) || !cajasIguales(c.Cambios[0].B.Sitios[0].Zonas[0], [4]float64{130, 620, 150, 640}) {
		t.Errorf("las opciones: %+v", c.Cambios)
	}
}

// Lo que se ha movido: hacia delante, hacia atrás, y cuánto hace falta para decirlo.
func TestCompararLoMovido(t *testing.T) {
	t.Parallel()
	uno := palabrasSueltas("uno", 160)
	mueve := func(desde, cuantas, hasta int) []string {
		return conPalabras(slices.Concat(uno[:desde], uno[desde+cuantas:]), hasta, uno[desde:desde+cuantas]...)
	}
	for _, c := range []struct{ desde, cuantas, hasta int }{{8, 12, 120}, {120, 12, 8}, {8, palabrasMovidas, 120}} {
		r := ladoALado(t, enHojas(t, "", uno), enHojas(t, "", mueve(c.desde, c.cuantas, c.hasta)))
		if len(r.Cambios) != 1 || r.Cambios[0].Hace != "movido" || r.Cambios[0].A.Texto != strings.Join(uno[c.desde:c.desde+c.cuantas], " ") {
			t.Errorf("%v: %s", c, resumenDe(r))
		}
	}
	r := ladoALado(t, enHojas(t, "", uno), enHojas(t, "", mueve(8, palabrasMovidas-1, 120)))
	if len(r.Cambios) != 2 || r.Cambios[0].Hace != "quitado" || r.Cambios[1].Hace != "anadido" {
		t.Errorf("unas pocas palabras: %s", resumenDe(r))
	}
	// Movido y retocado por el medio: dos trozos, y lo que se ha puesto entre ellos.
	r = ladoALado(t, enHojas(t, "", uno), enHojas(t, "", conPalabras(mueve(8, 16, 100), 108, "salvo", "pacto")))
	hacen := make([]string, 0, len(r.Cambios))
	for _, x := range r.Cambios {
		hacen = append(hacen, x.Hace+" "+x.A.Texto+x.B.Texto)
	}
	if len(hacen) != 3 || !slices.ContainsFunc(hacen, func(s string) bool { return s == "anadido salvo pacto" }) {
		t.Errorf("retocado: %s", resumenDe(r))
	}
	// Lo mismo escrito dos veces donde estaba una: una es la movida y la otra es nueva.
	trozo := uno[8:20]
	r = ladoALado(t, enHojas(t, "", uno), enHojas(t, "", conPalabras(conPalabras(slices.Concat(uno[:8], uno[20:]), 120, trozo...), 60, trozo...)))
	if len(r.Cambios) != 2 || r.Cambios[0].Hace == r.Cambios[1].Hace {
		t.Errorf("repetido: %s", resumenDe(r))
	}
}

// Lo que va al lado de un cambio, y el número de las páginas que no es un cambio.
func TestCompararLoDeAlLado(t *testing.T) {
	t.Parallel()
	uno := palabrasSueltas("uno", 40)
	otras := slices.Clone(uno)
	otras[0], otras[39] = "Cambia", "acaba"
	r := ladoALado(t, enHojas(t, "", uno), enHojas(t, "", otras))
	if len(r.Cambios) != 2 || r.Cambios[0].Antes != "" || !strings.HasPrefix(r.Cambios[0].Despues, "uno1 uno2") ||
		!strings.HasSuffix(r.Cambios[1].Antes, "uno37 uno38") || r.Cambios[1].Despues != "" {
		t.Errorf("%+v", r.Cambios)
	}
	// Lo que falta al principio se señala delante de la primera palabra; al final, detrás de la última.
	r = ladoALado(t, enHojas(t, "", uno), enHojas(t, "", uno[2:38]))
	if len(r.Cambios) != 2 {
		t.Fatal(resumenDe(r))
	}
	x, y := r.Cambios[0].B.Sitios[0].Zonas[0], r.Cambios[1].B.Sitios[0].Zonas[0]
	if x[0] != x[2] || x[0] != 50 || y[0] != y[2] || y[0] < 100 || y[1] >= x[1] {
		t.Errorf("los huecos: %v y %v", x, y)
	}
	for s, quiere := range map[string]int{"12": 12, "-12-": 12, "(3)": 3, "12/30": -1, "iv": -1, "": -1, "99999999999999999999": -1} {
		if n, ok := cifrasDe(s); ok != (quiere >= 0) || ok && n != quiere {
			t.Errorf("%q: %d %v", s, n, ok)
		}
	}
}

// Una palabra que no se sabe qué dice no se enseña, si hay otras que sí.
func TestCompararLoQueNoSeSabeLeer(t *testing.T) {
	t.Parallel()
	for espera, ps := range map[string][]string{
		"Sea H una� homotopía.": {"Sea", "H", letraIlegible, "una" + letraIlegible, "homotopía.", letraIlegible + letraIlegible},
		"� �":                   {letraIlegible, letraIlegible},
		"":                      nil,
	} {
		var puestas []palabraPuesta
		for _, p := range ps {
			puestas = append(puestas, palabraPuesta{texto: p})
		}
		if dice := textoDePalabras(puestas); dice != espera {
			t.Errorf("%q: %q", ps, dice)
		}
	}
}

// Los cambios que no caben no salen, y se dice.
func TestCompararDemasiadosCambios(t *testing.T) {
	t.Parallel()
	const cada = 8
	uno := palabrasSueltas("uno", cada*(maxCambios+10))
	otras := slices.Clone(uno)
	for i := 1; i < len(uno); i += cada {
		otras[i] = fmt.Sprintf("otra%d", i)
	}
	r := ladoALado(t, enHojas(t, "", uno), enHojas(t, "", otras))
	if len(r.Cambios) != maxCambios || !r.HayMas {
		t.Errorf("%d cambios, hay más: %v", len(r.Cambios), r.HayMas)
	}
}
