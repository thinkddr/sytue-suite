// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"strings"
	"unicode/utf16"
)

// Los identificadores de atributo de Android y los tipos de Res_value que se tocan.
const (
	targetSDK        = 0x01010270 // android:targetSdkVersion
	minSDK           = 0x0101020C // android:minSdkVersion
	tipoEntero       = 0x10       // Res_value::TYPE_INT_DEC
	tipoHex          = 0x11       // Res_value::TYPE_INT_HEX, el de los atributos de banderas
	atrNombre        = 0x01010003 // android:name
	tipoServicio     = 0x01010599 // android:foregroundServiceType (API 29)
	pictureInPicture = 0x010104F7 // android:supportsPictureInPicture (API 24)
	tipoBool         = 0x12       // Res_value::TYPE_INT_BOOLEAN
	ninguno          = 0xFFFFFFFF // «sin cadena» / «sin espacio de nombres»
)

// Los trozos (chunks) de un XML binario de Android.
const (
	trozoPool      = 0x0001
	trozoDocumento = 0x0003
	trozoElemento  = 0x0102
	trozoMapa      = 0x0180
)

// --- leer sin salirse ------------------------------------------------------------
// El guion leía con struct.unpack_from, que falla si el fichero no llega, e indexaba
// listas que fallan fuera de rango; sus rebanadas, en cambio, recortaban sin avisar.
// Aquí lo mismo: `u16`, `u32`, `indice`… paran la orden con un error (el pánico que
// llevan dentro lo recoge `protegido`: nunca sale como pánico, que daría otro código
// de salida) y `rebanada` recorta.

// corrupto es lo que el guion habría dejado en una traza: struct.error o IndexError.
type corrupto struct{ error }

func comprobar(d []byte, off, n int) {
	if off < 0 || n < 0 || off+n > len(d) || off+n < off {
		panic(corrupto{fmt.Errorf("unpack_from requires a buffer of at least %d bytes for unpacking %d bytes at offset %d (actual buffer size is %d)", off+n, n, off, len(d))})
	}
}

// cabe16 y cabe32 son los topes de struct.pack: "<H" y "<I" no truncan, fallan.
func cabe16(v int) uint16 {
	if v < 0 || v > 0xFFFF {
		panic(corrupto{errors.New("'H' format requires 0 <= number <= 65535")})
	}
	return uint16(v)
}

func cabe32(v int) uint32 {
	if v < 0 || v > 0xFFFFFFFF {
		panic(corrupto{errors.New("'I' format requires 0 <= number <= 4294967295")})
	}
	return uint32(v)
}

func u16(d []byte, off int) int {
	comprobar(d, off, 2)
	return int(binary.LittleEndian.Uint16(d[off:]))
}

func u32(d []byte, off int) uint32 {
	comprobar(d, off, 4)
	return binary.LittleEndian.Uint32(d[off:])
}

// i32 es u32 como índice o tamaño: en 64 bits cabe siempre en un int.
func i32(d []byte, off int) int { return int(u32(d, off)) }

func ponerU32(d []byte, off int, v uint32) {
	comprobar(d, off, 4)
	binary.LittleEndian.PutUint32(d[off:], v)
}

func ponerU16(d []byte, off, v int) {
	comprobar(d, off, 2)
	binary.LittleEndian.PutUint16(d[off:], cabe16(v))
}

// rebanada es datos[i:j] de Python con índices no negativos: recorta y nunca falla.
func rebanada(d []byte, i, j int) []byte {
	i, j = min(i, len(d)), min(j, len(d))
	if j < i {
		return nil
	}
	return d[i:j]
}

// protegido convierte un `corrupto` en el error de la orden.
func protegido(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(corrupto)
			if !ok {
				panic(r)
			}
			err = e.error
		}
	}()
	return f()
}

// fallo es un SystemExit del guion: su mensaje, tal cual, en la salida de errores.
func fallo(formato string, args ...any) error { return fmt.Errorf(formato, args...) }

// --- el pool de cadenas ----------------------------------------------------------

// cadenas lee la tabla de cadenas (ResStringPool) que empieza en `off`.
func cadenas(datos []byte, off int) []string {
	comprobar(datos, off, 28)
	cab := u16(datos, off+2)
	n, flags, inicio := i32(datos, off+8), u32(datos, off+16), i32(datos, off+20)
	comprobar(datos, off+cab, 4*n) // antes de reservar nada: n sale del fichero
	salida := make([]string, 0, n)
	for k := range n {
		p := off + inicio + i32(datos, off+cab+4*k)
		if flags&0x100 != 0 {
			// longitud en caracteres y luego en bytes, cada una de 1 o 2 bytes
			var largo int
			for range 2 {
				largo = int(byteEn(datos, p))
				p++
				if largo&0x80 != 0 {
					largo = (largo&0x7F)<<8 | int(byteEn(datos, p))
					p++
				}
			}
			salida = append(salida, strings.ToValidUTF8(string(rebanada(datos, p, p+largo)), "\uFFFD"))
			continue
		}
		largo := u16(datos, p)
		p += 2
		if largo&0x8000 != 0 {
			largo = (largo&0x7FFF)<<16 | u16(datos, p)
			p += 2
		}
		salida = append(salida, utf16LE(rebanada(datos, p, p+2*largo)))
	}
	return salida
}

func byteEn(d []byte, off int) byte {
	comprobar(d, off, 1)
	return d[off]
}

// utf16LE es el decode("utf-16-le", "replace") de Python.
func utf16LE(b []byte) string {
	unidades := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		unidades = append(unidades, binary.LittleEndian.Uint16(b[i:]))
	}
	s := string(utf16.Decode(unidades))
	if len(b)%2 != 0 {
		s += "\uFFFD"
	}
	return s
}

// identificadores lee el mapa de recursos: un uint32 por cadena, del trozo en `off`.
func identificadores(datos []byte, off, cab, largo int) []uint32 {
	if largo < cab {
		panic(corrupto{errors.New("repeat count given without format specifier")})
	}
	n := (largo - cab) / 4
	comprobar(datos, off+cab, 4*n) // antes de reservar nada: el tamaño sale del fichero
	ids := make([]uint32, n)
	for k := range n {
		ids[k] = u32(datos, off+cab+4*k)
	}
	return ids
}

func recurso(ids []uint32, i int) uint32 {
	if i < len(ids) {
		return ids[i]
	}
	return 0
}

// --- los niveles SDK, en su sitio --------------------------------------------------

// atributoSDK es la posición y el tipo del atributo `id` dentro de <uses-sdk>.
func atributoSDK(datos []byte, id uint32, nombreSDK string) (int, int, error) {
	comprobar(datos, 0, 8)
	if tipo := u16(datos, 0); tipo != trozoDocumento {
		return 0, 0, fallo("no es un XML binario de Android (tipo 0x%04x)", tipo)
	}
	var (
		lista       []string
		ids         []uint32
		encontrados [][2]int
	)
	for off := u16(datos, 2); off < len(datos); {
		tipo, cab, largo := u16(datos, off), u16(datos, off+2), i32(datos, off+4)
		if largo < 8 {
			return 0, 0, fallo("trozo de %d bytes en %d: fichero corrupto", largo, off)
		}
		switch tipo {
		case trozoPool:
			lista = cadenas(datos, off)
		case trozoMapa:
			ids = identificadores(datos, off, cab, largo)
		case trozoElemento:
			ext := off + cab
			nombre, aIni, aTam, aNum := i32(datos, ext+4), u16(datos, ext+8), u16(datos, ext+10), u16(datos, ext+12)
			if indice(lista, nombre) == "uses-sdk" {
				for i := range aNum {
					a := ext + aIni + i*aTam
					aNombre, aTipo := i32(datos, a+4), int(byteEn(datos, a+15))
					comprobar(datos, a, 20)
					if aNombre < len(ids) && ids[aNombre] == id {
						encontrados = append(encontrados, [2]int{a, aTipo})
					}
				}
			}
		}
		off += largo
	}
	if len(encontrados) != 1 {
		return 0, 0, fallo("se esperaba un %s en <uses-sdk> y hay %d", nombreSDK, len(encontrados))
	}
	return encontrados[0][0], encontrados[0][1], nil
}

// indice es lista[i] de Python: fuera de la lista es un error, no una cadena vacía.
func indice(lista []string, i int) string {
	if i < 0 || i >= len(lista) {
		panic(corrupto{errors.New("list index out of range")})
	}
	return lista[i]
}

func ponerSDK(salida io.Writer, ruta string, nivel *big.Int, id uint32, nombreSDK string) error {
	datos, err := leer(ruta)
	if err != nil {
		return err
	}
	var antes uint32
	err = protegido(func() error {
		a, aTipo, err := atributoSDK(datos, id, nombreSDK)
		if err != nil {
			return err
		}
		if aTipo != tipoEntero {
			return fallo("%s no es un entero (tipo 0x%02x)", nombreSDK, aTipo)
		}
		antes = u32(datos, a+16)
		// rawValue a «sin cadena» y el dato al nivel pedido: los dos campos de 4 bytes.
		ponerU32(datos, a+8, ninguno)
		ponerU32(datos, a+16, cabe32Grande(nivel))
		return nil
	})
	if err != nil {
		return err
	}
	if err := escribir(ruta, datos); err != nil {
		return err
	}
	_, err = fmt.Fprintf(salida, "%s %d -> %d\n", nombreSDK, antes, nivel)
	return err
}

func leerSDK(salida io.Writer, ruta string, id uint32, nombreSDK string) error {
	datos, err := leer(ruta)
	if err != nil {
		return err
	}
	return protegido(func() error {
		a, _, err := atributoSDK(datos, id, nombreSDK)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(salida, u32(datos, a+16))
		return err
	})
}

// --- recorrer los trozos -----------------------------------------------------------

type trozo struct{ off, tipo, cab, largo int }

// recorrerTrozos llama a `f` con cada trozo tras la cabecera del documento, en orden y
// según los va leyendo: un trozo roto después de otro bueno para la orden ahí, con lo
// que ya hubiera impreso, como el generador del guion.
func recorrerTrozos(datos []byte, f func(trozo) error) error {
	if u16(datos, 0) != trozoDocumento || i32(datos, 4) != len(datos) {
		return fallo("no es un XML binario de Android")
	}
	for off := u16(datos, 2); off < len(datos); {
		t := trozo{off, u16(datos, off), u16(datos, off+2), i32(datos, off+4)}
		if t.largo < 8 || off+t.largo > len(datos) {
			return fallo("trozo de %d bytes en %d: fichero corrupto", t.largo, off)
		}
		if err := f(t); err != nil {
			return err
		}
		off += t.largo
	}
	return nil
}

func todosLosTrozos(datos []byte) ([]trozo, error) {
	var lista []trozo
	err := recorrerTrozos(datos, func(t trozo) error {
		lista = append(lista, t)
		return nil
	})
	return lista, err
}

// elemento es la cabecera de un <elemento> (ResXMLTree_attrExt).
type elemento struct{ ext, nombre, aIni, aTam, aNum int }

func leerElemento(datos []byte, t trozo) elemento {
	ext := t.off + t.cab
	return elemento{ext, i32(datos, ext+4), u16(datos, ext+8), u16(datos, ext+10), u16(datos, ext+12)}
}

// --- añadir un atributo ------------------------------------------------------------

// esElDeClase dice si el elemento lleva android:name = clase.
func esElDeClase(clase string) func([]string, []byte, elemento, []uint32) bool {
	return func(lista []string, datos []byte, e elemento, ids []uint32) bool {
		for k := range e.aNum {
			a := e.ext + e.aIni + k*20
			aNombre, aCrudo := i32(datos, a+4), i32(datos, a+8)
			comprobar(datos, a, 12)
			if recurso(ids, aNombre) == atrNombre && aCrudo < len(lista) && lista[aCrudo] == clase {
				return true
			}
		}
		return false
	}
}

// atributoNuevo es lo que añadir y a qué elemento.
type atributoNuevo struct {
	etiqueta    string
	esEl        func([]string, []byte, elemento, []uint32) bool
	descripcion string
	nombre      string
	id          uint32
	tipo        byte
	dato        *big.Int // sin tope hasta escribirlo, como el entero de Python
}

// cabe32Grande es cabe32 para un entero sin tope.
func cabe32Grande(v *big.Int) uint32 {
	if v.Sign() < 0 || !v.IsUint64() || v.Uint64() > math.MaxUint32 {
		panic(corrupto{errors.New("'I' format requires 0 <= number <= 4294967295")})
	}
	return uint32(v.Uint64()) //nolint:gosec // G115: comprobado justo arriba.
}

func servicioEnPrimerPlano(salida io.Writer, ruta, clase string, banderas *big.Int) error {
	nuevo := atributoNuevo{
		"service", esElDeClase(clase), `<service android:name="` + clase + `">`,
		"foregroundServiceType", tipoServicio, tipoHex, banderas,
	}
	if err := anadirAtributo(ruta, nuevo); err != nil {
		return err
	}
	_, err := fmt.Fprintf(salida, "%s: foregroundServiceType 0x%x\n", clase, banderas)
	return err
}

func imagenEnImagen(salida io.Writer, ruta string) error {
	nuevo := atributoNuevo{
		"activity", esElDeClase("org.golang.app.GoNativeActivity"), "<activity>",
		"supportsPictureInPicture", pictureInPicture, tipoBool, big.NewInt(ninguno),
	}
	if err := anadirAtributo(ruta, nuevo); err != nil {
		return err
	}
	_, err := fmt.Fprintln(salida, "activity: supportsPictureInPicture")
	return err
}

// anadirAtributo añade el atributo al único elemento que lo pide y reescribe el fichero.
func anadirAtributo(ruta string, nuevo atributoNuevo) error {
	datos, err := leer(ruta)
	if err != nil {
		return err
	}
	var resultado []byte
	err = protegido(func() error {
		var err error
		resultado, err = conAtributo(datos, nuevo)
		return err
	})
	if err != nil {
		return err
	}
	return escribir(ruta, resultado)
}

// manifiesto es lo que hace falta del documento para tocarlo: sus trozos, el pool, el
// mapa y lo que ya dicen.
type manifiesto struct {
	datos      []byte
	trozos     []trozo
	pool, mapa trozo
	cadenas    []string
	ids        []uint32
}

func leerManifiesto(datos []byte) (*manifiesto, error) {
	trozos, err := todosLosTrozos(datos)
	if err != nil {
		return nil, err
	}
	m := &manifiesto{datos: datos, trozos: trozos}
	var pools, mapas []trozo
	for _, t := range trozos {
		switch t.tipo {
		case trozoPool:
			pools = append(pools, t)
		case trozoMapa:
			mapas = append(mapas, t)
		}
	}
	if len(pools) != 1 || len(mapas) != 1 {
		return nil, fallo("se esperaba un pool de cadenas y un mapa de recursos")
	}
	m.pool, m.mapa = pools[0], mapas[0]
	if u32(datos, m.pool.off+12) != 0 {
		return nil, fallo("el pool trae estilos: este apaño no los sabe mover")
	}
	m.cadenas = cadenas(datos, m.pool.off)
	m.ids = identificadores(datos, m.mapa.off, m.mapa.cab, m.mapa.largo)
	return m, nil
}

// destino busca el único elemento al que va el atributo, y el espacio de nombres de
// sus atributos (el del primero que lo lleve).
func (m *manifiesto) destino(nuevo atributoNuevo) (trozo, elemento, uint32, error) {
	type candidato struct {
		t  trozo
		e  elemento
		ns uint32
	}
	var hay []candidato
	for _, t := range m.trozos {
		if t.tipo != trozoElemento {
			continue
		}
		e := leerElemento(m.datos, t)
		if indice(m.cadenas, e.nombre) != nuevo.etiqueta || e.aTam != 20 || !nuevo.esEl(m.cadenas, m.datos, e, m.ids) {
			continue
		}
		ns := uint32(ninguno)
		for k := range e.aNum {
			if aNs := u32(m.datos, e.ext+e.aIni+k*20); aNs != ninguno {
				ns = aNs
				break
			}
		}
		hay = append(hay, candidato{t, e, ns})
	}
	if len(hay) != 1 {
		return trozo{}, elemento{}, 0, fallo("se esperaba un %s y hay %d", nuevo.descripcion, len(hay))
	}
	return hay[0].t, hay[0].e, hay[0].ns, nil
}

func conAtributo(datos []byte, nuevo atributoNuevo) ([]byte, error) {
	m, err := leerManifiesto(datos)
	if err != nil {
		return nil, err
	}
	te, e, ns, err := m.destino(nuevo)
	if err != nil {
		return nil, err
	}
	for k := range e.aNum {
		if recurso(m.ids, i32(datos, e.ext+e.aIni+k*20+4)) == nuevo.id {
			return nil, fallo("%s ya lleva %s", nuevo.descripcion, nuevo.nombre)
		}
	}
	indiceNuevo, poolNuevo, err := m.cadenaDelAtributo(nuevo)
	if err != nil {
		return nil, err
	}
	mapaNuevo := cabecera(trozoMapa, 8, 8+4*len(m.ids))
	for _, id := range m.ids {
		mapaNuevo = binary.LittleEndian.AppendUint32(mapaNuevo, id)
	}
	elem := m.elementoConAtributo(te, e, ns, indiceNuevo, nuevo)

	var cuerpo []byte
	for _, t := range m.trozos {
		switch t.off {
		case m.pool.off:
			cuerpo = append(cuerpo, poolNuevo...)
		case m.mapa.off:
			cuerpo = append(cuerpo, mapaNuevo...)
		case te.off:
			cuerpo = append(cuerpo, elem...)
		default:
			cuerpo = append(cuerpo, rebanada(datos, t.off, t.off+t.largo)...)
		}
	}
	cabDoc := u16(datos, 2)
	salida := cabecera(trozoDocumento, cabDoc, cabDoc+len(cuerpo))
	salida = append(salida, rebanada(datos, 8, cabDoc)...)
	return append(salida, cuerpo...), nil
}

// cabecera es la de un trozo: tipo, tamaño de la cabecera y tamaño total.
func cabecera(tipo, cab, largo int) []byte {
	b := binary.LittleEndian.AppendUint16(nil, cabe16(tipo))
	b = binary.LittleEndian.AppendUint16(b, cabe16(cab))
	return binary.LittleEndian.AppendUint32(b, cabe32(largo))
}

// cadenaDelAtributo es el índice de la cadena del atributo —la que ya puso otro elemento
// de este manifiesto, o una nueva al final— y el pool resultante. Con una nueva, el mapa
// de recursos se alarga con ceros hasta ella.
func (m *manifiesto) cadenaDelAtributo(nuevo atributoNuevo) (int, []byte, error) {
	p := m.pool
	for k, c := range m.cadenas {
		if c == nuevo.nombre && recurso(m.ids, k) == nuevo.id {
			return k, rebanada(m.datos, p.off, p.off+p.largo), nil
		}
	}
	n, flags, inicio := i32(m.datos, p.off+8), u32(m.datos, p.off+16), i32(m.datos, p.off+20)
	offs := make([]uint32, 0, n+1)
	for k := range n {
		offs = append(offs, u32(m.datos, p.off+p.cab+4*k))
	}
	textos := append([]byte(nil), rebanada(m.datos, p.off+inicio, p.off+p.largo)...)
	offs = append(offs, cabe32(len(textos)))
	codificada, err := codificar(nuevo.nombre, flags&0x100 != 0)
	if err != nil {
		return 0, nil, err
	}
	textos = append(textos, codificada...)
	textos = append(textos, make([]byte, (4-len(textos)%4)%4)...)
	inicioNuevo := p.cab + 4*(n+1)
	cab := append([]byte(nil), rebanada(m.datos, p.off, p.off+p.cab)...)
	comprobar(cab, 0, 28)
	copy(cab, cabecera(trozoPool, p.cab, inicioNuevo+len(textos)))
	for i, v := range []int{n + 1, 0, int(flags), inicioNuevo, 0} {
		ponerU32(cab, 8+4*i, cabe32(v))
	}
	pool := cab
	for _, o := range offs {
		pool = binary.LittleEndian.AppendUint32(pool, o)
	}
	pool = append(pool, textos...)
	for len(m.ids) < n {
		m.ids = append(m.ids, 0)
	}
	m.ids = append(m.ids, nuevo.id)
	return n, pool, nil
}

// codificar escribe una cadena del pool: en UTF-8, sus dos longitudes de un byte; en
// UTF-16, la suya de dos. Con terminador en los dos casos.
func codificar(texto string, utf8 bool) ([]byte, error) {
	caracteres := len([]rune(texto))
	if utf8 {
		if caracteres > 0x7F || len(texto) > 0x7F {
			return nil, fallo("cadena demasiado larga para este apaño: '%s'", texto)
		}
		b := make([]byte, 0, len(texto)+3)
		b = append(b, byte(caracteres), byte(len(texto))) //nolint:gosec // G115: los dos caben en 0x7F, comprobado arriba.
		return append(append(b, texto...), 0), nil
	}
	b := binary.LittleEndian.AppendUint16(nil, cabe16(caracteres))
	for _, u := range utf16.Encode([]rune(texto)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return append(b, 0, 0), nil
}

// elementoConAtributo es el trozo del elemento con el atributo en su sitio por
// identificador, su tamaño y su número de atributos al día, y los índices de id, class
// y style (base 1) corridos si quedaban detrás.
func (m *manifiesto) elementoConAtributo(te trozo, e elemento, ns uint32, cadena int, nuevo atributoNuevo) []byte {
	datos := m.datos
	primero := e.ext + e.aIni
	atrs := make([][]byte, e.aNum)
	pos := e.aNum
	for k := range e.aNum {
		atrs[k] = rebanada(datos, primero+k*20, primero+(k+1)*20)
		if pos == e.aNum && recurso(m.ids, i32(atrs[k], 4)) > nuevo.id {
			pos = k
		}
	}
	atr := binary.LittleEndian.AppendUint32(nil, ns)
	atr = binary.LittleEndian.AppendUint32(atr, cabe32(cadena))
	atr = binary.LittleEndian.AppendUint32(atr, ninguno)
	atr = binary.LittleEndian.AppendUint16(atr, 8)
	atr = append(atr, 0, nuevo.tipo)
	atr = binary.LittleEndian.AppendUint32(atr, cabe32Grande(nuevo.dato))

	largo := i32(datos, te.off+4)
	elem := append([]byte(nil), rebanada(datos, te.off, primero)...)
	for k, a := range atrs {
		if k == pos {
			elem = append(elem, atr...)
		}
		elem = append(elem, a...)
	}
	if pos == e.aNum {
		elem = append(elem, atr...)
	}
	elem = append(elem, rebanada(datos, primero+e.aNum*20, te.off+largo)...)
	ponerU32(elem, 4, cabe32(largo+20))
	rel := e.ext - te.off
	indices := []int{u16(elem, rel+14), u16(elem, rel+16), u16(elem, rel+18)}
	ponerU16(elem, rel+12, e.aNum+1)
	for i, v := range indices {
		if v > pos {
			v++
		}
		ponerU16(elem, rel+14+2*i, v)
	}
	return elem
}

// --- leer lo añadido -------------------------------------------------------------

// leerImagenEnImagen imprime «true» por cada <activity> con supportsPictureInPicture.
func leerImagenEnImagen(salida io.Writer, ruta string) error {
	datos, err := leer(ruta)
	if err != nil {
		return err
	}
	var (
		lista []string
		ids   []uint32
	)
	return protegido(func() error {
		return recorrerTrozos(datos, func(t trozo) error {
			switch t.tipo {
			case trozoPool:
				lista = cadenas(datos, t.off)
			case trozoMapa:
				ids = identificadores(datos, t.off, t.cab, t.largo)
			case trozoElemento:
				e := leerElemento(datos, t)
				if indice(lista, e.nombre) != "activity" {
					return nil
				}
				for k := range e.aNum {
					a := e.ext + e.aIni + k*e.aTam
					comprobar(datos, a, 20)
					aNombre, aTipo, dato := i32(datos, a+4), byteEn(datos, a+15), u32(datos, a+16)
					if recurso(ids, aNombre) == pictureInPicture && aTipo == tipoBool && dato != 0 {
						if _, err := fmt.Fprintln(salida, "true"); err != nil {
							return err
						}
					}
				}
			}
			return nil
		})
	})
}

// valorVisto es lo que el guion guardaba de cada atributo: su cadena si la tiene, o el
// dato.
type valorVisto struct {
	cadena   string
	esCadena bool
	dato     uint32
}

// leerServicio imprime las banderas de foregroundServiceType del <service> de `clase`.
func leerServicio(salida io.Writer, ruta, clase string) error {
	datos, err := leer(ruta)
	if err != nil {
		return err
	}
	var (
		lista []string
		ids   []uint32
	)
	return protegido(func() error {
		return recorrerTrozos(datos, func(t trozo) error {
			switch t.tipo {
			case trozoPool:
				lista = cadenas(datos, t.off)
			case trozoMapa:
				ids = identificadores(datos, t.off, t.cab, t.largo)
			case trozoElemento:
				e := leerElemento(datos, t)
				if indice(lista, e.nombre) != "service" {
					return nil
				}
				return imprimirServicio(salida, datos, e, lista, ids, clase)
			}
			return nil
		})
	})
}

func imprimirServicio(salida io.Writer, datos []byte, e elemento, lista []string, ids []uint32, clase string) error {
	vistos := map[uint32]valorVisto{}
	var anterior uint32
	for i := range e.aNum {
		a := e.ext + e.aIni + i*e.aTam
		comprobar(datos, a, 20)
		aNombre, aCrudo, dato := i32(datos, a+4), i32(datos, a+8), u32(datos, a+16)
		r := recurso(ids, aNombre)
		if r != 0 && r < anterior {
			return fallo("atributos del <service> desordenados: Android no vería alguno")
		}
		anterior = max(anterior, r)
		if aCrudo < len(lista) {
			vistos[r] = valorVisto{cadena: lista[aCrudo], esCadena: true}
		} else {
			vistos[r] = valorVisto{dato: dato}
		}
	}
	nombre, hayNombre := vistos[atrNombre]
	tipo, hayTipo := vistos[tipoServicio]
	if !hayNombre || !nombre.esCadena || nombre.cadena != clase || !hayTipo {
		return nil
	}
	if tipo.esCadena {
		// "0x%x" % una cadena: el guion moría con un TypeError.
		return fallo("TypeError: %%x format: an integer is required, not str")
	}
	_, err := fmt.Fprintf(salida, "0x%x\n", tipo.dato)
	return err
}
