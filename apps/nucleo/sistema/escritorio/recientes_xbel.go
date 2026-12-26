// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// # `recently-used.xbel`, los documentos recientes de Linux
//
// Un XML que comparten todos los programas del escritorio (especificación Desktop Bookmark,
// de freedesktop.org). Aquí se toca SOLO la entrada del fichero abierto, cortando y pegando
// en el texto: volver a escribirlo entero desde nuestras estructuras perdería lo que otros
// pusieron y no conocemos. Si no se entiende, no se toca.

var errXbel = errors.New("escritorio: la lista de documentos recientes no se entiende")

// appReciente es quien abre: el nombre con el que se reconocen las suyas y la orden con la
// que se vuelve a abrir, sin el `%u`.
type appReciente struct{ nombre, orden string }

const (
	xbelMarcas = "http://www.freedesktop.org/standards/desktop-bookmarks"
	xbelMime   = "http://www.freedesktop.org/standards/shared-mime-info"
	xbelVacio  = `<?xml version="1.0" encoding="UTF-8"?>
<xbel version="1.0"
      xmlns:bookmark="` + xbelMarcas + `"
      xmlns:mime="` + xbelMime + `"
>
</xbel>`
)

// tramo es un trozo del texto, de `desde` a `hasta`.
type tramo struct{ desde, hasta int64 }

// marcaXbel es una entrada y dónde está cada cosa suya.
type marcaXbel struct {
	entera, etiqueta tramo
	atributos        []xml.Attr
	ruta             string // vacía si no es un fichero de este equipo
	apps             []appXbel
	// finApps es dónde acaba la lista de programas, o 0 si no la tiene.
	finApps int64
}

type appXbel struct {
	tramo
	nombre, modificada string
	veces              int
}

// leerXbel sitúa las entradas. Usa los nombres tal como están escritos (`bookmark:`), que son
// los que ponen GLib y KDE, y comprueba que el prefijo es el de la norma.
func leerXbel(b []byte) (marcas []marcaXbel, fin int64, err error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	var abiertas []xml.Name
	for {
		antes := d.InputOffset()
		t, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, 0, errXbel
		}
		switch t := t.(type) {
		case xml.StartElement:
			abiertas = append(abiertas, t.Name)
			if len(abiertas) == 1 && !esXbel(t) {
				return nil, 0, errXbel
			}
			marcas = abrirMarca(marcas, t, len(abiertas), tramo{antes, d.InputOffset()})
		case xml.EndElement:
			if len(abiertas) == 0 || abiertas[len(abiertas)-1] != t.Name {
				return nil, 0, errXbel
			}
			switch {
			case len(abiertas) == 1:
				fin = antes
			case len(abiertas) == 2 && nombreXML(t.Name) == "bookmark":
				marcas[len(marcas)-1].entera.hasta = d.InputOffset()
			case len(marcas) > 0 && nombreXML(t.Name) == "bookmark:application":
				m := &marcas[len(marcas)-1]
				m.apps[len(m.apps)-1].hasta = d.InputOffset()
			case len(marcas) > 0 && nombreXML(t.Name) == "bookmark:applications":
				marcas[len(marcas)-1].finApps = antes
			}
			abiertas = abiertas[:len(abiertas)-1]
		}
	}
	if fin == 0 || len(abiertas) != 0 {
		return nil, 0, errXbel
	}
	return marcas, fin, nil
}

func esXbel(t xml.StartElement) bool {
	return nombreXML(t.Name) == "xbel" && atributo(t.Attr, "xmlns:bookmark") == xbelMarcas && atributo(t.Attr, "xmlns:mime") == xbelMime
}

// abrirMarca apunta una entrada que empieza, o un programa de la última.
func abrirMarca(marcas []marcaXbel, t xml.StartElement, nivel int, etiqueta tramo) []marcaXbel {
	switch {
	case nivel == 2 && nombreXML(t.Name) == "bookmark":
		return append(marcas, marcaXbel{
			entera: tramo{desde: etiqueta.desde}, etiqueta: etiqueta,
			atributos: slices.Clone(t.Attr), ruta: rutaDeDireccion(atributo(t.Attr, "href")),
		})
	case len(marcas) > 0 && nombreXML(t.Name) == "bookmark:application":
		m := &marcas[len(marcas)-1]
		veces, _ := strconv.Atoi(atributo(t.Attr, "count"))
		m.apps = append(m.apps, appXbel{
			tramo: tramo{desde: etiqueta.desde}, nombre: atributo(t.Attr, "name"),
			modificada: atributo(t.Attr, "modified"), veces: veces,
		})
	}
	return marcas
}

func nombreXML(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

func atributo(a []xml.Attr, nombre string) string {
	i := slices.IndexFunc(a, func(x xml.Attr) bool { return nombreXML(x.Name) == nombre })
	if i < 0 {
		return ""
	}
	return a[i].Value
}

// conReciente devuelve la lista con `ruta` abierta ahora por `quien`: una entrada nueva, o la
// que ya había con la fecha y la cuenta al día.
func conReciente(lista []byte, ruta, tipoMIME string, quien appReciente, ahora time.Time) ([]byte, error) {
	if len(bytes.TrimSpace(lista)) == 0 {
		lista = []byte(xbelVacio)
	}
	marcas, fin, err := leerXbel(lista)
	if err != nil {
		return nil, err
	}
	fecha := ahora.UTC().Format("2006-01-02T15:04:05.000000Z")
	i := slices.IndexFunc(marcas, func(m marcaXbel) bool { return m.ruta == ruta })
	if i < 0 {
		if tipoMIME == "" {
			tipoMIME = "application/octet-stream"
		}
		return cambiar(lista, cambioXbel{tramo{fin, fin}, "  <bookmark href=\"" + enXML(direccionGLib(ruta)) + "\" added=\"" + fecha +
			"\" modified=\"" + fecha + "\" visited=\"" + fecha + "\">\n    <info>\n      <metadata owner=\"http://freedesktop.org\">\n        <mime:mime-type type=\"" +
			enXML(tipoMIME) + "\"/>\n        <bookmark:applications>\n          " + etiquetaApp(quien, fecha, 1) +
			"\n        </bookmark:applications>\n      </metadata>\n    </info>\n  </bookmark>\n"}), nil
	}
	m := marcas[i]
	if m.finApps == 0 {
		return nil, errXbel
	}
	cambios := []cambioXbel{{m.etiqueta, etiquetaMarca(m.atributos, fecha)}}
	if j := slices.IndexFunc(m.apps, func(a appXbel) bool { return a.nombre == quien.nombre }); j >= 0 {
		cambios = append(cambios, cambioXbel{m.apps[j].tramo, etiquetaApp(quien, fecha, m.apps[j].veces+1)})
	} else {
		cambios = append(cambios, cambioXbel{tramo{m.finApps, m.finApps}, "  " + etiquetaApp(quien, fecha, 1) + "\n        "})
	}
	return cambiar(lista, cambios...), nil
}

// sinRecientesDe quita las de `quien`: la entrada entera si nadie más abrió ese fichero, y si
// no, solo su nombre.
func sinRecientesDe(lista []byte, quien string) ([]byte, error) {
	marcas, _, err := leerXbel(lista)
	if err != nil {
		return nil, err
	}
	var cambios []cambioXbel
	for _, m := range marcas {
		suyas := slices.DeleteFunc(slices.Clone(m.apps), func(a appXbel) bool { return a.nombre != quien })
		if len(suyas) > 0 && len(suyas) == len(m.apps) {
			cambios = append(cambios, cambioXbel{tramo: m.entera})
			continue
		}
		for _, a := range suyas {
			cambios = append(cambios, cambioXbel{tramo: a.tramo})
		}
	}
	return cambiar(lista, cambios...), nil
}

// recientesDe son las rutas que abrió `quien`, de la última a la primera.
func recientesDe(lista []byte, quien string) []string {
	marcas, _, err := leerXbel(lista)
	if err != nil {
		return nil
	}
	type abierto struct {
		ruta   string
		cuando time.Time
	}
	var suyos []abierto
	for _, m := range marcas {
		for _, a := range m.apps {
			if a.nombre == quien && m.ruta != "" {
				t, _ := time.Parse(time.RFC3339, a.modificada)
				suyos = append(suyos, abierto{m.ruta, t})
			}
		}
	}
	slices.SortStableFunc(suyos, func(a, b abierto) int { return cmp.Compare(b.cuando.UnixMicro(), a.cuando.UnixMicro()) })
	r := make([]string, len(suyos))
	for i, a := range suyos {
		r[i] = a.ruta
	}
	return r
}

type cambioXbel struct {
	tramo
	texto string
}

// cambiar aplica los cambios, que vienen en orden y no se pisan; lo demás queda byte a byte.
func cambiar(b []byte, cambios ...cambioXbel) []byte {
	var r bytes.Buffer
	var por int64
	for _, c := range cambios {
		r.Write(b[por:c.desde])
		r.WriteString(c.texto)
		por = c.hasta
	}
	r.Write(b[por:])
	return r.Bytes()
}

func etiquetaMarca(atributos []xml.Attr, fecha string) string {
	var r strings.Builder
	r.WriteString("<bookmark")
	for _, a := range atributos {
		if n := nombreXML(a.Name); n != "modified" && n != "visited" {
			r.WriteString(" " + n + "=\"" + enXML(a.Value) + "\"")
		}
	}
	r.WriteString(" modified=\"" + fecha + "\" visited=\"" + fecha + "\">")
	return r.String()
}

// etiquetaApp lleva la orden como GLib: la línea entera entre comillas de intérprete, y los
// `%` de la ruta dobles, que es como la norma los distingue de `%u`.
func etiquetaApp(q appReciente, fecha string, veces int) string {
	orden := entreComillas(entreComillas(strings.ReplaceAll(q.orden, "%", "%%")) + " %u")
	return "<bookmark:application name=\"" + enXML(q.nombre) + "\" exec=\"" + enXML(orden) + "\" modified=\"" + fecha +
		"\" count=\"" + strconv.Itoa(veces) + "\"/>"
}

func entreComillas(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func enXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // a un strings.Builder no falla
	return b.String()
}

// direccionGLib es la dirección de un fichero escrita como la escribe GLib, para no tener dos
// entradas del mismo: Go escapa además `!'()*`.
func direccionGLib(ruta string) string {
	var b strings.Builder
	b.WriteString("file://")
	for i := range len(ruta) {
		c := ruta[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("!$&'()*+,-./:=@_~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteString("%" + strings.ToUpper(strconv.FormatUint(uint64(c)|0x100, 16)[1:]))
	}
	return b.String()
}

func rutaDeDireccion(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "file" || (u.Host != "" && u.Host != "localhost") || strings.ContainsRune(u.Path, 0) {
		return ""
	}
	return u.Path
}
