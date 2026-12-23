// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package plist lee y escribe las property lists de Apple como el plistlib de Python.
//
// Escribir da los mismos bytes que `plistlib.dumps(v, fmt=FMT_XML, sort_keys=True)`:
// es lo que tools/generar-xcode deja versionado en apps/fyne/xcode (Info.plist de los
// widgets, derechos, PrivacyInfo.xcprivacy…) y lo que `--comprobar` compara byte a
// byte con el árbol, así que el formato no es negociable: cabecera y DOCTYPE fijos, un
// tabulador por nivel, `<dict>` al nivel de `<plist>`, `<true/>`, `<array/>` vacío y
// solo `&`, `<` y `>` escapados.
//
// Leer entiende los dos formatos que puede dejar Xcode —XML y el binario
// `bplist00`—, como plistlib.load, porque un Info.plist compilado para iOS es binario.
//
// Los valores son los de Go: map[string]any (dict), []any (array), string, bool,
// int64 (integer), float64 (real), []byte (data) y time.Time (date). LeerOrdenado da
// los dict como Ordenado, con sus claves en el orden del fichero, y Escribir y
// EscribirBinario los escriben en ese orden: es `sort_keys=False`.
package plist

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Cabecera es la de plistlib (y la de Xcode): declaración XML y DOCTYPE de Apple.
const Cabecera = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
`

// Escribir es plistlib.dumps(v, fmt=FMT_XML, sort_keys=True).
func Escribir(v any) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(Cabecera)
	e := escritor{b: &b}
	e.linea(`<plist version="1.0">`)
	if err := e.valor(v); err != nil {
		return nil, err
	}
	e.linea("</plist>")
	return b.Bytes(), nil
}

// Texto es Escribir para valores que construye el propio programa, como cadena.
func Texto(v any) string {
	b, err := Escribir(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

type escritor struct {
	b     *bytes.Buffer
	nivel int
}

func (e *escritor) linea(s string) {
	e.b.WriteString(strings.Repeat("\t", e.nivel))
	e.b.WriteString(s)
	e.b.WriteByte('\n')
}

func (e *escritor) simple(elemento, texto string) error {
	t, err := escapar(texto)
	if err != nil {
		return err
	}
	e.linea("<" + elemento + ">" + t + "</" + elemento + ">")
	return nil
}

func (e *escritor) valor(v any) error {
	switch x := v.(type) {
	case string:
		return e.simple("string", x)
	case bool:
		if x {
			e.linea("<true/>")
		} else {
			e.linea("<false/>")
		}
	case int:
		e.linea("<integer>" + strconv.Itoa(x) + "</integer>")
	case int64:
		e.linea("<integer>" + strconv.FormatInt(x, 10) + "</integer>")
	case float64:
		e.linea("<real>" + pyjson.Float(x) + "</real>") // repr() de Python
	case map[string]any:
		return e.dict(x)
	case Ordenado:
		return e.ordenado(x)
	case []any:
		return e.array(len(x), func(i int) any { return x[i] })
	case []string:
		return e.array(len(x), func(i int) any { return x[i] })
	case []map[string]any:
		return e.array(len(x), func(i int) any { return x[i] })
	case []byte:
		e.data(x)
	case time.Time:
		u := x.UTC()
		e.linea(fmt.Sprintf("<date>%04d-%02d-%02dT%02d:%02d:%02dZ</date>", u.Year(), u.Month(), u.Day(), u.Hour(), u.Minute(), u.Second()))
	default:
		return fmt.Errorf("plist: tipo no admitido %T", v)
	}
	return nil
}

// data es write_bytes de plistlib: base64 en líneas que, con su sangría contada a
// ocho columnas por tabulador, no pasan de 76 (ni bajan de 16 caracteres), al nivel
// de las etiquetas y no uno más.
func (e *escritor) data(d []byte) {
	e.linea("<data>")
	ancho := max(16, 76-8*e.nivel)
	trozo := ancho / 4 * 3
	for i := 0; i < len(d); i += trozo {
		e.linea(base64.StdEncoding.EncodeToString(d[i:min(i+trozo, len(d))]))
	}
	e.linea("</data>")
}

func (e *escritor) dict(d map[string]any) error { return e.ordenado(ordenar(d)) }

// ordenado escribe las claves en el orden en que vienen (sort_keys=False).
func (e *escritor) ordenado(d Ordenado) error {
	if len(d) == 0 {
		e.linea("<dict/>")
		return nil
	}
	e.linea("<dict>")
	e.nivel++
	for _, p := range d {
		if err := e.simple("key", p.Clave); err != nil {
			return err
		}
		if err := e.valor(p.Valor); err != nil {
			return err
		}
	}
	e.nivel--
	e.linea("</dict>")
	return nil
}

// ordenar es `sorted(d.items())`: el dict de Go con sus claves en orden.
func ordenar(d map[string]any) Ordenado {
	claves := make([]string, 0, len(d))
	for k := range d {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	o := make(Ordenado, 0, len(claves))
	for _, k := range claves {
		o = append(o, Par{k, d[k]})
	}
	return o
}

func (e *escritor) array(n int, elemento func(int) any) error {
	if n == 0 {
		e.linea("<array/>")
		return nil
	}
	e.linea("<array>")
	e.nivel++
	for i := range n {
		if err := e.valor(elemento(i)); err != nil {
			return err
		}
	}
	e.nivel--
	e.linea("</array>")
	return nil
}

// escapar es _escape de plistlib: sin caracteres de control (salvo \t, \n y \r),
// saltos de línea de Unix y solo &, < y > como entidades.
func escapar(s string) (string, error) {
	for _, r := range s {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return "", errors.New("plist: una cadena no puede llevar caracteres de control")
		}
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;"), nil
}

// Leer es plistlib.loads: XML o binario, según la cabecera.
func Leer(datos []byte) (any, error) {
	v, err := LeerOrdenado(datos)
	if err != nil {
		return nil, err
	}
	return aMapas(v), nil
}

// LeerOrdenado es Leer con los dict como Ordenado: las claves en el orden del
// fichero, que es lo que conserva plistlib para volver a escribir con
// sort_keys=False.
func LeerOrdenado(datos []byte) (any, error) {
	if bytes.HasPrefix(datos, []byte("bplist00")) {
		return leerBinario(datos)
	}
	return leerXML(datos)
}

// Dict lee una plist cuya raíz es un diccionario, como hacen todos los Info.plist.
func Dict(datos []byte) (map[string]any, error) {
	v, err := Leer(datos)
	if err != nil {
		return nil, err
	}
	d, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("plist: la raíz es %T, no un diccionario", v)
	}
	return d, nil
}

// --- XML ----------------------------------------------------------------------

func leerXML(datos []byte) (any, error) {
	dec := xml.NewDecoder(bytes.NewReader(datos))
	dec.Strict = true
	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, errors.New("plist: sin elemento <plist>")
			}
			return nil, fmt.Errorf("plist: %w", err)
		}
		inicio, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if inicio.Name.Local != "plist" {
			return nil, fmt.Errorf("plist: la raíz es <%s>", inicio.Name.Local)
		}
		v, fin, err := siguienteValor(dec)
		if err != nil {
			return nil, err
		}
		if fin {
			return nil, errors.New("plist: <plist> vacío")
		}
		return v, nil
	}
}

// siguienteValor lee el próximo elemento valor; fin es verdadero si en su lugar
// llega el cierre del contenedor.
func siguienteValor(dec *xml.Decoder) (any, bool, error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, false, fmt.Errorf("plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.EndElement:
			return nil, true, nil
		case xml.StartElement:
			v, err := valorXML(dec, t)
			return v, false, err
		}
	}
}

func valorXML(dec *xml.Decoder, inicio xml.StartElement) (any, error) {
	switch inicio.Name.Local {
	case "dict":
		return dictXML(dec)
	case "array":
		lista := []any{}
		for {
			v, fin, err := siguienteValor(dec)
			if err != nil {
				return nil, err
			}
			if fin {
				return lista, nil
			}
			lista = append(lista, v)
		}
	case "true", "false":
		if err := dec.Skip(); err != nil {
			return nil, fmt.Errorf("plist: %w", err)
		}
		return inicio.Name.Local == "true", nil
	}
	texto, err := textoXML(dec)
	if err != nil {
		return nil, err
	}
	return escalarXML(inicio.Name.Local, texto)
}

func escalarXML(elemento, texto string) (any, error) {
	switch elemento {
	case "string":
		return texto, nil
	case "integer":
		t := strings.TrimSpace(texto)
		base := 10
		if strings.HasPrefix(t, "0x") || strings.HasPrefix(t, "0X") {
			t, base = t[2:], 16
		}
		n, err := strconv.ParseInt(t, base, 64)
		if err != nil {
			return nil, fmt.Errorf("plist: <integer> %q: %w", texto, err)
		}
		return n, nil
	case "real":
		f, err := strconv.ParseFloat(strings.TrimSpace(texto), 64)
		if err != nil {
			return nil, fmt.Errorf("plist: <real> %q: %w", texto, err)
		}
		return f, nil
	case "data":
		limpio := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
				return -1
			}
			return r
		}, texto)
		return base64.StdEncoding.DecodeString(limpio)
	case "date":
		return time.Parse("2006-01-02T15:04:05Z", strings.TrimSpace(texto))
	}
	return nil, fmt.Errorf("plist: elemento <%s> desconocido", elemento)
}

func dictXML(dec *xml.Decoder) (Ordenado, error) {
	d := Ordenado{}
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.EndElement:
			return d, nil
		case xml.StartElement:
			if t.Name.Local != "key" {
				return nil, fmt.Errorf("plist: <%s> donde se esperaba <key>", t.Name.Local)
			}
			clave, err := textoXML(dec)
			if err != nil {
				return nil, err
			}
			v, fin, err := siguienteValor(dec)
			if err != nil {
				return nil, err
			}
			if fin {
				return nil, fmt.Errorf("plist: la clave %q no tiene valor", clave)
			}
			d = d.Poner(clave, v)
		}
	}
}

// textoXML lee el texto de un elemento simple hasta su cierre.
func textoXML(dec *xml.Decoder) (string, error) {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			return b.String(), nil
		case xml.StartElement:
			return "", fmt.Errorf("plist: <%s> dentro de un valor simple", t.Name.Local)
		}
	}
}

// --- Binario (bplist00) ---------------------------------------------------------

type binario struct {
	datos      []byte
	desplaz    []uint64
	tamRef     uint64
	profundida int
}

// Una plist anidada más hondo que esto solo puede ser un ciclo o un ataque.
const profundidadMaxima = 512

func leerBinario(datos []byte) (any, error) {
	if len(datos) < 8+32 {
		return nil, errors.New("plist: binaria demasiado corta")
	}
	cola := datos[len(datos)-32:]
	tamDesplaz, tamRef := uint64(cola[6]), uint64(cola[7])
	n := binary.BigEndian.Uint64(cola[8:16])
	raiz := binary.BigEndian.Uint64(cola[16:24])
	tabla := binary.BigEndian.Uint64(cola[24:32])
	if tamDesplaz < 1 || tamDesplaz > 8 || tamRef < 1 || tamRef > 8 || n == 0 || raiz >= n ||
		tabla >= uint64(len(datos)) || (uint64(len(datos))-tabla)/tamDesplaz < n {
		return nil, errors.New("plist: binaria con la cola dañada")
	}
	b := &binario{datos: datos, tamRef: tamRef, desplaz: make([]uint64, n)}
	for i := range b.desplaz {
		ini := tabla + uint64(i)*tamDesplaz
		b.desplaz[i] = entero(datos[ini : ini+tamDesplaz])
	}
	return b.objeto(raiz)
}

func entero(b []byte) uint64 {
	var n uint64
	for _, c := range b {
		n = n<<8 | uint64(c)
	}
	return n
}

func (b *binario) objeto(ref uint64) (any, error) {
	if ref >= uint64(len(b.desplaz)) {
		return nil, errors.New("plist: referencia fuera de la tabla")
	}
	b.profundida++
	defer func() { b.profundida-- }()
	if b.profundida > profundidadMaxima {
		return nil, errors.New("plist: binaria demasiado anidada")
	}
	pos := b.desplaz[ref]
	if pos >= uint64(len(b.datos)) {
		return nil, errors.New("plist: objeto fuera del fichero")
	}
	marca := b.datos[pos]
	tipo, info := marca>>4, uint64(marca&0x0F)
	switch tipo {
	case 0x0:
		switch marca {
		case 0x08:
			return false, nil
		case 0x09:
			return true, nil
		}
		return nil, nil //nolint:nilnil // el nulo de bplist (0x00) es None en plistlib.
	case 0x1:
		return b.enteroEn(pos+1, 1<<info)
	case 0x2:
		return b.realEn(pos+1, 1<<info)
	case 0x3:
		f, err := b.realEn(pos+1, 8)
		if err != nil {
			return nil, err
		}
		segundos, fraccion := math.Modf(f)
		return time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(segundos)*time.Second +
			time.Duration(fraccion*float64(time.Second))), nil
	case 0x4, 0x5, 0x6:
		return b.cadena(tipo, pos, info)
	case 0x8:
		return b.trozo(pos+1, info+1)
	case 0xA, 0xC, 0xD:
		return b.coleccion(tipo, pos, info)
	}
	return nil, fmt.Errorf("plist: marca binaria 0x%02x desconocida", marca)
}

func (b *binario) trozo(desde, n uint64) ([]byte, error) {
	if desde > uint64(len(b.datos)) || n > uint64(len(b.datos))-desde {
		return nil, errors.New("plist: objeto truncado")
	}
	return b.datos[desde : desde+n], nil
}

func (b *binario) enteroEn(desde, n uint64) (int64, error) {
	t, err := b.trozo(desde, n)
	if err != nil {
		return 0, err
	}
	switch n {
	case 1, 2, 4:
		return int64(entero(t)), nil //nolint:gosec // G115: hasta 4 bytes sin signo caben en int64.
	case 8:
		return int64(entero(t)), nil //nolint:gosec // G115: los de 8 bytes son con signo en bplist.
	case 16:
		return int64(entero(t[8:])), nil //nolint:gosec // G115: los de 16 bytes guardan el valor en los 8 bajos.
	}
	return 0, fmt.Errorf("plist: entero de %d bytes", n)
}

func (b *binario) realEn(desde, n uint64) (float64, error) {
	t, err := b.trozo(desde, n)
	if err != nil {
		return 0, err
	}
	switch n {
	case 4:
		return float64(math.Float32frombits(binary.BigEndian.Uint32(t))), nil
	case 8:
		return math.Float64frombits(binary.BigEndian.Uint64(t)), nil
	}
	return 0, fmt.Errorf("plist: real de %d bytes", n)
}

// cuenta devuelve el número de elementos y dónde empiezan: si el nibble bajo es
// 0xF, el número va en un entero a continuación de la marca.
func (b *binario) cuenta(pos, info uint64) (uint64, uint64, error) {
	if info != 0x0F {
		return info, pos + 1, nil
	}
	t, err := b.trozo(pos+1, 1)
	if err != nil {
		return 0, 0, err
	}
	if t[0]>>4 != 0x1 {
		return 0, 0, errors.New("plist: cuenta sin entero")
	}
	ancho := uint64(1) << (t[0] & 0x0F)
	n, err := b.enteroEn(pos+2, ancho)
	if err != nil || n < 0 {
		return 0, 0, errors.New("plist: cuenta inválida")
	}
	return uint64(n), pos + 2 + ancho, nil
}

func (b *binario) cadena(tipo byte, pos, info uint64) (any, error) {
	n, desde, err := b.cuenta(pos, info)
	if err != nil {
		return nil, err
	}
	switch tipo {
	case 0x4:
		t, err := b.trozo(desde, n)
		if err != nil {
			return nil, err
		}
		return bytes.Clone(t), nil
	case 0x5:
		t, err := b.trozo(desde, n)
		return string(t), err
	}
	if n > uint64(len(b.datos)) {
		return nil, errors.New("plist: cadena truncada")
	}
	t, err := b.trozo(desde, 2*n)
	if err != nil {
		return nil, err
	}
	unidades := make([]uint16, n)
	for i := range unidades {
		unidades[i] = binary.BigEndian.Uint16(t[2*i:])
	}
	return string(utf16.Decode(unidades)), nil
}

func (b *binario) coleccion(tipo byte, pos, info uint64) (any, error) {
	n, desde, err := b.cuenta(pos, info)
	if err != nil {
		return nil, err
	}
	total := n
	if tipo == 0xD {
		total = 2 * n
	}
	if total > uint64(len(b.datos)) {
		return nil, errors.New("plist: colección truncada")
	}
	refs, err := b.trozo(desde, total*b.tamRef)
	if err != nil {
		return nil, err
	}
	ref := func(i uint64) uint64 { return entero(refs[i*b.tamRef : (i+1)*b.tamRef]) }
	if tipo != 0xD {
		lista := make([]any, 0, n)
		for i := range n {
			v, err := b.objeto(ref(i))
			if err != nil {
				return nil, err
			}
			lista = append(lista, v)
		}
		return lista, nil
	}
	d := make(Ordenado, 0, n)
	for i := range n {
		k, err := b.objeto(ref(i))
		if err != nil {
			return nil, err
		}
		clave, ok := k.(string)
		if !ok {
			return nil, fmt.Errorf("plist: clave de diccionario %T", k)
		}
		v, err := b.objeto(ref(n + i))
		if err != nil {
			return nil, err
		}
		d = d.Poner(clave, v)
	}
	return d, nil
}
