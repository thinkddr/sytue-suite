package pdf

import (
	"bytes"
	"fmt"
	"maps"
	"testing"
	"time"
)

// Los ataques de sombra («shadow attacks», Mainka, Mladenov y Rohlmann, NDSS
// 2021) y sus primos: después de firmar, una revisión cambia lo que se ve y se
// disfraza de lo que un validador deja pasar. La firma sigue íntegra; tiene que
// salir «modificada».
func TestVerificarAtaquesDeSombra(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	flujo := func(dict, datos string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(datos), datos)
	}
	const pagado = "BT /Helv 40 Tf 20 100 Td (PAGADO) Tj ET"
	firmado := firmarPara(t, reabrir(t, pdfConFormulario(t)), id, nil)
	// conCatalogo redefine el catálogo de `pdf` con una clave más.
	conCatalogo := func(pdf []byte, clave pdfName, valor pdfObj) []byte {
		d := reabrir(t, pdf)
		raiz, _ := d.trailer["Root"].(pdfRef)
		cat := maps.Clone(d.resolver(raiz).(pdfDict))
		cat[clave] = valor
		return anexarRevision(t, pdf, raiz.Num, string(serializarSinCifrar(objetoSalida{valor: cat})))
	}

	for _, c := range []struct {
		que string
		pdf []byte
	}{
		// El contenido de la página (objeto 4) reescrito con un /Type que se admitía
		// sin mirar qué era el objeto antes.
		{"contenido disfrazado de /DSS", anexarRevision(t, firmado, 4, flujo("/Type /DSS", pagado))},
		{"contenido disfrazado de /VRI", anexarRevision(t, firmado, 4, flujo("/Type /VRI", pagado))},
		{"contenido disfrazado de /Metadata", anexarRevision(t, firmado, 4, flujo("/Type /Metadata /Subtype /XML", pagado))},
		// El catálogo nuevo apunta su /DSS o su /Metadata al contenido de la página, y
		// luego se reescribe «como datos de validación».
		{"el /DSS apuntado al contenido", anexarRevision(t, conCatalogo(firmado, "DSS", pdfRef{Num: 4}), 4, flujo("", pagado))},
		{"el /Metadata apuntado al contenido", anexarRevision(t, conCatalogo(firmado, "Metadata", pdfRef{Num: 4}), 4, flujo("", pagado))},
	} {
		t.Run(c.que, func(t *testing.T) {
			f := unaFirma(t, verificar(t, c.pdf, esc.opciones(time.Now())))
			if f.Veredicto != VeredictoModificada || f.Cambios.Alcance != AlcanceOtros {
				t.Fatalf("veredicto=%s motivos=%v cambios=%+v; quería «modificada»", f.Veredicto, f.Motivos, f.Cambios)
			}
		})
	}

	// Ocultar y sustituir: lo firmado ya traía dos versiones del contenido, la
	// primera tapada por una revisión anterior a la firma; después, una revisión
	// que solo trae una tabla de referencias vuelve a apuntar a la primera. Ningún
	// objeto nuevo detrás de la firma, y la página cambia.
	t.Run("una tabla que apunta a lo tapado", func(t *testing.T) {
		sombra := anexarRevision(t, pdfConFormulario(t), 4, flujo("", pagado))
		tapado := int64(bytes.LastIndex(sombra, []byte("\n4 0 obj")) + 1)
		firmado := firmarPara(t, reabrir(t, anexarRevision(t, sombra, 4, flujo("", ""))), id, nil)
		f := unaFirma(t, verificar(t, apuntarA(t, firmado, 4, tapado), esc.opciones(time.Now())))
		if f.Veredicto != VeredictoModificada || f.Cambios.Alcance != AlcanceOtros {
			t.Fatalf("veredicto=%s motivos=%v cambios=%+v; quería «modificada»", f.Veredicto, f.Motivos, f.Cambios)
		}
	})
}

// apuntarA añade una revisión que solo trae una tabla de referencias: el objeto
// `num` pasa a leerse en `offset`.
func apuntarA(t *testing.T, pdf []byte, num int, offset int64) []byte {
	t.Helper()
	d := reabrir(t, pdf)
	antes, err := offsetDelUltimoXref(pdf)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.Write(pdf)
	b.WriteString("\n")
	xref := b.Len()
	raiz, _ := d.trailer["Root"].(pdfRef)
	tam, _ := comoEntero(d.trailer["Size"])
	fmt.Fprintf(&b, "xref\n%d 1\n%010d 00000 n \ntrailer\n<< /Size %d /Root %d 0 R /Prev %d >>\nstartxref\n%d\n%%%%EOF\n",
		num, offset, tam, raiz.Num, antes, xref)
	return b.Bytes()
}

// Lo que sí se puede reescribir en su sitio después de firmar, incluso tras una
// certificación /P 1: el XMP del catálogo, el /DSS y su /VRI. Pero solo si en la
// versión firmada eran eso y nada más: el mismo objeto usado también para pintar
// es un ataque de sombra.
func TestVerificarDatosQueNoSePintan(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	flujo := func(dict, datos string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(datos), datos)
	}
	// 5 es el XMP, 6 el /DSS y 7 su /VRI. `contenido` y `recursos` son los de la
	// página: ahí se cuela el uso que no debe tener.
	montar := func(contenido, recursos string) []byte {
		return pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R /Metadata 5 0 R /DSS 6 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents ` + contenido + ` /Resources ` + recursos + ` >>`,
			flujo("", "BT /Helv 12 Tf 20 100 Td (acta) Tj ET"),
			flujo("/Type /Metadata /Subtype /XML", "<x:xmpmeta xmlns:x='adobe:ns:meta/'/>"),
			`<< /Type /DSS /VRI 7 0 R >>`,
			`<< >>`,
		})
	}
	xmp := flujo("/Type /Metadata /Subtype /XML", "<x:xmpmeta xmlns:x='adobe:ns:meta/'><!-- otra --></x:xmpmeta>")
	for _, c := range []struct {
		que              string
		pdf              []byte
		num              int
		nuevo            string
		vale, validacion bool
	}{
		{"el XMP del catálogo", montar("4 0 R", "<< >>"), 5, xmp, true, true},
		{"el /DSS", montar("4 0 R", "<< >>"), 6, `<< /Type /DSS /VRI 7 0 R /Certs [] >>`, true, true},
		{"el /VRI", montar("4 0 R", "<< >>"), 7, `<< /ABCD << /Type /VRI >> >>`, true, true},
		{"el XMP que además se pinta", montar("[4 0 R 5 0 R]", "<< >>"), 5, xmp, false, false},
		{
			"el /DSS que además son los recursos de la página", montar("4 0 R", "6 0 R"), 6,
			`<< /Type /DSS /VRI 7 0 R /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Courier >> >> >>`, false, false,
		},
	} {
		t.Run(c.que, func(t *testing.T) {
			firmado := firmarPara(t, reabrir(t, c.pdf), id, nil)
			f := unaFirma(t, verificar(t, anexarRevision(t, firmado, c.num, c.nuevo), esc.opciones(time.Now())))
			if !c.vale {
				if f.Veredicto != VeredictoModificada || f.Cambios.Alcance != AlcanceOtros {
					t.Fatalf("veredicto=%s motivos=%v cambios=%+v; quería «modificada»", f.Veredicto, f.Motivos, f.Cambios)
				}
				return
			}
			if f.Veredicto != VeredictoValida || f.Cambios.Alcance != AlcancePermitidos || f.Cambios.soloValidacion != c.validacion {
				t.Fatalf("veredicto=%s motivos=%v cambios=%+v", f.Veredicto, f.Motivos, f.Cambios)
			}
		})
	}
}

// Borrar lo firmado también es cambiarlo: el texto de la página desaparece si su
// objeto deja de existir, y eso no es «nada nuevo detrás de la firma».
func TestVerificarObjetoBorradoTrasFirmar(t *testing.T) {
	esc := nuevoEscenario(t)
	id := esc.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	base := anexarRevision(t, pdfConFormulario(t), 4, "<< /Length 38 >>\nstream\nBT /Helv 12 Tf 20 100 Td (acta) Tj ET\nendstream")
	firmado := firmarPara(t, reabrir(t, base), id, nil)
	d := reabrir(t, firmado)
	raiz, _ := d.trailer["Root"].(pdfRef)
	tam, _ := comoEntero(d.trailer["Size"])
	antes, err := offsetDelUltimoXref(firmado)
	if err != nil {
		t.Fatal(err)
	}
	cola := func(tabla, trailer string) []byte {
		var b bytes.Buffer
		b.Write(firmado)
		b.WriteString("\n")
		xref := b.Len()
		fmt.Fprintf(&b, "xref\n%strailer\n<< /Size %d /Root %d 0 R %s>>\nstartxref\n%d\n%%%%EOF\n", tabla, tam, raiz.Num, trailer, xref)
		return b.Bytes()
	}
	// Una tabla sin /Prev que repite todo lo firmado menos el contenido.
	var todo bytes.Buffer
	for num := 1; num < int(tam); num++ {
		if e, ok := d.xref[num]; ok && num != 4 && !e.enFlujo {
			fmt.Fprintf(&todo, "%d 1\n%010d 00000 n \n", num, e.offset)
		}
	}
	for _, c := range []struct {
		que string
		pdf []byte
	}{
		{"marcado libre", cola("4 1\n0000000000 00001 f \n", fmt.Sprintf("/Prev %d ", antes))},
		{"fuera de una tabla sin /Prev", cola(todo.String(), "")},
	} {
		t.Run(c.que, func(t *testing.T) {
			f := unaFirma(t, verificar(t, c.pdf, esc.opciones(time.Now())))
			if f.Veredicto != VeredictoModificada || f.Cambios.Alcance != AlcanceOtros {
				t.Fatalf("veredicto=%s motivos=%v cambios=%+v; quería «modificada»", f.Veredicto, f.Motivos, f.Cambios)
			}
		})
	}
}
