// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
)

// estructuraSana dice si un lector que no tolera nada llega por el índice del
// documento a su catálogo: los tráileres se cierran y traen /Size, y cada flujo
// de referencias y cada flujo de objetos mide lo que dice su /Length y se
// descomprime sin error. Es lo que recorre un validador de firmas antes de
// llegar a la que se anexe (medido con pyHanko); lo demás lo lee solo si lo
// necesita, y un contenido con el /Length mal no le estorba.
func (d *PDFDoc) estructuraSana() bool {
	if d.reparado || d.indiceTolerado {
		return false
	}
	if _, ok := comoEntero(d.trailer["Size"]); !ok {
		return false
	}
	for _, off := range d.flujosXref {
		o, ok := d.leerEstricto(0, off)
		st, esFlujo := o.(*pdfStream)
		if !ok || !esFlujo || !d.flujoEstricto(st) {
			return false
		}
	}
	contenedores := map[int]bool{}
	for _, e := range d.xref {
		if e.enFlujo {
			contenedores[e.flujoNum] = true
		}
	}
	for num := range contenedores {
		e, ok := d.xref[num]
		if !ok || e.enFlujo {
			return false
		}
		o, ok := d.leerEstricto(num, int(e.offset))
		st, esFlujo := o.(*pdfStream)
		if !ok || !esFlujo || !d.flujoEstricto(st) {
			return false
		}
	}
	if raiz, ok := d.trailer["Root"].(pdfRef); ok {
		if e, ok := d.xref[raiz.Num]; ok && !e.enFlujo {
			if _, ok := d.leerEstricto(raiz.Num, int(e.offset)); !ok {
				return false
			}
		}
	}
	return true
}

// indiceQueReescribir: el índice no está sano y el documento se puede
// reescribir sin perder nada: ni firmas, ni adjuntos cifrados cuya clave no se
// tiene, ni objetos que aquí no se leen. Con eso, lo que se anexe va a una copia
// limpia. Medido con pyHanko sobre lo que se anexaba: de 6860 PDF reales firmados
// así, 28 de los 67 que no validaba tienen el índice dañado y solo 6 de los que
// sí; de 1617 dañados a propósito, 158 de 182 contra 42. Reescritos, pyHanko
// valida los 34 reales y 144 de esos 158.
func (d *PDFDoc) indiceQueReescribir() bool {
	return !d.reparado && !d.conservaFirmas() && !d.soloAdjuntosCifrados() && !d.estructuraSana() &&
		d.todoSeLee()
}

// todoSeLee dice si se lee cada objeto que el índice promete y al que se llega
// desde el tráiler. Reescribir copia lo que se lee, así que un objeto que no se
// lee se pierde, cuando PDFium puede sacarlo de los bytes originales: con un
// ObjStm dañado, PDFium ve 56 páginas y aquí 22. Anexar conserva esos bytes.
// De los 184 dañados a propósito que se reescribían, los 4 que PDFium veía
// distintos de su original tienen alguno así.
func (d *PDFDoc) todoSeLee() bool {
	vistos := map[int]bool{}
	pila := []pdfObj{d.trailer}
	for len(pila) > 0 {
		o := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		switch v := o.(type) {
		case pdfRef:
			if vistos[v.Num] {
				continue
			}
			vistos[v.Num] = true
			if _, ok := d.xref[v.Num]; !ok {
				continue // un objeto que no existe es null y no se pierde nada (§7.3.10)
			}
			if !d.seLee(v.Num) {
				return false
			}
			obj, _ := d.objeto(v.Num)
			pila = append(pila, obj)
		case pdfDict:
			for _, x := range v {
				pila = append(pila, x)
			}
		case pdfArray:
			pila = append(pila, v...)
		case *pdfStream:
			pila = append(pila, v.Dict)
		}
	}
	return true
}

// seLee dice si el objeto num se lee sin error. objeto guarda un null cuando
// falla, así que un null ya guardado se vuelve a leer para distinguirlo.
func (d *PDFDoc) seLee(num int) bool {
	o, guardado := d.objs[num]
	if !guardado {
		_, err := d.objeto(num)
		return err == nil
	}
	if _, nulo := o.(pdfNull); !nulo {
		return true
	}
	e := d.xref[num]
	var err error
	if e.enFlujo {
		_, err = d.objetoDeFlujo(e.flujoNum, num)
	} else {
		_, err = d.parsearObjetoIndirectoEn(int(e.offset), num)
	}
	return err == nil
}

// seReescribeAlAnexar: paraAnexar no anexa a este documento sino a una copia.
func (d *PDFDoc) seReescribeAlAnexar() bool { return d.reparado || d.indiceQueReescribir() }

// leerEstricto lee el objeto de off sin tolerar nada: tiene que ser el num (0,
// cualquiera), leerse sin saltarse un byte y, si es un flujo, acabar donde dice
// su /Length.
func (d *PDFDoc) leerEstricto(num, off int) (pdfObj, bool) {
	if off < 0 || off >= len(d.buf) {
		return nil, false
	}
	lx := &pdfLexer{buf: d.buf, pos: off}
	n, ok := lx.entero()
	if !ok || (num > 0 && n != int64(num)) {
		return nil, false
	}
	gen, ok := lx.entero()
	if !ok {
		return nil, false
	}
	lx.saltarEspacios()
	if !lx.aceptaPalabra("obj") {
		return nil, false
	}
	o, err := d.parsearObjeto(lx)
	if err != nil || lx.anomalias > 0 {
		return nil, false
	}
	lx.saltarEspacios()
	if !lx.aceptaPalabra("stream") {
		return o, true
	}
	dict, ok := o.(pdfDict)
	if !ok {
		return nil, false
	}
	if lx.byteActual() == '\r' {
		lx.pos++
	}
	if lx.byteActual() == '\n' {
		lx.pos++
	}
	largo, ok := comoEntero(d.resolver(dict["Length"]))
	if !ok || largo < 0 || largo > int64(len(d.buf)-lx.pos) || !d.pareceEndstream(lx.pos+int(largo)) {
		return nil, false
	}
	tipo, _ := d.resolver(dict["Type"]).(pdfName)
	return &pdfStream{Dict: dict, Raw: d.buf[lx.pos : lx.pos+int(largo)], Num: int(n), Gen: int(gen), sinCifrar: tipo == "XRef"}, true
}

// flujoEstricto: un flujo con FlateDecode que se descomprime entero y con su
// suma bien. El lector aprovecha uno cortado o con la suma mal; uno estricto no.
func (d *PDFDoc) flujoEstricto(st *pdfStream) bool {
	filtros := d.listaDeNombres(st.Dict["Filter"])
	if len(filtros) != 1 || filtroCanonico(filtros[0]) != "FlateDecode" {
		return true
	}
	datos := st.Raw
	if d.cripto != nil && !st.sinCifrar {
		var err error
		if datos, err = d.cripto.descifrarFlujo(d, st); err != nil {
			return false
		}
	}
	z, err := zlib.NewReader(bytes.NewReader(datos))
	if err != nil {
		return false
	}
	defer func() { _ = z.Close() }()
	_, err = leerAcotado(z)
	return err == nil
}
