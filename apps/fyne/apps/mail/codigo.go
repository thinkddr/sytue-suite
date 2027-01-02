// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// El código de un correo de verificación («Tu código es 123 456»), para copiarlo de un
// toque en vez de seleccionarlo a mano.
//
// Se busca la palabra «código» —en los 26 idiomas empieza por unas pocas raíces— y el
// primer número de cuatro a ocho cifras que la sigue. Ante la duda, nada: un botón que
// copia un importe o un teléfono es peor que no tenerlo.
//
// Gemelo de `apps/frontend/apps/mail/src/lib/codigoVerificacion.ts`; los casos de los dos,
// en `testdata/codigos.json`.

var (
	// claveCodigo son las raíces de «código» en los 26 idiomas, ya plegadas.
	claveCodigo = expresion.Perezosa(`(?:^|[^\p{L}])(?:cod|kod|kood|κωδικ|код|(?:pin|otp)(?:$|[^\p{L}]))`)
	// otroCodigo: «código postal», «código de descuento» también son códigos, y no son estos.
	otroCodigo = expresion.Perezosa(`postal|\bzip\b|promo|descuento|discount|rabat|cupon|coupon|\biban\b|\bswift\b`)
	numeros    = expresion.Perezosa(`\d{3}[ -]\d{3}|\d+`)
	// letraDelServicio es la «G-» de «G-123456».
	letraDelServicio = expresion.Perezosa(`(?:^|[^\p{L}\d])\p{Lu}-$`)
)

const (
	// topeCodigo es hasta dónde se mira: un correo de verificación es corto y lo dice al principio.
	topeCodigo = 6000
	// lineasDespues son cuántas líneas con texto detrás de la palabra puede estar el número.
	lineasDespues = 3
)

func esCifra(r rune) bool { return r >= '0' && r <= '9' }

// vecinos son los dos caracteres de antes y los dos de después; en un extremo, el
// comodín de `utf8`, que no es letra, cifra ni signo.
func vecinos(antes, despues string) (a1, a2, d1, d2 rune) {
	a1, n := utf8.DecodeLastRuneInString(antes)
	a2, _ = utf8.DecodeLastRuneInString(antes[:len(antes)-n])
	d1, n = utf8.DecodeRuneInString(despues)
	d2, _ = utf8.DecodeRuneInString(despues[n:])
	return a1, a2, d1, d2
}

func codigoEn(linea string) string {
	for _, m := range numeros.FindAllStringIndex(linea, -1) {
		previo := linea[:m[0]]
		antes, masAntes, despues, masDespues := vecinos(previo, linea[m[1]:])
		// Pegado a letras, a otra cifra o a un signo de número, es parte de otra cosa: un
		// importe, una fecha, un teléfono, una referencia. «G-123456» sí es un código.
		switch {
		case esCifra(antes), unicode.IsLetter(antes), strings.ContainsRune(".,/+#€$£_", antes),
			antes == ' ' && esCifra(masAntes),
			antes == '-' && !letraDelServicio.MatchString(previo),
			esCifra(despues), unicode.IsLetter(despues), strings.ContainsRune("/%€$£_-", despues),
			strings.ContainsRune(".,: ", despues) && esCifra(masDespues),
			despues == ' ' && strings.ContainsRune("€$£%", masDespues):
			continue
		}
		cifras := strings.NewReplacer(" ", "", "-", "").Replace(linea[m[0]:m[1]])
		if len(cifras) < 4 || len(cifras) > 8 {
			continue
		}
		if len(cifras) == 4 && (strings.HasPrefix(cifras, "19") || strings.HasPrefix(cifras, "20")) {
			continue // un año
		}
		return cifras
	}
	return ""
}

// CodigoVerificacion es el código del mensaje, solo sus cifras, o "" si no lo parece.
func CodigoVerificacion(asunto, texto string) string {
	if r := []rune(texto); len(r) > topeCodigo {
		texto = string(r[:topeCodigo])
	}
	var lineas []string
	for l := range strings.SplitSeq(asunto+"\n"+texto, "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lineas = append(lineas, l)
		}
	}
	for i, l := range lineas {
		plegada := buscar.Plegar(l)
		if !claveCodigo.MatchString(plegada) || otroCodigo.MatchString(plegada) {
			continue
		}
		for _, cerca := range lineas[i:min(len(lineas), i+1+lineasDespues)] {
			if c := codigoEn(cerca); c != "" {
				return c
			}
		}
	}
	return ""
}
