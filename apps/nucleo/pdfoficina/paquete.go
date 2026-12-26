// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"archive/zip"
	"bytes"
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// ErrFormato es pedir uno que no se sabe escribir.
var ErrFormato = errors.New("pdfoficina: formato desconocido")

// tipos es el de contenido de cada formato.
var tipos = map[Formato]string{
	DOCX:  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	XLSX:  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	PPTX:  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	HTML:  "text/html; charset=utf-8",
	Plano: "text/plain; charset=utf-8",
	RTF:   "application/rtf",
	PNG:   "image/png",
	JPEG:  "image/jpeg",
	TIFF:  "image/tiff",
}

// TipoDe es el de contenido de un formato, o vacío si no lo hay.
func TipoDe(f Formato) string { return tipos[f] }

// Escribir da el fichero.
func Escribir(d Documento, op Opciones) ([]byte, error) {
	d.Idioma = idiomaValido(d.Idioma)
	if op.Formato != PPTX && (!op.Formato.DeWord() || !op.ComoLaHoja) {
		d = legible(d)
	}
	switch op.Formato {
	case DOCX:
		return escribirDOCX(d, op)
	case XLSX:
		return escribirXLSX(d, op)
	case PPTX:
		return escribirPPTX(d, op)
	case HTML:
		return escribirHTML(d, op)
	case RTF:
		return escribirRTF(d, op)
	case Plano:
		return escribirTexto(d), nil
	case PNG, JPEG, TIFF: // se pintan, no se escriben: los hace el motor
	}
	return nil, ErrFormato
}

const (
	cabeceraXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	relaciones  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	emuPorPunto = 12700
)

// paquete es un fichero de Office (OPC, ECMA-376 parte 2): un ZIP de partes con sus tipos y sus
// relaciones.
type paquete struct {
	b      bytes.Buffer
	z      *zip.Writer
	err    error
	partes []string          // <Override>, en su orden
	medios map[string]string // los bytes de cada imagen -> su nombre
	exts   map[string]bool
}

func nuevoPaquete() *paquete {
	p := &paquete{medios: map[string]string{}, exts: map[string]bool{}}
	p.z = zip.NewWriter(&p.b)
	return p
}

// parte escribe una de XML. tipo es el suyo, o vacío si es el de su extensión.
func (p *paquete) parte(nombre, tipo, contenido string) {
	if tipo != "" {
		p.partes = append(p.partes, `<Override PartName="/`+nombre+`" ContentType="`+tipo+`"/>`)
	}
	p.crudo(nombre, []byte(cabeceraXML+contenido))
}

func (p *paquete) crudo(nombre string, datos []byte) {
	if p.err != nil {
		return
	}
	w, err := p.z.Create(nombre)
	if err == nil {
		_, err = w.Write(datos)
	}
	p.err = err
}

// medio guarda una imagen en esa carpeta y da su nombre en ella. La misma dos veces es una.
func (p *paquete) medio(carpeta string, im *Imagen) string {
	clave := carpeta + "\x00" + string(im.Datos)
	if n, ya := p.medios[clave]; ya {
		return n
	}
	n := "imagen" + strconv.Itoa(len(p.medios)+1) + "." + im.Tipo
	p.medios[clave] = n
	p.exts[im.Tipo] = true
	p.crudo(carpeta+"/"+n, im.Datos)
	return n
}

// cerrar escribe los tipos y da el fichero.
func (p *paquete) cerrar() ([]byte, error) {
	var t strings.Builder
	t.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>`)
	for _, e := range [][2]string{{"jpg", "image/jpeg"}, {"png", "image/png"}} {
		if p.exts[e[0]] {
			t.WriteString(`<Default Extension="` + e[0] + `" ContentType="` + e[1] + `"/>`)
		}
	}
	t.WriteString(strings.Join(p.partes, "") + `</Types>`)
	p.crudo("[Content_Types].xml", []byte(cabeceraXML+t.String()))
	if p.err == nil {
		p.err = p.z.Close()
	}
	return p.b.Bytes(), p.err
}

// propiedades escribe docProps/core.xml.
func (p *paquete) propiedades(d Documento) {
	p.parte("docProps/core.xml", "application/vnd.openxmlformats-package.core-properties+xml",
		`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/">`+
			`<dc:title>`+escapar(d.Titulo)+`</dc:title><dc:creator>`+escapar(d.Autor)+`</dc:creator>`+
			`<dc:language>`+escapar(d.Idioma)+`</dc:language></cp:coreProperties>`)
}

// enlaces son las relaciones de una parte.
type enlaces struct {
	xml strings.Builder
	n   int
	de  map[string]string
}

// a da el identificador de la relación con ese destino. fuera, si es una dirección.
func (e *enlaces) a(tipo, destino string, fuera bool) string {
	clave := tipo + "\x00" + destino
	if id, ya := e.de[clave]; ya {
		return id
	}
	if e.de == nil {
		e.de = map[string]string{}
	}
	e.n++
	id := "rId" + strconv.Itoa(e.n)
	e.de[clave] = id
	if !strings.Contains(tipo, "://") {
		tipo = relaciones + "/" + tipo
	}
	e.xml.WriteString(`<Relationship Id="` + id + `" Type="` + tipo + `" Target="` + escapar(destino) + `"`)
	if fuera {
		e.xml.WriteString(` TargetMode="External"`)
	}
	e.xml.WriteString(`/>`)
	return id
}

func (e *enlaces) parte() string {
	return `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + e.xml.String() + `</Relationships>`
}

// deXML son las entidades de lo que en XML quiere decir otra cosa.
var deXML = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;", "\t", "&#x9;", "\n", "&#xA;")

// escapar deja un texto listo para ir en XML, sin los caracteres que no admite.
func escapar(s string) string {
	return deXML.Replace(strings.Map(func(r rune) rune {
		if r < ' ' && r != '\t' && r != '\n' || r == 0xFFFE || r == 0xFFFF {
			return -1
		}
		return r
	}, s))
}

func entero(v float64) string { return strconv.Itoa(int(math.Round(v))) }

func emu(pt float64) string { return entero(pt * emuPorPunto) }

// idiomaValido es el del documento, si es un código de idioma: lo pone quien lo hizo.
func idiomaValido(s string) string {
	for i, x := range strings.Split(s, "-") {
		if len(x) > 8 || i == 0 && (len(x) < 2 || len(x) > 3) || strings.ContainsFunc(x, func(r rune) bool { return r > 'z' || !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			return ""
		}
	}
	return s
}

// direccionValida es la de una web o un correo, bien escrita: con una mal escrita Office no abre
// el fichero entero. Vacía, si no lo es.
func direccionValida(s string) string {
	u, err := url.Parse(strings.ReplaceAll(strings.TrimSpace(s), " ", "%20"))
	if err != nil || u.Scheme != "mailto" && (u.Scheme != "http" && u.Scheme != "https" || u.Host == "") {
		return ""
	}
	if s = u.String(); strings.ContainsAny(s, " \"<>\\^`{|}") {
		return ""
	}
	return s
}
