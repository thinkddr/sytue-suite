// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"maps"
	"slices"
)

// combinarCatalogos pone en el catálogo de un documento hecho con páginas de
// otros —combinar, extraer, borrar— lo que esas páginas necesitan del catálogo
// de su origen para verse y usarse igual: el formulario y las capas.
//
// Antes no viajaba nada, porque solo `conservarCatalogo` copiaba el catálogo y
// solo lo hace con un documento entero. Medido con el barrido de operaciones sin
// efecto visual: combinar un documento consigo mismo cambiaba cómo se ve en 45
// del corpus. En 9 las capas ocultas salían visibles, que en un plano o en un
// documento con versiones enseña lo que el autor apagó. En los otros 36 el
// formulario dejaba de serlo: sin /NeedAppearances los campos no se redibujan,
// y sin /DA ni /DR no se sabe con qué letra.
func (e *PDFEnsamblador) combinarCatalogos(catalogo pdfDict) {
	var docs []*PDFDoc
	paginas := map[*PDFDoc]map[int]bool{}
	if e.base != nil {
		// El primero, aunque su primera página sea de otro: si dos campos se llaman igual,
		// el que cambia de nombre es el que llega.
		docs = append(docs, e.base)
		paginas[e.base] = map[int]bool{}
	}
	for _, pp := range e.pendientes {
		if pp.origen == nil {
			continue
		}
		if paginas[pp.origen] == nil {
			docs = append(docs, pp.origen)
			paginas[pp.origen] = map[int]bool{}
		}
		if pp.p.num != 0 {
			paginas[pp.origen][pp.p.num] = true
		}
	}
	enteros := map[*PDFDoc]bool{}
	for _, d := range docs {
		enteros[d] = len(paginas[d]) == d.NumPaginas()
	}
	if _, propia := e.extrasCatalogo["OCProperties"]; !propia {
		if capas := e.capasCombinadas(docs); capas != nil {
			catalogo["OCProperties"] = capas
		}
	}
	if _, propio := e.extrasCatalogo["AcroForm"]; !propio {
		if forma := e.formularioCombinado(docs, enteros, e.conWidgets()); forma != nil {
			catalogo["AcroForm"] = forma
		}
	}
}

// capas es el /OCProperties del catálogo, o nil.
func (d *PDFDoc) capas() pdfDict {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	ocp, _ := d.resolver(raiz["OCProperties"]).(pdfDict)
	return ocp
}

// capasCombinadas: con un solo documento que tenga capas, las suyas tal cual,
// con sus configuraciones. Con varios, una configuración que reproduce la de
// cada uno: todas encendidas salvo las que cada documento abría apagadas, y en
// el panel de capas el orden de cada documento detrás del anterior. Las
// configuraciones alternativas (/Configs) no se pueden juntar —la «Impresión»
// de uno no es la del otro— y no viajan.
func (e *PDFEnsamblador) capasCombinadas(docs []*PDFDoc) pdfObj {
	var con []*PDFDoc
	for _, d := range docs {
		if d.capas() != nil {
			con = append(con, d)
		}
	}
	switch len(con) {
	case 0:
		return nil
	case 1:
		return e.copiarValor(con[0], con[0].capas())
	}
	var ocgs, apagadas, orden, radio, bloqueadas, automaticas pdfArray
	copiar := func(d *PDFDoc, v pdfObj) pdfArray {
		arr, _ := d.resolver(v).(pdfArray)
		copia, _ := e.copiarValor(d, arr).(pdfArray)
		return copia
	}
	for _, d := range con {
		ocp := d.capas()
		todas := copiar(d, ocp["OCGs"])
		ocgs = append(ocgs, todas...)
		off, def := d.ocgApagadosDeBase()
		for _, n := range slices.Sorted(maps.Keys(off)) {
			apagadas = append(apagadas, e.copiarValor(d, pdfRef{Num: n}))
		}
		if suyo := copiar(d, def["Order"]); len(suyo) > 0 {
			orden = append(orden, suyo...)
		} else {
			orden = append(orden, todas...)
		}
		radio = append(radio, copiar(d, def["RBGroups"])...)
		bloqueadas = append(bloqueadas, copiar(d, def["Locked"])...)
		// /AS se aplica sobre el estado de base, que es el que lleva /OFF: así
		// la capa «solo para imprimir» sigue apagada en pantalla y sale al
		// imprimir, como en su documento.
		automaticas = append(automaticas, copiar(d, def["AS"])...)
	}
	def := pdfDict{"BaseState": pdfName("ON"), "Order": orden}
	for k, v := range map[pdfName]pdfArray{"OFF": apagadas, "RBGroups": radio, "Locked": bloqueadas, "AS": automaticas} {
		if len(v) > 0 {
			def[k] = v
		}
	}
	return pdfDict{"OCGs": ocgs, "D": def}
}

// formularioCombinado junta el /AcroForm de cada documento de origen con los
// campos que tienen algún widget en las páginas copiadas —o todos, si el
// documento viaja entero—.
//
//   - Un campo que no se copió no se añade: sus widgets están en páginas que no
//     viajan, y añadirlo arrastraría con /Kids y /P lo que se quiso dejar fuera.
//   - Dos campos de documentos distintos con el mismo nombre serían el MISMO
//     campo para un lector: rellenar uno cambiaría el otro. El del segundo se
//     renombra con el mismo criterio que al crear campos (nombreLibre).
//   - /DA y /Q son del documento: los de cada uno bajan a sus campos cuando no
//     coinciden con los del primero, que son los que se quedan en el catálogo.
//   - /DR se une; si dos usan el mismo nombre de recurso, gana el primero.
//   - /XFA no viaja: describe el formulario entero de UN documento y ya no
//     corresponde a ninguno de los dos.
func (e *PDFEnsamblador) formularioCombinado(docs []*PDFDoc, enteros, conWidgets map[*PDFDoc]bool) pdfDict {
	u := &formularioUnido{recursos: pdfDict{}, usados: map[string]bool{}, vistos: map[int]bool{}}
	for _, d := range docs {
		if forma := d.formulario(); forma != nil {
			e.unirFormulario(u, d, forma, enteros[d], conWidgets[d])
		}
	}
	return u.cerrar()
}

// formularioUnido es el /AcroForm que se va juntando, documento a documento.
type formularioUnido struct {
	salida           pdfDict // nil hasta el primer documento con formulario
	campos, calculos pdfArray
	recursos         pdfDict
	usados           map[string]bool // nombres de los documentos anteriores
	vistos           map[int]bool    // campos ya en /Fields, por número de destino
	daBase           pdfString
	qBase            int64
	necesita, aporta bool
	firmas           int64
}

// unirFormulario añade a `u` el formulario `forma` del documento `d`.
func (e *PDFEnsamblador) unirFormulario(u *formularioUnido, d *PDFDoc, forma pdfDict, entero, widgets bool) {
	da, _ := d.resolver(forma["DA"]).(pdfString)
	q, _ := d.resolver(forma["Q"]).(int64)
	if u.salida == nil {
		u.salida = pdfDict{}
		for _, k := range clavesOrdenadas(forma) {
			switch k {
			case "Fields", "CO", "DR", "XFA", "NeedAppearances", "SigFlags":
				continue
			}
			u.salida[k] = e.copiarValor(d, forma[k])
		}
		u.daBase, u.qBase = da, q
	}
	lista, _ := d.resolver(forma["Fields"]).(pdfArray)
	antes := len(u.campos)
	ocupados := u.ocupadosCon(d, lista)
	propios := map[string]bool{}
	for _, c := range lista {
		num, ok := e.campoCopiado(d, c, entero)
		if !ok || u.vistos[num] {
			continue
		}
		u.vistos[num] = true
		u.campos = append(u.campos, pdfRef{Num: num})
		if campo, _ := e.cuerpos[num-1].valor.(pdfDict); campo != nil {
			u.ajustarCampo(campo, ocupados, propios, da, q)
		}
	}
	maps.Copy(u.usados, propios)
	// Un documento aporta su formulario si viaja alguno de sus campos o algún
	// widget: el de /Fields ilegible que los tiene solo en las páginas sigue
	// necesitando su /NeedAppearances y su /DR (form-bad-fields-array, qpdf).
	u.aporta = u.aporta || len(propios) > 0 || widgets
	co, _ := d.resolver(forma["CO"]).(pdfArray)
	for _, c := range co {
		if num, ok := e.campoCopiado(d, c, entero); ok {
			u.calculos = append(u.calculos, pdfRef{Num: num})
		}
	}
	e.unirRecursos(u.recursos, d, d.resolver(forma["DR"]))
	// Si no viaja ninguno de sus campos, que pidiera redibujarlos no va con los de otro:
	// PDFium los redibuja sin su letra, y una casilla deja de verse como era.
	if v, _ := d.resolver(forma["NeedAppearances"]).(bool); v && (widgets || len(u.campos) > antes) {
		u.necesita = true
	}
	if v, _ := d.resolver(forma["SigFlags"]).(int64); v > 0 {
		u.firmas |= v
	}
}

// ocupadosCon son los nombres que un campo renombrado de `d` no puede tomar: los
// de los documentos anteriores y los que el propio `d` usa más adelante.
func (u *formularioUnido) ocupadosCon(d *PDFDoc, lista pdfArray) map[string]bool {
	ocupados := maps.Clone(u.usados)
	for _, c := range lista {
		if campo, ok := d.resolver(c).(pdfDict); ok {
			if t, ok := d.resolver(campo["T"]).(pdfString); ok {
				ocupados[decodificarTextoPDF(t)] = true
			}
		}
	}
	return ocupados
}

// ajustarCampo renombra el campo ya copiado si su nombre lo usa un documento
// anterior, y le baja el /DA y el /Q de su documento si no son los del primero.
func (u *formularioUnido) ajustarCampo(campo pdfDict, ocupados, propios map[string]bool, da pdfString, q int64) {
	if t, ok := campo["T"].(pdfString); ok {
		nombre := decodificarTextoPDF(t)
		if u.usados[nombre] {
			nombre = nombreLibre(nombre, len(u.campos)-1, ocupados)
			campo["T"] = cadenaDeNombre(nombre)
			ocupados[nombre] = true
		}
		propios[nombre] = true
	}
	if _, suyo := campo["DA"]; !suyo && len(da) > 0 && !bytes.Equal(da, u.daBase) {
		campo["DA"] = da
	}
	if _, suyo := campo["Q"]; !suyo && q != u.qBase {
		campo["Q"] = q
	}
}

// cerrar devuelve el /AcroForm juntado, o nil si ningún documento aporta nada.
func (u *formularioUnido) cerrar() pdfDict {
	if !u.aporta && len(u.campos) == 0 {
		return nil
	}
	u.salida["Fields"] = append(pdfArray{}, u.campos...)
	if len(u.calculos) > 0 {
		u.salida["CO"] = u.calculos
	}
	if len(u.recursos) > 0 {
		u.salida["DR"] = u.recursos
	}
	if len(u.daBase) > 0 {
		u.salida["DA"] = u.daBase
	}
	if u.qBase != 0 {
		u.salida["Q"] = u.qBase
	}
	if u.necesita {
		u.salida["NeedAppearances"] = true
	}
	if u.firmas != 0 {
		u.salida["SigFlags"] = u.firmas
	}
	return u.salida
}

// conWidgets dice de qué documentos de origen viaja alguna página con widgets.
func (e *PDFEnsamblador) conWidgets() map[*PDFDoc]bool {
	out := map[*PDFDoc]bool{}
	for _, pp := range e.pendientes {
		if pp.origen == nil || out[pp.origen] {
			continue
		}
		anots, _ := e.deSalida(pp.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			if dict, _ := e.deSalida(a).(pdfDict); dict["Subtype"] == pdfName("Widget") {
				out[pp.origen] = true
				break
			}
		}
	}
	return out
}

// campoCopiado da el número en el destino del campo `c` de `d`: el que ya tiene
// si algo lo copió —un widget de una página que viaja—, o uno nuevo si `copiar`.
func (e *PDFEnsamblador) campoCopiado(d *PDFDoc, c pdfObj, copiar bool) (int, bool) {
	ref, ok := c.(pdfRef)
	if !ok {
		return 0, false
	}
	llave := origenObj{doc: d, num: ref.Num}
	if e.excluidos[llave] {
		return 0, false
	}
	num, ya := e.copiados[llave]
	if !ya {
		if !copiar {
			return 0, false
		}
		num = e.copiarObjeto(d, ref.Num)
	}
	if e.paginaReservada[num] {
		return 0, false // una página donde va un campo: ni es campo ni viaja así
	}
	if dict, ok := e.cuerpos[num-1].valor.(pdfDict); ok {
		if tipo, _ := dict["Type"].(pdfName); tipo == "Page" {
			return 0, false
		}
	}
	return num, true
}

// unirRecursos añade a `destino` los recursos de `origen` que no tenga ya, por
// categoría (/Font, /XObject…) y nombre.
func (e *PDFEnsamblador) unirRecursos(destino pdfDict, d *PDFDoc, origen pdfObj) {
	dr, _ := origen.(pdfDict)
	for _, cat := range clavesOrdenadas(dr) {
		sub, ok := d.resolver(dr[cat]).(pdfDict)
		if !ok {
			if _, hay := destino[cat]; !hay {
				destino[cat] = e.copiarValor(d, dr[cat])
			}
			continue
		}
		suyo, _ := destino[cat].(pdfDict)
		if suyo == nil {
			suyo = pdfDict{}
			destino[cat] = suyo
		}
		for _, n := range clavesOrdenadas(sub) {
			if _, hay := suyo[n]; !hay {
				suyo[n] = e.copiarValor(d, sub[n])
			}
		}
	}
}

// excluirAnotacionesDeOtras marca como excluidas las anotaciones de las páginas
// de `doc` que NO están en `indices`, salvo las que también cuelguen de una que
// sí. Sin esto, un campo con un widget en cada página arrastraba por /Kids los
// de las páginas que no se extraen, que quedaban en el fichero sin página.
func (e *PDFEnsamblador) excluirAnotacionesDeOtras(doc *PDFDoc, indices []int) {
	dentro := map[int]bool{}
	for _, i := range indices {
		dentro[i] = true
	}
	quedan := map[int]bool{}
	var fuera []int
	for i := range doc.NumPaginas() {
		p, err := doc.Pagina(i)
		if err != nil {
			continue
		}
		anots, _ := doc.resolver(p.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ref, ok := a.(pdfRef)
			if !ok {
				continue
			}
			if dentro[i] {
				quedan[ref.Num] = true
			} else {
				fuera = append(fuera, ref.Num)
			}
		}
	}
	for _, n := range fuera {
		if quedan[n] {
			continue
		}
		if e.excluidos == nil {
			e.excluidos = map[origenObj]bool{}
		}
		e.excluidos[origenObj{doc: doc, num: n}] = true
	}
}
