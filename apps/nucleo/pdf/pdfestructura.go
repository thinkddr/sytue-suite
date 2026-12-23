// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"slices"
)

// Leer el árbol de etiquetas de un documento (/StructTreeRoot, §14.7): qué es cada parte de
// lo que se ve, en qué orden se lee y qué dice de una imagen quien no la ve.

// elementoLeido es un elemento de estructura.
type elementoLeido struct {
	num  int
	dict pdfDict
	// tipo es el estándar: el suyo ya pasado por el /RoleMap.
	tipo  pdfName
	hijos []hijoLeido
	padre *elementoLeido
}

// hijoLeido es otro elemento, un trozo marcado de un contenido o una anotación.
type hijoLeido struct {
	elemento *elementoLeido
	// pagina es el objeto de la página, y flujo, el del formulario donde está la marca mcid;
	// cero, si está en el contenido de la página.
	pagina, flujo, mcid int
	objeto              int
}

const (
	maxElementosDeEstructura = 1 << 18
	maxProfundidadDeEt       = 64
	maxSaltosDeRol           = 16
)

type lectorDeEstructura struct {
	d      *PDFDoc
	roles  pdfDict
	vistos map[int]bool
	n      int
}

// estructura es el árbol de etiquetas, o nil si no tiene.
func (d *PDFDoc) estructura() *elementoLeido {
	arbol := d.arbolDeEtiquetas()
	if arbol == nil {
		return nil
	}
	roles, _ := d.resolver(arbol["RoleMap"]).(pdfDict)
	l := &lectorDeEstructura{d: d, roles: roles, vistos: map[int]bool{}}
	raiz := &elementoLeido{dict: arbol, tipo: "StructTreeRoot"}
	l.hijos(raiz, arbol["K"], 0, 0)
	if len(raiz.hijos) == 0 {
		return nil
	}
	return raiz
}

// rol es el tipo estándar de uno que quizá es del autor.
func (l *lectorDeEstructura) rol(tipo pdfName) pdfName {
	for range maxSaltosDeRol {
		otro, ok := l.d.resolver(l.roles[tipo]).(pdfName)
		if !ok || otro == tipo {
			break
		}
		tipo = otro
	}
	return tipo
}

func (l *lectorDeEstructura) hijos(padre *elementoLeido, k pdfObj, pagina, prof int) {
	l.n++
	if l.n > maxElementosDeEstructura || prof > maxProfundidadDeEt {
		return
	}
	num := 0
	if r, ok := k.(pdfRef); ok {
		num = r.Num
	}
	switch v := l.d.resolver(k).(type) {
	case int64:
		if v >= 0 && v < maxElementosDeEstructura {
			padre.hijos = append(padre.hijos, hijoLeido{pagina: pagina, mcid: int(v)})
		}
	case pdfArray:
		for _, x := range v {
			l.hijos(padre, x, pagina, prof+1)
		}
	case pdfDict:
		l.diccionario(padre, v, num, pagina, prof)
	}
}

func (l *lectorDeEstructura) diccionario(padre *elementoLeido, v pdfDict, num, pagina, prof int) {
	if r, ok := v["Pg"].(pdfRef); ok {
		pagina = r.Num
	}
	switch tipo, _ := l.d.resolver(v["Type"]).(pdfName); tipo {
	case "MCR":
		h := hijoLeido{pagina: pagina}
		if n, ok := comoEntero(l.d.resolver(v["MCID"])); ok && n >= 0 && n < maxElementosDeEstructura {
			h.mcid = int(n)
			if r, ok := v["Stm"].(pdfRef); ok {
				h.flujo = r.Num
			}
			padre.hijos = append(padre.hijos, h)
		}
	case "OBJR":
		if r, ok := v["Obj"].(pdfRef); ok {
			padre.hijos = append(padre.hijos, hijoLeido{pagina: pagina, objeto: r.Num, mcid: -1})
		}
	default:
		if num != 0 && l.vistos[num] {
			return
		}
		l.vistos[num] = true
		suyo, _ := l.d.resolver(v["S"]).(pdfName)
		e := &elementoLeido{num: num, dict: v, tipo: l.rol(suyo), padre: padre}
		padre.hijos = append(padre.hijos, hijoLeido{elemento: e, mcid: -1})
		l.hijos(e, v["K"], pagina, prof+1)
	}
}

// recorrer da cada elemento, en orden de lectura.
func (e *elementoLeido) recorrer(ver func(*elementoLeido)) {
	ver(e)
	for _, h := range e.hijos {
		if h.elemento != nil {
			h.elemento.recorrer(ver)
		}
	}
}

// texto es una de sus cadenas: /Alt, /ActualText, /T.
func (e *elementoLeido) texto(d *PDFDoc, clave pdfName) string {
	s, _ := d.resolver(e.dict[clave]).(pdfString)
	return decodificarTextoPDF(s)
}

// marcaDeContenido dice dónde está un trozo marcado: el flujo es cero en el de la página.
type marcaDeContenido struct{ pagina, flujo, mcid int }

// marcaDe es la marca con número que envuelve un operador, la de más adentro.
func (n *nivelDeContenido) marcaDe(abiertas []int) (int, bool) {
	for _, m := range slices.Backward(abiertas) {
		if n.ops[m].op != "BDC" {
			continue
		}
		_, props := n.d.propiedadesDeMarca(n.recursos, n.ops[m].operandos)
		if id, ok := comoEntero(n.d.resolver(props["MCID"])); ok && id >= 0 && id < maxElementosDeEstructura {
			return int(id), true
		}
	}
	return 0, false
}
