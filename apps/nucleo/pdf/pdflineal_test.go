// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// docParaLaWeb son tres páginas. La 1 y la 2 llevan la misma imagen; la 2 y la 3, la misma
// letra; y la 1 y la 3, un sitio cada una del mismo campo. Con índice y con estructura.
func docParaLaWeb(t *testing.T, catalogo string, extras ...string) *PDFDoc {
	t.Helper()
	flujo := func(dict, datos string) string {
		return `<< ` + dict + ` /Length ` + strconv.Itoa(len(datos)) + " >>\nstream\n" + datos + "\nendstream"
	}
	texto := func(s string) string {
		return flujo("", `q 60 0 0 60 100 100 cm /Im0 Do Q BT /F1 12 Tf 10 10 Td (`+s+`) Tj ET`)
	}
	letra := func(s string) string { return `<< /Type /Font /Subtype /Type1 /BaseFont /` + s + ` >>` }
	pagina := func(contenido, recursos, resto string) string {
		return `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /StructParents 0 /Contents ` + contenido + ` 0 R /Resources << ` + recursos + ` >> ` + resto + ` >>`
	}
	sitio := func(pagina string) string {
		return `<< /Type /Annot /Subtype /Widget /Parent 12 0 R /P ` + pagina + ` 0 R /Rect [10 50 90 70] /AP << /N ` + pagina + `4 0 R >> >>`
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm 15 0 R /Outlines 16 0 R /StructTreeRoot 18 0 R ` + catalogo + ` >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>`,
		pagina("6", "/Font << /F1 9 0 R >> /XObject << /Im0 11 0 R >>", "/Annots [13 0 R] /Thumb 19 0 R"),
		pagina("7", "/Font << /F1 10 0 R >> /XObject << /Im0 11 0 R >>", ""),
		pagina("8", "/Font << /F1 10 0 R >>", "/Annots [14 0 R]"),
		texto("Uno"), texto("Dos"), texto("Tres"),
		letra("Helvetica"), letra("Courier"),
		flujo(`/Type /XObject /Subtype /Image /Width 16 /Height 16 /ColorSpace /DeviceGray /BitsPerComponent 8`, strings.Repeat("\x10\xa0", 128)),
		`<< /FT /Tx /T (nif) /V (1) /Kids [13 0 R 14 0 R] >>`,
		sitio("3"), sitio("5"),
		`<< /Fields [12 0 R] >>`,
		`<< /Type /Outlines /First 17 0 R /Last 17 0 R /Count 1 >>`,
		`<< /Title (Dos) /Parent 16 0 R /Dest [4 0 R /Fit] >>`,
		`<< /Type /StructTreeRoot /K << /Type /StructElem /S /Document /P 18 0 R /Pg 5 0 R >> >>`,
		flujo(`/Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8`, "\x80"),
	}
	for len(objs) < 33 {
		objs = append(objs, "null")
	}
	apariencia := flujo(`/Type /XObject /Subtype /Form /BBox [0 0 80 20]`, `0 0 1 rg 0 0 80 20 re f`)
	objs = append(objs, apariencia)
	for len(objs) < 53 {
		objs = append(objs, "null")
	}
	objs = append(append(objs, apariencia), extras...)
	return reabrir(t, pdfMinimo(t, `<< /Size `+strconv.Itoa(len(objs)+1)+` /Root 1 0 R >>`, objs))
}

// pistasLeidas es lo que saca de las pistas un lector que baja el fichero a trozos.
type pistasLeidas struct {
	lineal     pdfDict
	paginas    [][2]int   // de qué byte a qué byte va cada una
	objetos    []int      // cuántos objetos lleva
	comparte   [][][2]int // los trozos de otras que usa cada una
	marcadores [2]int     // el índice
}

// leerPistas las interpreta por su cuenta, según el anexo F: lo escrito no se da por bueno
// porque lo entienda quien lo escribió.
func leerPistas(t *testing.T, d *PDFDoc) (p pistasLeidas) {
	t.Helper()
	datos := d.buf
	numero := func(re string) (n int) {
		if m := regexp.MustCompile(re).FindSubmatch(datos[:400]); len(m) == 2 {
			n, _ = strconv.Atoi(string(m[1]))
		}
		return n
	}
	o, err := d.objeto(numero(`(\d+) 0 obj`))
	if err != nil {
		t.Fatal(err)
	}
	p.lineal, _ = o.(pdfDict)
	h, _ := p.lineal["H"].(pdfArray)
	en, largo := int(h[0].(int64)), int(h[1].(int64))
	numPistas, _ := strconv.Atoi(string(datos[en : en+bytes.IndexByte(datos[en:], ' ')]))
	o, _ = d.objeto(numPistas)
	fl, _ := o.(*pdfStream)
	if fl == nil {
		t.Fatalf("en %d no están las pistas: %.40q", en, datos[en:])
	}
	bruto, err := d.datosDeFlujo(fl)
	if err != nil {
		t.Fatal(err)
	}
	r := &lectorDeBits{datos: bruto}
	leer := func(n int) int { v, _ := r.leer(n); return int(v) } //nolint:gosec // de 32 bits como mucho
	columna := func(cuantos, menos, ancho int) []int {
		out := make([]int, cuantos)
		for i := range out {
			out[i] = menos + leer(ancho)
		}
		r.alinearAByte()
		return out
	}
	corrido := func(x int) int { // las pistas hablan como si ellas no estuvieran
		if x >= en {
			return x + largo
		}
		return x
	}
	n := int(p.lineal["N"].(int64))
	menosObjetos, primera, bitsObjetos := leer(32), corrido(leer(32)), leer(16)
	menosLargo, bitsLargo := leer(32), leer(16)
	r.pos += 32 + 16 + 32 + 16
	bitsUsa, bitsLugar := leer(16), leer(16)
	r.pos += 32
	p.objetos = columna(n, menosObjetos, bitsObjetos)
	largos := columna(n, menosLargo, bitsLargo)
	usa := columna(n, 0, bitsUsa)
	lugares := make([][]int, n)
	for i, x := range usa {
		for range x {
			lugares[i] = append(lugares[i], leer(bitsLugar))
		}
	}
	// La primera página está donde empieza y las demás van detrás de la suya, seguidas.
	x := primera
	for _, l := range largos {
		p.paginas = append(p.paginas, [2]int{x, x + l})
		x += l
	}

	r.pos = 8 * int(fl.Dict["S"].(int64))
	_, compartidosEn := leer(32), corrido(leer(32))
	enLaPrimera, grupos := leer(32), leer(32)
	r.pos += 16
	menosPeso, bitsPeso := leer(32), leer(16)
	pesos := columna(grupos, menosPeso, bitsPeso)
	sitios := make([][2]int, grupos)
	x = primera
	for i, l := range pesos {
		if i == enLaPrimera {
			x = compartidosEn
		}
		sitios[i] = [2]int{x, x + l}
		x += l
	}
	for _, ls := range lugares {
		var suyos [][2]int
		for _, k := range ls {
			suyos = append(suyos, sitios[k])
		}
		p.comparte = append(p.comparte, suyos)
	}
	if o, hay := fl.Dict["O"].(int64); hay {
		r.pos = 8*int(o) + 32
		desde := corrido(leer(32))
		r.pos += 32
		p.marcadores = [2]int{desde, desde + leer(32)}
	}
	return p
}

// bastaCon dice si con lo que mandan bajar las pistas para una página está todo lo que hace
// falta para verla: el principio del fichero, su trozo y los que comparte.
func (p pistasLeidas) bastaCon(t *testing.T, d *PDFDoc, i int) {
	t.Helper()
	trozos := append([][2]int{{0, int(p.lineal["H"].(pdfArray)[0].(int64))}, p.paginas[i]}, p.comparte[i]...)
	pag, err := d.Pagina(i)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[int]bool{}
	var mirar func(o pdfObj)
	mirar = func(o pdfObj) {
		switch v := o.(type) {
		case pdfRef:
			if vistos[v.Num] {
				return
			}
			vistos[v.Num] = true
			en := int(d.xref[v.Num].offset)
			if !slices.ContainsFunc(trozos, func(x [2]int) bool { return en >= x[0] && en < x[1] }) {
				t.Errorf("la página %d necesita el objeto %d, que está en %d, y las pistas mandan bajar %v", i+1, v.Num, en, trozos)
			}
			mirar(d.resolver(v))
		case pdfArray:
			for _, x := range v {
				mirar(x)
			}
		case pdfDict:
			for k, x := range v {
				// Lo de arriba, lo de los otros sitios del campo y la miniatura no son de la página.
				if k != "Kids" && k != "Thumb" && k != "P" && (k != "Parent" || v["Type"] != pdfName("Page")) {
					mirar(x)
				}
			}
		case *pdfStream:
			mirar(v.Dict)
		}
	}
	mirar(pag.dict)
}

func TestParaLaWeb(t *testing.T) {
	protegido := func(conID bool) func(*PDFDoc) *PDFDoc {
		return func(d *PDFDoc) *PDFDoc {
			datos, err := ProtegerPDF(d, OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
			if err != nil {
				t.Fatal(err)
			}
			if !conID {
				datos = bytes.Replace(datos, []byte("/ID ["), []byte("/IX ["), 1)
			}
			if d, err = LeerPDFConClave(datos, "x"); err != nil {
				t.Fatal(err)
			}
			return d
		}
	}
	igual := func(d *PDFDoc) *PDFDoc { return d }
	for _, c := range []struct {
		nombre  string
		doc     *PDFDoc
		pasa    func(*PDFDoc) *PDFDoc
		clasica bool
		indice  bool
	}{
		{nombre: "normal", doc: docParaLaWeb(t, ""), pasa: igual},
		{nombre: "con el índice abierto", doc: docParaLaWeb(t, "/PageMode /UseOutlines"), pasa: igual, indice: true},
		{nombre: "PDF/A-1", doc: docParaLaWeb(t, "/Metadata 55 0 R", metadatosPDFA("1")), pasa: igual, clasica: true},
		{nombre: "protegido", doc: docParaLaWeb(t, ""), pasa: protegido(true), clasica: true},
		{nombre: "protegido y sin /ID", doc: docParaLaWeb(t, ""), pasa: protegido(false), clasica: true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			antes := c.pasa(c.doc)
			salida, res, err := ComprimirParaLaWebPDF(antes, CompresionSinPerdida)
			if err != nil {
				t.Fatal(err)
			}
			d, err := LeerPDFConClave(salida, "x")
			if err != nil {
				t.Fatal(err)
			}
			if d.reparado || !d.Huella().ParaLaWeb || res.Despues != len(salida) {
				t.Errorf("reparado = %v, para la web = %v, ocupa %d y dice %d", d.reparado, d.Huella().ParaLaWeb, len(salida), res.Despues)
			}
			if clasica := bytes.Contains(salida, []byte("\nxref\n")) && !bytes.Contains(salida, []byte("/ObjStm")); clasica != c.clasica {
				t.Errorf("con la tabla clásica = %v", clasica)
			}
			if !c.clasica {
				enSuSitio(t, d)
			}
			// En los cifrados de antes la clave sale del /ID: el que había, también si no había.
			if antes.cripto != nil && !bytes.Equal(d.primerID(), antes.cripto.id0) {
				t.Errorf("el /ID era %x y es %x", antes.cripto.id0, d.primerID())
			}
			for i := range 3 {
				if !mismosPixeles(t, antes, d, i) {
					t.Errorf("la página %d no se ve igual", i+1)
				}
			}
			arbol, _ := d.resolver(d.catalogo()["Pages"]).(pdfDict)
			paginas, _ := arbol["Kids"].(pdfArray)
			p := leerPistas(t, d)
			for i, x := range p.paginas {
				suya := numeroDe(paginas[i])
				if en := int(d.xref[suya].offset); en != x[0] {
					t.Errorf("la página %d está en %d y las pistas dicen %d", i+1, en, x[0])
				}
				if n := bytes.Count(salida[x[0]:x[1]], []byte(" 0 obj\n")); n != p.objetos[i] || !bytes.HasSuffix(salida[:x[1]], []byte("\nendobj\n")) {
					t.Errorf("la página %d lleva %d objetos y las pistas dicen %d", i+1, n, p.objetos[i])
				}
				p.bastaCon(t, d, i)
			}
			// La primera lo lleva todo; la segunda comparte su imagen y, con la tercera, la letra.
			if hay := []int{len(p.comparte[0]), len(p.comparte[1]), len(p.comparte[2])}; !slices.Equal(hay, []int{0, 2, 2}) {
				t.Errorf("comparten %v", hay)
			}
			dice := map[pdfName]int{}
			for _, k := range []pdfName{"Linearized", "L", "O", "E", "N", "T"} {
				dice[k] = int(p.lineal[k].(int64))
			}
			tabla := bytes.LastIndex(salida, []byte(" 0 obj\n"))
			tabla = bytes.LastIndexByte(salida[:tabla], '\n') + 1
			if c.clasica {
				tabla = bytes.LastIndex(salida, []byte("\n0000000000 65535 f"))
			}
			if quiero := map[pdfName]int{"Linearized": 1, "L": len(salida), "O": numeroDe(paginas[0]), "E": p.paginas[0][1], "N": 3, "T": tabla}; !maps.Equal(dice, quiero) {
				t.Errorf("dice %v; quería %v", dice, quiero)
			}
			// Los marcadores van con la primera página solo si se abre enseñándolos.
			indice := int(d.xref[numeroDe(d.catalogo()["Outlines"])].offset)
			if c.indice && (p.marcadores[0] != indice || p.marcadores[1] != p.paginas[0][1]) || !c.indice && p.marcadores != [2]int{} {
				t.Errorf("el índice está en %d y las pistas dicen %v; la página acaba en %d", indice, p.marcadores, p.paginas[0][1])
			}
			// Con algo anexado ya no se ve antes, y se dice.
			anexado, err := AnadirAnotacionesPDF(d, []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "Nota"}})
			if err != nil {
				t.Fatal(err)
			}
			if d, err = LeerPDFConClave(anexado, "x"); err != nil || d.Huella().ParaLaWeb {
				t.Errorf("con un comentario anexado: %v, para la web = %v", err, d.Huella().ParaLaWeb)
			}
		})
	}
}

// Lo que solo se apunta para ir más deprisa se deja si pesa más que lo que ahorra, y ni lo
// repartido ni el orden cambian.
func TestRepartirLinealSinApuntarLoCompartido(t *testing.T) {
	pagina := func(refs ...int) objetoSalida {
		a := make(pdfArray, len(refs))
		for i, n := range refs {
			a[i] = pdfRef{Num: n}
		}
		return objetoSalida{valor: pdfDict{"Type": pdfName("Page"), "Annots": a}}
	}
	cuerpos := []objetoSalida{pagina(4), pagina(4, 5, 6), pagina(5, 7), {valor: pdfDict{}}, {valor: pdfDict{}}, {valor: pdfDict{}}, {valor: pdfDict{}}, {valor: pdfDict{"Type": pdfName("Catalog")}}}
	con, sin := repartirLineal(cuerpos, []int{1, 2, 3}, []int{8}, 3), repartirLineal(cuerpos, []int{1, 2, 3}, []int{8}, 2)
	if hay := fmt.Sprint(con.paginas, con.compartidos, con.usa); hay != "[[1 4] [2 6] [3 7]] [5] [[] [1 2] [2]]" {
		t.Errorf("reparte %s", hay)
	}
	if hay := fmt.Sprint(sin.paginas, sin.compartidos, sin.usa); hay != "[[1 4] [2 6] [3 7]] [5] [[] [] []]" {
		t.Errorf("sin apuntar reparte %s", hay)
	}
}

// Por la operación: para la web se da siempre lo escrito, aunque ocupe más que el original; sin
// pedirlo, lo de siempre.
func TestComprimirParaLaWebPorLaOperacion(t *testing.T) {
	d := reabrir(t, mustComprimir(t, docParaLaWeb(t, "")))
	for web, quiero := range map[string]bool{"": false, "0": false, "1": true} {
		r, err := ApplyToolOperation(d, map[string]string{"op": "comprimir", "nivel": "sin-perdida", "web": web})
		if err != nil {
			t.Fatal(err)
		}
		if hay := reabrir(t, r.Data).Huella().ParaLaWeb; hay != quiero || (r.Compression.Despues > r.Compression.Antes) != quiero {
			t.Errorf("web=%q: para la web = %v, de %d a %d", web, hay, r.Compression.Antes, r.Compression.Despues)
		}
	}
}

// Un número que se llama /Linearized pero no es el largo del fichero, o que no es de ningún
// diccionario, no cuenta.
func TestNoTodoLoQueDiceLinearizedLoEs(t *testing.T) {
	salida, _, err := ComprimirParaLaWebPDF(docParaLaWeb(t, ""), CompresionSinPerdida)
	if err != nil {
		t.Fatal(err)
	}
	for de, a := range map[string]string{"/Linearized 1": "/Linearized 2", "/Linearized": "/Linearised", "<< /E": "   /E", "/L ": "/M "} {
		if hay := (&PDFDoc{buf: bytes.Replace(salida, []byte(de), []byte(a), 1)}).seVeAntes(); hay != (a == "/Linearized 2") {
			t.Errorf("con %q en vez de %q = %v", a, de, hay)
		}
	}
	if (&PDFDoc{}).seVeAntes() {
		t.Error("un fichero vacío no se ve antes")
	}
}
