// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// pet construye una petición con los campos de formulario dados, que es lo que
// `aplicarOperacionDePagina` lee.
func pet(campos map[string]string) *http.Request {
	form := url.Values{}
	for k, v := range campos {
		form.Set(k, v)
	}
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	r.Header.Set("content-type", "application/x-www-form-urlencoded")
	return r
}

// Lo propio de este endpoint es la VALIDACIÓN de la petición; que las páginas se
// combinen y se corten bien ya lo cubren los tests del motor
// (`domain/pdfwrite_test.go`) y no se duplica aquí.
//
// El parseo de la lista de páginas es donde un despiste borra la equivocada: la
// API cuenta DESDE 1 porque es lo que el usuario ve en su visor y el motor
// cuenta desde 0, así que la conversión vive en un solo sitio y se valida el
// rango antes de tocar nada.

func TestParsearPaginasSueltasYRangos(t *testing.T) {
	casos := []struct {
		spec   string
		total  int
		quiero []int // ya en 0-based
	}{
		{"1", 3, []int{0}},
		{"1,3", 3, []int{0, 2}},
		{"1-3", 3, []int{0, 1, 2}},
		{"2-3,1", 3, []int{1, 2, 0}}, // se conserva el orden pedido
		{" 1 , 2 ", 3, []int{0, 1}},  // espacios alrededor
		{"1,1,1", 3, []int{0, 0, 0}}, // duplicar una página es legítimo
		{"3-1", 3, []int{2, 1, 0}},   // rango al revés: esas páginas invertidas
	}
	for _, c := range casos {
		got, e := parsearPaginas(c.spec, c.total)
		if e != nil {
			t.Errorf("%q: error inesperado: %v", c.spec, e)
			continue
		}
		if len(got) != len(c.quiero) {
			t.Errorf("%q → %v, quería %v", c.spec, got, c.quiero)
			continue
		}
		for i := range got {
			if got[i] != c.quiero[i] {
				t.Errorf("%q → %v, quería %v", c.spec, got, c.quiero)
				break
			}
		}
	}
}

func TestParsearPaginasFueraDeRango(t *testing.T) {
	// Pedir la página 4 de un documento de 3 tiene que fallar ANTES de tocar
	// nada, no producir un PDF a medias.
	for _, spec := range []string{"4", "0", "1-9", "-1", "2,7"} {
		if _, e := parsearPaginas(spec, 3); e == nil {
			t.Errorf("%q sobre 3 páginas debería fallar", spec)
		}
	}
}

func TestParsearPaginasEntradaSinSentido(t *testing.T) {
	// «,» solo, sin ningún número, sí falla: no hay nada que extraer.
	for _, spec := range []string{"", "   ", "abc", "1-", "1-a", ",", ",,"} {
		if _, e := parsearPaginas(spec, 5); e == nil {
			t.Errorf("%q debería fallar", spec)
		}
	}
}

func TestParsearPaginasToleraComasSobrantes(t *testing.T) {
	// «1,,,» es un dedo torpe, no una petición inválida: quien lo escribe quiere
	// la página 1. Se tolera igual que los espacios, mientras quede algún número.
	got, e := parsearPaginas("1,,,2", 5)
	if e != nil {
		t.Fatalf("error inesperado: %v", e)
	}
	if len(got) != 2 || got[0] != 0 || got[1] != 1 {
		t.Errorf("«1,,,2» → %v, quería [0 1]", got)
	}
}

func TestParsearPaginasTopeDeSeguridad(t *testing.T) {
	// Un rango enorme no debe hacer trabajar al servidor sin límite aunque el
	// documento sea grande de verdad.
	_, e := parsearPaginas("1-20000", 30000)
	if e == nil {
		t.Fatal("un rango por encima del tope debería fallar")
	}
	if !strings.Contains(e.Error(), "Too many") {
		t.Errorf("el mensaje debería explicar que son demasiadas páginas: %q", e.Error())
	}
}

func TestParsearGrados(t *testing.T) {
	ok := map[string]int{"90": 90, "180": 180, "270": 270, "-90": 270, "360": 0, "450": 90}
	for entrada, quiero := range ok {
		got, e := parsearGrados(entrada)
		if e != nil {
			t.Errorf("%q: error inesperado: %v", entrada, e)
			continue
		}
		if got != quiero {
			t.Errorf("%q → %d, quería %d", entrada, got, quiero)
		}
	}
	// PDF solo admite múltiplos de 90 en /Rotate: aceptar 45 escribiría un
	// fichero que los visores ignoran en silencio.
	for _, malo := range []string{"", "45", "1", "abc", "9.5"} {
		if _, e := parsearGrados(malo); e == nil {
			t.Errorf("%q debería fallar", malo)
		}
	}
}

func TestAplicarOperacionValidaLaOperacion(t *testing.T) {
	if _, e := aplicarOperacionDePagina("", nil, pet(map[string]string{"paginas": "1"})); e == nil {
		t.Error("sin operación debería fallar")
	}
	if _, e := aplicarOperacionDePagina("destruir", nil, pet(map[string]string{"paginas": "1"})); e == nil {
		t.Error("una operación desconocida debería fallar")
	}
}

// Los campos de insertar y reemplazar llegan al motor, y lo que no casa se dice con su
// código, que es lo que la interfaz explica.
func TestInsertarYReemplazarLeenSusCampos(t *testing.T) {
	// Una página con texto y las demás en blanco.
	documento := func(paginas int) *domain.PDFDoc {
		t.Helper()
		d, err := domain.LeerPDF(pdfCon("hola"))
		if err != nil {
			t.Fatal(err)
		}
		datos, err := domain.ApplyPageInsertion(domain.PageInsertion, map[string]string{"blancas": strconv.Itoa(paginas - 1)}, d)
		if err != nil {
			t.Fatal(err)
		}
		if d, err = domain.LeerPDF(datos); err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, c := range []struct {
		op      string
		campos  map[string]string
		paginas int
	}{
		{"insertar", map[string]string{"tras": "1", "blancas": "2", "de": "1"}, 6},
		{"reemplazar", map[string]string{"paginas": "2-3"}, 3},
		{"reemplazar", map[string]string{"paginas": "2-3", "de": "2"}, 2},
		{"reemplazar", map[string]string{"paginas": "2", "de": "1", "conservar": "1"}, 3},
	} {
		out, err := aplicarOperacionDePagina(c.op, []*domain.PDFDoc{documento(3), documento(2)}, pet(c.campos))
		if err != nil {
			t.Errorf("%s con %v: %v", c.op, c.campos, err)
			continue
		}
		if d, err := domain.LeerPDF(out); err != nil || d.NumPaginas() != c.paginas {
			t.Errorf("%s con %v deja %d páginas (%v)", c.op, c.campos, d.NumPaginas(), err)
		}
	}
	_, err := aplicarOperacionDePagina("reemplazar", []*domain.PDFDoc{documento(3), documento(2)},
		pet(map[string]string{"paginas": "2-3", "de": "1", "conservar": "1"}))
	var e *httpx.Error
	if !errors.As(err, &e) || e.Code != "pdf_pages_mismatch" || e.Status != http.StatusUnprocessableEntity {
		t.Errorf("dos páginas por una, conservando lo puesto: %v", err)
	}
}

// leerPrueba es un documento con una página por texto.
func leerPrueba(t *testing.T, textos ...string) *domain.PDFDoc {
	t.Helper()
	docs := make([]*domain.PDFDoc, len(textos))
	for i, texto := range textos {
		d, err := domain.LeerPDF(pdfCon(texto))
		if err != nil {
			t.Fatal(err)
		}
		docs[i] = d
	}
	datos, err := domain.CombinarPDF(docs...)
	if err != nil {
		t.Fatal(err)
	}
	d, err := domain.LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Una capa ya puesta se cambia por otra y se quita con los campos de siempre.
func TestLasCapasPuestasSeCambianYSeQuitan(t *testing.T) {
	aplicar := func(op string, d *domain.PDFDoc, campos map[string]string) *domain.PDFDoc {
		t.Helper()
		out, err := aplicarOperacionDePagina(op, []*domain.PDFDoc{d}, pet(campos))
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		if d, err = domain.LeerPDF(out); err != nil {
			t.Fatal(err)
		}
		return d
	}
	dice := func(d *domain.PDFDoc) string {
		txt, err := d.TextoPlano(1)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(txt), "")
	}
	d := aplicar("encabezado", leerPrueba(t, "uno", "dos"), map[string]string{"texto": "Acta"})
	d = aplicar("bates", d, map[string]string{"texto": "EXP", "sustituye": d.CapasPuestas()[0].ID})
	if got := dice(d); got != "dosEXP000002" {
		t.Errorf("cambiada: %q", got)
	}
	d = aplicar("quitar-capas", d, map[string]string{"capas": d.CapasPuestas()[0].ID})
	if got := dice(d); got != "dos" {
		t.Errorf("quitada: %q", got)
	}
}

// Una marca de agua con una imagen: el fichero va en su parte, y al cambiarla no hace falta.
func TestPDFFileLayersOverHTTP(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewGray(image.Rect(0, 0, 20, 10))); err != nil {
		t.Fatal(err)
	}
	run := func(raw []byte, fields map[string]string, files map[string][]byte) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		(&Handler{}).pdfPages(response, editRequest(t, raw, fields, files))
		return response
	}
	fields := map[string]string{"op": "marca-agua", "nombre": "logo.png", "escala": "30", "giro": "45", "opacidad": "70", "posicion": "superior-izquierda"}
	response := run(pdfCon("uno"), fields, map[string][]byte{domain.LayerFile: picture.Bytes()})
	for _, opacity := range []string{"70", "20"} {
		if response.Code != http.StatusOK {
			t.Fatal(response.Code, response.Body)
		}
		doc, err := domain.LeerPDF(response.Body.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		layers := doc.CapasPuestas()
		if len(layers) != 1 || layers[0].Texto != "logo.png" || layers[0].Campos["giro"] != "45" || layers[0].Campos["escala"] != "30" || layers[0].Campos["opacidad"] != opacity {
			t.Fatalf("%+v", layers)
		}
		fields["sustituye"], fields["opacidad"] = layers[0].ID, "20"
		response = run(response.Body.Bytes(), fields, map[string][]byte{})
	}
	bad := run(pdfCon("uno"), map[string]string{"op": "fondo"}, map[string][]byte{domain.LayerFile: []byte("hola")})
	if bad.Code != http.StatusUnprocessableEntity || !strings.Contains(bad.Body.String(), "pdf_layer_file_unreadable") {
		t.Fatal(bad.Code, bad.Body)
	}
}

// Numerar un fichero dice por dónde sigue el siguiente, que es como se numera un expediente.
func TestBatesDicePorDondeSigue(t *testing.T) {
	numerar := func(op string) string {
		res := httptest.NewRecorder()
		(&Handler{}).pdfPages(res, editRequest(t, pdfCon("uno"), map[string]string{"op": op, "desde": "41"}, map[string][]byte{}))
		if res.Code != http.StatusOK {
			t.Fatal(op, res.Code, res.Body)
		}
		return res.Header().Get("X-Sytue-Siguiente")
	}
	if got := numerar("bates"); got != "42" {
		t.Errorf("sigue en %q", got)
	}
	if got := numerar("numerar"); got != "" {
		t.Errorf("la numeración corriente no sigue: %q", got)
	}
}

// Los campos de las operaciones que recomponen y de las capas llegan al motor: uno que
// faltara en la lista se perdería sin error, y saldría otro documento del pedido.
func TestRecomponerYLasCapasLeenSusCampos(t *testing.T) {
	uno, dos := leerPrueba(t, "uno", "dos"), leerPrueba(t, "tres", "cuatro")
	for _, c := range []struct {
		op     string
		docs   []*domain.PDFDoc
		campos map[string]string
		dice   string
	}{
		{"intercalar", []*domain.PDFDoc{uno, dos}, map[string]string{"invertir": "1"}, "uno|cuatro|dos|tres"},
		{"varias", []*domain.PDFDoc{uno}, map[string]string{"porhoja": "4", "paginas": "2"}, "dos"},
		{"varias", []*domain.PDFDoc{uno}, map[string]string{"folleto": "1"}, "uno|dos"},
		{"poster", []*domain.PDFDoc{uno}, map[string]string{"paginas": "2", "escala": "60"}, "dos"},
		{"imprimir", []*domain.PDFDoc{uno}, map[string]string{"paginas": "2", "anotaciones": "sin-comentarios"}, "dos"},
		{"partir", []*domain.PDFDoc{uno}, map[string]string{"paginas": "2", "corte": "30", "derecha": "1"}, "uno|dos|dos"},
		{"extraer", []*domain.PDFDoc{uno}, map[string]string{"paginas": "2,1", "grados": "90,0"}, "dos|uno"},
		{"numerar", []*domain.PDFDoc{uno}, map[string]string{"texto": "N{pagina}", "paginas": "2", "desde": "7", "digitos": "3", "tamano": "14", "opacidad": "50", "posicion": "superior-izquierda"}, "uno|dosN007"},
	} {
		out, err := aplicarOperacionDePagina(c.op, c.docs, pet(c.campos))
		if err != nil {
			t.Fatalf("%s: %v", c.op, err)
		}
		d, err := domain.LeerPDF(out)
		if err != nil {
			t.Fatal(err)
		}
		dichas := make([]string, d.NumPaginas())
		for i := range dichas {
			txt, err := d.TextoPlano(i)
			if err != nil {
				t.Fatal(err)
			}
			dichas[i] = strings.Join(strings.Fields(txt), "")
		}
		if got := strings.Join(dichas, "|"); got != c.dice {
			t.Errorf("%s %v: %q; quería %q", c.op, c.campos, got, c.dice)
		}
		if p, err := d.Pagina(0); c.op == "extraer" && (err != nil || p.Rotacion != 90) {
			t.Errorf("extraer no ha girado la primera: %v %v", p.Rotacion, err)
		}
		if c.op != "partir" {
			continue
		}
		// Delante la derecha, que con el corte al 30 % es la grande.
		entera, _ := d.Pagina(0)
		if p, err := d.Pagina(1); err != nil || math.Abs(p.Ancho/entera.Ancho-0.7) > 0.001 {
			t.Errorf("la primera mitad mide %v de %v: %v", p.Ancho, entera.Ancho, err)
		}
	}
}

func TestAplicarOperacionCuentaFicheros(t *testing.T) {
	// Combinar necesita dos o más; y aplicar «borrar la página 2» a dos ficheros
	// distintos a la vez no significa nada, así que también se rechaza.
	if _, e := aplicarOperacionDePagina("combinar", []*domain.PDFDoc{nil}, pet(nil)); e == nil {
		t.Error("combinar con un solo fichero debería fallar")
	}
	if _, e := aplicarOperacionDePagina("borrar", []*domain.PDFDoc{nil, nil}, pet(map[string]string{"paginas": "1"})); e == nil {
		t.Error("borrar sobre dos ficheros debería fallar")
	}
}

// Al combinar llega el marcador de cada fichero.
func TestCombinarPoneLosMarcadoresPedidos(t *testing.T) {
	docs := []*domain.PDFDoc{leerPrueba(t, "uno"), leerPrueba(t, "dos")}
	salida, err := aplicarOperacionDePagina("combinar", docs, pet(map[string]string{"marcadores": `["","Anexo"]`}))
	if err != nil {
		t.Fatal(err)
	}
	d, err := domain.LeerPDFConClave(salida, "")
	if err != nil {
		t.Fatal(err)
	}
	if ms := d.IndiceDelDocumento(); len(ms) != 1 || ms[0].Titulo != "Anexo" || ms[0].Pagina != 1 {
		t.Errorf("marcadores: %+v", ms)
	}
	if _, err := aplicarOperacionDePagina("combinar", docs, pet(map[string]string{"marcadores": `["Uno"]`})); err == nil {
		t.Error("un marcador para dos ficheros debería fallar")
	}
}

func TestTraducirErrorPDFDaMensajesAccionables(t *testing.T) {
	// Un PDF con contraseña no es «error del servidor»: el usuario puede
	// resolverlo, y el mensaje tiene que decírselo y nombrar el fichero, porque
	// puede haber enviado varios de golpe.
	//
	// Desde que el motor sabe descifrar, los dos casos se separan: «hace falta
	// una contraseña» —que la interfaz puede PEDIR, y por eso lleva código
	// propio— y «esta protección no la sabemos abrir», que no tiene arreglo por
	// parte del usuario. Confundirlos hacía que se pidiera una contraseña que no
	// iba a servir de nada.
	e := traducirErrorPDF(domain.ErrPDFClaveIncorrecta, "nomina.pdf")
	if !strings.Contains(e.Error(), "password") || !strings.Contains(e.Error(), "nomina.pdf") {
		t.Errorf("mensaje de contraseña = %q", e.Error())
	}
	// El código va en el error para que el cliente lo distinga sin leer el texto,
	// que está traducido: es lo que le permite abrir el diálogo de contraseña en
	// vez de enseñar un mensaje y quedarse ahí.
	if !strings.Contains(e.Error(), "pdf_password_required") {
		t.Errorf("falta el código pdf_password_required en %q", e.Error())
	}
	if p := traducirErrorPDF(domain.ErrPDFCifrado, "raro.pdf").Error(); !strings.Contains(p, "raro.pdf") {
		t.Errorf("mensaje de protección no soportada = %q", p)
	}
	if !strings.Contains(traducirErrorPDF(domain.ErrPDFNoEsPDF, "foto.png").Error(), "is not a PDF") {
		t.Error("el mensaje de «no es PDF» no lo dice")
	}
	if !strings.Contains(traducirErrorPDF(errors.New("otra cosa"), "x.pdf").Error(), "x.pdf") {
		t.Error("el mensaje genérico debería nombrar el fichero")
	}

	// Y cada caso con SU código: la frase está en inglés y solo el código se traduce.
	// Con los cuatro como `bad_request`, «no es un PDF» y «está dañado» se veían igual.
	for err, quiero := range map[error]string{
		domain.ErrPDFNoEsPDF:     "pdf_not_pdf",
		domain.ErrPDFCifrado:     "pdf_encryption_unsupported",
		domain.ErrPDFNoSoportado: "pdf_unsupported",
		errors.New("otra cosa"):  "pdf_unreadable",
	} {
		if got := httpx.AsError(traducirErrorPDF(err, "x.pdf")).Code; got != quiero {
			t.Errorf("%v: código %q, quería %q", err, got, quiero)
		}
	}
}

func TestAplicarCapaExigeTextoSalvoAlNumerar(t *testing.T) {
	// La marca de agua y el encabezado necesitan qué escribir; numerar y Bates
	// tienen formato por defecto, así que el texto vacío es legítimo ahí.
	for _, op := range []string{"marca-agua", "encabezado", "pie"} {
		if _, e := aplicarOperacionDePagina(op, []*domain.PDFDoc{nil}, pet(nil)); e == nil {
			t.Errorf("%q sin texto debería fallar", op)
		}
	}
}

func TestAplicarCapaAcotaElTexto(t *testing.T) {
	// Una cadena enorme se dibujaría en CADA página; el fichero resultante sería
	// absurdo y el trabajo, proporcional a lo que mande el cliente.
	largo := strings.Repeat("x", 501)
	_, e := aplicarOperacionDePagina("marca-agua", []*domain.PDFDoc{nil}, pet(map[string]string{"texto": largo}))
	if e == nil {
		t.Fatal("un texto por encima del máximo debería fallar")
	}
	if !strings.Contains(e.Error(), "too long") {
		t.Errorf("mensaje = %q", e.Error())
	}
}

func TestAplicarCapaSobreVariosFicherosFalla(t *testing.T) {
	campos := pet(map[string]string{"texto": "BORRADOR"})
	if _, e := aplicarOperacionDePagina("marca-agua", []*domain.PDFDoc{nil, nil}, campos); e == nil {
		t.Error("una capa sobre dos ficheros a la vez debería fallar")
	}
}

func TestEnteroOpcional(t *testing.T) {
	if n, e := enteroOpcional("", 6, 12); e != nil || n != 6 {
		t.Errorf("vacío → %d, %v; quería el valor por defecto 6", n, e)
	}
	if n, e := enteroOpcional("3", 6, 12); e != nil || n != 3 {
		t.Errorf("«3» → %d, %v", n, e)
	}
	// Fuera de rango y no numérico fallan: un Bates de 900 dígitos o de «abc»
	// no es un descuido que convenga tragarse en silencio.
	for _, malo := range []string{"0", "13", "abc", "-1", "1e3"} {
		if _, e := enteroOpcional(malo, 6, 12); e == nil {
			t.Errorf("%q debería fallar", malo)
		}
	}
}

func TestPosicionDeCaeEnElPieAnteLoDesconocido(t *testing.T) {
	// Es una preferencia estética: fallar por ella tiraría el trabajo entero.
	if got := posicionDe("no-existe"); got != domain.CapaInferiorCen {
		t.Errorf("posición desconocida → %q, quería el pie centrado", got)
	}
	if got := posicionDe("superior-derecha"); got != domain.CapaSuperiorDer {
		t.Errorf("«superior-derecha» → %q", got)
	}
}

func TestImprimirConMarcasSobreimpresionYMarcadoresHTTP(t *testing.T) {
	w := pdfsimple.Nuevo()
	for i := range 4 {
		if i > 0 {
			w.NuevaPagina()
		}
		w.Texto("Pagina "+strconv.Itoa(i+1), "F1", 12)
	}
	base, err := domain.LeerPDF(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	conIndice, err := domain.EscribirIndicePDF(base, []domain.Marcador{
		{Titulo: "Cap 1", Nivel: 0, Pagina: 0},
		{Titulo: "Cap 2", Nivel: 0, Pagina: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := domain.LeerPDF(conIndice)
	if err != nil {
		t.Fatal(err)
	}

	// Imprimir marcador 1 (págs 2-3) con marcas de corte y sangrado de 3 mm.
	salida, err := aplicarOperacionDePagina(domain.PagePrint, []*domain.PDFDoc{doc}, pet(map[string]string{
		"marcadores": "1",
		"marcas":     "true",
		"sangrado":   "3",
	}))
	if err != nil {
		t.Fatalf("imprimir con marcadores y marcas: %v", err)
	}
	res, err := domain.LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	if res.NumPaginas() != 2 {
		t.Fatalf("esperaba 2 páginas para Cap 2, salieron %d", res.NumPaginas())
	}
	p0, _ := doc.Pagina(2)
	pRes, _ := res.Pagina(0)
	if pRes.Ancho <= p0.Ancho || pRes.Alto <= p0.Alto {
		t.Errorf("la hoja con marcas debía ser mayor: %v×%v vs %v×%v", pRes.Ancho, pRes.Alto, p0.Ancho, p0.Alto)
	}

	// Imprimir con simulación de sobreimpresión activada.
	sobre, err := aplicarOperacionDePagina(domain.PagePrint, []*domain.PDFDoc{doc}, pet(map[string]string{
		"paginas":        "1",
		"sobreimpresion": "1",
	}))
	if err != nil {
		t.Fatalf("imprimir con sobreimpresion: %v", err)
	}
	if r2, err := domain.LeerPDF(sobre); err != nil || r2.NumPaginas() != 1 {
		t.Fatalf("resultado sobreimpresion: %v", err)
	}
}
