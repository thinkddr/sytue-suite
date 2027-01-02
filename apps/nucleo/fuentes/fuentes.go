// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package fuentes son los ficheros de letra de la marca, en crudo.
//
// Bytes de TTF y nada más: quien los quiera los convierte con lo que use su toolkit
// —`opentype.ParseCollection` en Gio, `fyne.NewStaticResource` en Fyne—. Están aquí, y
// no dentro del tema de uno de los dos, porque son más de un mega por copia y la copia
// que se queda atrás es la que un día enseña otra letra.
//
// Son DOS familias, con dos oficios (ADR 0092):
//
//   - [Nombres], la letra de la INTERFAZ: IBM Plex Sans v3.006 (SIL OFL 1.1, ver
//     OFL-IBMPlexSans.txt), las instancias estáticas de github.com/IBM/plex tal como las
//     publica `@ibm/plex-sans` 2.0.0. Trae latín, griego y cirílico, así que los 26
//     idiomas de la suite se pintan con una sola familia. Es la primera de `--font-sans`
//     en la web (`packages/config/src/theme.css`).
//   - [Documento], la letra por defecto del CONTENIDO de los documentos —Docus, Diapos,
//     Calcus—: Figtree (SIL OFL 1.1, ver OFL.txt), instancias estáticas de
//     github.com/erikdkennedy/figtree. Fue la letra de toda la suite hasta el ADR 0092 y
//     se queda donde ya había texto escrito con ella: cambiarla recompondría cada
//     documento guardado. Es `--font-document` en la web.
//
// Estáticas y no las variables que usa la web: ni Gio ni Fyne instancian los ejes de
// variación, así que una variable saldría siempre en su peso por defecto y «SemiBold»
// sería un nombre sin efecto.
//
// Y la cara monoespaciada, [Mono]: JetBrains Mono Regular v2.304 (SIL OFL 1.1, ver
// OFL-JetBrainsMono.txt), estática, de github.com/JetBrains/JetBrainsMono. Es la primera
// familia del `--font-mono` de la web; aquí no hay pila de respaldo que valga: sin ella
// un PEM o un identificador salían en la letra de la interfaz, sin columnas.
//
// [Matematica] es Noto Sans Math Regular v3.000 (SIL OFL 1.1, ver
// OFL-NotoSansMath.txt), el TTF hinted original de la release
// github.com/notofonts/math/releases/tag/NotoSansMath-v3.000. La reserva web de las
// flechas usa esta cara; traerla evita que su avance dependa de la versión del SO.
package fuentes

import (
	"embed"
	"io/fs"
	"unsafe"
)

//go:embed OFL.txt OFL-IBMPlexSans.txt OFL-NotoSansMath.txt
//go:embed IBMPlexSans-Regular.ttf IBMPlexSans-Medium.ttf IBMPlexSans-SemiBold.ttf IBMPlexSans-Bold.ttf IBMPlexSans-Italic.ttf IBMPlexSans-BoldItalic.ttf
//go:embed Figtree-Regular.ttf Figtree-Medium.ttf Figtree-SemiBold.ttf Figtree-Bold.ttf Figtree-Italic.ttf Figtree-BoldItalic.ttf
//go:embed JetBrainsMono-Regular.ttf NotoSansMath-Regular.ttf
var ttf embed.FS

// FS contiene las caras .ttf y las licencias embebidas, por su nombre de fichero.
//
// Es un tipo vacío y no `ttf`: asignar `ttf` a una variable del paquete es un paso del
// arranque que la nombra, y con él quien importa el paquete por una sola cara (`pdffuente`,
// en la web y en los servicios) enlaza las catorce, que son 3 MB.
var FS fs.FS = carpeta{}

type carpeta struct{}

func (carpeta) Open(n string) (fs.File, error)          { return ttf.Open(n) }
func (carpeta) ReadFile(n string) ([]byte, error)       { return ttf.ReadFile(n) }
func (carpeta) ReadDir(n string) ([]fs.DirEntry, error) { return ttf.ReadDir(n) }

// Mono es el fichero de la cara monoespaciada. No está en Nombres, que es la familia
// de la interfaz: quien recorre Nombres para armar su colección no la quiere.
const Mono = "JetBrainsMono-Regular.ttf"

// Matematica es la cara de reserva para símbolos. No pertenece a Nombres ni a Documento.
const Matematica = "NotoSansMath-Regular.ttf"

// Nombres son las seis caras de la INTERFAZ (IBM Plex Sans), en el orden en que se
// declaran: normal, media, seminegra, negra, cursiva y negra cursiva. No hay 800: la
// familia acaba en 700 y quien pida más peso recibe la negra.
var Nombres = []string{
	"IBMPlexSans-Regular.ttf",
	"IBMPlexSans-Medium.ttf",
	"IBMPlexSans-SemiBold.ttf",
	"IBMPlexSans-Bold.ttf",
	"IBMPlexSans-Italic.ttf",
	"IBMPlexSans-BoldItalic.ttf",
}

// Documento son las seis caras de Figtree, la letra por defecto del contenido de los
// documentos, en el mismo orden que Nombres.
var Documento = []string{
	"Figtree-Regular.ttf",
	"Figtree-Medium.ttf",
	"Figtree-SemiBold.ttf",
	"Figtree-Bold.ttf",
	"Figtree-Italic.ttf",
	"Figtree-BoldItalic.ttf",
}

// Las mismas caras que FS, como texto. El compilador guarda una sola copia de un fichero
// embebido en los dos sitios, y un `string` deja llegar a sus bytes sin copiarlos: ver Leer.
var (
	//go:embed IBMPlexSans-Regular.ttf
	plexRegular string
	//go:embed IBMPlexSans-Medium.ttf
	plexMedium string
	//go:embed IBMPlexSans-SemiBold.ttf
	plexSemiBold string
	//go:embed IBMPlexSans-Bold.ttf
	plexBold string
	//go:embed IBMPlexSans-Italic.ttf
	plexItalic string
	//go:embed IBMPlexSans-BoldItalic.ttf
	plexBoldItalic string
	//go:embed Figtree-Regular.ttf
	figtreeRegular string
	//go:embed Figtree-Medium.ttf
	figtreeMedium string
	//go:embed Figtree-SemiBold.ttf
	figtreeSemiBold string
	//go:embed Figtree-Bold.ttf
	figtreeBold string
	//go:embed Figtree-Italic.ttf
	figtreeItalic string
	//go:embed Figtree-BoldItalic.ttf
	figtreeBoldItalic string
	//go:embed JetBrainsMono-Regular.ttf
	jetBrainsMono string
	//go:embed NotoSansMath-Regular.ttf
	notoSansMath string
)

// Leer devuelve una cara o licencia embebida. Un nombre que no está es un error de
// programación —los recursos son fijos—, así que entra en pánico.
//
// Los bytes de una cara son los del propio ejecutable, SIN copiar: son 3 MB que cada app
// tenía además en el montón desde el arranque, y así son páginas del binario que el
// sistema puede soltar y volver a leer. Están en memoria de solo lectura: quien los
// quiera cambiar los copia antes (`bytes.Clone`), porque escribir en ellos tira la app.
func Leer(nombre string) []byte {
	switch nombre {
	case Nombres[0]:
		return sinCopiar(plexRegular)
	case Nombres[1]:
		return sinCopiar(plexMedium)
	case Nombres[2]:
		return sinCopiar(plexSemiBold)
	case Nombres[3]:
		return sinCopiar(plexBold)
	case Nombres[4]:
		return sinCopiar(plexItalic)
	case Nombres[5]:
		return sinCopiar(plexBoldItalic)
	case Documento[0]:
		return sinCopiar(figtreeRegular)
	case Documento[1]:
		return sinCopiar(figtreeMedium)
	case Documento[2]:
		return sinCopiar(figtreeSemiBold)
	case Documento[3]:
		return sinCopiar(figtreeBold)
	case Documento[4]:
		return sinCopiar(figtreeItalic)
	case Documento[5]:
		return sinCopiar(figtreeBoldItalic)
	case Mono:
		return sinCopiar(jetBrainsMono)
	case Matematica:
		return sinCopiar(notoSansMath)
	}
	datos, err := fs.ReadFile(ttf, nombre)
	if err != nil {
		panic("fuentes: " + err.Error())
	}
	return datos
}

// Figtree es la cara de Documento normal, negra, cursiva o negra cursiva, como Leer. Aparte
// porque Leer nombra todas las caras, y quien solo quiere estas (`pdffuente`, también en el
// servidor) se llevaría las catorce en el binario.
func Figtree(negrita, cursiva bool) []byte {
	switch {
	case negrita && cursiva:
		return sinCopiar(figtreeBoldItalic)
	case negrita:
		return sinCopiar(figtreeBold)
	case cursiva:
		return sinCopiar(figtreeItalic)
	}
	return sinCopiar(figtreeRegular)
}

// JetBrainsMono es la cara de [Mono], como Leer y aparte por lo mismo que Figtree.
func JetBrainsMono() []byte { return sinCopiar(jetBrainsMono) }

// sinCopiar son los bytes de s, en su sitio. La capacidad es la longitud, así que un
// `append` de quien los reciba copia y no escribe detrás.
func sinCopiar(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }
