// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// VersionIndiceDeTexto es el formato de serialización vigente de IndiceDeTexto.
const VersionIndiceDeTexto = 1

const (
	// maxRunasExtractoIndice es la longitud máxima de un extracto devuelto por Buscar.
	maxRunasExtractoIndice = 140
)

// IndiceDeTexto es un índice invertido de texto completo sobre varios documentos PDF,
// incremental y serializable a JSON para búsquedas instantáneas sin reabrir los ficheros.
type IndiceDeTexto struct {
	Version    int                       `json:"version"`
	Documentos []DocIndexado             `json:"documentos"`
	Terminos   map[string][]PosteoIndice `json:"terminos"`

	porRuta map[string]int
}

// DocIndexado guarda los metadatos y el texto plano por página de un PDF indexado.
type DocIndexado struct {
	Ruta    string   `json:"ruta"`
	Nombre  string   `json:"nombre"`
	Huella  string   `json:"huella"`
	Paginas int      `json:"paginas"`
	Textos  []string `json:"textos"`
}

// PosteoIndice registra en qué documento y página aparece un término y con qué frecuencia.
type PosteoIndice struct {
	Doc        int `json:"d"`
	Pagina     int `json:"p"`
	Frecuencia int `json:"f"`
}

// OpcionesBusquedaIndice ajusta la búsqueda en un IndiceDeTexto.
type OpcionesBusquedaIndice struct {
	DistinguirMayusculas bool `json:"distinguir_mayusculas,omitempty"`
	PalabraCompleta      bool `json:"palabra_completa,omitempty"`
	Limite               int  `json:"limite,omitempty"`
}

// CoincidenciaIndice resume las apariciones de la consulta en una página (0-based).
type CoincidenciaIndice struct {
	Pagina      int    `json:"pagina"`
	Ocurrencias int    `json:"ocurrencias"`
	Extracto    string `json:"extracto"`
}

// ResultadoIndice es un documento que cumple todos los términos de la consulta.
type ResultadoIndice struct {
	Ruta          string               `json:"ruta"`
	Nombre        string               `json:"nombre"`
	Total         int                  `json:"total"`
	Coincidencias []CoincidenciaIndice `json:"coincidencias"`
}

// NuevoIndiceDeTexto crea un índice invertido vacío listo para indexar documentos.
func NuevoIndiceDeTexto() *IndiceDeTexto {
	return &IndiceDeTexto{
		Version:    VersionIndiceDeTexto,
		Documentos: []DocIndexado{},
		Terminos:   map[string][]PosteoIndice{},
		porRuta:    map[string]int{},
	}
}

// CargarIndiceDeTexto reconstruye un índice previamente serializado con Guardar.
func CargarIndiceDeTexto(datos []byte) (*IndiceDeTexto, error) {
	if len(datos) == 0 {
		return nil, inputError("The text index is empty.")
	}
	var idx IndiceDeTexto
	if err := json.Unmarshal(datos, &idx); err != nil {
		return nil, inputError(fmt.Sprintf("The text index is not valid JSON: %v", err))
	}
	if idx.Version != VersionIndiceDeTexto {
		return nil, inputError(fmt.Sprintf("Unsupported text index version %d.", idx.Version))
	}
	if idx.Documentos == nil {
		idx.Documentos = []DocIndexado{}
	}
	if idx.Terminos == nil {
		idx.Terminos = map[string][]PosteoIndice{}
	}
	for termino, posteos := range idx.Terminos {
		for _, p := range posteos {
			if p.Doc < 0 || p.Doc >= len(idx.Documentos) || p.Pagina < 0 || p.Pagina >= len(idx.Documentos[p.Doc].Textos) {
				return nil, inputError(fmt.Sprintf("The text index has an out-of-range posting for %q.", termino))
			}
		}
	}
	idx.reconstruirRutas()
	return &idx, nil
}

// Guardar serializa el índice completo a JSON compacto.
func (idx *IndiceDeTexto) Guardar() ([]byte, error) {
	if idx == nil {
		return NuevoIndiceDeTexto().Guardar()
	}
	idx.asegurar()
	return json.Marshal(idx)
}

// TextoPorPaginaPDF extrae el texto limpio de cada página (0-based) para indexarlo.
func TextoPorPaginaPDF(doc *PDFDoc) ([]string, error) {
	if doc == nil {
		return nil, inputError("The PDF is missing.")
	}
	doc = doc.Vista()
	n := doc.NumPaginas()
	paginas := make([]string, n)
	for i := range n {
		txt, err := doc.TextoPlano(i)
		if err != nil {
			continue
		}
		paginas[i] = limpiarTextoDePagina(txt)
	}
	return paginas, nil
}

// Indexar extrae el texto por página de `doc` y lo indexa si `ruta` es nueva o su `huella`
// ha cambiado. Devuelve `cambiado = false` sin reextraer texto si `huella` no cambió.
func (idx *IndiceDeTexto) Indexar(ruta, nombre, huella string, doc *PDFDoc) (cambiado bool, err error) {
	if doc == nil {
		return false, inputError("The PDF is missing.")
	}
	idx.asegurar()
	if pos, ok := idx.porRuta[ruta]; ok && huella != "" && idx.Documentos[pos].Huella == huella {
		if nombre != "" && idx.Documentos[pos].Nombre != nombre {
			idx.Documentos[pos].Nombre = nombre
			return true, nil
		}
		return false, nil
	}
	paginas, err := TextoPorPaginaPDF(doc)
	if err != nil {
		return false, err
	}
	return idx.IndexarPaginas(ruta, nombre, huella, paginas), nil
}

// IndexarPaginas actualiza el índice con el texto ya extraído de cada página de `ruta`.
// Omite el trabajo y devuelve false si `ruta` ya está indexada con la misma `huella` no vacía.
func (idx *IndiceDeTexto) IndexarPaginas(ruta, nombre, huella string, paginas []string) bool {
	idx.asegurar()
	if pos, ok := idx.porRuta[ruta]; ok && huella != "" && idx.Documentos[pos].Huella == huella {
		if nombre != "" && idx.Documentos[pos].Nombre != nombre {
			idx.Documentos[pos].Nombre = nombre
			return true
		}
		return false
	}
	limpias := make([]string, len(paginas))
	for i, p := range paginas {
		limpias[i] = limpiarTextoDePagina(p)
	}
	nuevo := DocIndexado{
		Ruta:    ruta,
		Nombre:  nombre,
		Huella:  huella,
		Paginas: len(limpias),
		Textos:  limpias,
	}
	pos, existe := idx.porRuta[ruta]
	if existe {
		idx.borrarPosteosDe(pos, idx.Documentos[pos].Textos)
		idx.Documentos[pos] = nuevo
	} else {
		pos = len(idx.Documentos)
		idx.Documentos = append(idx.Documentos, nuevo)
		idx.porRuta[ruta] = pos
	}
	idx.anadirPosteosDe(pos, limpias)
	return true
}

// Quitar elimina `ruta` y todos sus posteos del índice. Devuelve true si existía.
func (idx *IndiceDeTexto) Quitar(ruta string) bool {
	if idx == nil {
		return false
	}
	idx.asegurar()
	pos, ok := idx.porRuta[ruta]
	if !ok {
		return false
	}
	ultimo := len(idx.Documentos) - 1
	idx.borrarPosteosDe(pos, idx.Documentos[pos].Textos)
	delete(idx.porRuta, ruta)
	if pos != ultimo {
		movido := idx.Documentos[ultimo]
		idx.Documentos[pos] = movido
		idx.porRuta[movido.Ruta] = pos
		idx.renumerarPosteosDe(ultimo, pos, movido.Textos)
	}
	idx.Documentos = idx.Documentos[:ultimo]
	return true
}

// PurgarAusentes elimina todos los documentos cuya ruta no está marcada en `presentes`
// y devuelve cuántos se han quitado.
func (idx *IndiceDeTexto) PurgarAusentes(presentes map[string]bool) int {
	if idx == nil {
		return 0
	}
	idx.asegurar()
	quitados := 0
	for i := len(idx.Documentos) - 1; i >= 0; i-- {
		if !presentes[idx.Documentos[i].Ruta] {
			if idx.Quitar(idx.Documentos[i].Ruta) {
				quitados++
			}
		}
	}
	return quitados
}

// Buscar consulta el índice admitiendo varios términos (AND), frases entre comillas,
// distinción de mayúsculas, palabra completa y límite de resultados.
func (idx *IndiceDeTexto) Buscar(consulta string, op OpcionesBusquedaIndice) []ResultadoIndice {
	if idx == nil || len(idx.Documentos) == 0 {
		return nil
	}
	idx.asegurar()
	clausulas := parsearConsultaIndice(consulta)
	if len(clausulas) == 0 {
		return nil
	}
	candidatos := idx.candidatosDe(clausulas, op)
	if len(candidatos) == 0 {
		return nil
	}
	type puntuado struct {
		res          ResultadoIndice
		mismaPagina  bool
		maxPorPagina int
	}
	encontrados := make([]puntuado, 0, len(candidatos))
	for docIdx := range candidatos {
		res, mismaPag, maxPag, ok := evaluarDocEnIndice(idx.Documentos[docIdx], clausulas, op)
		if !ok {
			continue
		}
		encontrados = append(encontrados, puntuado{res: res, mismaPagina: mismaPag, maxPorPagina: maxPag})
	}
	slices.SortFunc(encontrados, func(a, b puntuado) int {
		if a.mismaPagina != b.mismaPagina {
			if a.mismaPagina {
				return -1
			}
			return 1
		}
		return cmp.Or(
			cmp.Compare(b.res.Total, a.res.Total),
			cmp.Compare(b.maxPorPagina, a.maxPorPagina),
			cmp.Compare(a.res.Ruta, b.res.Ruta),
		)
	})
	if op.Limite > 0 && len(encontrados) > op.Limite {
		encontrados = encontrados[:op.Limite]
	}
	out := make([]ResultadoIndice, len(encontrados))
	for i, e := range encontrados {
		out[i] = e.res
	}
	return out
}

// --- Mantenimiento del índice invertido ------------------------------------------

func (idx *IndiceDeTexto) asegurar() {
	if idx.Version == 0 {
		idx.Version = VersionIndiceDeTexto
	}
	if idx.Documentos == nil {
		idx.Documentos = []DocIndexado{}
	}
	if idx.Terminos == nil {
		idx.Terminos = map[string][]PosteoIndice{}
	}
	if idx.porRuta == nil {
		idx.reconstruirRutas()
	}
}

func (idx *IndiceDeTexto) reconstruirRutas() {
	idx.porRuta = make(map[string]int, len(idx.Documentos))
	for i, d := range idx.Documentos {
		idx.porRuta[d.Ruta] = i
	}
}

func (idx *IndiceDeTexto) anadirPosteosDe(docIdx int, paginas []string) {
	for pag, txt := range paginas {
		freqs := contarTokensPlegados(txt)
		for tok, n := range freqs {
			idx.Terminos[tok] = append(idx.Terminos[tok], PosteoIndice{Doc: docIdx, Pagina: pag, Frecuencia: n})
		}
	}
}

func (idx *IndiceDeTexto) borrarPosteosDe(docIdx int, paginas []string) {
	vistos := tokensUnicosDePaginas(paginas)
	for tok := range vistos {
		lista := slices.DeleteFunc(idx.Terminos[tok], func(p PosteoIndice) bool { return p.Doc == docIdx })
		if len(lista) == 0 {
			delete(idx.Terminos, tok)
		} else {
			idx.Terminos[tok] = lista
		}
	}
}

func (idx *IndiceDeTexto) renumerarPosteosDe(desde, hacia int, paginas []string) {
	vistos := tokensUnicosDePaginas(paginas)
	for tok := range vistos {
		lista := idx.Terminos[tok]
		for i := range lista {
			if lista[i].Doc == desde {
				lista[i].Doc = hacia
			}
		}
	}
}

func tokensUnicosDePaginas(paginas []string) map[string]struct{} {
	vistos := map[string]struct{}{}
	for _, p := range paginas {
		for _, tok := range tokenizarPlegado(p) {
			vistos[tok] = struct{}{}
		}
	}
	return vistos
}

func contarTokensPlegados(texto string) map[string]int {
	tokens := tokenizarPlegado(texto)
	if len(tokens) == 0 {
		return nil
	}
	freqs := make(map[string]int, len(tokens))
	for _, tok := range tokens {
		freqs[tok]++
	}
	return freqs
}

// tokenizarPlegado pliega a minúsculas sin diacríticos (NFD vía buscar.Plegar) y separa
// en secuencias contiguas de letras y dígitos Unicode.
func tokenizarPlegado(texto string) []string {
	plegado := buscar.Plegar(texto)
	return strings.FieldsFunc(plegado, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func limpiarTextoDePagina(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lineas := strings.Split(s, "\n")
	out := make([]string, 0, len(lineas))
	for _, l := range lineas {
		if limpia := strings.Join(strings.Fields(l), " "); limpia != "" {
			out = append(out, limpia)
		}
	}
	return strings.Join(out, "\n")
}

// --- Consulta, filtrado invertido y evaluación -----------------------------------

type clausulaIndice struct {
	texto  string
	frase  bool
	tokens []string
}

func parsearConsultaIndice(consulta string) []clausulaIndice {
	rs := []rune(strings.TrimSpace(consulta))
	var out []clausulaIndice
	for i := 0; i < len(rs); {
		for i < len(rs) && unicode.IsSpace(rs[i]) {
			i++
		}
		if i >= len(rs) {
			break
		}
		frase := rs[i] == '"'
		if frase {
			i++
		}
		ini := i
		for i < len(rs) {
			if frase && rs[i] == '"' {
				break
			}
			if !frase && (unicode.IsSpace(rs[i]) || rs[i] == '"') {
				break
			}
			i++
		}
		trozo := strings.Join(strings.Fields(string(rs[ini:i])), " ")
		if frase && i < len(rs) && rs[i] == '"' {
			i++
		}
		if trozo != "" {
			out = append(out, clausulaIndice{
				texto:  trozo,
				frase:  frase,
				tokens: tokenizarPlegado(trozo),
			})
		}
	}
	return out
}

type clavePagina struct{ doc, pagina int }

type modoCoincidenciaToken int

const (
	modoTokenExacto modoCoincidenciaToken = iota
	modoTokenContiene
	modoTokenSufijo
	modoTokenPrefijo
)

func (idx *IndiceDeTexto) posteosParaToken(tok string, modo modoCoincidenciaToken) []PosteoIndice {
	if modo == modoTokenExacto {
		return idx.Terminos[tok]
	}
	var out []PosteoIndice
	for k, lista := range idx.Terminos {
		var ok bool
		switch modo {
		case modoTokenSufijo:
			ok = strings.HasSuffix(k, tok)
		case modoTokenPrefijo:
			ok = strings.HasPrefix(k, tok)
		default:
			ok = strings.Contains(k, tok)
		}
		if ok {
			out = append(out, lista...)
		}
	}
	return out
}

func (idx *IndiceDeTexto) docsDeClausula(c clausulaIndice, op OpcionesBusquedaIndice) map[int]struct{} {
	if len(c.tokens) == 0 {
		todos := make(map[int]struct{}, len(idx.Documentos))
		for i := range idx.Documentos {
			todos[i] = struct{}{}
		}
		return todos
	}
	if len(c.tokens) == 1 {
		modo := modoTokenContiene
		if op.PalabraCompleta {
			modo = modoTokenExacto
		}
		docs := map[int]struct{}{}
		for _, p := range idx.posteosParaToken(c.tokens[0], modo) {
			docs[p.Doc] = struct{}{}
		}
		return docs
	}
	// Frase o término compuesto: todos sus tokens han de coexistir en la misma página.
	var paginas map[clavePagina]struct{}
	for i, tok := range c.tokens {
		modo := modoTokenExacto
		if !op.PalabraCompleta {
			switch i {
			case 0:
				modo = modoTokenSufijo
			case len(c.tokens) - 1:
				modo = modoTokenPrefijo
			}
		}
		actual := map[clavePagina]struct{}{}
		for _, p := range idx.posteosParaToken(tok, modo) {
			clave := clavePagina{doc: p.Doc, pagina: p.Pagina}
			if paginas == nil {
				actual[clave] = struct{}{}
			} else if _, ok := paginas[clave]; ok {
				actual[clave] = struct{}{}
			}
		}
		paginas = actual
		if len(paginas) == 0 {
			return nil
		}
	}
	docs := make(map[int]struct{}, len(paginas))
	for cp := range paginas {
		docs[cp.doc] = struct{}{}
	}
	return docs
}

func (idx *IndiceDeTexto) candidatosDe(clausulas []clausulaIndice, op OpcionesBusquedaIndice) map[int]struct{} {
	var comun map[int]struct{}
	for _, c := range clausulas {
		docs := idx.docsDeClausula(c, op)
		if len(docs) == 0 {
			return nil
		}
		if comun == nil {
			comun = docs
			continue
		}
		for d := range comun {
			if _, ok := docs[d]; !ok {
				delete(comun, d)
			}
		}
		if len(comun) == 0 {
			return nil
		}
	}
	return comun
}

func evaluarDocEnIndice(doc DocIndexado, clausulas []clausulaIndice, op OpcionesBusquedaIndice) (res ResultadoIndice, mismaPag bool, maxPag int, ok bool) {
	cumplidas := make([]bool, len(clausulas))
	var coincidencias []CoincidenciaIndice
	total := 0

	for pag, texto := range doc.Textos {
		if texto == "" {
			continue
		}
		plano := strings.Join(strings.Fields(texto), " ")
		rs := []rune(plano)
		ocurrenciasPag := 0
		clausulasEnPag := 0
		primerInicio, primerFin := -1, -1

		for i, c := range clausulas {
			rangos := rangosEnPaginaIndice(rs, c.texto, op)
			if len(rangos) == 0 {
				continue
			}
			cumplidas[i] = true
			clausulasEnPag++
			ocurrenciasPag += len(rangos)
			if primerInicio < 0 || rangos[0][0] < primerInicio {
				primerInicio, primerFin = rangos[0][0], rangos[0][1]
			}
		}
		if ocurrenciasPag == 0 {
			continue
		}
		if clausulasEnPag == len(clausulas) {
			mismaPag = true
		}
		if ocurrenciasPag > maxPag {
			maxPag = ocurrenciasPag
		}
		total += ocurrenciasPag
		coincidencias = append(coincidencias, CoincidenciaIndice{
			Pagina:      pag,
			Ocurrencias: ocurrenciasPag,
			Extracto:    extractoAlrededor(rs, primerInicio, primerFin, maxRunasExtractoIndice),
		})
	}
	for _, si := range cumplidas {
		if !si {
			return ResultadoIndice{}, false, 0, false
		}
	}
	if len(coincidencias) == 0 {
		return ResultadoIndice{}, false, 0, false
	}
	return ResultadoIndice{
		Ruta:          doc.Ruta,
		Nombre:        doc.Nombre,
		Total:         total,
		Coincidencias: coincidencias,
	}, mismaPag, maxPag, true
}

func rangosEnPaginaIndice(rs []rune, aguja string, op OpcionesBusquedaIndice) [][2]int {
	rangos := rangosDeAguja(rs, aguja, op.DistinguirMayusculas)
	if !op.PalabraCompleta || len(rangos) == 0 {
		return rangos
	}
	return slices.DeleteFunc(rangos, func(r [2]int) bool {
		return !esPalabraEntera(rs, r[0], r[1])
	})
}

func extractoAlrededor(rs []rune, desde, hasta, limite int) string {
	if len(rs) <= limite {
		return string(rs)
	}
	inicio := max(0, desde-limite/3)
	inicio = min(inicio, len(rs)-limite)
	if inicio > 0 {
		if k := slices.Index(rs[inicio:min(inicio+15, desde)], ' '); k >= 0 {
			inicio += k + 1
		}
	}
	fin := min(len(rs), max(inicio+limite, hasta))
	if fin-inicio > limite {
		fin = inicio + limite
	}
	if fin < len(rs) {
		for k := fin; k > max(inicio, fin-15) && k > hasta; k-- {
			if rs[k] == ' ' {
				fin = k
				break
			}
		}
	}
	s := string(rs[inicio:fin])
	if inicio > 0 {
		s = "…" + s
	}
	if fin < len(rs) {
		s += "…"
	}
	return s
}
