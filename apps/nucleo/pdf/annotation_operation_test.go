// SPDX-License-Identifier: Apache-2.0
package pdf

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestAnnotationOperationUsesStrictExistingJSONAndIndexRules(t *testing.T) {
	doc := docDePrueba(t, "annotation original")
	for _, fields := range []map[string]string{
		{"op": "poner", "anotaciones": "[] {}"},
		{"op": "poner", "anotaciones": `[{"pagina":0,"tipo":"nota","unknown":true}]`},
		{"op": "poner"},
		{"op": "borrar", "indices": "1-3"},
		{"op": "borrar", "indices": "-1"},
		{"op": "borrar", "indices": ""},
		{"op": "responder", "indice": "100001"},
		{"op": "marcar", "indice": "0"},
		{"op": "missing"},
	} {
		if _, err := ApplyAnnotationOperation(doc, AnnotationOperationInput{Fields: fields, Author: "owner"}); err == nil {
			t.Fatal("malformed annotation operation accepted", fields["op"])
		}
	}
	if _, err := ParseNonNegativeIndices(strings.Repeat("1,", MaxSelectedPages+1)); err == nil {
		t.Fatal("unbounded index list accepted")
	}
	indices, err := ParseNonNegativeIndices("0, 2,, 5,2")
	if err != nil || !reflect.DeepEqual(indices, []int{0, 2, 5, 2}) {
		t.Fatal("legacy selection changed", indices, err)
	}
	if _, err := ApplyAnnotationOperation(nil, AnnotationOperationInput{}); err == nil {
		t.Fatal("nil document accepted")
	}
	_, err = ParseNonNegativeIndices("invalid")
	if _, ok := errors.AsType[*InputError](err); !ok {
		t.Fatal("invalid index lost client failure", err)
	}
}

func TestAnnotationOperationChangesLinks(t *testing.T) {
	doc := docDePrueba(t, "Private original text")
	apply := func(raw string) ([]byte, error) {
		return ApplyAnnotationOperation(doc, AnnotationOperationInput{Fields: map[string]string{"op": "enlaces", "anotaciones": raw}})
	}
	out, err := apply(`{"poner":[{"pagina":0,"rect":[10,10,60,20],"url":"www.example.org","destino":-1}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if links := reabrir(t, out).EnlacesDelDocumento(); len(links) != 1 || links[0].URL != "https://www.example.org" {
		t.Fatal("link lost", links)
	}
	for raw, code := range map[string]string{
		`{"poner":[{"pagina":0,"rect":[10,10,60,20],"destino":99}]}`: "pdf_link_invalid",
		`{"direcciones":true}`: "pdf_links_none",
	} {
		_, err := apply(raw)
		if failure := DescribeOperationError(err); err == nil || failure.Code != code {
			t.Errorf("%s: %+v; want %s", raw, failure, code)
		}
	}
	if _, err := apply(`{"poner":[],"otra":1}`); err == nil {
		t.Error("unknown fields accepted")
	}
}

func TestAnnotationOperationChangesComments(t *testing.T) {
	doc := reabrir(t, pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F 4 >>"))
	out, err := ApplyAnnotationOperation(doc, AnnotationOperationInput{Fields: map[string]string{
		"op": "cambiar", "anotaciones": `[{"indice":0,"rect":[30,30,90,70],"texto":"new"}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if a := reabrir(t, out).AnotacionesDelDocumento()[0]; a.Texto != "new" || a.Rect != [4]float64{30, 30, 90, 70} {
		t.Errorf("%+v", a)
	}
	if _, err := ApplyAnnotationOperation(doc, AnnotationOperationInput{Fields: map[string]string{"op": "cambiar", "anotaciones": "[]"}}); err == nil {
		t.Error("an empty change accepted")
	}
}

func TestAnnotationOperationErases(t *testing.T) {
	doc := reabrir(t, pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /Ink /Rect [10 40 90 60] /InkList [[20 50 80 50]] /F 4 >>"))
	out, err := ApplyAnnotationOperation(doc, AnnotationOperationInput{Fields: map[string]string{
		"op": "goma", "anotaciones": `[{"pagina":0,"puntos":[[50,50]],"radio":5}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := trazosDe(reabrir(t, out), 0); got != "20 50 44.5 50 | 55.5 50 80 50" {
		t.Errorf("left %q", got)
	}
	_, err = ApplyAnnotationOperation(doc, AnnotationOperationInput{Fields: map[string]string{"op": "goma", "anotaciones": `[{"puntos":[[50,90]],"radio":5}]`}})
	if failure := DescribeOperationError(err); failure.Code != "pdf_nothing_to_erase" || failure.Status != 422 {
		t.Errorf("%+v", failure)
	}
}
