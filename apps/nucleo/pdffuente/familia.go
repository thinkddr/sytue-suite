// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdffuente

import (
	"io/fs"
	"sync"

	"golang.org/x/image/font/sfnt"

	"git.sytue.eu/sytue/one/apps/nucleo/fuentes"
)

// Las dos familias que Sytue incrusta en los PDF que exporta, ambas SIL OFL 1.1 (los
// textos de licencia van al lado: datos/OFL-*.txt) y con fsType 0, es decir, incrustación
// libre:
//
//   - Figtree, la letra de la marca: la de apps/nucleo/fuentes, sin otra copia aquí. Cubre
//     latín y latín extendido.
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
// Y la octava, JetBrains Mono (SIL OFL), la de apps/nucleo/fuentes sin otra copia aquí: la de lo
// escrito con letra de ancho fijo en lo que se exporta. Hace falta además de la Cursor porque aquella
// no se puede incrustar en subconjunto (sus contornos son CFF) ni trae cirílico, y las dos avanzan 600
// milésimas, como la Courier New: los renglones se parten donde en pantalla. Solo hay regular: la
// negrita y la cursiva las pone quien escribe.
//
// Cada cara se lee la primera vez que se pide, y sola: las ocho de la pila eran 2 MB en el
// montón de quien solo pintaba la regular.
var (
	marca, reserva, serif [4]cara[*Fuente]
	mono, sans            [4]cara[*sfnt.Font]
	dingbats              cara[*Fuente]
	symbol                cara[*sfnt.Font]
)

// cara es una fuente que se lee una vez, al pedirla.
type cara[T any] struct {
	una    sync.Once
	fuente T
}

// de es la cara de `fichero`, que está en datos/. Son recursos fijos del binario: uno que
// falta o no se abre es un error de programación.
func (c *cara[T]) de(fichero string, abrir func([]byte) (T, error)) T {
	c.una.Do(func() {
		var d []byte
		datos, err := abrirDatos()
		if err == nil {
			d, err = fs.ReadFile(datos, fichero)
		}
		if err == nil {
			c.fuente, err = abrir(d)
		}
		if err != nil {
			panic(fichero + ": " + err.Error())
		}
	})
	return c.fuente
}

// Pila devuelve las fuentes en orden de preferencia para un estilo: primero la de la marca
// y luego la de reserva. Quien maqueta usa la primera que trae el carácter.
func Pila(negrita, cursiva bool) []*Fuente {
	i := indiceEstilo(negrita, cursiva)
	m := &marca[i]
	m.una.Do(func() {
		var err error
		if m.fuente, err = Abrir(fuentes.Figtree(negrita, cursiva)); err != nil {
			panic("Figtree-" + estilosTTF[i] + ": " + err.Error())
		}
	})
	return []*Fuente{m.fuente, reserva[i].de("LiberationSans-"+estilosTTF[i]+".ttf", Abrir)}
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

// Los nombres de fichero de cada estilo, en el orden de indiceEstilo.
var (
	estilosTTF  = [4]string{"Regular", "Bold", "Italic", "BoldItalic"}
	estilosGyre = [4]string{"regular", "bold", "italic", "bolditalic"}
)

// Serif devuelve la cara de Liberation Serif para un estilo: la de quien pinta texto en
// Times sin incrustar.
func Serif(negrita, cursiva bool) *Fuente {
	i := indiceEstilo(negrita, cursiva)
	return serif[i].de("LiberationSerif-"+estilosTTF[i]+".ttf", Abrir)
}

// Fija es la cara de ancho fijo que se incrusta: JetBrains Mono, en su único estilo. Se lee la primera
// vez que se pide.
var Fija = sync.OnceValue(func() *Fuente {
	f, err := Abrir(fuentes.JetBrainsMono())
	if err != nil {
		panic("JetBrainsMono-Regular: " + err.Error()) // recurso fijo del binario
	}
	return f
})

// Mono devuelve la cara de TeX Gyre Cursor para un estilo: la de quien pinta texto en
// Courier sin incrustar. Es una *sfnt.Font y no una Fuente porque sus contornos son CFF,
// que Abrir rechaza: aquí no hace falta sacar subconjuntos, solo dibujar.
func Mono(negrita, cursiva bool) *sfnt.Font {
	i := indiceEstilo(negrita, cursiva)
	return mono[i].de("texgyrecursor-"+estilosGyre[i]+".otf", sfnt.Parse)
}

// Sans devuelve la cara de TeX Gyre Heros para un estilo: la de quien pinta texto de palo
// seco sin incrustar. Como Mono, es una *sfnt.Font porque sus contornos son CFF.
func Sans(negrita, cursiva bool) *sfnt.Font {
	i := indiceEstilo(negrita, cursiva)
	return sans[i].de("texgyreheros-"+estilosGyre[i]+".otf", sfnt.Parse)
}

// Dingbats devuelve los símbolos de ZapfDingbats en el dibujo de DejaVu Sans: los de quien
// pinta texto en ZapfDingbats sin incrustar.
func Dingbats() *Fuente { return dingbats.de("DejaVuSans-Dingbats.ttf", Abrir) }

// Symbol devuelve los dibujos de la fuente estándar Symbol: el del código c está en el
// carácter U+F000+c. Son los de quien pinta texto en Symbol sin incrustar.
func Symbol() *sfnt.Font { return symbol.de("SytueSymbol.otf", sfnt.Parse) }
