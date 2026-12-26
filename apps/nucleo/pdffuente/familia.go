// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdffuente

import (
	"embed"
	"sync"

	"golang.org/x/image/font/sfnt"
)

// Las dos familias que Sytue incrusta en los PDF que exporta, ambas SIL OFL 1.1 (los
// textos de licencia van al lado: datos/OFL-*.txt) y con fsType 0, es decir, incrustación
// libre:
//
//   - Figtree, la letra de la marca (las mismas instancias estáticas que apps/nucleo/fuentes;
//     un test vigila que no diverjan). Cubre latín y latín extendido.
//   - Liberation Sans 2.1.5 como RESERVA: añade griego y cirílico, que Figtree no trae, y
//     cubre así los 24 idiomas oficiales de la UE (el búlgaro es cirílico y el griego es
//     griego). Quedan fuera, sin glifo, las escrituras no europeas (CJK, árabe, hebreo,
//     devanagari…): el exportador sustituye esos caracteres y lo cuenta, no pinta .notdef.
//
// Y una tercera, Liberation Serif 2.1.5 (la misma licencia, el mismo OFL-Liberation.txt),
// con las métricas de Times New Roman, que ningún exportador usa. Es la que pinta el
// lector un PDF que pide Times sin incrustarla, como hacen Poppler con la del sistema y
// Foxit con la suya (con una de palo seco, toda una página en Times cambiaba de
// aspecto), y la que pone el editor de texto en lo que le falta a una fuente de remate.
// Y la cuarta, TeX Gyre Cursor 2.004, una Courier con remates y de trazo fino, para
// un PDF que pide Courier sin incrustarla. Su licencia es la GUST Font License, una
// LPPL 1.3c (datos/LICENSE-TeXGyre.txt, con lo que pide al repartir solo sus .otf);
// ningún exportador escribe con ella: se pinta, y sus letras completan la copia
// PDF/A o PDF/X de un PDF que no traía las suyas. Tiene el mismo dibujo que la
// Courier de PDFium y Foxit, algo más fino: medida con el binario de PDFium sobre el
// mismo texto, se aparta la mitad que la Liberation Mono que se usaba antes, que solo
// copiaba las métricas de Courier New con un dibujo de palo seco. No trae cirílico
// (PDFium no pinta nada ahí con su Courier); lo que le falta sale de la reserva.
//
// Y la quinta, TeX Gyre Heros 2.004, de la misma casa y la misma licencia que la
// Cursor, una Helvetica, para un PDF que pide Helvetica, Arial o cualquier otra de
// palo seco sin incrustarla y sin una del sistema que se llame igual. PDFium pinta
// todas esas con su Helvetica: la Liberation Sans, que es una Arial, ponía pie a la
// «1», la pata de la «R» en diagonal y la «G» sin espolón, y sus mayúsculas quedaban
// más bajas. Se usa para lo mismo y tampoco trae cirílico: eso sigue saliendo de la Liberation.
//
// Y la sexta, un subconjunto de DejaVu Sans 2.37 con solo los símbolos de ZapfDingbats
// (licencia de Bitstream Vera y lo de DejaVu en dominio público, datos/LICENSE-DejaVu.txt;
// fsType 0), para un PDF que la pide sin incrustar: PDFium y Foxit la pintan con la suya,
// y sin ella las tijeras, las cruces o las flechas eran un cuadrado. Pesa 47 KB.
//
// Y la séptima, SytueSymbol, para un PDF que pide Symbol sin incrustarla: sus 188 dibujos
// —el griego, la lógica, las flechas, las piezas de corchetes y llaves grandes—, cada uno en
// U+F000 más su código en Symbol. Salen de TeX Gyre Termes Math 1.543 (y los tres de palo
// seco, ® © ™, de Heros), con la misma licencia y el cambio de nombre que pide a quien la
// modifica. Pesa 17 KB.
//
//go:embed datos/*.ttf datos/*.otf datos/OFL-*.txt datos/LICENSE-*.txt
var datos embed.FS

var (
	unaVez sync.Once
	caras  [2][4]*Fuente
)

// Pila devuelve las fuentes en orden de preferencia para un estilo: primero la de la marca
// y luego la de reserva. Quien maqueta usa la primera que trae el carácter.
func Pila(negrita, cursiva bool) []*Fuente {
	unaVez.Do(func() {
		for fam, nombres := range [2][4]string{
			{"Figtree-Regular", "Figtree-Bold", "Figtree-Italic", "Figtree-BoldItalic"},
			{"LiberationSans-Regular", "LiberationSans-Bold", "LiberationSans-Italic", "LiberationSans-BoldItalic"},
		} {
			for i, n := range nombres {
				d, err := datos.ReadFile("datos/" + n + ".ttf")
				if err != nil {
					panic(err) // recursos fijos del binario: un nombre que falta es un error de programación
				}
				if caras[fam][i], err = Abrir(d); err != nil {
					panic(n + ": " + err.Error())
				}
			}
		}
	})
	i := indiceEstilo(negrita, cursiva)
	return []*Fuente{caras[0][i], caras[1][i]}
}

// indiceEstilo es la posición de un estilo en las listas de caras: regular, negrita,
// cursiva y negrita cursiva, que son los bits 0 y 1.
func indiceEstilo(negrita, cursiva bool) int {
	i := 0
	if negrita {
		i |= 1
	}
	if cursiva {
		i |= 2
	}
	return i
}

var (
	unaVezSerif sync.Once
	carasSerif  [4]*Fuente
)

// Serif devuelve la cara de Liberation Serif para un estilo. Se lee la primera vez que
// se pide: solo la necesita quien pinta texto en Times sin incrustar.
func Serif(negrita, cursiva bool) *Fuente {
	unaVezSerif.Do(func() {
		for i, n := range [4]string{"LiberationSerif-Regular", "LiberationSerif-Bold", "LiberationSerif-Italic", "LiberationSerif-BoldItalic"} {
			d, err := datos.ReadFile("datos/" + n + ".ttf")
			if err != nil {
				panic(err) // recurso fijo del binario
			}
			if carasSerif[i], err = Abrir(d); err != nil {
				panic(n + ": " + err.Error())
			}
		}
	})
	return carasSerif[indiceEstilo(negrita, cursiva)]
}

var (
	unaVezMono sync.Once
	carasMono  [4]*sfnt.Font
)

// Mono devuelve la cara de TeX Gyre Cursor para un estilo. Se lee la primera vez que
// se pide: solo la necesita quien pinta texto en Courier sin incrustar. Es una
// *sfnt.Font y no una Fuente porque sus contornos son CFF, que Abrir rechaza: aquí
// no hace falta sacar subconjuntos, solo dibujar.
func Mono(negrita, cursiva bool) *sfnt.Font {
	unaVezMono.Do(func() {
		for i, n := range [4]string{"regular", "bold", "italic", "bolditalic"} {
			d, err := datos.ReadFile("datos/texgyrecursor-" + n + ".otf")
			if err != nil {
				panic(err) // recurso fijo del binario
			}
			if carasMono[i], err = sfnt.Parse(d); err != nil {
				panic("texgyrecursor-" + n + ": " + err.Error())
			}
		}
	})
	return carasMono[indiceEstilo(negrita, cursiva)]
}

var (
	unaVezDingbats sync.Once
	caraDingbats   *Fuente
)

// Dingbats devuelve los símbolos de ZapfDingbats en el dibujo de DejaVu Sans. Se lee la
// primera vez que se pide: solo la necesita quien pinta texto en ZapfDingbats sin
// incrustar.
func Dingbats() *Fuente {
	unaVezDingbats.Do(func() {
		d, err := datos.ReadFile("datos/DejaVuSans-Dingbats.ttf")
		if err != nil {
			panic(err) // recurso fijo del binario
		}
		if caraDingbats, err = Abrir(d); err != nil {
			panic("DejaVuSans-Dingbats: " + err.Error())
		}
	})
	return caraDingbats
}

var (
	unaVezSans sync.Once
	carasSans  [4]*sfnt.Font
)

// Sans devuelve la cara de TeX Gyre Heros para un estilo. Se lee la primera vez que
// se pide: solo la necesita quien pinta texto de palo seco sin incrustar. Como Mono,
// es una *sfnt.Font porque sus contornos son CFF.
func Sans(negrita, cursiva bool) *sfnt.Font {
	unaVezSans.Do(func() {
		for i, n := range [4]string{"regular", "bold", "italic", "bolditalic"} {
			d, err := datos.ReadFile("datos/texgyreheros-" + n + ".otf")
			if err != nil {
				panic(err) // recurso fijo del binario
			}
			if carasSans[i], err = sfnt.Parse(d); err != nil {
				panic("texgyreheros-" + n + ": " + err.Error())
			}
		}
	})
	return carasSans[indiceEstilo(negrita, cursiva)]
}

var (
	unaVezSymbol sync.Once
	caraSymbol   *sfnt.Font
)

// Symbol devuelve los dibujos de la fuente estándar Symbol: el del código c está en el
// carácter U+F000+c. Se lee la primera vez que se pide: solo la necesita quien pinta texto
// en Symbol sin incrustar.
func Symbol() *sfnt.Font {
	unaVezSymbol.Do(func() {
		d, err := datos.ReadFile("datos/SytueSymbol.otf")
		if err != nil {
			panic(err) // recurso fijo del binario
		}
		if caraSymbol, err = sfnt.Parse(d); err != nil {
			panic("SytueSymbol: " + err.Error())
		}
	})
	return caraSymbol
}
