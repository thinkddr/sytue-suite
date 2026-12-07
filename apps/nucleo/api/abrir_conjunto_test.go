// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

// conConjunto pone EnElConjunto durante el test: atiende dentro los enlaces cuyo
// esquema está en `secciones` y apunta todo lo que se le pregunta.
func conConjunto(t *testing.T, secciones ...string) *[]string {
	t.Helper()
	antes := EnElConjunto
	t.Cleanup(func() { EnElConjunto = antes })
	var preguntados []string
	EnElConjunto = func(u *url.URL) bool {
		preguntados = append(preguntados, u.String())
		return slices.Contains(secciones, u.Scheme)
	}
	return &preguntados
}

// TestUnaSeccionDelConjuntoSeAbreDentro: en Sytue One, abrir Docus desde Drive no se le
// pide al sistema (en macOS podría elegir la app suelta instalada al lado): lo atiende
// el anfitrión, con el MISMO enlace que se le habría dado al sistema, y no se toca ni el
// sistema ni la web. Lo que el anfitrión no atiende sigue como siempre, y sin anfitrión
// (las apps sueltas) EnElConjunto ni existe.
//
// VISTO EN ROJO: sin la consulta en AbrirEn y AbrirURL, el enlace de la sección llega al
// sistema y EnElConjunto no se pregunta nunca.
func TestUnaSeccionDelConjuntoSeAbreDentro(t *testing.T) {
	ref := Referencia{ID: "abc-123", Ruta: "/Docs/acta.odt"}
	enlaceDocs := "sytue-docs:/open-from-drive?file=abc-123&volver=%2FDocs"
	web := "https://calcus.sytue.eu/calcus/edit?id=x"
	enlaceSheets := "sytue-sheets:/calcus/edit?id=x"

	// Sin anfitrión: lo de siempre.
	antes := EnElConjunto
	EnElConjunto = nil
	t.Cleanup(func() { EnElConjunto = antes })
	suelta := &abridorDoble{}
	if !AbrirFichero(suelta, ApexProd, "", "acta.odt", ref) || !slices.Equal(suelta.urls, []string{enlaceDocs}) {
		t.Fatalf("una app suelta le da al sistema %v; quiero %q", suelta.urls, enlaceDocs)
	}

	preguntados := conConjunto(t, "sytue-docs", "sytue-sheets")
	dentro := &abridorDoble{}
	if !AbrirFichero(dentro, ApexProd, "acme", "acta.odt", ref) {
		t.Fatal("la sección atendió el fichero y AbrirFichero dice que no se abrió")
	}
	if err := AbrirURL(dentro, "sheets", web); err != nil {
		t.Fatal(err)
	}
	if len(dentro.urls) != 0 {
		t.Fatalf("lo de una sección llegó al sistema: %v", dentro.urls)
	}
	if !slices.Equal(*preguntados, []string{enlaceDocs, enlaceSheets}) {
		t.Fatalf("al anfitrión se le preguntó %v; quiero los enlaces que habría recibido el sistema", *preguntados)
	}

	// Lo que no es una sección (Mail, aquí) sigue al sistema y, si falla, a la web.
	*preguntados = nil
	fuera := &abridorDoble{falla: func(u string) bool { return strings.HasPrefix(u, "sytue-") }}
	if err := AbrirEn(fuera, ApexProd, "mail", "", "/mail/inbox"); err != nil {
		t.Fatal(err)
	}
	if len(*preguntados) != 1 || len(fuera.urls) != 2 || fuera.urls[0] != (*preguntados)[0] ||
		!strings.HasPrefix(fuera.urls[1], "https://") {
		t.Fatalf("Mail: preguntado %v, al sistema %v; quiero el esquema y luego la web", *preguntados, fuera.urls)
	}

	// Pages (solo web) y AbrirFuera no son enlaces de la suite: no se pregunta.
	*preguntados = nil
	if err := AbrirEn(&abridorDoble{}, ApexProd, "pages", "", "/"); err != nil {
		t.Fatal(err)
	}
	if err := AbrirFuera(&abridorDoble{}, "https://sytue.eu"); err != nil {
		t.Fatal(err)
	}
	if len(*preguntados) != 0 {
		t.Fatalf("se le preguntó al anfitrión por %v", *preguntados)
	}
}
