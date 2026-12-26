// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lo que cambia en los contenidos cuando una capa deja de serlo (pdfcapascambiar.go).
//
// Lo que ya no se verá nunca se quita de verdad: el texto, las imágenes y los trazos, y los
// recursos que solo usaba él. Lo que no pinta puede seguir valiendo detrás —un color, una
// matriz, el sitio donde sigue la línea— y se queda.
package pdf

import (
	"bytes"
	"math"
	"slices"
	"strings"
)

// visitaDeCapas es un flujo leído con los recursos de una página: uno que no declara los suyos
// usa los de quien lo dibuja, y son otros en cada una.
type visitaDeCapas struct {
	num    int
	pagina uintptr
}

// nombresDeRecursos son los de un catálogo (los /XObject de unos /Resources, por ejemplo) que
// nombra lo que se queda y los que nombraba lo quitado.
type nombresDeRecursos struct{ usados, sueltos map[pdfName]bool }

// repasarContenidos lee todo lo que se dibuja en el documento, con las anotaciones que quedan, y
// apunta los contenidos que cambian.
func (c *cambioDeCapas) repasarContenidos(annots []pdfArray) error {
	c.respetarFormulario()
	for i, p := range c.d.paginas {
		datos, err := c.d.contenidoDePagina(p)
		if err != nil {
			return errCapasIlegibles
		}
		recursos, _ := c.d.resolver(p.dict["Resources"]).(pdfDict)
		r := recursosDeFlujo{suyos: recursos, pagina: recursos}
		nuevo, cambia, err := c.contenido(p.num, datos, r)
		if err != nil {
			return err
		}
		if cambia {
			c.paginas[i] = nuevo
		}
		lista := annots[i]
		if lista == nil {
			lista, _ = c.d.resolver(p.dict["Annots"]).(pdfArray)
		}
		for _, x := range lista {
			ad, _ := c.d.resolver(x).(pdfDict)
			ap, _ := c.d.resolver(ad["AP"]).(pdfDict)
			for _, modo := range ap {
				if err := c.dibujos(modo, r); err != nil {
					return err
				}
			}
		}
		// Y lo que está en los recursos sin que nadie lo dibuje: también lleva capas.
		if err := c.sinDibujar(r, 0); err != nil {
			return err
		}
	}
	return nil
}

// respetarFormulario da por usados los recursos del formulario: los nombra el /DA de cada campo.
func (c *cambioDeCapas) respetarFormulario() {
	raiz, _ := c.d.resolver(c.d.trailer["Root"]).(pdfDict)
	forma, _ := c.d.resolver(raiz["AcroForm"]).(pdfDict)
	dr, _ := c.d.resolver(forma["DR"]).(pdfDict)
	for clase, v := range dr {
		cat, _ := c.d.resolver(v).(pdfDict)
		for n := range cat {
			c.apuntarNombre(recursosDeFlujo{suyos: dr}, clase, n, true)
		}
	}
}

// dibujos mira la apariencia de una anotación, que es un flujo o uno por estado.
func (c *cambioDeCapas) dibujos(v pdfObj, r recursosDeFlujo) error {
	if estados, ok := c.d.resolver(v).(pdfDict); ok {
		for _, x := range estados {
			if err := c.flujo(x, r); err != nil {
				return err
			}
		}
		return nil
	}
	return c.flujo(v, r)
}

func (c *cambioDeCapas) sinDibujar(r recursosDeFlujo, nivel int) error {
	if nivel > maxProfundidadFormulario {
		return nil
	}
	for _, clase := range []pdfName{"XObject", "Pattern", "ExtGState", "Font"} {
		cat, _ := c.d.resolver(r.suyos[clase]).(pdfDict)
		for _, n := range clavesOrdenadas(cat) {
			if c.sobra(n, cat) {
				continue
			}
			if err := c.recurso(clase, cat[n], r); err != nil {
				return err
			}
		}
	}
	return nil
}

// recurso mira lo que se dibuja al usar un recurso.
func (c *cambioDeCapas) recurso(clase pdfName, v pdfObj, r recursosDeFlujo) error {
	switch x := c.d.resolver(v).(type) {
	case *pdfStream:
		if clase == "Pattern" || clase == "XObject" && c.d.resolver(x.Dict["Subtype"]) != pdfName("Image") {
			return c.flujo(v, r)
		}
	case pdfDict:
		if clase == "ExtGState" {
			mascara, _ := c.d.resolver(x["SMask"]).(pdfDict)
			return c.flujo(mascara["G"], r)
		}
		glifos, _ := c.d.resolver(x["CharProcs"]).(pdfDict)
		if suyos, ok := c.d.resolver(x["Resources"]).(pdfDict); ok {
			r.suyos = suyos
		}
		for _, n := range clavesOrdenadas(glifos) {
			if err := c.flujo(glifos[n], r); err != nil {
				return err
			}
		}
	}
	return nil
}

// flujo repasa un formulario, un mosaico o un glifo, una vez por página que lo dibuja.
func (c *cambioDeCapas) flujo(v pdfObj, r recursosDeFlujo) error {
	st, ok := c.d.resolver(v).(*pdfStream)
	if !ok {
		return nil
	}
	visita := visitaDeCapas{st.Num, identidadDe(r.pagina)}
	if c.vistos[visita] {
		return nil
	}
	c.vistos[visita] = true
	if suyos, ok := c.d.resolver(st.Dict["Resources"]).(pdfDict); ok {
		r.suyos = suyos
	} else {
		r.suyos = r.pagina
	}
	datos, err := c.d.datosDeFlujo(st)
	if err != nil {
		return errCapasIlegibles
	}
	nuevo, cambia, err := c.contenido(st.Num, datos, r)
	if err != nil {
		return err
	}
	if cambia {
		c.flujos[st.Num] = nuevo
	}
	return c.sinDibujar(r, 1)
}

// catalogo es el de esa clase para un contenido: la que no declara la toma de la página, como al
// pintar (recursosConHerencia).
func (c *cambioDeCapas) catalogo(r recursosDeFlujo, clase pdfName) pdfDict {
	if cat, ok := c.d.resolver(r.suyos[clase]).(pdfDict); ok {
		return cat
	}
	cat, _ := c.d.resolver(r.pagina[clase]).(pdfDict)
	return cat
}

func (c *cambioDeCapas) apuntarNombre(r recursosDeFlujo, clase, nombre pdfName, queda bool) {
	cat := c.catalogo(r, clase)
	if cat == nil || cat[nombre] == nil {
		return
	}
	quien := identidadDe(cat)
	n := c.nombres[quien]
	if n == nil {
		n = &nombresDeRecursos{usados: map[pdfName]bool{}, sueltos: map[pdfName]bool{}}
		c.nombres[quien] = n
	}
	if queda {
		n.usados[nombre] = true
	} else {
		n.sueltos[nombre] = true
	}
}

// --- Un contenido ------------------------------------------------------------------

// contenido devuelve el del objeto `num` —una página o un flujo— sin lo que ya no se verá y sin
// las marcas de lo que se verá siempre.
func (c *cambioDeCapas) contenido(num int, datos []byte, r recursosDeFlujo) ([]byte, bool, error) {
	k := corteDeCapas{c: c, datos: datos, recursos: r, ops: c.d.opsDeContenido(datos), cambios: map[int]string{}}
	k.emparejar()
	for i := 0; i < len(k.ops); i++ {
		switch o := k.ops[i]; o.op {
		case "BDC":
			oc, _ := c.d.propiedadesDeMarca(pdfDict{"Properties": c.catalogo(r, "Properties")}, o.operandos)
			switch c.suerte(oc) {
			case capaSiempre:
				if len(o.operandos) > 0 && o.nombre(0) != "OC" {
					continue // la marca dice algo más que la capa
				}
				k.quitar(i)
				k.quitar(k.pareja[i])
			case capaNunca:
				k.ocultar(i, k.pareja[i])
				i = k.pareja[i]
			case capaComoEstaba:
			}
		case "Do":
			x, _ := c.d.resolver(c.catalogo(r, "XObject")[o.nombre(len(o.operandos)-1)]).(*pdfStream)
			if x != nil && c.suerte(x.Dict["OC"]) == capaNunca {
				k.quitar(i)
			}
		}
	}
	for _, i := range slices.Backward(k.letras) {
		if !k.letraEnUso(i+1, len(k.ops)) {
			k.quitar(i)
		}
	}
	if len(k.cambios) > 0 {
		c.marcas[num] = k.marcasVacias()
	}
	if err := k.apuntarNombres(); err != nil {
		return nil, false, err
	}
	return k.escrito(), len(k.cambios) > 0, nil
}

// corteDeCapas es un contenido partido en operadores y lo que se cambia de cada uno.
type corteDeCapas struct {
	c        *cambioDeCapas
	datos    []byte
	recursos recursosDeFlujo
	ops      []opDeContenido
	// pareja es, de cada q, BT, BMC y BDC, dónde se cierra; len(ops) si no se cierra.
	pareja []int
	// letras son los Tf que se quedan de una capa quitada.
	letras []int
	// cambios es lo que se escribe en lugar de un operador; vacío, nada.
	cambios map[int]string
	// hasta corta el contenido: lo de detrás es de una capa que no se cierra.
	hasta int

	lapiz   *censor // el estado del texto hasta el operador `leidos`
	leidosA int
}

func (k *corteDeCapas) emparejar() {
	k.pareja, k.hasta = make([]int, len(k.ops)), len(k.datos)
	var estados, marcas []int
	texto := -1
	cerrar := func(pila []int, i int) []int {
		if len(pila) == 0 {
			return pila
		}
		k.pareja[pila[len(pila)-1]] = i
		return pila[:len(pila)-1]
	}
	for i, o := range k.ops {
		k.pareja[i] = len(k.ops)
		switch o.op {
		case "q":
			estados = append(estados, i)
		case "Q":
			estados = cerrar(estados, i)
		case "BMC", "BDC":
			marcas = append(marcas, i)
		case "EMC":
			marcas = cerrar(marcas, i)
		case "BT":
			texto = i
		case "ET":
			if texto >= 0 {
				k.pareja[texto], texto = i, -1
			}
		}
	}
}

// apuntarNombres dice qué recursos usa lo que se queda y cuáles usaba lo quitado, y mira lo que
// dibujan los primeros.
func (k *corteDeCapas) apuntarNombres() error {
	for i, o := range k.ops {
		clase, nombres := claseDeRecurso[o.op], o.operandos
		if o.op == "BI" {
			// Una imagen en línea puede nombrar un espacio de color de la página.
			clase, nombres = "ColorSpace", k.operandos(i)
		}
		_, fuera := k.cambios[i]
		for _, x := range nombres {
			n, ok := x.(pdfName)
			if !ok || clase == "" {
				continue
			}
			k.c.apuntarNombre(k.recursos, clase, n, !fuera)
			if v := k.c.catalogo(k.recursos, clase)[n]; !fuera && v != nil {
				if err := k.c.recurso(clase, v, k.recursos); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// marcasVacias da los MCID de las marcas que se van y los de las que se quedan sin nada que
// pintar por lo quitado: sus etiquetas ya no hablan de nada.
func (k *corteDeCapas) marcasVacias() map[int64]bool {
	vacias, quedan := map[int64]bool{}, map[int64]bool{}
	for i, o := range k.ops {
		if o.op != "BDC" {
			continue
		}
		_, props := k.c.d.propiedadesDeMarca(pdfDict{"Properties": k.c.catalogo(k.recursos, "Properties")}, o.operandos)
		mcid, ok := comoEntero(k.c.d.resolver(props["MCID"]))
		if !ok {
			continue
		}
		_, fuera := k.cambios[i]
		algoFuera := false
		for j := i + 1; !fuera && j < k.pareja[i]; j++ {
			if _, quitado := k.cambios[j]; quitado {
				algoFuera = true
			} else if pinta[k.ops[j].op] {
				algoFuera = false
				break
			}
		}
		if fuera || algoFuera {
			vacias[mcid] = true
		} else {
			quedan[mcid] = true
		}
	}
	for m := range quedan {
		delete(vacias, m)
	}
	return vacias
}

func (k *corteDeCapas) quitar(i int) { k.cambiar(i, "") }

func (k *corteDeCapas) cambiar(i int, por string) {
	if i < len(k.ops) {
		k.cambios[i] = por
	}
}

// ocultar quita lo que pinta entre la marca `a` y su cierre `b`, y las dos.
func (k *corteDeCapas) ocultar(a, b int) {
	k.quitar(a)
	k.quitar(b)
	if b >= len(k.ops) {
		k.hasta = k.ops[len(k.ops)-1].fin
	}
	t := tramoOculto{k: k, b: b, texto: -1, empezado: a > 0 && esOperadorDeTrazado(k.ops[a-1].op)}
	for i := a + 1; i < b; i++ {
		if fin := k.pareja[i]; k.ops[i].op == "q" && fin < b {
			// De un q…Q entero no sale nada, ni el estado.
			for ; i < fin; i++ {
				k.quitar(i)
			}
		} else if t.operador(i) {
			if k.ops[i].op == "Tf" {
				k.letras = append(k.letras, i)
			}
			continue
		}
		k.quitar(i)
	}
}

// letraEnUso dice si entre i y fin se escribe algo con la letra que estaba puesta. Si no, su Tf
// sobra, y con él una fuente que enseña qué letras llevaba lo quitado.
func (k *corteDeCapas) letraEnUso(i, fin int) bool {
	for ; i < fin; i++ {
		if por, cambia := k.cambios[i]; cambia && !strings.HasSuffix(por, "TJ") {
			continue
		}
		switch o := k.ops[i]; o.op {
		case "Tf", "Q":
			return false
		case "q":
			if k.letraEnUso(i+1, k.pareja[i]) {
				return true
			}
			i = k.pareja[i]
		case "Tj", "TJ", "'", "\"":
			return true
		case "Do":
			// Un formulario empieza con el estado de quien lo dibuja.
			x, _ := k.c.d.resolver(k.c.catalogo(k.recursos, "XObject")[o.nombre(len(o.operandos)-1)]).(*pdfStream)
			if x != nil && k.c.d.resolver(x.Dict["Subtype"]) != pdfName("Image") {
				return true
			}
		}
	}
	return false
}

// tramoOculto recorre lo que lleva una capa que se quita.
type tramoOculto struct {
	k *corteDeCapas
	b int
	// texto es el ET del objeto de texto que va entero dentro, o -1.
	texto int
	// camino son los operadores del trazado a medias; recorta, si sirve también de recorte;
	// empezado, si empezó antes de la capa.
	camino            []int
	recorta, empezado bool
}

// operador dice si se queda, él o lo que se haya puesto en su lugar.
func (t *tramoOculto) operador(i int) bool {
	k, op := t.k, t.k.ops[i].op
	switch {
	case esOperadorDeTrazado(op):
		t.camino = append(t.camino, i)
		return true
	case op == "W" || op == "W*":
		t.camino, t.recorta = append(t.camino, i), true
		return true
	case esPintadoDeTrazado(op):
		queda := t.recorta || t.empezado
		if queda {
			k.cambiar(i, "n")
		} else {
			for _, j := range t.camino {
				k.quitar(j)
			}
		}
		t.camino, t.recorta, t.empezado = nil, false, false
		return queda
	}
	switch op {
	case "Do", "sh", "BI", "BMC", "BDC", "EMC", "MP", "DP":
		return false
	case "BT":
		if fin := k.pareja[i]; fin < t.b {
			t.texto = fin
			return false
		}
	case "ET":
		if i == t.texto {
			t.texto = -1
			return false
		}
	case "Td", "Tm", "T*":
		return t.texto < 0
	case "TD":
		if t.texto >= 0 {
			// También fija el salto de línea, que sigue valiendo detrás.
			if n := k.numeros(i); len(n) >= 2 {
				k.cambiar(i, numPDF(-n[len(n)-1])+" TL")
				return true
			}
			return false
		}
	case "Tj", "TJ", "'", "\"":
		if por := k.sinPintar(i, t.texto < 0); por != "" {
			k.cambiar(i, por)
			return true
		}
		return false
	}
	return true
}

// operandos son los de un operador, y de una imagen en línea, su diccionario.
func (k *corteDeCapas) operandos(i int) []pdfObj {
	o := k.ops[i]
	lx := &pdfLexer{buf: k.datos[:o.fin], pos: o.ini}
	if o.op == "BI" {
		lx.pos = o.ini + bytes.Index(lx.buf[o.ini:], []byte("BI")) + 2
	}
	var out []pdfObj
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) || !empiezaOperando(lx.buf[lx.pos]) {
			return out
		}
		antes := lx.pos
		x, err := k.c.d.parsearObjeto(lx)
		if err != nil || lx.pos == antes {
			return out
		}
		out = append(out, x)
	}
}

func (k *corteDeCapas) numeros(i int) []float64 {
	ops := k.operandos(i)
	out := make([]float64, len(ops))
	for j, x := range ops {
		out[j] = comoReal(x)
	}
	return out
}

// sinPintar es lo que hace un operador de texto además de pintar: saltar de línea, fijar los
// espacios y, si el texto sigue detrás de la capa, dejar el lápiz donde acababa.
func (k *corteDeCapas) sinPintar(i int, sigue bool) string {
	ops := k.operandos(i)
	por := ""
	if n := len(ops); k.ops[i].op == "\"" && n >= 3 {
		por = numPDF(comoReal(ops[n-3])) + " Tw " + numPDF(comoReal(ops[n-2])) + " Tc"
	}
	if !sigue {
		return por
	}
	if op := k.ops[i].op; op == "'" || op == "\"" {
		por += " T*"
	}
	if len(ops) == 0 {
		return por
	}
	elems, ok := ops[len(ops)-1].(pdfArray)
	if !ok {
		elems = pdfArray{ops[len(ops)-1]}
	}
	if ajuste := k.avance(i, elems); ajuste != "" {
		por += " [" + ajuste + "] TJ"
	}
	return por
}

// avance es el ajuste de un TJ que mueve el lápiz lo mismo que esas cadenas.
func (k *corteDeCapas) avance(i int, elems pdfArray) string {
	c := k.textoEn(i)
	if n := k.numeros(i); k.ops[i].op == "\"" && len(n) >= 3 {
		c.tw, c.tc = n[len(n)-3], n[len(n)-2] // él mismo los fija antes de pintar
	}
	porMil := c.tfs * c.th
	if c.fuente != nil && c.fuente.vertical {
		porMil = c.tfs
	}
	if c.fuente == nil || porMil == 0 {
		return ""
	}
	suma := 0.0
	for _, el := range elems {
		switch v := el.(type) {
		case int64, float64:
			suma += comoReal(v)
		case pdfString:
			for _, g := range c.fuente.decodificar(v) {
				a, _ := c.medirLetra(g)
				suma -= a * 1000 / porMil
			}
		}
	}
	if suma == 0 || math.IsNaN(suma) || math.IsInf(suma, 0) {
		return ""
	}
	return ajusteTJ(suma)
}

// textoEn es el estado del texto justo antes del operador i.
func (k *corteDeCapas) textoEn(i int) *censor {
	if k.lapiz == nil {
		recursos := pdfDict{"Font": k.c.catalogo(k.recursos, "Font")}
		k.lapiz = nuevoCensor(k.c.d, &nivelCensura{recursos: recursos}, &sesionCensura{}, nil, 0)
	}
	for ; k.leidosA < i; k.leidosA++ {
		switch op := k.ops[k.leidosA].op; op {
		case "q", "Q", "BT", "Tf", "Tc", "Tw", "Tz", "\"":
			pila := k.operandos(k.leidosA)
			num := func(desdeElFinal int) float64 {
				if n := len(pila) - desdeElFinal; n >= 0 {
					return comoReal(pila[n])
				}
				return 0
			}
			if op == "\"" {
				k.lapiz.tw, k.lapiz.tc = num(3), num(2)
			} else {
				k.lapiz.mueveEstado(op, len(pila), num, pila)
			}
		}
	}
	return k.lapiz
}

// escrito es el contenido con los cambios puestos.
func (k *corteDeCapas) escrito() []byte {
	if len(k.cambios) == 0 {
		return k.datos
	}
	cuales := make([]int, 0, len(k.cambios))
	for i := range k.cambios {
		cuales = append(cuales, i)
	}
	slices.Sort(cuales)
	var out bytes.Buffer
	desde := 0
	for _, i := range cuales {
		o := k.ops[i]
		out.Write(k.datos[desde:o.ini])
		if por := k.cambios[i]; por != "" {
			out.WriteString("\n" + por + "\n")
		}
		desde = o.fin
	}
	if desde < k.hasta {
		out.Write(k.datos[desde:k.hasta])
	}
	return out.Bytes()
}
