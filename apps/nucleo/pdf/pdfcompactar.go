// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/sha256"
	"strconv"
)

// Escritura compacta al comprimir.
//
// Word, LibreOffice o Chrome guardan los diccionarios de un PDF en flujos de
// objetos comprimidos (/ObjStm, PDF 1.5) y la tabla de referencias en un flujo
// /XRef. Copiado objeto a objeto con la tabla clásica, cada diccionario volvía
// a ir en claro y cada referencia costaba 20 bytes. «Comprimir sin pérdida»
// salía MÁS grande en 137 de los 334 PDF del corpus que ya venían así, y se
// devolvía el original sin tocar.
//
// Así que al comprimir:
//   - los objetos que no son flujos van de objetosPorFlujo en objetosPorFlujo
//     en flujos de objetos, y las referencias en un flujo /XRef (§7.5.7, §7.5.8);
//   - las imágenes, los programas de fuente, los perfiles ICC, las funciones y
//     los ficheros adjuntos idénticos se escriben una vez (compartirIguales). No
//     cambian nunca, y un documento combinado de otros que llevaban la misma
//     fuente o el mismo logotipo los traía repetidos.
//
// No se comparten las apariencias ni los contenidos de página: un programa que
// rellena un campo puede reescribir su /AP en el mismo objeto, y cambiaría
// también la del campo de al lado.
//
// Se sigue con la tabla clásica en dos casos:
//   - el documento protegido: un flujo de objetos se cifra entero y no cadena a
//     cadena, y el código de integridad se sella sobre los bytes (pdfmac.go);
//   - PDF/A-1, que es de PDF 1.4 y no admite ni lo uno ni lo otro.

// objetosPorFlujo es cuántos objetos van en cada flujo de objetos. Con más se
// comprime algo mejor, pero para leer uno hay que descomprimir su flujo entero.
const objetosPorFlujo = 100

// maxRondasCompartir acota las vueltas de compartirIguales: cada una puede
// igualar lo que apuntaba a dos copias de lo mismo (la imagen con su /SMask).
const maxRondasCompartir = 8

// escribirCompacto escribe los cuerpos con flujos de objetos y un flujo de
// referencias, con las del tráiler dado.
func (e *PDFEnsamblador) escribirCompacto(cabecera string, deTodo pdfDict) []byte {
	cuerpos, nuevo := compartirIguales(e.cuerpos)

	var buf bytes.Buffer
	buf.WriteString(cabecera)
	offsets := make(map[int]int, len(cuerpos)+2)
	var sueltos []int
	for i, o := range cuerpos {
		num := i + 1
		if !o.esFlujo {
			sueltos = append(sueltos, num)
			continue
		}
		offsets[num] = buf.Len()
		buf.WriteString(strconv.Itoa(num) + " 0 obj\n")
		buf.Write(serializarSinCifrar(o))
		buf.WriteString("\nendobj\n")
	}

	enFlujo := make(map[int][2]int, len(sueltos))
	siguiente := len(cuerpos) + 1
	for len(sueltos) > 0 {
		lote := sueltos[:min(objetosPorFlujo, len(sueltos))]
		sueltos = sueltos[len(lote):]
		numFlujo := siguiente
		siguiente++
		flujo := flujoDeObjetosDe(lote, cuerpos, func(pos, num int) { enFlujo[num] = [2]int{numFlujo, pos} })
		offsets[numFlujo] = buf.Len()
		buf.WriteString(strconv.Itoa(numFlujo) + " 0 obj\n")
		buf.Write(serializarSinCifrar(flujo))
		buf.WriteString("\nendobj\n")
	}

	numXref := siguiente
	// El /ID, como en la tabla clásica: de los bytes, para que la misma entrada dé
	// siempre el mismo fichero.
	huella := sha256.Sum256(buf.Bytes())
	trailer := pdfDict{
		"Size": int64(numXref + 1),
		"ID":   pdfArray{pdfString(huella[:16]), pdfString(huella[:16])},
	}
	for k, v := range deTodo {
		if ref, ok := v.(pdfRef); ok {
			trailer[k] = pdfRef{Num: nuevo[ref.Num]}
		}
	}
	inicioXref := buf.Len()
	offsets[numXref] = inicioXref
	nums := make([]int, numXref+1)
	for i := range nums {
		nums[i] = i
	}
	escribirXrefEnFlujo(&buf, numXref, nums, offsets, enFlujo, trailer)
	buf.WriteString("startxref\n" + strconv.Itoa(inicioXref) + "\n%%EOF")
	return buf.Bytes()
}

// compartirIguales deja una copia de cada flujo compartible repetido (ver
// compartible) y numera de nuevo los objetos, sin huecos. Devuelve los cuerpos
// que quedan y el número nuevo de cada uno de ellos, por el de antes.
func compartirIguales(cuerpos []objetoSalida) ([]objetoSalida, []int) {
	igual := make([]int, len(cuerpos)+1)
	for n := range igual {
		igual[n] = n
	}
	for range maxRondasCompartir {
		vistos := map[[sha256.Size]byte]int{}
		cambia := false
		for i, o := range cuerpos {
			n := i + 1
			if igual[n] != n || !compartible(o) {
				continue
			}
			h := huellaDeFlujo(o)
			if m, ok := vistos[h]; ok {
				igual[n] = m
				cambia = true
				continue
			}
			vistos[h] = n
		}
		if !cambia {
			break
		}
		for _, o := range cuerpos {
			reapuntar(o.valor, igual)
		}
	}

	nuevo := make([]int, len(cuerpos)+1)
	var quedan []objetoSalida
	for i, o := range cuerpos {
		if n := i + 1; igual[n] == n {
			quedan = append(quedan, o)
			nuevo[n] = len(quedan)
		}
	}
	// Lo que se ha quitado ya no lo nombra nadie: cada vuelta reapunta a los que
	// quedan.
	for _, o := range quedan {
		reapuntar(o.valor, nuevo)
	}
	return quedan, nuevo
}

// huellaDeFlujo resume un flujo con su diccionario, sin copiar sus datos.
func huellaDeFlujo(o objetoSalida) [sha256.Size]byte {
	d, _ := o.valor.(pdfDict)
	sin := make(pdfDict, len(d))
	for k, v := range d {
		if k != "Length" {
			sin[k] = v
		}
	}
	h := sha256.New()
	h.Write(serializarObjetoPDF(sin))
	h.Write(o.flujo)
	var out [sha256.Size]byte
	h.Sum(out[:0])
	return out
}

// compartible dice si un objeto es un recurso que puede servir a quien apuntaba
// a otro idéntico: una imagen, un programa de fuente, un perfil ICC, una
// función o un fichero adjunto.
func compartible(o objetoSalida) bool {
	if !o.esFlujo {
		return false
	}
	d, _ := o.valor.(pdfDict)
	tipo, _ := d["Type"].(pdfName)
	sub, _ := d["Subtype"].(pdfName)
	switch {
	case sub == "Image", tipo == "EmbeddedFile":
		return true
	case sub == "Type1C", sub == "CIDFontType0C", sub == "OpenType":
		return true
	case tipo != "" || sub != "":
		return false
	}
	// Sin /Type ni /Subtype: /Length1 lo llevan /FontFile y /FontFile2, /N el
	// perfil ICC y /FunctionType las funciones de flujo (muestreada y PostScript).
	for _, k := range []pdfName{"Length1", "N", "FunctionType"} {
		if _, ok := d[k]; ok {
			return true
		}
	}
	return false
}

// reapuntar cambia, dentro de o, cada referencia al objeto n por una al objeto
// a[n]. Las que se salen de a se quedan como estaban.
func reapuntar(o pdfObj, a []int) {
	switch v := o.(type) {
	case pdfDict:
		for k, x := range v {
			if r, ok := x.(pdfRef); ok {
				v[k] = reapuntada(r, a)
				continue
			}
			reapuntar(x, a)
		}
	case pdfArray:
		for i, x := range v {
			if r, ok := x.(pdfRef); ok {
				v[i] = reapuntada(r, a)
				continue
			}
			reapuntar(x, a)
		}
	}
}

func reapuntada(r pdfRef, a []int) pdfRef {
	if r.Num > 0 && r.Num < len(a) {
		r.Num = a[r.Num]
	}
	return r
}
