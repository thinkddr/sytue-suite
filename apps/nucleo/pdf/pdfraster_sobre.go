package pdf

import (
	"encoding/binary"
	"image"
	"image/color"
)

// sobreConMascara pinta el color c a través de la máscara m sobre dst, en la
// zona r: lo mismo, byte a byte, que
//
//	draw.DrawMask(dst, r, image.NewUniform(c), image.Point{}, m, mp, draw.Over)
//
// con la misma cuenta en 32 bits de la biblioteca (drawGlyphOver). Lo que
// cambia es el recorrido: la biblioteca mira la máscara byte a byte, y un
// relleno cuya caja es casi toda vacía —un marco, el anillo de un degradado
// hecho a mano— la recorría entera; aquí los tramos vacíos se saltan de ocho
// en ocho. Y con un color opaco, donde la máscara está llena la cuenta da el
// color tal cual, así que se copia.
func sobreConMascara(dst *image.RGBA, r image.Rectangle, c color.NRGBA, m *image.Alpha, mp image.Point) {
	// El recorte de draw.DrawMask: un color uniforme no tiene bordes, así que
	// solo cuentan los del destino y los de la máscara.
	orig := r.Min
	r = r.Intersect(dst.Bounds()).Intersect(m.Bounds().Add(orig.Sub(mp)))
	if r.Empty() {
		return
	}
	mp = mp.Add(r.Min.Sub(orig))

	const tope = 0xffff
	sr, sg, sb, sa := c.RGBA()
	opaco := sa == tope
	pixel := binary.LittleEndian.Uint32([]byte{c.R, c.G, c.B, 0xff})
	lleno := uint64(pixel)<<32 | uint64(pixel)
	w := r.Dx()
	for y := 0; y < r.Dy(); y++ {
		i := dst.PixOffset(r.Min.X, r.Min.Y+y)
		fila := dst.Pix[i : i+4*w : i+4*w]
		j := m.PixOffset(mp.X, mp.Y+y)
		alfas := m.Pix[j : j+w : j+w]
		for x := 0; x < w; x++ {
			for x+8 <= w && binary.LittleEndian.Uint64(alfas[x:x+8:x+8]) == 0 {
				x += 8
			}
			for opaco && x+8 <= w && binary.LittleEndian.Uint64(alfas[x:x+8:x+8]) == ^uint64(0) {
				o := fila[4*x : 4*x+32 : 4*x+32]
				binary.LittleEndian.PutUint64(o[0:8], lleno)
				binary.LittleEndian.PutUint64(o[8:16], lleno)
				binary.LittleEndian.PutUint64(o[16:24], lleno)
				binary.LittleEndian.PutUint64(o[24:32], lleno)
				x += 8
			}
			if x >= w {
				break
			}
			ma := uint32(alfas[x])
			if ma == 0 {
				continue
			}
			if opaco && ma == 0xff {
				binary.LittleEndian.PutUint32(fila[4*x:4*x+4:4*x+4], pixel)
				continue
			}
			ma |= ma << 8
			a := (tope - (sa * ma / tope)) * 0x101
			d := fila[4*x : 4*x+4 : 4*x+4]
			d[0] = uint8((uint32(d[0])*a + sr*ma) / tope >> 8) //nolint:gosec // G115: la cuenta de la biblioteca, cabe en un byte
			d[1] = uint8((uint32(d[1])*a + sg*ma) / tope >> 8) //nolint:gosec // G115: la cuenta de la biblioteca, cabe en un byte
			d[2] = uint8((uint32(d[2])*a + sb*ma) / tope >> 8) //nolint:gosec // G115: la cuenta de la biblioteca, cabe en un byte
			d[3] = uint8((uint32(d[3])*a + sa*ma) / tope >> 8) //nolint:gosec // G115: la cuenta de la biblioteca, cabe en un byte
		}
	}
}
