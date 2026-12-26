// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// conArticulos son tres hojas (3, 4 y 5) y dos artículos: «Uno» empieza en la primera, sigue en
// la tercera y acaba en la segunda, y «Dos» tiene una caja en la primera. `otros` cambia objetos
// por su número.
func conArticulos(t *testing.T, otros map[int]string) *PDFDoc {
	t.Helper()
	hoja := func(suyas string) string {
		return "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 200] /B " + suyas + " >>"
	}
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /Threads 6 0 R >>", "<< /Type /Pages /Count 3 /Kids [3 0 R 4 0 R 5 0 R] >>",
		hoja("[12 0 R 9 0 R]"), hoja("[11 0 R]"), hoja("14 0 R"),
		"[7 0 R 8 0 R]",
		"<< /Type /Thread /F 9 0 R /I << /Title (Uno) /Author (Ana) >> >>", "<< /F 12 0 R /I 13 0 R >>",
		"<< /Type /Bead /T 7 0 R /N 10 0 R /V 11 0 R /P 3 0 R /R [10 100 50 190] >>",
		"<< /Type /Bead /T 7 0 R /N 11 0 R /V 9 0 R /P 5 0 R /R [20 10 60 90] >>",
		"<< /Type /Bead /T 7 0 R /N 9 0 R /V 10 0 R /P 4 0 R /R [30 90 70 20] >>",
		"<< /T 8 0 R /N 12 0 R /V 12 0 R /P 3 0 R /R [60 100 90 190] >>",
		"<< /Title (Dos) >>", "[10 0 R]",
	}
	for n, o := range otros {
		objs[n-1] = o
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

const losDos = "Uno: 0[10 100 50 190] 2[20 10 60 90] 1[30 20 70 90] | Dos: 0[60 100 90 190]"

func leidos(d *PDFDoc) string {
	articulos := d.ArticulosDelDocumento()
	out := make([]string, 0, len(articulos))
	for _, a := range articulos {
		s := a.Titulo + ":"
		for _, c := range a.Cajas {
			s += fmt.Sprintf(" %d%v", c.Pagina, c.Rect)
		}
		out = append(out, s)
	}
	return strings.Join(out, " | ")
}

// sanos los lee después de mirar que nada queda a medias: cada círculo se cierra en los dos
// sentidos, y cada página lista las cajas que son suyas, una vez, y ninguna más.
func sanos(t *testing.T, d *PDFDoc) string {
	t.Helper()
	enPagina := map[int][]int{}
	for _, p := range d.paginas {
		for _, v := range arrayResuelto(d, p.dict["B"]) {
			enPagina[p.num] = append(enPagina[p.num], numDeRef(v))
		}
	}
	cajas := 0
	for _, h := range d.hilos() {
		for i, c := range h.cajas {
			sigue := h.cajas[(i+1)%len(h.cajas)]
			if numDeRef(c.dict["N"]) != sigue.num || numDeRef(sigue.dict["V"]) != c.num || c.dict["T"] != nil && numDeRef(c.dict["T"]) != h.num || numDeRef(h.dict["F"]) != h.cajas[0].num {
				t.Errorf("la caja %d de %v está suelta: %v", i, h.dict, c.dict)
			}
			suyas := enPagina[d.paginas[c.Pagina].num]
			if n := len(suyas); n == 0 || len(slices.DeleteFunc(slices.Clone(suyas), func(x int) bool { return x == c.num })) != n-1 {
				t.Errorf("la página %d no lista su caja %d: %v", c.Pagina, c.num, suyas)
			}
		}
		cajas += len(h.cajas) + len(h.sueltas)
	}
	for _, suyas := range enPagina {
		cajas -= len(suyas)
	}
	if cajas != 0 {
		t.Errorf("las páginas listan %d cajas que no son de nadie", -cajas)
	}
	return leidos(d)
}

func TestLosArticulos(t *testing.T) {
	t.Parallel()
	if hay := leidos(conArticulos(t, nil)); hay != losDos {
		t.Errorf("salen %s", hay)
	}
	const caja = "<< /N %s /P %s /R [10 100 50 190] >>"
	for _, c := range []struct {
		caso, quiere string
		otros        map[int]string
	}{
		{"sin lista", "", map[int]string{1: "<< /Type /Catalog /Pages 2 0 R >>"}},
		{"una lista que no lo es", "", map[int]string{6: "(x)"}},
		{"el hilo escrito en la lista", "Dos: 0[60 100 90 190]", map[int]string{6: "[7 << /F 12 0 R /I 13 0 R >>]"}},
		{"el mismo dos veces", losDos, map[int]string{6: "[7 0 R 8 0 R 7 0 R]"}},
		{"un círculo que vuelve a la mitad", "Uno: 0[10 100 50 190] 2[20 10 60 90] | Dos: 0[60 100 90 190]", map[int]string{10: "<< /N 10 0 R /P 5 0 R /R [20 10 60 90] >>"}},
		{"una caja sin siguiente", "Uno: 0[10 100 50 190] | Dos: 0[60 100 90 190]", map[int]string{9: fmt.Sprintf(caja, "null", "3 0 R")}},
		{"una caja en ninguna página", "Uno: 2[20 10 60 90] 1[30 20 70 90] | Dos: 0[60 100 90 190]", map[int]string{9: fmt.Sprintf(caja, "10 0 R", "99 0 R")}},
		{"una caja de dos", "Uno: 0[10 100 50 190] 2[20 10 60 90] 1[30 20 70 90] | Dos:", map[int]string{8: "<< /F 10 0 R /I 13 0 R >>"}},
		{"sin título ni cajas", ": | Dos: 0[60 100 90 190]", map[int]string{7: "<< >>"}},
	} {
		if hay := leidos(conArticulos(t, c.otros)); hay != c.quiere {
			t.Errorf("%s: %s", c.caso, hay)
		}
	}
}

func conArticulo(t *testing.T, d *PDFDoc, c CambioDeArticulo) *PDFDoc {
	t.Helper()
	out, err := CambiarArticuloPDF(d, c)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, d.buf) {
		t.Fatal("se anexa, y se ha reescrito")
	}
	return reabrir(t, out)
}

func TestPonerCambiarYQuitarArticulos(t *testing.T) {
	t.Parallel()
	d := conArticulos(t, nil)
	mira := func(que, quiere string) {
		t.Helper()
		if hay := sanos(t, d); hay != quiere {
			t.Fatalf("%s: %s", que, hay)
		}
	}
	uno, dos, tres := 0, 1, 2
	d = conArticulo(t, d, CambioDeArticulo{Titulo: " Añadido\n", Cajas: []CajaDeArticulo{{1, [4]float64{0, 0, 9, 9}}, {0, [4]float64{1, 1, 9, 9}}, {1, [4]float64{2, 2, 9, 9}}}})
	d2 := "Dos: 0[60 100 90 190] | Añadido: 1[0 0 9 9] 0[1 1 9 9] 1[2 2 9 9]"
	mira("al poner", strings.Replace(losDos, "Dos: 0[60 100 90 190]", d2, 1))

	// Con otro título sigue siendo de quien era.
	d = conArticulo(t, d, CambioDeArticulo{Cual: &uno, Titulo: "Primero"})
	d = conArticulo(t, d, CambioDeArticulo{Cual: &dos, Titulo: "Segundo"})
	if info := d.resolver(d.hilos()[0].dict["I"]).(pdfDict); textoDeObjeto(d, info["Author"]) != "Ana" || d.hilos()[1].dict["I"] != (pdfRef{Num: 13}) {
		t.Errorf("queda %v y %v", info, d.hilos()[1].dict)
	}
	d2 = strings.Replace(d2, "Dos", "Segundo", 1)
	mira("al renombrar", "Primero: 0[10 100 50 190] 2[20 10 60 90] 1[30 20 70 90] | "+d2)

	// Las cajas de antes se aprovechan: a la primera la puede nombrar una acción.
	d = conArticulo(t, d, CambioDeArticulo{Cual: &uno, Cajas: []CajaDeArticulo{{2, [4]float64{5, 5, 9, 9}}}})
	mira("con menos cajas", "Primero: 2[5 5 9 9] | "+d2)
	if h := d.hilos()[0]; h.cajas[0].num != 9 || d.resolver(pdfRef{Num: 10}) != nil && d.resolver(pdfRef{Num: 10}) != (pdfNull{}) {
		t.Errorf("empieza en el %d, y el 10 es %v", h.cajas[0].num, d.resolver(pdfRef{Num: 10}))
	}
	d = conArticulo(t, d, CambioDeArticulo{Cual: &uno, Cajas: []CajaDeArticulo{{2, [4]float64{5, 5, 9, 9}}, {0, [4]float64{6, 6, 9, 9}}}})
	mira("con más", "Primero: 2[5 5 9 9] 0[6 6 9 9] | "+d2)

	d = conArticulo(t, d, CambioDeArticulo{Cual: &tres, Quitar: true})
	mira("al quitar uno", "Primero: 2[5 5 9 9] 0[6 6 9 9] | Segundo: 0[60 100 90 190]")
	for range 2 {
		d = conArticulo(t, d, CambioDeArticulo{Cual: &uno, Quitar: true})
	}
	mira("sin ninguno", "")
	if v := d.resolver(pdfRef{Num: 7}); v != nil && v != (pdfNull{}) {
		t.Errorf("el quitado sigue ahí: %v", v)
	}
	for _, p := range append(slices.Clone(d.paginas), PDFPagina{dict: d.catalogo()}) {
		if p.dict["B"] != nil || p.dict["Threads"] != nil {
			t.Errorf("queda %v", p.dict)
		}
	}
	// El primero estrena la lista, en un objeto suyo.
	d = conArticulo(t, d, CambioDeArticulo{Titulo: "Otra vez", Cajas: []CajaDeArticulo{{0, [4]float64{5, 5, 9, 9}}}})
	mira("al estrenar", "Otra vez: 0[5 5 9 9]")
	if _, es := d.catalogo()["Threads"].(pdfRef); !es {
		t.Errorf("la lista es %v", d.catalogo()["Threads"])
	}

	bien := []CajaDeArticulo{{0, [4]float64{0, 0, 9, 9}}}
	for _, malo := range []CambioDeArticulo{
		{Titulo: "sin cajas"},
		{Cajas: bien},
		{Titulo: "\n", Cajas: bien},
		{Titulo: "x", Cajas: append(bien, CajaDeArticulo{3, bien[0].Rect})},
		{Titulo: "x", Cajas: append(bien, CajaDeArticulo{-1, bien[0].Rect})},
		{Titulo: "x", Cajas: append(bien, CajaDeArticulo{0, [4]float64{5, 5, 5, 9}})},
	} {
		if _, err := CambiarArticuloPDF(d, malo); !esDeEntrada(err) {
			t.Errorf("%+v da %v", malo, err)
		}
	}
	menos := -1
	for _, cual := range []*int{&dos, &menos} {
		if _, err := CambiarArticuloPDF(d, CambioDeArticulo{Cual: cual, Quitar: true}); !errors.Is(err, ErrSinArticulo) {
			t.Errorf("el %d da %v", *cual, err)
		}
	}
}

// La lista puede ir en el catálogo, y un artículo, escrito en ella: al cambiarlos cada uno pasa a
// su objeto. Y una página puede heredar o compartir: solo cambia la suya.
func TestCambiarArticulosMalPuestos(t *testing.T) {
	t.Parallel()
	d := conArticulos(t, map[int]string{1: "<< /Type /Catalog /Pages 2 0 R /Threads [<< /F 9 0 R /I << /Title (Uno) >> >> 8 0 R] >>", 2: "<< /Type /Pages /Count 3 /Rotate 90 /Kids [3 0 R 4 0 R 5 0 R] >>"})
	uno := 0
	d = conArticulo(t, d, CambioDeArticulo{Cual: &uno, Titulo: "Primero"})
	if hay := sanos(t, d); hay != strings.Replace(losDos, "Uno", "Primero", 1) {
		t.Errorf("queda %s", hay)
	}
	if hoja := d.resolver(pdfRef{Num: 3}).(pdfDict); hoja["Rotate"] != nil {
		t.Errorf("la página se queda lo que heredaba: %v", hoja)
	}
	// La caja que no se ve también se quita.
	d = conArticulos(t, map[int]string{9: "<< /T 7 0 R /N 10 0 R /V 11 0 R /P 3 0 R /R [10 100 10 190] >>"})
	if d = conArticulo(t, d, CambioDeArticulo{Cual: &uno, Quitar: true}); sanos(t, d) != "Dos: 0[60 100 90 190]" {
		t.Errorf("al quitar queda %s", leidos(d))
	}
}

// Al cambiar las páginas quedan las cajas de las que siguen, bien enlazadas, y de lo que se va no
// viaja ni el título.
func TestLosArticulosSiguenASusPaginas(t *testing.T) {
	t.Parallel()
	hecho := func(out []byte, err error) *PDFDoc {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, out)
	}
	nuevo := func() *PDFDoc { return conArticulos(t, nil) }
	const a, b, c, dos = "0[10 100 50 190]", "[20 10 60 90]", "[30 20 70 90]", "0[60 100 90 190]"
	otro := nuevo()
	comprimido, _, err := ComprimirPDF(nuevo(), CompresionSinPerdida)
	for caso, x := range map[string]struct {
		d      *PDFDoc
		quiere string
	}{
		"girar":               {hecho(RotarPaginasPDF(nuevo(), map[int]int{1: 90})), losDos},
		"comprimir":           {hecho(comprimido, err), losDos},
		"borrar la primera":   {hecho(BorrarPaginasPDF(nuevo(), []int{0})), "Uno: 1" + b + " 0" + c},
		"borrar la última":    {hecho(BorrarPaginasPDF(nuevo(), []int{2})), "Uno: " + a + " 1" + c + " | Dos: " + dos},
		"extraer":             {hecho(ExtraerPaginasPDF(nuevo(), []int{2})), "Uno: 0" + b},
		"darles la vuelta":    {hecho(ExtraerPaginasPDF(nuevo(), []int{2, 1, 0})), "Uno: 2[10 100 50 190] 0" + b + " 1" + c + " | Dos: 2[60 100 90 190]"},
		"unir":                {hecho(CombinarPDF(nuevo(), otro)), losDos + " | Uno: 3[10 100 50 190] 5" + b + " 4" + c + " | Dos: 3[60 100 90 190]"},
		"unir consigo mismo":  {hecho(CombinarPDF(otro, otro)), losDos},
		"repetir la primera":  {hecho(InsertarPaginasPDF(nuevo(), Insercion{Tras: 3, Repetidas: []int{0}})), losDos},
		"insertar de otro":    {hecho(InsertarPaginasPDF(nuevo(), Insercion{Tras: 3, Otros: []*PDFDoc{otro}, DeOtros: [][]int{{1}}})), losDos + " | Uno: 3" + c},
		"cambiar la primera":  {hecho(ReemplazarPaginasPDF(nuevo(), Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{otro}, DeOtros: [][]int{{0}}})), "Uno: 2" + b + " 1" + c},
		"el doble de grandes": {hecho(CambiarTamanoPDF(nuevo(), TamanoDePagina{Papel: [2]float64{200, 400}, Contenido: ContenidoAjustado, Posicion: CapaCentro})), "Uno: 0[20 200 100 380] 2[40 20 120 180] 1[60 40 140 180] | Dos: 0[120 200 180 380]"},
		"quitar metadatos":    {hecho(SanearMetadatosPDF(nuevo())), ""},
		"censurar":            {hecho(RedactarPDF(nuevo(), []AreaRedaccion{{Pagina: 1, X2: 9, Y2: 9}})), ""},
	} {
		if hay := sanos(t, x.d); hay != x.quiere {
			t.Errorf("al %s: %s\nse espera %s", caso, hay, x.quiere)
		}
		// Lo comprimido no se lee así.
		for dicho, con := range map[string]string{"(Uno)": "Uno", "(Ana)": "Uno", "(Dos)": "Dos"} {
			if caso != "comprimir" && bytes.Contains(x.d.buf, []byte(dicho)) != strings.Contains(x.quiere, con) {
				t.Errorf("al %s, ¿%s?", caso, dicho)
			}
		}
	}
}

// Una acción lleva al artículo que queda, y si no queda, a ninguno.
func TestLaAccionDeUnArticulo(t *testing.T) {
	t.Parallel()
	d := conArticulos(t, map[int]string{4: "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 200] /B [11 0 R] /Annots [<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /A << /S /Thread /D 7 0 R /B 10 0 R >> >> << /Type /Annot /Subtype /Link /Rect [0 0 9 9] /A << /S /Thread /D 8 0 R >> >>] >>"})
	out, err := BorrarPaginasPDF(d, []int{0})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	if hay := sanos(t, d); hay != "Uno: 1[20 10 60 90] 0[30 20 70 90]" {
		t.Errorf("queda %s", hay)
	}
	h := d.hilos()[0]
	notas := arrayResuelto(d, d.paginas[0].dict["Annots"])
	acciones := make([]pdfDict, len(notas))
	for i, x := range notas {
		acciones[i] = d.resolver(d.resolver(x).(pdfDict)["A"]).(pdfDict)
	}
	if numDeRef(acciones[0]["D"]) != h.num || numDeRef(acciones[0]["B"]) != h.cajas[0].num {
		t.Errorf("va a %v, y el artículo es el %d", acciones[0], h.num)
	}
	if v := d.resolver(acciones[1]["D"]); v != nil && v != (pdfNull{}) || bytes.Contains(out, []byte("(Dos)")) {
		t.Errorf("la del que no está lleva a %v", v)
	}
}

func TestOperacionDeLosArticulos(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, "", "")
	if n, hay := Summary(d, 0)["articulos"]; hay {
		t.Errorf("sin artículos dice %v", n)
	}
	entrada := func(op, cambio string) EditOperationInput {
		return EditOperationInput{Fields: map[string]string{"op": op, "cambio": cambio}}
	}
	poner := entrada("cambiar-articulo", `{"titulo":"Uno","cajas":[{"pagina":0,"rect":[1,2,30,40]}]}`)
	res, err := ApplyEditOperation(d, poner)
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, res.Data)
	if n := Summary(d, 0)["articulos"]; n != 1 {
		t.Errorf("el resumen dice %v", n)
	}
	lista, err := ApplyEditOperation(d, entrada("articulos", ""))
	if err != nil || string(lista.Data) != `{"articulos":[{"titulo":"Uno","cajas":[{"pagina":0,"rect":[1,2,30,40]}]}]}` {
		t.Errorf("%s, %v", lista.Data, err)
	}
	for _, malo := range []string{"", "[]", `{"titulo":"x","guion":1}`} {
		if _, err := ApplyEditOperation(d, entrada("cambiar-articulo", malo)); err == nil {
			t.Errorf("%q no falla", malo)
		}
	}
	if vacio, _ := json.Marshal(conDestinos(t, "", "").ArticulosDelDocumento()); string(vacio) != "[]" {
		t.Errorf("sin ninguno da %s", vacio)
	}

	firmado := reabrir(t, firmadoConFormulario(t))
	if _, err = ApplyEditOperation(firmado, poner); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("firmado da %v", err)
	}
	if _, err = CambiarArticuloPDF(roto(t, firmadoConFormulario(t)), CambioDeArticulo{Titulo: "Uno", Cajas: []CajaDeArticulo{{0, [4]float64{1, 2, 30, 40}}}}); !errors.Is(err, ErrNoIncremental) {
		t.Errorf("firmado y roto da %v", err)
	}
	if _, err = ApplyEditOperation(firmado, entrada("articulos", "")); err != nil {
		t.Errorf("mirarlos en uno firmado da %v", err)
	}
	firmado.PermitirInvalidarFirmas()
	if res, err = ApplyEditOperation(firmado, poner); err != nil || sanos(t, reabrir(t, res.Data)) != "Uno: 0[1 2 30 40]" {
		t.Errorf("con permiso da %v", err)
	}
}
