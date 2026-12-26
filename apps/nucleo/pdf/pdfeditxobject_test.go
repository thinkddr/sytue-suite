package pdf

import (
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

// conXObject es un documento de `paginas` páginas que dibujan, cada una con
// `dibujo`, el mismo XObject de formulario /X0 con «Hola mundo» en Helvetica.
// La primera lleva además su propio texto, «Fuera». `recursosX` son los
// /Resources del XObject («» para que herede los de la página).
func conXObject(t *testing.T, paginas int, dibujo, recursosX string) []byte {
	t.Helper()
	kids := make([]string, 0, paginas)
	objs := make([]string, 0, 4+2*paginas)
	objs = append(objs, "<< /Type /Catalog /Pages 2 0 R >>", "")
	fuente := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"
	// Va filtrado: la copia reescrita sale sin filtro y no puede heredar el suyo.
	xobj := flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 300 100] /Matrix [1 0 0 1 10 20] /Filter /ASCIIHexDecode "+recursosX,
		hex.EncodeToString([]byte("BT /F1 12 Tf 5 5 Td (Hola mundo) Tj ET"))+">")
	objs = append(objs, fuente, xobj) // 3 y 4
	for i := range paginas {
		num := len(objs) + 1
		kids = append(kids, strconv.Itoa(num)+" 0 R")
		cuerpo := dibujo
		if i == 0 {
			cuerpo = "BT /F1 12 Tf 20 300 Td (Fuera) Tj ET " + dibujo
		}
		objs = append(objs,
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Contents "+strconv.Itoa(num+1)+" 0 R"+
				" /Resources << /Font << /F1 3 0 R >> /XObject << /X0 4 0 R >> >> >>",
			flujoDePrueba("", cuerpo))
	}
	objs[1] = "<< /Type /Pages /Kids [" + strings.Join(kids, " ") + "] /Count " + strconv.Itoa(paginas) + " >>"
	return pdfMinimo(t, "<< /Size "+strconv.Itoa(len(objs)+1)+" /Root 1 0 R >>", objs)
}

// fragmentosPorID son los fragmentos editables de la página `i`, por ID.
func fragmentosPorID(t *testing.T, d *PDFDoc, i int) map[int]FragmentoEditable {
	t.Helper()
	a, err := d.AnalizarEdicion(i)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int]FragmentoEditable{}
	for _, f := range a.Fragmentos {
		out[f.ID] = f
	}
	return out
}

// El texto que la página dibuja con un XObject de formulario se ofrece y se
// edita, en su sitio de la página, y solo en esa página: antes no se ofrecía,
// y era el 42 de las 45 páginas del corpus con menos de la mitad de su texto
// editable.
func TestEditarTextoDentroDeUnXObject(t *testing.T) {
	t.Parallel()
	original := conXObject(t, 2, "q 1 0 0 1 100 200 cm /X0 Do Q", "/Resources << /Font << /F1 3 0 R >> >>")
	d := reabrir(t, original)
	frags := fragmentosPorID(t, d, 0)
	if frags[0].Texto != "Fuera" {
		t.Fatalf("fragmento 0 = %q; quería el texto propio de la página", frags[0].Texto)
	}
	dentro, ok := frags[idEnXObject]
	if !ok || dentro.Texto != "Hola mundo" {
		t.Fatalf("fragmentos = %+v; quería «Hola mundo» con el ID del primer XObject", frags)
	}
	// 5 del Td, 10 de su /Matrix y 100 del `cm` de la página.
	if math.Abs(dentro.X-115) > 1e-6 || math.Abs(dentro.Y-225) > 1e-6 {
		t.Errorf("«Hola mundo» en (%.2f, %.2f); quería (115, 225), en la página", dentro.X, dentro.Y)
	}

	editado, err := EditarTextoPDF(d, []CambioDeTexto{
		// La «м» no está en la WinAnsi de su Helvetica: va con la fuente de
		// sustitución, que cuelga de los recursos del XObject.
		{Pagina: 0, ID: idEnXObject, Nuevo: "Hola мундо"},
		{Pagina: 0, ID: 0, Nuevo: "Dentro"},
	})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, editado)
	frags = fragmentosPorID(t, d2, 0)
	if frags[idEnXObject].Texto != "Hola мундо" || frags[0].Texto != "Dentro" {
		t.Errorf("tras editar: %q y %q; quería «Hola мундо» y «Dentro»", frags[idEnXObject].Texto, frags[0].Texto)
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := d2.resolver(p.dict["Resources"]).(pdfDict)
	if fuentes, _ := d2.resolver(rec["Font"]).(pdfDict); fuentes["F1"] == nil {
		t.Errorf("la página perdió su /F1: %v", rec)
	}
	// La otra página dibuja el mismo XObject y no se ha tocado.
	if otra := fragmentosPorID(t, d2, 1)[idEnXObject].Texto; otra != "Hola mundo" {
		t.Errorf("la segunda página dice %q; quería «Hola mundo», sin cambiar", otra)
	}
}

// Si solo esta página usaba el XObject, el original no se copia: el texto viejo
// no queda en el fichero, a un editor hexadecimal de distancia.
func TestEditarUnXObjectNoDejaElViejo(t *testing.T) {
	t.Parallel()
	d := reabrir(t, conXObject(t, 1, "/X0 Do", "/Resources << /Font << /F1 3 0 R >> >>"))
	editado, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: idEnXObject, Nuevo: "Hola gente"}})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, editado)
	for num := range d2.xref {
		st, ok := d2.resolver(pdfRef{Num: num}).(*pdfStream)
		if !ok {
			continue
		}
		if datos, _ := d2.datosDeFlujo(st); strings.Contains(string(datos), "Hola mundo") {
			t.Errorf("el objeto %d sigue llevando «Hola mundo»", num)
		}
	}
}

// Un XObject que la página dibuja dos veces no se ofrece: cambiarlo cambiaría
// los dos sitios a la vez.
func TestXObjectDibujadoDosVecesNoSeOfrece(t *testing.T) {
	t.Parallel()
	d := reabrir(t, conXObject(t, 1, "/X0 Do q 1 0 0 1 0 50 cm /X0 Do Q", "/Resources << /Font << /F1 3 0 R >> >>"))
	for id, f := range fragmentosPorID(t, d, 0) {
		if id >= idEnXObject {
			t.Errorf("se ofrece %q (ID %d) de un XObject dibujado dos veces", f.Texto, id)
		}
	}
	if _, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: idEnXObject, Nuevo: "x"}}); err == nil {
		t.Error("se editó un XObject dibujado dos veces")
	}
}

// Un XObject sin /Resources usa los de la página. Una letra que su fuente no
// tiene se escribe con la de sustitución, que tiene que colgar de la página, que
// es de donde la lee.
func TestXObjectQueHeredaLosRecursosConLetraNueva(t *testing.T) {
	t.Parallel()
	d := reabrir(t, conXObject(t, 1, "/X0 Do", ""))
	editado, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: idEnXObject, Nuevo: "Жола мундо"}})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, editado)
	if got := fragmentosPorID(t, d2, 0)[idEnXObject].Texto; got != "Жола мундо" {
		t.Errorf("tras editar dice %q; quería «Жола мундо»", got)
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := d2.resolver(p.dict["Resources"]).(pdfDict)
	cat, _ := d2.resolver(rec["XObject"]).(pdfDict)
	if st, _ := d2.resolver(cat["X0"]).(*pdfStream); st == nil || st.Dict["Resources"] != nil {
		t.Errorf("el XObject reescrito trae /Resources; tenía que seguir heredando los de la página")
	}
}

// Los datos de una imagen en línea no son operadores. Sin saltarlos, un `(`
// entre ellos abría una cadena que se tragaba el resto de la página, y editar
// solo veía el texto de antes de la imagen: survey.pdf de PDFBox, de
// Ghostscript, ofrecía 1 fragmento de 53.
func TestEditarTrasUnaImagenEnLinea(t *testing.T) {
	t.Parallel()
	imagen := "BI /W 4 /H 1 /BPC 8 /CS /G ID (((( EI "
	d := reabrir(t, conXObject(t, 1, imagen+"BT /F1 12 Tf 20 100 Td (Tras la imagen) Tj ET "+imagen+"/X0 Do",
		"/Resources << /Font << /F1 3 0 R >> >>"))
	frags := fragmentosPorID(t, d, 0)
	if frags[1].Texto != "Tras la imagen" || frags[idEnXObject].Texto != "Hola mundo" {
		t.Fatalf("fragmentos = %+v; quería «Tras la imagen» y el XObject detrás de las imágenes", frags)
	}
	editado, err := EditarTextoPDF(d, []CambioDeTexto{
		{Pagina: 0, ID: 1, Nuevo: "Tras el dibujo"},
		{Pagina: 0, ID: idEnXObject, Nuevo: "Hola gente"},
	})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, editado)
	frags = fragmentosPorID(t, d2, 0)
	if frags[1].Texto != "Tras el dibujo" || frags[idEnXObject].Texto != "Hola gente" {
		t.Errorf("tras editar: %q y %q", frags[1].Texto, frags[idEnXObject].Texto)
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	if c, _ := d2.contenidoDePagina(p); strings.Count(string(c), "ID (((( EI") != 2 {
		t.Errorf("las imágenes en línea no se copiaron tal cual: %q", c)
	}
}

// anidado describe un documento cuyas páginas dibujan el XObject /A, que
// dibuja con `dibujoA` el /In con «Hola mundo» en Helvetica; el objeto 6 es un
// XObject sin texto. `recursosA` y
// `recursosIn` son sus /Resources («» para que hereden), y `catalogo` y
// `pagina` el /XObject y el contenido de las páginas; vacíos, /A y dibujarlo en
// (100, 200).
type anidado struct {
	paginas                                          int
	pagina, catalogo, recursosA, dibujoA, recursosIn string
}

func (a anidado) pdf(t *testing.T) []byte {
	t.Helper()
	a.paginas = max(a.paginas, 1)
	if a.pagina == "" {
		a.pagina = "q 1 0 0 1 100 200 cm /A Do Q"
	}
	if a.catalogo == "" {
		a.catalogo = "/A 4 0 R"
	}
	kids := make([]string, 0, a.paginas)
	objs := make([]string, 0, 6+2*a.paginas)
	objs = append(objs, "<< /Type /Catalog /Pages 2 0 R >>", "",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 300 300] /Matrix [1 0 0 1 10 20] "+a.recursosA, a.dibujoA),
		flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 300 100] /Matrix [1 0 0 1 1 2] /Filter /ASCIIHexDecode "+a.recursosIn,
			hex.EncodeToString([]byte("BT /F1 12 Tf 5 5 Td (Hola mundo) Tj ET"))+">"),
		flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 10 10]", "0 0 m 10 10 l S"))
	for range a.paginas {
		num := len(objs) + 1
		kids = append(kids, strconv.Itoa(num)+" 0 R")
		objs = append(objs,
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Contents "+strconv.Itoa(num+1)+" 0 R"+
				" /Resources << /Font << /F1 3 0 R >> /XObject << "+a.catalogo+" >> >> >>",
			flujoDePrueba("", a.pagina))
	}
	objs[1] = "<< /Type /Pages /Kids [" + strings.Join(kids, " ") + "] /Count " + strconv.Itoa(a.paginas) + " >>"
	return pdfMinimo(t, "<< /Size "+strconv.Itoa(len(objs)+1)+" /Root 1 0 R >>", objs)
}

// fragmentoConTexto es el fragmento de la página `i` que dice `texto`.
func fragmentoConTexto(t *testing.T, d *PDFDoc, i int, texto string) (FragmentoEditable, bool) {
	t.Helper()
	for _, f := range fragmentosPorID(t, d, i) {
		if f.Texto == texto {
			return f, true
		}
	}
	return FragmentoEditable{}, false
}

// flujosQueDicen cuenta los flujos del documento cuyo contenido lleva `texto`.
func flujosQueDicen(d *PDFDoc, texto string) int {
	n := 0
	for num := range d.xref {
		if st, ok := d.resolver(pdfRef{Num: num}).(*pdfStream); ok {
			if datos, _ := d.datosDeFlujo(st); strings.Contains(string(datos), texto) {
				n++
			}
		}
	}
	return n
}

// El texto de un XObject que dibuja otro XObject se ofrece en su sitio de la
// página y se edita solo en esa página. Es lo que deja Kami al aplanar sus
// anotaciones (issue19971.pdf de pdf.js) y lo que dejan otros aplanadores que
// agrupan las apariencias en un XObject (issue15629.pdf).
func TestEditarTextoEnUnXObjectAnidado(t *testing.T) {
	t.Parallel()
	// /V se dibuja dos veces antes que /A: no se ofrece, y no descoloca a los que
	// vienen detrás.
	caso := anidado{
		paginas: 2, pagina: "/V Do /V Do q 1 0 0 1 100 200 cm /A Do Q", catalogo: "/A 4 0 R /V 6 0 R", recursosA: "/Resources << /XObject << /In 5 0 R >> >>",
		dibujoA: "q 2 0 0 2 30 40 cm /In Do Q", recursosIn: "/Resources << /Font << /F1 3 0 R >> >>",
	}
	d := reabrir(t, caso.pdf(t))
	f, ok := fragmentoConTexto(t, d, 0, "Hola mundo")
	if !ok || f.ID < idEnXObject {
		t.Fatalf("no se ofrece «Hola mundo» del XObject anidado: %+v", fragmentosPorID(t, d, 0))
	}
	// (5, 5) del Td, +(1, 2) de su /Matrix, ×2 +(30, 40) del `cm` de /A, +(10, 20)
	// de la /Matrix de /A y +(100, 200) del `cm` de la página.
	if math.Abs(f.X-152) > 1e-6 || math.Abs(f.Y-274) > 1e-6 {
		t.Errorf("«Hola mundo» en (%.2f, %.2f); quería (152, 274), en la página", f.X, f.Y)
	}
	// La «м» no está en la WinAnsi de su Helvetica: va con la de sustitución, en
	// los recursos de /In, que son suyos.
	editado, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: f.ID, Nuevo: "Hola мундо"}})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, editado)
	if _, ok := fragmentoConTexto(t, d2, 0, "Hola мундо"); !ok {
		t.Errorf("tras editar: %+v; quería «Hola мундо»", fragmentosPorID(t, d2, 0))
	}
	if _, ok := fragmentoConTexto(t, d2, 1, "Hola mundo"); !ok {
		t.Errorf("la segunda página cambió: %+v", fragmentosPorID(t, d2, 1))
	}

	// Con una sola página, ni /In ni /A originales se copian: el texto viejo no
	// queda en el fichero.
	caso.paginas = 1
	d = reabrir(t, caso.pdf(t))
	editado, err = EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: f.ID, Nuevo: "Hola gente"}})
	if err != nil {
		t.Fatal(err)
	}
	d2 = reabrir(t, editado)
	if n := flujosQueDicen(d2, "Hola mundo"); n != 0 {
		t.Errorf("%d flujos siguen llevando «Hola mundo»", n)
	}
	if n := flujosQueDicen(d2, "/In Do"); n != 1 {
		t.Errorf("%d flujos dibujan /In; quería la copia de /A y nada más", n)
	}
}

// Un XObject anidado sin /Resources usa los del que lo dibuja: la fuente de
// sustitución cuelga de los de la copia de ese, no de la página.
func TestXObjectAnidadoQueHeredaConLetraNueva(t *testing.T) {
	t.Parallel()
	d := reabrir(t, anidado{recursosA: "/Resources << /Font << /F1 3 0 R >> /XObject << /In 5 0 R >> >>", dibujoA: "/In Do"}.pdf(t))
	f, ok := fragmentoConTexto(t, d, 0, "Hola mundo")
	if !ok || f.ID < idEnXObject {
		t.Fatalf("no se ofrece «Hola mundo» del XObject anidado: %+v", fragmentosPorID(t, d, 0))
	}
	editado, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: f.ID, Nuevo: "Жола мундо"}})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, editado)
	if _, ok := fragmentoConTexto(t, d2, 0, "Жола мундо"); !ok {
		t.Errorf("tras editar: %+v; quería «Жола мундо»", fragmentosPorID(t, d2, 0))
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := d2.resolver(p.dict["Resources"]).(pdfDict)
	if fuentes, _ := d2.resolver(rec["Font"]).(pdfDict); len(fuentes) != 1 {
		t.Errorf("la página tiene las fuentes %v; quería solo su /F1", fuentes)
	}
	a, _ := d2.resolver(d2.resolver(rec["XObject"]).(pdfDict)["A"]).(*pdfStream)
	recA, _ := d2.resolver(a.Dict["Resources"]).(pdfDict)
	if fuentes, _ := d2.resolver(recA["Font"]).(pdfDict); len(fuentes) != 2 || fuentes["F1"] == nil {
		t.Errorf("/A tiene las fuentes %v; quería /F1 y la de sustitución", fuentes)
	}
	in, _ := d2.resolver(d2.resolver(recA["XObject"]).(pdfDict)["In"]).(*pdfStream)
	if in == nil || in.Dict["Resources"] != nil {
		t.Errorf("/In reescrito trae /Resources o no está: %v", in)
	}

	// Si /A también hereda, los dos usan los de la página: ahí está /In, y ahí
	// cuelga la fuente nueva. /A no se copia, porque no cambia nada suyo.
	d = reabrir(t, anidado{catalogo: "/A 4 0 R /In 5 0 R", dibujoA: "/In Do"}.pdf(t))
	if f, ok = fragmentoConTexto(t, d, 0, "Hola mundo"); !ok {
		t.Fatalf("no se ofrece «Hola mundo» del XObject anidado: %+v", fragmentosPorID(t, d, 0))
	}
	if editado, err = EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: f.ID, Nuevo: "Жола мундо"}}); err != nil {
		t.Fatal(err)
	}
	d2 = reabrir(t, editado)
	if _, ok := fragmentoConTexto(t, d2, 0, "Жола мундо"); !ok {
		t.Errorf("tras editar: %+v; quería «Жола мундо»", fragmentosPorID(t, d2, 0))
	}
	if n := flujosQueDicen(d2, "/In Do"); n != 1 {
		t.Errorf("%d flujos dibujan /In; quería solo /A, sin copiar", n)
	}
}

// Un XObject anidado que se dibuja más de una vez en el árbol de la página no
// se ofrece, se dibuje desde donde se dibuje: cambiarlo cambiaría varios sitios.
func TestXObjectAnidadoDibujadoVariasVecesNoSeOfrece(t *testing.T) {
	t.Parallel()
	propios := "/Resources << /XObject << /In 5 0 R >> >>"
	fuentes := "/Resources << /Font << /F1 3 0 R >> >>"
	casos := map[string]anidado{
		"dos veces en /A": {recursosA: propios, dibujoA: "/In Do q 1 0 0 1 0 50 cm /In Do Q", recursosIn: fuentes},
		"/A dos veces":    {pagina: "/A Do q 1 0 0 1 0 50 cm /A Do Q", recursosA: propios, dibujoA: "/In Do", recursosIn: fuentes},
		"/A con dos nombres": {
			pagina: "/A Do /B Do", catalogo: "/A 4 0 R /B 4 0 R",
			recursosA: "/Resources << /Font << /F1 3 0 R >> /XObject << /In 5 0 R >> >>",
			dibujoA:   "BT /F1 12 Tf 0 0 Td (En A) Tj ET /In Do", recursosIn: fuentes,
		},
		"en /A y en la página": {pagina: "/A Do /In Do", catalogo: "/A 4 0 R /In 5 0 R", dibujoA: "/In Do", recursosIn: fuentes},
	}
	for nombre, caso := range casos {
		d := reabrir(t, caso.pdf(t))
		for id, f := range fragmentosPorID(t, d, 0) {
			if id >= idEnXObject {
				t.Errorf("%s: se ofrece %q (ID %d)", nombre, f.Texto, id)
			}
		}
	}
}

// Un XObject que se dibuja a sí mismo no se ofrece, y recorrerlo termina sin
// dejar de ofrecer los demás: issue19800.pdf de pdf.js.
func TestXObjectQueSeDibujaASiMismo(t *testing.T) {
	t.Parallel()
	d := reabrir(t, anidado{
		pagina: "/A Do /In Do", catalogo: "/A 4 0 R /In 5 0 R",
		recursosA: "/Resources << /Font << /F1 3 0 R >> /XObject << /A 4 0 R >> >>",
		dibujoA:   "BT /F1 12 Tf 0 0 Td (En A) Tj ET /A Do", recursosIn: "/Resources << /Font << /F1 3 0 R >> >>",
	}.pdf(t))
	if f, ok := fragmentoConTexto(t, d, 0, "En A"); ok {
		t.Errorf("se ofrece «En A» (ID %d), de un XObject que se dibuja a sí mismo", f.ID)
	}
	if _, ok := fragmentoConTexto(t, d, 0, "Hola mundo"); !ok {
		t.Errorf("no se ofrece «Hola mundo», que se dibuja una vez: %+v", fragmentosPorID(t, d, 0))
	}
}

// Pasado maxXObjectsRecorridos XObjects distintos no se ofrece ninguno: sin
// abrirlos todos no se sabe si uno de los primeros se dibuja también desde uno
// de los últimos.
func TestDemasiadosXObjectsNoSeOfreceNinguno(t *testing.T) {
	t.Parallel()
	for _, n := range []int{maxXObjectsRecorridos - 1, maxXObjectsRecorridos + 1} {
		objs := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "", ""}
		var cat, dibujo strings.Builder
		for i := range n {
			num := len(objs) + 1
			fmt.Fprintf(&cat, "/X%d %d 0 R ", i, num)
			fmt.Fprintf(&dibujo, "/X%d Do ", i)
			objs = append(objs, flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 10 10]", "0 0 m 1 1 l S"))
		}
		// El primero lleva texto: con el tope pasado, tampoco se ofrece.
		objs[4] = flujoDePrueba("/Type /XObject /Subtype /Form /BBox [0 0 10 10] /Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>",
			"BT /F1 12 Tf (Primero) Tj ET")
		objs[2] = "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Contents 4 0 R /Resources << /XObject << " + cat.String() + ">> >> >>"
		objs[3] = flujoDePrueba("", dibujo.String())
		d := reabrir(t, pdfMinimo(t, "<< /Size "+strconv.Itoa(len(objs)+1)+" /Root 1 0 R >>", objs))
		_, ok := fragmentoConTexto(t, d, 0, "Primero")
		if ok != (n <= maxXObjectsRecorridos) {
			t.Errorf("con %d XObjects, ¿se ofrece el texto del primero? %v", n, ok)
		}
	}
}
