// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"
)

// conMarcas es una página de 200×200 con esas anotaciones, desde el objeto 6.
func conMarcas(t *testing.T, anots ...string) []byte {
	t.Helper()
	refs := ""
	for i := range anots {
		refs += pdfRefTexto(6+i) + " "
	}
	return pdfDe200(t, "BT /F1 12 Tf 30 115 Td (SECRETO) Tj ET", "/Font << /F1 5 0 R >>", "/Annots ["+refs+"]",
		append([]string{helveticaDePrueba}, anots...)...)
}

func pdfRefTexto(n int) string { return string(serializarObjetoPDF(pdfRef{Num: n})) }

const marcaAjena = "<< /Type /Annot /Subtype /Redact /Rect [20 100 180 140] /T (Eva) "

// Lo que otro programa dejó marcado para censurar se lee con sus zonas y con lo que pide que se
// vea encima.
func TestLeerLaCensuraPendiente(t *testing.T) {
	t.Parallel()
	d := reabrir(t, conMarcas(t,
		"<< /Type /Annot /Subtype /Text /Rect [0 0 20 20] /Contents (nota) >>",
		marcaAjena+"/IC [0 0 0] /OverlayText (  \\(b\\)\\(6\\) ) /DA (1 0 0 rg /TiBo 9 Tf) /Q 2 /Repeat true >>",
		marcaAjena+"/QuadPoints [30 120 80 120 30 100 80 100 90 140 140 140 90 122 140 122] /IC [1 1 0] /OverlayText (x) /DA (/Helv 0 Tf) >>",
		marcaAjena+">>",
		marcaAjena+"/IC [0 0 0] /RO 5 0 R >>",
		marcaAjena+"/IC [0.5] /OverlayText (y) /Q 1 /DA (/ArialMT-Bold 900 Tf 0 g) >>",
		"<< /Type /Annot /Subtype /Redact /Rect [20 100 20 140] >>"))
	i := func(n int) *int { return &n }
	quiere := []MarcaDeCensura{
		{Indice: i(1), Rect: [4]float64{20, 100, 180, 140}, Autor: "Eva", Encima: &EncimaRedaccion{
			Relleno: "#000000", Texto: "(b)(6)", Color: "#ff0000", Tamano: 9, Alineacion: "derecha", Repetir: true, Remates: true, Negrita: true,
		}},
		{Indice: i(2), Rect: [4]float64{30, 100, 80, 120}, Autor: "Eva", Encima: &EncimaRedaccion{Relleno: "#ffff00", Texto: "x", Color: "#000000", Alineacion: "izquierda"}},
		{Indice: i(2), Rect: [4]float64{90, 122, 140, 140}, Autor: "Eva", Encima: &EncimaRedaccion{Relleno: "#ffff00", Texto: "x", Color: "#000000", Alineacion: "izquierda"}},
		{Indice: i(3), Rect: [4]float64{20, 100, 180, 140}, Autor: "Eva", Encima: &EncimaRedaccion{Relleno: sinRelleno}},
		{Indice: i(4), Rect: [4]float64{20, 100, 180, 140}, Autor: "Eva"},
		{Indice: i(5), Rect: [4]float64{20, 100, 180, 140}, Autor: "Eva", Encima: &EncimaRedaccion{
			Relleno: "#808080", Texto: "y", Color: "#000000", Tamano: maxTamanoEncima, Alineacion: "centro", Negrita: true,
		}},
	}
	got, _ := json.Marshal(d.MarcasDeCensura())
	want, _ := json.Marshal(quiere)
	if !bytes.Equal(got, want) {
		t.Errorf("marcas:\n%s\nquería:\n%s", got, want)
	}
	if m := reabrir(t, tapada(t, "")).MarcasDeCensura(); m == nil || len(m) != 0 {
		t.Errorf("sin marcas: %v; quería una lista vacía", m)
	}
}

// Las zonas se guardan como anotaciones: se ven marcadas, el texto sigue debajo, y se vuelven a
// leer como se guardaron. Guardar otra vez lo mismo no toca el fichero.
func TestGuardarLaCensuraPendiente(t *testing.T) {
	t.Parallel()
	orig := conMarcas(t, "<< /Type /Annot /Subtype /Text /Rect [0 0 20 20] /Contents (nota) >>")
	marcas := []MarcaDeCensura{
		{Rect: [4]float64{180, 140, 20, 100}, Autor: "quien diga", Encima: &EncimaRedaccion{
			Relleno: "#ffe080", Texto: "(b)(6)", Color: "#0000ff", Tamano: 9, Alineacion: "derecha", Repetir: true, Remates: true,
		}},
		{Rect: [4]float64{20, 20, 60, 40}},
		{Rect: [4]float64{80, 20, 120, 40}, Encima: &EncimaRedaccion{Relleno: sinRelleno, Texto: "a", Negrita: true}},
	}
	salida, err := GuardarMarcasDeCensuraPDF(reabrir(t, orig), slices.Clone(marcas), "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(salida, orig) {
		t.Error("guardar las marcas reescribió el documento")
	}
	sinTextos(t, salida, nil, []string{"SECRETO", "nota"})
	leidas := reabrir(t, salida).MarcasDeCensura()
	if len(leidas) != 3 {
		t.Fatalf("se leen %d marcas", len(leidas))
	}
	if leidas[0].Rect != ([4]float64{20, 100, 180, 140}) || *leidas[0].Encima != *marcas[0].Encima {
		t.Errorf("la primera vuelve como %+v %+v", leidas[0], leidas[0].Encima)
	}
	if got := *leidas[1].Encima; got != (EncimaRedaccion{Relleno: "#000000"}) {
		t.Errorf("un recuadro negro vuelve como %+v", got)
	}
	if got := *leidas[2].Encima; got != (EncimaRedaccion{Relleno: sinRelleno, Texto: "a", Color: "#000000", Alineacion: "centro", Negrita: true}) {
		t.Errorf("la tercera vuelve como %+v", got)
	}
	for _, m := range leidas {
		if m.Autor != "Ana" {
			t.Errorf("la marca es de %q; la puso Ana", m.Autor)
		}
	}
	// Un contorno rojo, y lo de dentro a la vista.
	img := renderPagina(t, salida)
	escala := float64(img.Bounds().Dx()) / 200
	en := func(x, y float64) color.RGBA {
		return color.RGBAModel.Convert(img.At(int(x*escala), int((200-y)*escala))).(color.RGBA)
	}
	if c := en(100, 100.5); c.R != 255 || c.G > 60 {
		t.Errorf("el borde de la marca sale %v", c)
	}
	if c := en(100, 120); c.R != 255 || c.G != 255 {
		t.Errorf("el interior de la marca sale %v", c)
	}
	otra, err := GuardarMarcasDeCensuraPDF(reabrir(t, salida), leidas, "Eva")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(otra, salida) {
		t.Error("guardar lo mismo cambió el fichero")
	}
}

// Una marca ajena que trae su propio dibujo, que no copiamos, sigue como estaba si no se toca. Y
// una sin nada puesto encima enseña al pasar el ratón el recuadro negro que quedará.
func TestLaMarcaSinNadaEncima(t *testing.T) {
	t.Parallel()
	d := reabrir(t, conMarcas(t, marcaAjena+"/IC [1 0 0] /RO 7 0 R >>"))
	m := d.MarcasDeCensura()
	if len(m) != 1 || m[0].Encima != nil {
		t.Fatalf("se lee %+v", m)
	}
	salida, err := GuardarMarcasDeCensuraPDF(d, m, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(salida, d.buf) {
		t.Error("guardarla como estaba cambió el fichero")
	}
	salida, err = GuardarMarcasDeCensuraPDF(d, append(m, MarcaDeCensura{Rect: [4]float64{20, 20, 60, 40}}), "Ana")
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, salida)
	ap, _ := d.resolver(d.comentariosEnumerados()[1].dict["AP"]).(pdfDict)
	quedara, _ := d.resolver(ap["R"]).(*pdfStream)
	if quedara == nil {
		t.Fatal("no dice cómo quedará")
	}
	if dibujo, err := d.datosDeFlujo(quedara); err != nil || !strings.HasPrefix(string(dibujo), "0 g 20.00 20.00 40.00 20.00 re f") {
		t.Errorf("quedará %q (%v)", dibujo, err)
	}
}

// Al guardar quedan las zonas que se piden y ninguna más: la que cambia se escribe de nuevo con
// su autor, la que sobra se quita y la que sigue igual no se toca. Lo demás tampoco.
func TestGuardarLaCensuraPendienteCambiaSoloLoQueCambia(t *testing.T) {
	t.Parallel()
	orig := conMarcas(t,
		marcaAjena+"/IC [0 0 0] /QuadPoints [30 120 80 120 30 100 80 100 90 140 140 140 90 122 140 122] >>",
		"<< /Type /Annot /Subtype /Text /Rect [0 0 20 20] /Contents (nota) >>",
		marcaAjena+"/IC [0 0 0] /Popup 9 0 R >>",
		"<< /Type /Annot /Subtype /Popup /Rect [0 0 20 20] /Parent 8 0 R >>",
		marcaAjena+"/IC [1 1 1] >>")
	d := reabrir(t, orig)
	m := d.MarcasDeCensura()
	if len(m) != 4 {
		t.Fatalf("hay %d marcas", len(m))
	}
	m[1].Rect[0] = 95 // la segunda zona de la primera
	// La última es de una marca que otro quitó mientras tanto: se pone de nuevo.
	quedan := append(slices.Clone(m[:2]), m[3], MarcaDeCensura{Rect: [4]float64{1, 1, 9, 9}, Indice: ptr(99)})
	salida, err := GuardarMarcasDeCensuraPDF(d, quedan, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	annots := arrayResuelto(d2, d2.paginas[0].dict["Annots"])
	nums := make([]int, len(annots))
	for i, a := range annots {
		nums[i] = a.(pdfRef).Num
	}
	if len(nums) != 5 || nums[0] != 7 || nums[1] != 10 {
		t.Errorf("las anotaciones quedan %v; quería la nota (7) y la que no cambia (10), y tres nuevas", nums)
	}
	leidas := d2.MarcasDeCensura()
	autores, x := make([]string, len(leidas)), make([]float64, len(leidas))
	for i, l := range leidas {
		autores[i], x[i] = l.Autor, l.Rect[0]
	}
	if !slices.Equal(autores, []string{"Eva", "Ana", "Eva", "Eva"}) || !slices.Equal(x, []float64{20, 1, 30, 95}) {
		t.Errorf("marcas de %q en %v", autores, x)
	}
	sin, err := GuardarMarcasDeCensuraPDF(d2, nil, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(reabrir(t, sin).MarcasDeCensura()); n != 0 {
		t.Errorf("quedan %d marcas", n)
	}
}

func TestLasMarcasDeCensuraQueNoValen(t *testing.T) {
	t.Parallel()
	for _, m := range []MarcaDeCensura{
		{Pagina: 1, Rect: [4]float64{1, 1, 9, 9}},
		{Pagina: -1, Rect: [4]float64{1, 1, 9, 9}},
		{Rect: [4]float64{1, 1, 1, 9}},
		{Rect: [4]float64{1, 1, 9, 9}, Encima: &EncimaRedaccion{Relleno: "rojo"}},
	} {
		if _, err := GuardarMarcasDeCensuraPDF(reabrir(t, tapada(t, "")), []MarcaDeCensura{m}, ""); !esErrorDeEntrada(err) {
			t.Errorf("%+v: %v", m, err)
		}
	}
	muchas := make([]MarcaDeCensura, maxAreasRedaccion+1)
	for i := range muchas {
		muchas[i].Rect = [4]float64{1, 1, 9, 9}
	}
	if _, err := GuardarMarcasDeCensuraPDF(reabrir(t, tapada(t, "")), muchas, ""); !esErrorDeEntrada(err) {
		t.Errorf("demasiadas: %v", err)
	}
}

// En un documento firmado se anexan y la firma sigue valiendo; tras una certificación que solo
// deja comentar se pregunta, porque una marca de censura puede tapar la página.
func TestMarcarParaCensurarUnDocumentoFirmado(t *testing.T) {
	marca := []MarcaDeCensura{{Rect: [4]float64{20, 20, 60, 40}}}
	firmado := firmadoConFormulario(t)
	salida, err := GuardarMarcasDeCensuraPDF(reabrir(t, firmado), marca, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	conservaLaFirma(t, "marcar para censurar", firmado, salida)

	e := nuevoEscenario(t)
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	cert := firmarPara(t, docDePrueba(t, "contrato"), id, e.sello(t, time.Now()), func(o *OpcionesFirma) { o.Bloquear, o.permisos = true, 3 })
	if _, err := GuardarMarcasDeCensuraPDF(reabrir(t, cert), marca, "Ana"); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("tras /P 3: %v; quería preguntarlo", err)
	}
	d := reabrir(t, cert)
	d.PermitirInvalidarFirmas()
	if out, err := GuardarMarcasDeCensuraPDF(d, marca, "Ana"); err != nil || len(reabrir(t, out).MarcasDeCensura()) != 1 {
		t.Errorf("con permiso: %v", err)
	}
}

// Las dos operaciones, como las piden las aplicaciones.
func TestLaCensuraPendientePorSuOperacion(t *testing.T) {
	t.Parallel()
	salida, err := ApplyAnnotationOperation(reabrir(t, tapada(t, "")), AnnotationOperationInput{Author: "Ana", Fields: map[string]string{
		"op": "censura", "anotaciones": `[{"pagina":0,"rect":[20,100,180,140],"encima":{"texto":"(b)(6)"},"autor":"otro"}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ApplyEditOperation(reabrir(t, salida), EditOperationInput{Fields: map[string]string{"op": "censura-pendiente"}})
	if err != nil {
		t.Fatal(err)
	}
	const quiere = `{"marcas":[{"indice":0,"pagina":0,"rect":[20,100,180,140],"encima":{"relleno":"#000000","texto":"(b)(6)","color":"#ffffff","alineacion":"centro"},"autor":"Ana"}]}`
	if string(res.Data) != quiere {
		t.Errorf("marcas = %s\nquería  %s", res.Data, quiere)
	}
	// Y al censurar con ellas, la anotación se va con lo tapado.
	hecho, err := ApplyProtectionOperation(reabrir(t, salida), map[string]string{
		"op": "redactar", "areas": `[{"pagina":0,"x1":20,"y1":100,"x2":180,"y2":140,"encima":{"texto":"(b)(6)"}}]`,
	})
	if err != nil {
		t.Fatal(err)
	}
	sinTextos(t, hecho.Data, []string{"SECRETO", "OverlayText"}, []string{"Queda"})
	if got := leidoEn(encimaDe(t, hecho.Data)); !slices.Equal(got, []string{"(b)(6)"}) {
		t.Errorf("en la zona se lee %q", got)
	}
	if _, err := ApplyAnnotationOperation(reabrir(t, salida), AnnotationOperationInput{Fields: map[string]string{"op": "censura", "anotaciones": "{"}}); !esErrorDeEntrada(err) {
		t.Errorf("un JSON roto: %v", err)
	}
}

// Cambiar solo lo que se verá encima, o solo de página, también es cambiar la marca.
func TestCambiarUnaMarcaDeCensura(t *testing.T) {
	t.Parallel()
	orig := conMarcas(t, marcaAjena+"/IC [0 0 0] /OverlayText (x) /Q 1 /DA (/Helv 9 Tf 1 g) >>")
	for que, c := range map[string]struct {
		cambia func(*MarcaDeCensura)
		toca   bool
	}{
		"nada":             {func(*MarcaDeCensura) {}, false},
		"menos de un pelo": {func(m *MarcaDeCensura) { m.Rect[2] -= 0.005 }, false},
		"el texto":         {func(m *MarcaDeCensura) { m.Encima.Texto = "y" }, true},
		"el relleno":       {func(m *MarcaDeCensura) { m.Encima.Relleno = sinRelleno }, true},
		"sin nada encima":  {func(m *MarcaDeCensura) { m.Encima = nil }, true},
		"más ancha":        {func(m *MarcaDeCensura) { m.Rect[2] += 1 }, true},
		"más estrecha":     {func(m *MarcaDeCensura) { m.Rect[2]-- }, true},
	} {
		d := reabrir(t, orig)
		m := d.MarcasDeCensura()
		c.cambia(&m[0])
		quiere := m[0]
		salida, err := GuardarMarcasDeCensuraPDF(d, m, "Ana")
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(salida, orig) == c.toca {
			t.Errorf("%s: ¿se escribe otra vez? %t", que, !c.toca)
		}
		leidas := reabrir(t, salida).MarcasDeCensura()
		if len(leidas) != 1 || leidas[0].Rect != quiere.Rect && c.toca || leidas[0].Autor != "Eva" {
			t.Fatalf("%s: vuelve %+v", que, leidas)
		}
		if quiere.Encima != nil && *leidas[0].Encima != *quiere.Encima || quiere.Encima == nil && leidas[0].Encima.Texto != "" {
			t.Errorf("%s: encima vuelve %+v", que, leidas[0].Encima)
		}
	}
	dos := paginasDePrueba(t, 2)
	salida, err := GuardarMarcasDeCensuraPDF(dos, []MarcaDeCensura{{Rect: [4]float64{1, 1, 9, 9}}}, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, salida)
	m := d.MarcasDeCensura()
	m[0].Pagina = 1
	if salida, err = GuardarMarcasDeCensuraPDF(d, m, "Ana"); err != nil {
		t.Fatal(err)
	}
	if m = reabrir(t, salida).MarcasDeCensura(); len(m) != 1 || m[0].Pagina != 1 {
		t.Errorf("en otra página vuelve %+v", m)
	}
}

// Cada marca lleva su nombre, su letra y su lado, que es lo que lee otro programa; sin autor ni
// texto, nada en su lugar.
func TestComoSeEscribeUnaMarcaDeCensura(t *testing.T) {
	t.Parallel()
	r := [4]float64{1, 1, 90, 20}
	salida, err := GuardarMarcasDeCensuraPDF(reabrir(t, tapada(t, "")), []MarcaDeCensura{
		{Rect: r, Encima: &EncimaRedaccion{Texto: "a", Remates: true, Negrita: true, Alineacion: "izquierda"}},
		{Rect: r, Encima: &EncimaRedaccion{Texto: "a", Negrita: true, Alineacion: "derecha", Tamano: 7}},
		{Rect: r, Encima: &EncimaRedaccion{Texto: "a", Remates: true}},
		{Rect: r, Encima: &EncimaRedaccion{Texto: " "}},
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, salida)
	nombres := map[string]bool{}
	for i, quiere := range []struct {
		letra string
		lado  any
	}{{"/TiBo 0 Tf", int64(0)}, {"/HeBo 7 Tf", int64(2)}, {"/TiRo 0 Tf", int64(1)}, {"", nil}} {
		a := d.comentariosEnumerados()[i].dict
		if da := d.textoDe(a["DA"]); !strings.HasPrefix(da, quiere.letra) || (da == "") != (quiere.letra == "") || a["Q"] != quiere.lado {
			t.Errorf("la %d lleva /DA %q y /Q %v", i, da, a["Q"])
		}
		if a["T"] != nil || (a["OverlayText"] == nil) != (quiere.letra == "") {
			t.Errorf("la %d lleva /T %v y /OverlayText %v", i, a["T"], a["OverlayText"])
		}
		nombres[d.textoDe(a["NM"])] = true
	}
	if len(nombres) != 4 || nombres[""] {
		t.Errorf("los nombres son %v", nombres)
	}
}

// Lo que viene mal en una marca ajena no se inventa: sin una zona con superficie no hay marca, y
// una letra de menos de un punto es la que quepa.
func TestLeerMarcasDeCensuraRaras(t *testing.T) {
	t.Parallel()
	d := reabrir(t, conMarcas(t,
		marcaAjena+"/QuadPoints [30 120 80 120 30 120 80 120 90 140 90 140 90 122 90 122] /IC [0 1 1 0] >>",
		marcaAjena+"/IC [1 0] /OverlayText (x) /DA (/Helv 0.5 Tf) >>",
		"<< /Type /Annot /Subtype /Redact /Rect [20 140 180 140] >>",
		"<< /Type /Annot /Subtype /Redact /Rect [20 140] >>"))
	m := d.MarcasDeCensura()
	if len(m) != 2 {
		t.Fatalf("hay %d marcas: %+v", len(m), m)
	}
	entera := [4]float64{20, 100, 180, 140}
	if m[0].Rect != entera || m[0].Encima.Relleno == sinRelleno || m[0].Encima.Relleno == "#000000" {
		t.Errorf("la de CMYK es %+v %+v", m[0].Rect, m[0].Encima)
	}
	if m[1].Rect != entera || m[1].Encima.Relleno != sinRelleno || m[1].Encima.Tamano != 0 {
		t.Errorf("la de letra diminuta es %+v %+v", m[1].Rect, m[1].Encima)
	}
	muchas := make([]string, 0, 3)
	for range 3 {
		muchas = append(muchas, marcaAjena+"/QuadPoints ["+strings.Repeat("30 120 80 120 30 100 80 100 ", maxAreasRedaccion/2)+"] >>")
	}
	if n := len(reabrir(t, conMarcas(t, muchas...)).MarcasDeCensura()); n != maxAreasRedaccion {
		t.Errorf("se leen %d marcas; el tope son %d", n, maxAreasRedaccion)
	}
}
