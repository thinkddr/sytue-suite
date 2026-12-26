// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package exif

// Toma son los ajustes con los que se hizo la foto. Cero es que el fichero no lo trae.
type Toma struct {
	Tiempo   float64 // segundos
	Apertura float64 // el número f
	ISO      int
	Focal    float64 // milímetros
}

// Las cuatro etiquetas, todas del IFD de Exif.
const (
	tagTiempo   = 0x829A
	tagApertura = 0x829D
	tagISO      = 0x8827
	tagFocal    = 0x920A
)

// LeerToma saca los ajustes de la toma de un JPEG, o de su cabecera (BytesDeCabecera);
// false, no trae ninguno. Va aparte de Leer porque solo los quiere la ficha del visor: ni
// la ingesta ni el índice los guardan. Las guardas son las mismas.
func LeerToma(datos []byte) (Toma, bool) {
	tiff, orden, ok := localizarTIFF(datos)
	if !ok {
		return Toma{}, false
	}
	var t Toma
	for _, c := range leerIFD(tiff, orden, 0) {
		if c.tag != tagExifIFD {
			continue
		}
		if off, ok := c.entero(); ok && off > 0 {
			for _, s := range leerIFD(tiff, orden, int(off)) {
				t.recoger(s)
			}
		}
		break // el puntero se sigue una vez, como en Leer
	}
	return t, t != Toma{}
}

func (t *Toma) recoger(c campo) {
	racional := func() float64 {
		if r := c.racionales(1); len(r) == 1 {
			return r[0]
		}
		return 0
	}
	switch c.tag {
	case tagTiempo:
		t.Tiempo = racional()
	case tagApertura:
		t.Apertura = racional()
	case tagFocal:
		t.Focal = racional()
	case tagISO:
		if v, ok := c.entero(); ok {
			t.ISO = int(v)
		}
	}
}
