// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"strings"
	"unicode"
)

// Texto con /ActualText al editar.
//
// Una marca `/Span <</ActualText (…)>> BDC … EMC` dice qué texto representa lo
// que pinta dentro, y quien lee la página (buscar, copiar, pdftotext) usa ESE
// texto y no el de los glifos. Dos consecuencias al editar:
//
//   - El cuadro tiene que enseñar el de la marca. LibreOffice pinta cada sílaba
//     índica en una marca, y su /ToUnicode da a cada glifo el texto de la primera
//     sílaba en que salió: la matra «ि» de «मि» se leía «कि», y el cuadro decía
//     «कि\f» donde ponía «मि».
//   - Reescribir lo de dentro sin tocar la marca dejaba el texto viejo para buscar
//     y copiar, también en latín (Word marca así las ligaduras «fi»).
//
// Así que lo que pinta una marca se edita como un fragmento: el del primer
// operador, con el texto de la marca y la anchura de todos. Al reescribirlo, lo
// nuevo va en ese operador, los demás se vacían y la marca lleva el texto nuevo.
// Cuando no se puede juntar (varias líneas, otra fuente…), cada operador sigue
// siendo su fragmento, y reescribir uno quita el /ActualText de la marca: el
// texto vuelve a ser el de los glifos, que es el que ha cambiado.

// opTexto es un operador de texto tal y como lo ve fragmentosEditables.
type opTexto struct {
	f   FragmentoEditable
	hay bool // con texto propio: fragmento por sí solo
	// posicionado: entre el operador anterior y este hubo un Tm, Td, TD, T*, BT o
	// ET, o es `'` o `"`. Sin eso empieza donde acabó el anterior.
	posicionado             bool
	antes, despues          matriz
	tamano, subida, escalaH float64
	// aprieta es lo que su espaciado negativo echa atrás a lo que venga, en em (aprietaEnEm).
	aprieta float64
	// Lo que tiene que coincidir para juntarlo con el de al lado en una línea
	// (fundirLineas): la CTM, cómo pinta y el contenido marcado en que va,
	// que cambia en cada BDC, BMC o EMC.
	ctm            matriz
	relleno, trazo string
	modo           int
	tramoMarcado   int
}

// fundirOperadores convierte los operadores en fragmentos, uno por marca con
// /ActualText o por línea escrita a trozos (pdfeditlineas.go) cuando se puede.
func fundirOperadores(ops []opTexto) []FragmentoEditable {
	// Una marca cuyos operadores no van seguidos (otra marca dentro, entre ellos)
	// no se junta: no hay un sitio donde escribir lo nuevo.
	tramos := map[int]int{}
	for i, o := range ops {
		if o.f.marca != 0 && (i == 0 || ops[i-1].f.marca != o.f.marca) {
			tramos[o.f.marca]++
		}
	}
	var out []FragmentoEditable
	for i := 0; i < len(ops); {
		var fs []FragmentoEditable
		if ops[i].f.marca == 0 {
			fs, i = deUnaLinea(ops, i)
		} else {
			fs, i = deUnaMarca(ops, i, tramos)
		}
		out = append(out, fs...)
	}
	return out
}

// deUnaMarca son los fragmentos de los operadores de la marca que empieza en
// ops[i], y dónde acaban: uno si se juntan, el de cada uno si no.
func deUnaMarca(ops []opTexto, i int, tramos map[int]int) ([]FragmentoEditable, int) {
	j := i + 1
	for j < len(ops) && ops[j].f.marca == ops[i].f.marca {
		j++
	}
	grupo := ops[i:j]
	f, ok := fragmentoDeMarca(grupo, j == len(ops) || ops[j].posicionado)
	if !ok || tramos[ops[i].f.marca] != 1 {
		return sueltos(grupo), j
	}
	// Un guion blando (U+00AD) o un espacio no se ven: no son un texto que
	// editar, como un `( ) Tj`.
	if strings.TrimFunc(f.Texto, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }) == "" {
		return nil, j
	}
	return []FragmentoEditable{f}, j
}

// sueltos son los fragmentos de un grupo que no se ha podido juntar: el de cada
// operador con texto propio.
func sueltos(grupo []opTexto) []FragmentoEditable {
	var out []FragmentoEditable
	for _, o := range grupo {
		if o.hay {
			out = append(out, o.f)
		}
	}
	return out
}

// fragmentoDeMarca junta los operadores de una marca en un fragmento: misma
// fuente, tamaño y escala, misma matriz salvo la posición, en una línea y
// avanzando hacia la derecha. Con más de uno, lo que viene detrás tiene que
// colocarse por su cuenta (siguientePosicionado): lo nuevo ocupa el hueco de
// todos desde el primero, y un texto que empezara donde acababa el último se
// movería.
func fragmentoDeMarca(grupo []opTexto, siguientePosicionado bool) (FragmentoEditable, bool) {
	primero := grupo[0]
	f := primero.f
	f.Texto = deLaPresentacion(f.actual)
	f.deLaMarca = true
	f.LetrasDesconocidas = false
	if len(grupo) == 1 {
		return f, true
	}
	if !siguientePosicionado {
		return FragmentoEditable{}, false
	}
	enTexto, em, ok := ejeDeLinea(primero)
	if !ok {
		return FragmentoEditable{}, false
	}
	a, th := primero.antes, primero.escalaH
	inicio, fin, mayor, subida := math.Inf(1), 0.0, -1.0, primero.subida
	var originales []glifo
	for _, o := range grupo {
		if o.f.fuente != primero.f.fuente || o.tamano != primero.tamano || o.escalaH != th || !mismaOrientacion(o.antes, a) {
			return FragmentoEditable{}, false
		}
		ini, traves := enTexto(o.antes)
		acaba, _ := enTexto(o.despues)
		if math.Abs(traves) > em/2 {
			return FragmentoEditable{}, false
		}
		// Su primer glifo empieza tras el desplazamiento con que abre su TJ. Uno
		// puede retroceder (una marca diacrítica que vuelve sobre su letra): lo
		// que cuenta es lo que ocupan todos.
		inicio = min(inicio, ini-o.f.prefijoTJ/1000*o.tamano*th, acaba)
		fin = max(fin, ini, acaba)
		if acaba-ini > mayor {
			mayor, subida = acaba-ini, o.subida
		}
		originales = append(originales, o.f.originales...)
	}
	if fin <= inicio {
		return FragmentoEditable{}, false
	}
	abarcar(&f, grupo, inicio, fin)
	f.originales = originales
	if subida != primero.subida {
		f.subidaBase, f.subidaDistinta = subida, true
	}
	return f, true
}

// ejeDeLinea mide desde el primer operador de un grupo: enTexto da la
// distancia desde su origen a lo largo de la línea (en el espacio del texto,
// como las anchuras por Th) y de través (en puntos), y em es el tamaño de la
// letra en puntos. false si su matriz no deja medir.
func ejeDeLinea(primero opTexto) (enTexto func(matriz) (float64, float64), em float64, ok bool) {
	a := primero.antes
	norma := a[0]*a[0] + a[1]*a[1]
	em = math.Abs(primero.tamano) * math.Hypot(a[2], a[3])
	if norma <= 1e-12 || em <= 0 || primero.escalaH <= 0 || primero.tamano == 0 {
		return nil, 0, false
	}
	return func(m matriz) (float64, float64) {
		dx, dy := m[4]-a[4], m[5]-a[5]
		return (dx*a[0] + dy*a[1]) / norma, (dy*a[0] - dx*a[1]) / math.Sqrt(norma)
	}, em, true
}

// abarcar da al fragmento del primer operador el hueco de todo el grupo, de
// inicio a fin a lo largo de su línea (ejeDeLinea), y le apunta los demás
// como compañeros: al reescribirlo se vacían (planearMarcas).
func abarcar(f *FragmentoEditable, grupo []opTexto, inicio, fin float64) {
	primero := grupo[0]
	f.AnchoDisponible = fin * math.Abs(primero.antes[0])
	f.ordenVisual = true
	f.prefijoTJ = -inicio * 1000 / (primero.tamano * primero.escalaH)
	f.secuencia = nil // se colocan con Tm o con Ts: no se aprenden como un TJ
	for _, o := range grupo[1:] {
		f.companeros = append(f.companeros, o.f.ID)
	}
}

func mismaOrientacion(m, n matriz) bool {
	for i := range 4 {
		if math.Abs(m[i]-n[i]) > 1e-6*(math.Abs(n[i])+1) {
			return false
		}
	}
	return true
}

// planMarcas es lo que reescribirTexto tiene que hacer con las marcas: vaciar
// los operadores que acompañaban a un fragmento reescrito y cambiar o quitar
// su /ActualText.
type planMarcas struct {
	porID      map[int]FragmentoEditable
	vaciar     map[int]bool
	textoNuevo map[int]string // marca → su /ActualText nuevo
	sinTexto   map[int]bool   // marca → se le quita
}

func planearMarcas(previos []FragmentoEditable, nuevos map[int]string) planMarcas {
	p := planMarcas{porID: map[int]FragmentoEditable{}, vaciar: map[int]bool{}, textoNuevo: map[int]string{}, sinTexto: map[int]bool{}}
	for _, f := range previos {
		p.porID[f.ID] = f
		nuevo, hay := nuevos[f.ID]
		if !hay || nuevo == f.Texto {
			continue
		}
		// Los compañeros son los de una marca o una línea juntadas en él.
		for _, c := range f.companeros {
			p.vaciar[c] = true
		}
		switch {
		case f.marca == 0:
		case f.deLaMarca:
			p.textoNuevo[f.marca] = nuevo
		default:
			p.sinTexto[f.marca] = true
		}
	}
	return p
}

// marcaReescrita es el BDC con el /ActualText nuevo, o sin él. Las propiedades
// van en línea, aunque vinieran con nombre de /Properties: así no se toca un
// diccionario que puede usar otra marca. En línea solo caben objetos directos
// (§14.6.2), y las referencias se quedan fuera.
func (p planMarcas) marcaReescrita(e *ejecucion, operandos []pdfObj) (string, bool) {
	if len(operandos) < 2 || len(e.marcas) == 0 {
		return "", false
	}
	m := e.marcas[len(e.marcas)-1]
	if !m.presente {
		return "", false
	}
	nuevo, cambia := p.textoNuevo[m.n]
	if !cambia && !p.sinTexto[m.n] {
		return "", false
	}
	etiqueta, ok := operandos[0].(pdfName)
	if !ok {
		return "", false
	}
	_, viejas := e.l.d.propiedadesDeMarca(e.recursos, operandos)
	props := propiedadesEnLinea(viejas, "ActualText")
	if cambia {
		props["ActualText"] = cadenaUTF16(nuevo)
	}
	return marcaEnLinea(etiqueta, props), true
}

// propiedadesDeMarca son las propiedades del BDC cuyos operandos son `ops`: las
// que van en línea o las que nombra de las /Properties de `recursos`. `crudo`
// es el operando ya traducido por /Properties y sin resolver, que es lo que se
// compara con un grupo de contenido opcional.
func (d *PDFDoc) propiedadesDeMarca(recursos pdfDict, ops []pdfObj) (crudo pdfObj, props pdfDict) {
	if len(ops) < 2 {
		return nil, nil
	}
	crudo = ops[len(ops)-1]
	prop := d.resolver(crudo)
	if nombre, ok := prop.(pdfName); ok {
		catalogo, _ := d.resolver(recursos["Properties"]).(pdfDict)
		crudo = catalogo[nombre]
		prop = d.resolver(crudo)
	}
	props, _ = prop.(pdfDict)
	return crudo, props
}

// propiedadesEnLinea copia las propiedades de una marca para escribirlas en
// línea, sin las claves de `fuera`. En línea solo caben objetos directos
// (§14.6.2), y las referencias se quedan fuera.
func propiedadesEnLinea(props pdfDict, fuera ...pdfName) pdfDict {
	out := pdfDict{}
	for k, v := range props {
		if _, esRef := v.(pdfRef); !esRef && !slices.Contains(fuera, k) {
			out[k] = v
		}
	}
	return out
}

// marcaEnLinea escribe un BDC con sus propiedades en línea, entre saltos de
// línea para no pegarse a lo que tenga a los lados.
func marcaEnLinea(etiqueta pdfName, props pdfDict) string {
	return "\n" + string(serializarObjetoPDF(etiqueta)) + " " + string(serializarObjetoPDF(props)) + " BDC\n"
}
