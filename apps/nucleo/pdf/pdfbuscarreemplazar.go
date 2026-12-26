// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Buscar y reemplazar en TODO el documento.
//
// La edición de texto ya existía, pero por fragmento y página: para cambiar el
// nombre de una empresa en un contrato de cuarenta páginas había que ir página
// a página buscando a ojo. Es de lo que más se usa en un editor de PDF de pago
// y de lo que peor se hace a mano.
//
// La diferencia con un procesador de textos, y hay que decirla antes: un PDF
// guarda posiciones, no párrafos. Sustituir «Acme» por «Corporación Industrial
// Acme» NO empuja el resto de la línea; el texto se encoge para caber, y pasado
// cierto punto se nota. Por eso la búsqueda devuelve, para cada coincidencia,
// si el reemplazo CABE — y la interfaz lo enseña antes de tocar nada.
package pdf

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// BusquedaReemplazo describe qué cambiar.
type BusquedaReemplazo struct {
	Buscar     string `json:"buscar"`
	Reemplazar string `json:"reemplazar"`
	// DistinguirMayusculas: por defecto NO, que es lo que espera quien busca el
	// nombre de una empresa escrito de tres formas distintas en el mismo pliego.
	DistinguirMayusculas bool `json:"distinguir_mayusculas"`
	// SoloPaginas acota la búsqueda (0-based). Vacío = todo el documento.
	SoloPaginas []int `json:"solo_paginas,omitempty"`
}

// Coincidencia es un fragmento que casa, con lo que pasaría al cambiarlo.
type Coincidencia struct {
	Pagina  int    `json:"pagina"`
	ID      int    `json:"id"`
	Antes   string `json:"antes"`
	Despues string `json:"despues"`
	// Cabe dice si el texto nuevo entra en el hueco del viejo SIN encogerlo
	// tanto que se note. Falso no impide el cambio: avisa de que ese fragmento
	// va a quedar apretado, que es la única forma honesta de ofrecer esto.
	Cabe bool `json:"cabe"`
}

// maxCoincidencias acota la respuesta. Buscar «de» en un pliego devuelve miles
// y ninguna interfaz enseña eso.
const maxCoincidencias = 500

// encogidoQueSeNota es el límite a partir del cual el ajuste entre caracteres
// deja de ser invisible. Un 12 % de más ya se lee apretado en un párrafo.
const encogidoQueSeNota = 1.12

// holguraEnCaracteres es el crecimiento absoluto que se da por bueno pase lo que
// pase con la proporción. Dos caracteres los absorbe el interletraje de
// cualquier línea; es el umbral relativo el que manda en cuanto se pasa de ahí.
const holguraEnCaracteres = 2

// BuscarParaReemplazar devuelve lo que cambiaría, sin cambiar nada.
//
// Va antes del reemplazo a propósito: es lo que permite enseñar la lista, decir
// cuáles quedan apretadas y dejar que se elijan.
func (d *PDFDoc) BuscarParaReemplazar(b BusquedaReemplazo) ([]Coincidencia, error) {
	aguja := strings.TrimSpace(b.Buscar)
	if aguja == "" {
		return nil, fmt.Errorf("pdf: no se ha indicado qué buscar")
	}
	paginas, err := paginasABuscar(d, b.SoloPaginas)
	if err != nil {
		return nil, err
	}

	var out []Coincidencia
	for _, i := range paginas {
		if len(out) >= maxCoincidencias {
			break
		}
		a, err := d.AnalizarEdicion(i)
		if err != nil {
			// Una página ilegible no tumba la búsqueda: se sigue con las demás y
			// quien mira la lista ve lo que sí se pudo leer.
			continue
		}
		for _, f := range a.Fragmentos {
			nuevo, hay := sustituir(f.Texto, aguja, b.Reemplazar, b.DistinguirMayusculas)
			if !hay {
				continue
			}
			out = append(out, Coincidencia{
				Pagina: i, ID: f.ID, Antes: f.Texto, Despues: nuevo,
				Cabe: cabeEnElHueco(f, nuevo),
			})
			if len(out) >= maxCoincidencias {
				break
			}
		}
	}
	return out, nil
}

// ReemplazarEnDocumentoPDF aplica el cambio y devuelve cuántos fragmentos tocó.
//
// `soloEstos` limita a unos IDs concretos —los que se hayan marcado en la
// lista—; vacío significa todos los que casen.
func ReemplazarEnDocumentoPDF(doc *PDFDoc, b BusquedaReemplazo, soloEstos []Coincidencia) ([]byte, int, error) {
	salida, n, _, err := reemplazarEnDocumento(doc, b, soloEstos)
	return salida, n, err
}

// reemplazarEnDocumento es ReemplazarEnDocumentoPDF con el informe de la edición:
// cuántas letras nuevas hubo que escribir con otra fuente.
func reemplazarEnDocumento(doc *PDFDoc, b BusquedaReemplazo, soloEstos []Coincidencia) ([]byte, int, informeEdicion, error) {
	coincidencias, err := doc.BuscarParaReemplazar(b)
	if err != nil {
		return nil, 0, informeEdicion{}, err
	}
	if len(coincidencias) == 0 {
		return nil, 0, informeEdicion{}, fmt.Errorf("pdf: no se encontró %q en el documento", b.Buscar)
	}
	if len(soloEstos) > 0 {
		elegidos := make(map[[2]int]bool, len(soloEstos))
		for _, c := range soloEstos {
			elegidos[[2]int{c.Pagina, c.ID}] = true
		}
		filtradas := coincidencias[:0]
		for _, c := range coincidencias {
			if elegidos[[2]int{c.Pagina, c.ID}] {
				filtradas = append(filtradas, c)
			}
		}
		coincidencias = filtradas
		if len(coincidencias) == 0 {
			return nil, 0, informeEdicion{}, fmt.Errorf("pdf: ninguna de las coincidencias elegidas sigue estando")
		}
	}

	cambios := make([]CambioDeTexto, 0, len(coincidencias))
	for _, c := range coincidencias {
		cambios = append(cambios, CambioDeTexto{Pagina: c.Pagina, ID: c.ID, Nuevo: c.Despues})
	}
	salida, informe, err := editarTexto(doc, cambios)
	if err != nil {
		return nil, 0, informeEdicion{}, err
	}
	return salida, len(cambios), informe, nil
}

// paginasABuscar valida el filtro de páginas.
func paginasABuscar(d *PDFDoc, solo []int) ([]int, error) {
	if len(solo) == 0 {
		todas := make([]int, d.NumPaginas())
		for i := range todas {
			todas[i] = i
		}
		return todas, nil
	}
	for _, i := range solo {
		if i < 0 || i >= d.NumPaginas() {
			return nil, fmt.Errorf("pdf: la página %d no existe", i+1)
		}
	}
	return solo, nil
}

// sustituir cambia TODAS las apariciones dentro de un fragmento, con la regla
// de buscar de la suite (buscar.Rangos: sin mayúsculas ni acentos, «reunion»
// casa con «reunión») salvo que se pida distinguir mayúsculas, que compara tal
// cual. Y en los dos casos, un espacio de la aguja casa con cualquier tramo de
// blancos: en un PDF el hueco entre palabras es de posición, no de caracteres,
// y «fin.  Sigue», con los dos espacios tras el punto de muchos documentos, no
// salía al buscar «fin. Sigue» (PDFium junta los blancos al extraer el texto).
//
// Las ligaduras («ﬁ», «ﬀ», «ﬃ»…) y las formas de presentación se buscan como
// las letras que son, igual que al extraer el texto (sinFormasDePresentacion):
// el fragmento trae el glifo que dibuja el PDF, y «oﬁcina» no salía al buscar
// «oficina», que el visor sí encuentra. Lo que no se sustituye se queda como
// estaba, con su ligadura; solo una que la coincidencia corta por la mitad
// pasa a letras, para no perder la «f» de «deﬁne» al cambiar «ine».
//
// Se sustituye sobre las runas del original: buscar en el texto en minúsculas
// y cortar el original por esas posiciones perdía letras cuando una cambia de
// largo al pasar a minúscula («Ⱥ», el signo de Kelvin).
func sustituir(texto, aguja, nuevo string, distinguir bool) (string, bool) {
	rs := []rune(texto)
	// letras es el texto con cada forma de presentación hecha letras; grupo[i]
	// es donde empiezan, en letras, las de la runa i del original.
	letras := make([]rune, 0, len(rs))
	grupo := make([]int, 0, len(rs)+1)
	for _, r := range rs {
		grupo = append(grupo, len(letras))
		if esFormaDePresentacion(r) {
			letras = append(letras, []rune(sinFormasDePresentacion(string(r)))...)
			continue
		}
		letras = append(letras, r)
	}
	grupo = append(grupo, len(letras))
	// El texto con cada tramo de blancos hecho un espacio y, de cada runa suya,
	// la de `letras` en que empieza.
	plano := make([]rune, 0, len(letras))
	origen := make([]int, 0, len(letras)+1)
	for i, r := range letras {
		if unicode.IsSpace(r) {
			if n := len(plano); n > 0 && plano[n-1] == ' ' {
				continue
			}
			r = ' '
		}
		plano = append(plano, r)
		origen = append(origen, i)
	}
	origen = append(origen, len(letras))
	aguja = strings.Join(strings.Fields(sinFormasDePresentacion(aguja)), " ")
	var rangos [][2]int
	if distinguir {
		rangos = rangosExactos(plano, []rune(aguja))
	} else {
		rangos = buscar.Rangos(plano, aguja)
	}
	if len(rangos) == 0 {
		return texto, false
	}
	var b strings.Builder
	// copiar escribe letras[desde:hasta] con las runas del original que caben
	// enteras, y en letras las que el corte parte.
	copiar := func(desde, hasta int) {
		i := sort.Search(len(rs), func(i int) bool { return grupo[i+1] > desde })
		for k := desde; k < hasta; {
			if grupo[i] >= desde && grupo[i+1] <= hasta {
				b.WriteRune(rs[i])
				k = grupo[i+1]
				i++
				continue
			}
			b.WriteRune(letras[k])
			k++
			if k >= grupo[i+1] {
				i++
			}
		}
	}
	hecho := 0
	for _, rg := range rangos {
		copiar(hecho, origen[rg[0]])
		b.WriteString(nuevo)
		hecho = origen[rg[1]]
	}
	copiar(hecho, len(letras))
	return b.String(), true
}

// rangosExactos son las apariciones de aguja en pajar, runa a runa y sin
// solaparse, como rangos [inicio, fin).
func rangosExactos(pajar, aguja []rune) [][2]int {
	if len(aguja) == 0 {
		return nil
	}
	var out [][2]int
	for j := 0; j+len(aguja) <= len(pajar); {
		if !slices.Equal(pajar[j:j+len(aguja)], aguja) {
			j++
			continue
		}
		out = append(out, [2]int{j, j + len(aguja)})
		j += len(aguja)
	}
	return out
}

// cabeEnElHueco estima si el texto nuevo entra sin apretarse de forma visible.
//
// Se compara por número de caracteres y no midiendo la fuente: el ancho exacto
// depende de la fuente vigente en ese punto del flujo, que aquí no está a mano,
// y errar por poco en un aviso es mejor que no dar el aviso. El fragmento
// conoce su ancho real, así que la proporción es la parte fiable.
//
// La proporción SOLA no vale para fragmentos cortos: en uno de cuatro letras,
// una letra más ya es un 25 % y saltaba el aviso. Cambiar «Acme» por «Sytue» no
// es lo que este aviso viene a evitar —eso es meter un párrafo donde había una
// palabra—, y un aviso que salta siempre se aprende a ignorar.
func cabeEnElHueco(f FragmentoEditable, nuevo string) bool {
	viejos := len([]rune(f.Texto))
	nuevos := len([]rune(nuevo))
	if nuevos <= viejos || viejos == 0 {
		return true
	}
	if nuevos-viejos <= holguraEnCaracteres {
		return true
	}
	return float64(nuevos)/float64(viejos) <= encogidoQueSeNota
}
