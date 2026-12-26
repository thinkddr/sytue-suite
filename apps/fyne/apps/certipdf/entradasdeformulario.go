// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
)

// Lo que se ha escrito en otros formularios, para no teclearlo otra vez: el
// `entradasDeFormulario.ts` de la web. Apagado hasta que se pide, de la persona y de este equipo: ni
// viaja ni entra en el PDF.

const (
	claveEntradas   = "pdfEntradas"
	topeDeEntradas  = 200
	letrasDeEntrada = 100
	// camposDeEntrada: de los campos en los que se puso cada una, los últimos.
	camposDeEntrada = 6
	masSugerencias  = 5
)

type entrada struct {
	Texto string `json:"texto"`
	// Campos son el nombre y el rótulo de aquellos en los que se puso.
	Campos []string `json:"campos"`
}

type entradas struct {
	// Numeros: también documentos, cuentas y teléfonos, que de fábrica no se apuntan.
	Numeros bool `json:"numeros"`
	// Lista lleva delante la última que se usó. Sin ella se lee como apagado: nunca es nil.
	Lista []entrada `json:"lista"`
}

// leerEntradas lee lo guardado; nil si no se ha pedido.
func leerEntradas(guardado string) *entradas {
	var v struct {
		Numeros json.RawMessage   `json:"numeros"`
		Lista   []json.RawMessage `json:"lista"`
	}
	if json.Unmarshal([]byte(guardado), &v) != nil || v.Lista == nil {
		return nil
	}
	e := &entradas{Numeros: string(v.Numeros) == "true", Lista: []entrada{}}
	for _, crudo := range v.Lista {
		var x entrada
		if json.Unmarshal(crudo, &x) == nil && x.Texto != "" && x.Campos != nil {
			e.Lista = append(e.Lista, x)
		}
	}
	return e
}

func limpio(s string) string { return strings.Join(strings.Fields(s), " ") }

func paraComparar(s string) string { return strings.ToLower(limpio(s)) }

// esNumero: un documento, una cuenta, un teléfono. No tiene más letras que cifras.
func esNumero(s string) bool {
	n := 0
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			n++
		case unicode.IsLetter(r):
			n--
		}
	}
	return n >= 0
}

// conNumeros los recuerda o no; al quitarlos, se van los que había.
func (e *entradas) conNumeros(si bool) *entradas {
	lista := slices.Clone(e.Lista)
	if !si {
		lista = slices.DeleteFunc(lista, func(x entrada) bool { return esNumero(x.Texto) })
	}
	return &entradas{Numeros: si, Lista: lista}
}

func (e *entradas) sin(texto string) *entradas {
	return &entradas{Numeros: e.Numeros, Lista: slices.DeleteFunc(slices.Clone(e.Lista), func(x entrada) bool { return x.Texto == texto })}
}

// seRecuerda es de lo que se escribe a mano, en un renglón y a la vista.
func seRecuerda(x Campo) bool {
	return x.Tipo == "texto" && !x.Contrasena && !x.SoloLectura && !x.Calculado && !x.Peine && !x.VariasLineas && x.Codigo == nil
}

var numeroDelNombre = regexp.MustCompile(`\[\d+\]$`)

// nombresDelCampo es por lo que se reconoce el mismo campo en otro impreso: su rótulo y su nombre,
// sin de quién cuelga ni qué número hace.
func nombresDelCampo(x Campo) []string {
	nombre := numeroDelNombre.ReplaceAllString(x.Nombre[strings.LastIndex(x.Nombre, ".")+1:], "")
	return slices.DeleteFunc([]string{paraComparar(x.Etiqueta), paraComparar(nombre)}, func(n string) bool { return n == "" })
}

// con apunta lo que se acaba de guardar en esos campos.
func (e *entradas) con(campos []Campo, datos map[string]string) *entradas {
	lista := slices.Clone(e.Lista)
	for _, c := range campos {
		texto := limpio(datos[c.Nombre])
		letras := utf8.RuneCountInString(texto)
		if !seRecuerda(c) || letras < 2 || letras > letrasDeEntrada || !e.Numeros && esNumero(texto) {
			continue
		}
		nombres := nombresDelCampo(c)
		if i := slices.IndexFunc(lista, func(x entrada) bool { return paraComparar(x.Texto) == paraComparar(texto) }); i >= 0 {
			nombres = append(nombres, lista[i].Campos...)
			lista = slices.Delete(lista, i, i+1)
		}
		nombres = sinRepetir(nombres)
		lista = slices.Insert(lista, 0, entrada{Texto: texto, Campos: nombres[:min(len(nombres), camposDeEntrada)]})
	}
	return &entradas{Numeros: e.Numeros, Lista: lista[:min(len(lista), topeDeEntradas)]}
}

// sinRepetir deja la primera de cada una, en su orden.
func sinRepetir(xs []string) []string {
	out := []string{}
	for _, x := range xs {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

// sugerencias son las que empiezan como lo escrito y valen en el campo: antes, las de otro que se
// llama igual.
func (e *entradas) sugerencias(x Campo, escrito string) []string {
	empieza := paraComparar(escrito)
	if empieza == "" {
		return nil
	}
	if r, _ := utf8.DecodeLastRuneInString(escrito); unicode.IsSpace(r) {
		empieza += " " // tras «ana » ya no se busca a Anabel
	}
	suyos := nombresDelCampo(x)
	var iguales, otras []string
	for _, q := range e.Lista {
		v := paraComparar(q.Texto)
		switch {
		case v == empieza || !strings.HasPrefix(v, empieza),
			x.MaxLongitud > 0 && utf8.RuneCountInString(q.Texto) > x.MaxLongitud,
			reparoDeValor(x.Formato, q.Texto) != "":
		case slices.ContainsFunc(q.Campos, func(n string) bool { return slices.Contains(suyos, n) }):
			iguales = append(iguales, q.Texto)
		default:
			otras = append(otras, q.Texto)
		}
	}
	todas := slices.Concat(iguales, otras)
	return todas[:min(len(todas), masSugerencias)]
}

// recuerdaEntradas dice si aquí se puede: de un documento de la bóveda, nada. La edición local
// tampoco tiene servidor, pero lo que abre son ficheros del disco.
func (p *Pantalla) recuerdaEntradas() bool {
	return p.SitioPorRuta || p.doc != nil && !sinServidor(p.doc)
}

// entradas es lo recordado, o nil. Se lee cada vez: otra ventana lo puede haber cambiado.
func (p *Pantalla) entradas() *entradas {
	if !p.recuerdaEntradas() {
		return nil
	}
	return leerEntradas(p.leerGuardado(claveEntradas))
}

// ponerEntradas las guarda; nil lo apaga y lo borra.
func (p *Pantalla) ponerEntradas(e *entradas) { p.guardarJSON(claveEntradas, e, e == nil) }

// recordar apunta, para otra vez, lo que se acaba de guardar.
func (p *Pantalla) recordar(campos []Campo, datos map[string]string) {
	if e := p.entradas(); e != nil {
		p.ponerEntradas(e.con(campos, datos))
	}
}

// sugerir ofrece, bajo el campo en el que se escribe, lo de otras veces que empieza igual.
func (p *Pantalla) sugerir(x Campo) {
	var hay []string
	if e := p.entradas(); e != nil && seRecuerda(x) {
		hay = e.sugerencias(x, p.panel.respuestas().valor(x))
	}
	p.sugeridas.Poner(fyne.CurrentApp().Driver().CanvasForObject(p.raiz), hay)
}
