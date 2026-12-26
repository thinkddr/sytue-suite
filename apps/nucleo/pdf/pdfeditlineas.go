// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"strings"
	"unicode/utf8"
)

// Líneas escritas a trozos al editar.
//
// Muchos generadores pintan una línea con un operador por palabra o por trozo
// de palabra: un `Td` entre «Broad», «Agency» y «Announcement» (pdfplumber),
// o «Ov», «er» y «view» partidos por el kerning (PDFBOX-3044). Cada operador
// era un fragmento, y cambiar una frase obligaba a editarla palabra a palabra,
// sin poder pasar una letra de una a otra.
//
// Así que los operadores seguidos que pintan la misma línea con la misma
// letra, el mismo color y en el mismo contenido marcado se editan como un
// fragmento: el del primero, con el texto y la anchura de todos. Los huecos
// entre ellos se leen como en el texto de la página (de emEspacioFragmento en
// adelante, un espacio) y al reescribir vuelven a ser huecos (huecoPalabra),
// como los del TJ de LaTeX: así no hace falta un espacio que la fuente, en
// subconjunto, a menudo no trae. Lo nuevo va en el primer operador y los demás
// se vacían, como en una marca con /ActualText (planearMarcas).
//
// Lo que no se junta, según lo medido en el corpus:
//   - un hueco de más de emHuecoLinea: a partir de ahí son celdas de una tabla o
//     una etiqueta con su valor («Rank» «Name», «性别:» «男»), y cada uno tiene
//     que seguir en su sitio;
//   - un solape de más de emSolapeLinea: una letra repintada encima de sí misma
//     para simular la negrita no es otra letra;
//   - otra fuente, tamaño, color, CTM o contenido marcado: un operador pinta con
//     una sola, y vaciar uno de otro contenido marcado cambiaría lo que dice el
//     árbol de estructura;
//   - la escritura de derecha a izquierda, el árabe y las índicas, que se
//     reescriben con su orden, sus formas y sus sílabas, operador a operador.
const (
	emHuecoLinea  = 0.6
	emSolapeLinea = 0.15
	// emBaseLinea es cuánto pueden separarse de través dos trozos de una línea.
	emBaseLinea = 0.1
)

// deUnaLinea son los fragmentos de la línea que empieza en ops[i], y dónde
// acaba: uno si se juntan, el de cada operador si no.
func deUnaLinea(ops []opTexto, i int) ([]FragmentoEditable, int) {
	j := grupoDeLinea(ops, i)
	if f, ok := fragmentoDeLinea(ops[i:j]); ok {
		return []FragmentoEditable{f}, j
	}
	return sueltos(ops[i:j]), j
}

// grupoDeLinea es el final del grupo de operadores que se editan con ops[i]
// como una línea: los que le siguen y se le pueden juntar (juntables).
func grupoDeLinea(ops []opTexto, i int) int {
	j := i + 1
	for j < len(ops) && juntables(ops[i], ops[j-1], ops[j]) {
		j++
	}
	// Lo que viene detrás tiene que colocarse por su cuenta: con los compañeros
	// vaciados, empezaría donde empezaba el último y no donde acababa.
	for j > i+1 && j < len(ops) && !ops[j].posicionado {
		j--
	}
	return j
}

// juntables dice si el operador b va justo detrás del a en la línea que empieza
// primero, pintado igual y a un hueco de palabra como mucho.
func juntables(primero, a, b opTexto) bool {
	if b.f.marca != 0 || b.f.fuente != a.f.fuente || a.f.fuente.vertical ||
		b.tamano != a.tamano || b.escalaH != a.escalaH || b.subida != a.subida || !mismaOrientacion(b.antes, a.antes) ||
		b.ctm != a.ctm || b.relleno != a.relleno || b.trazo != a.trazo || b.modo != a.modo ||
		b.tramoMarcado != a.tramoMarcado || !porLinea(a.f) || !porLinea(b.f) {
		return false
	}
	enTexto, em, ok := ejeDeLinea(primero)
	if !ok {
		return false
	}
	fin, _ := enTexto(a.despues)
	ini, traves := enTexto(b.antes)
	if math.Abs(traves) > emBaseLinea*em {
		return false
	}
	hueco := (inicioDeGlifos(b, ini) - fin) / emEnTexto(primero)
	return hueco >= -emSolapeLinea && hueco+a.aprieta <= emHuecoLinea
}

// porLinea: el fragmento de un operador se puede juntar con otros en una
// línea. Ni de derecha a izquierda, ni con formas o sílabas que modelar, ni con
// letras que no se sabe qué son.
func porLinea(f FragmentoEditable) bool {
	return f.ordenVisual && !f.LetrasDesconocidas && !strings.ContainsFunc(f.Texto, esRTL) &&
		!necesitaModelado(f.Texto) && !necesitaSilabas(f.Texto)
}

// inicioDeGlifos es dónde empieza el primer glifo de o, que empieza en ini:
// tras el desplazamiento con que abre su TJ.
func inicioDeGlifos(o opTexto, ini float64) float64 {
	return ini - o.f.prefijoTJ/1000*o.tamano*o.escalaH
}

// emEnTexto es lo que mide un em de la letra de o a lo largo de su línea, en
// el espacio del texto (ejeDeLinea).
func emEnTexto(o opTexto) float64 {
	return math.Abs(o.tamano) * o.escalaH
}

// fragmentoDeLinea junta un grupo de grupoDeLinea en un fragmento. Con uno solo,
// es el suyo.
func fragmentoDeLinea(grupo []opTexto) (FragmentoEditable, bool) {
	primero := grupo[0]
	if len(grupo) == 1 {
		return primero.f, primero.hay
	}
	enTexto, _, ok := ejeDeLinea(primero)
	if !ok {
		return FragmentoEditable{}, false
	}
	f := primero.f
	var texto strings.Builder
	suma, n := 0.0, 0
	inicio, fin, previo := math.Inf(1), 0.0, 0.0
	for k, o := range grupo {
		ini, _ := enTexto(o.antes)
		acaba, _ := enTexto(o.despues)
		glifos := inicioDeGlifos(o, ini)
		if k > 0 {
			hueco := (glifos - previo) / emEnTexto(primero)
			if hueco+grupo[k-1].aprieta > emEspacioFragmento && hayEspacioEntre(texto.String(), o.f.Texto) {
				texto.WriteByte(' ')
				suma -= hueco * 1000
				n++
			}
		}
		texto.WriteString(o.f.Texto)
		suma += o.f.huecoPalabra * float64(o.f.huecosTJ)
		n += o.f.huecosTJ
		inicio = min(inicio, glifos, acaba)
		fin = max(fin, ini, acaba)
		previo = acaba
	}
	if fin <= inicio {
		return FragmentoEditable{}, false
	}
	f.Texto = texto.String()
	f.huecoPalabra, f.huecosTJ = 0, n
	if n > 0 {
		f.huecoPalabra = suma / float64(n)
	}
	abarcar(&f, grupo, inicio, fin)
	return f, strings.TrimSpace(f.Texto) != ""
}

// hayEspacioEntre: un hueco entre lo que va antes y lo que va después es un
// espacio, como en el TJ (textoConHuecosDeTJ): si ninguno lo trae ya y no son
// de una escritura que no separa las palabras.
func hayEspacioEntre(antes, despues string) bool {
	ultima, _ := utf8.DecodeLastRuneInString(antes)
	return antes != "" && despues != "" && !strings.HasSuffix(antes, " ") && !strings.HasPrefix(despues, " ") &&
		!sinEspaciosEntrePalabras(string(ultima)) && !sinEspaciosEntrePalabras(despues)
}
