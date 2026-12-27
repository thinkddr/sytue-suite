// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "math"

// Contornos vectoriales de reserva para emojis comunes y escritura árabe cuando ni las fuentes
// incrustadas ni las fuentes del sistema disponibles traen el glifo: evita cuadros vacíos al
// renderizar documentos con árabe o emojis en entornos sin fuentes de sistema.

func esEmojiReserva(r rune) bool {
	return r >= 0x1F300 && r <= 0x1FAFF ||
		r >= 0x2600 && r <= 0x26FF ||
		r >= 0x2700 && r <= 0x27BF ||
		r >= 0x2300 && r <= 0x23FF
}

func esArabeReserva(r rune) bool {
	return r >= 0x0600 && r <= 0x06FF ||
		r >= 0x0750 && r <= 0x077F ||
		r >= 0x08A0 && r <= 0x08FF ||
		r >= 0xFB50 && r <= 0xFDFF ||
		r >= 0xFE70 && r <= 0xFEFF
}

func (r *rasterizador) contornoSignoReserva(uni rune, trm matriz, dx, dy, tamano float64) [][]punto {
	pt := func(u, v float64) punto {
		return r.punto(trm, dx+u*tamano, dy+v*tamano)
	}
	if subs := contornoEmojiReserva(uni, pt); len(subs) > 0 {
		return subs
	}
	if esArabeReserva(uni) {
		return contornoArabeReserva(uni, pt)
	}
	return nil
}

// trazoReserva convierte una polilínea en un polígono cerrado de grosor g en espacio de em.
func trazoReserva(pt func(u, v float64) punto, g float64, ps [][2]float64) [][]punto {
	out := make([][]punto, 0, max(0, len(ps)-1))
	mitad := g / 2
	for i := 0; i+1 < len(ps); i++ {
		ax, ay := ps[i][0], ps[i][1]
		bx, by := ps[i+1][0], ps[i+1][1]
		largo := math.Hypot(bx-ax, by-ay)
		if largo < 1e-6 {
			continue
		}
		nx, ny := -(by-ay)/largo*mitad, (bx-ax)/largo*mitad
		out = append(out, []punto{
			pt(ax+nx, ay+ny), pt(bx+nx, by+ny), pt(bx-nx, by-ny), pt(ax-nx, ay-ny),
		})
	}
	return out
}

func circuloReserva(pt func(u, v float64) punto, cx, cy, radio float64, pasos int) []punto {
	out := make([]punto, pasos)
	for i := range pasos {
		a := 2 * math.Pi * float64(i) / float64(pasos)
		out[i] = pt(cx+radio*math.Cos(a), cy+radio*math.Sin(a))
	}
	return out
}

func anilloReserva(pt func(u, v float64) punto, cx, cy, ext, inn float64, pasos int) [][]punto {
	fuera := circuloReserva(pt, cx, cy, ext, pasos)
	dentro := make([]punto, pasos)
	for i := range pasos {
		a := -2 * math.Pi * float64(i) / float64(pasos)
		dentro[i] = pt(cx+inn*math.Cos(a), cy+inn*math.Sin(a))
	}
	return [][]punto{fuera, dentro}
}

func rectReserva(pt func(u, v float64) punto, x0, y0, x1, y1 float64) []punto {
	return []punto{pt(x0, y0), pt(x1, y0), pt(x1, y1), pt(x0, y1)}
}

func contornoEmojiReserva(uni rune, pt func(u, v float64) punto) [][]punto {
	if subs := contornoEmojiMarca(uni, pt); len(subs) > 0 {
		return subs
	}
	if subs := contornoEmojiIcono(uni, pt); len(subs) > 0 {
		return subs
	}
	if esEmojiReserva(uni) {
		out := anilloReserva(pt, 0.48, 0.46, 0.38, 0.30, 18)
		return append(out, circuloReserva(pt, 0.48, 0.46, 0.12, 12))
	}
	return nil
}

func contornoEmojiMarca(uni rune, pt func(u, v float64) punto) [][]punto {
	switch uni {
	case '✅', '☑':
		marca := trazoReserva(pt, 0.09, [][2]float64{{0.24, 0.45}, {0.42, 0.27}, {0.72, 0.66}})
		marco := make([][]punto, 0, 2+len(marca))
		marco = append(marco,
			rectReserva(pt, 0.08, 0.06, 0.88, 0.86),
			[]punto{pt(0.16, 0.14), pt(0.16, 0.78), pt(0.80, 0.78), pt(0.80, 0.14)},
		)
		return append(marco, marca...)
	case '☐':
		return [][]punto{
			rectReserva(pt, 0.08, 0.06, 0.88, 0.86),
			{pt(0.16, 0.14), pt(0.16, 0.78), pt(0.80, 0.78), pt(0.80, 0.14)},
		}
	case '❌', '✖':
		a := trazoReserva(pt, 0.11, [][2]float64{{0.18, 0.16}, {0.78, 0.76}})
		b := trazoReserva(pt, 0.11, [][2]float64{{0.78, 0.16}, {0.18, 0.76}})
		return append(a, b...)
	case '⚠':
		return [][]punto{
			{pt(0.48, 0.86), pt(0.08, 0.10), pt(0.88, 0.10)},
			{pt(0.48, 0.71), pt(0.75, 0.19), pt(0.21, 0.19)},
			rectReserva(pt, 0.44, 0.34, 0.52, 0.60),
			circuloReserva(pt, 0.48, 0.25, 0.045, 10),
		}
	case '⭐', '★', '☆':
		return [][]punto{estrellaDingbat(pt)}
	case '❤':
		if f, ok := dingbatFijo('♥', pt); ok {
			return f
		}
	case 'ℹ':
		out := anilloReserva(pt, 0.48, 0.46, 0.40, 0.32, 20)
		return append(out, rectReserva(pt, 0.44, 0.22, 0.52, 0.52), circuloReserva(pt, 0.48, 0.64, 0.05, 10))
	case '➕':
		return append(trazoReserva(pt, 0.12, [][2]float64{{0.16, 0.46}, {0.80, 0.46}}), trazoReserva(pt, 0.12, [][2]float64{{0.48, 0.14}, {0.48, 0.78}})...)
	case '➖':
		return trazoReserva(pt, 0.12, [][2]float64{{0.16, 0.46}, {0.80, 0.46}})
	case '❗':
		return [][]punto{rectReserva(pt, 0.42, 0.30, 0.54, 0.82), circuloReserva(pt, 0.48, 0.16, 0.07, 10)}
	case '❓':
		arco := trazoReserva(pt, 0.10, [][2]float64{{0.30, 0.66}, {0.40, 0.78}, {0.58, 0.78}, {0.66, 0.66}, {0.58, 0.52}, {0.48, 0.44}, {0.48, 0.32}})
		return append(arco, circuloReserva(pt, 0.48, 0.16, 0.07, 10))
	}
	return nil
}

func contornoEmojiIcono(uni rune, pt func(u, v float64) punto) [][]punto {
	switch uni {
	case '😀', '😊', '🙂', '😁', '😄':
		out := anilloReserva(pt, 0.48, 0.46, 0.40, 0.33, 20)
		out = append(out, circuloReserva(pt, 0.35, 0.56, 0.05, 10), circuloReserva(pt, 0.61, 0.56, 0.05, 10))
		sonrisa := trazoReserva(pt, 0.06, [][2]float64{{0.31, 0.36}, {0.40, 0.27}, {0.56, 0.27}, {0.65, 0.36}})
		return append(out, sonrisa...)
	case '📄', '📃', '📋':
		return [][]punto{
			{pt(0.16, 0.08), pt(0.80, 0.08), pt(0.80, 0.68), pt(0.62, 0.86), pt(0.16, 0.86)},
			{pt(0.24, 0.16), pt(0.24, 0.78), pt(0.58, 0.78), pt(0.72, 0.64), pt(0.72, 0.16)},
			rectReserva(pt, 0.30, 0.54, 0.64, 0.60),
			rectReserva(pt, 0.30, 0.40, 0.64, 0.46),
			rectReserva(pt, 0.30, 0.26, 0.54, 0.32),
		}
	case '🔒':
		cuerpo := rectReserva(pt, 0.18, 0.10, 0.78, 0.52)
		arco := trazoReserva(pt, 0.08, [][2]float64{{0.30, 0.52}, {0.30, 0.72}, {0.40, 0.82}, {0.56, 0.82}, {0.66, 0.72}, {0.66, 0.52}})
		return append([][]punto{cuerpo}, arco...)
	case '🔍', '🔎':
		out := anilloReserva(pt, 0.40, 0.54, 0.26, 0.18, 18)
		return append(out, trazoReserva(pt, 0.09, [][2]float64{{0.58, 0.36}, {0.82, 0.12}})...)
	case '🎉':
		return [][]punto{
			{pt(0.14, 0.12), pt(0.62, 0.36), pt(0.38, 0.64)},
			circuloReserva(pt, 0.70, 0.72, 0.06, 10),
			circuloReserva(pt, 0.80, 0.52, 0.05, 10),
			circuloReserva(pt, 0.52, 0.80, 0.05, 10),
		}
	case '🚫', '⛔':
		out := anilloReserva(pt, 0.48, 0.46, 0.40, 0.32, 20)
		return append(out, trazoReserva(pt, 0.08, [][2]float64{{0.24, 0.70}, {0.72, 0.22}})...)
	case '🔴', '🟢', '🔵', '🟡', '🟠', '🟣', '⚫':
		return [][]punto{circuloReserva(pt, 0.48, 0.46, 0.38, 20)}
	case '⚪':
		return anilloReserva(pt, 0.48, 0.46, 0.38, 0.30, 20)
	}
	return nil
}

// rangosBaseArabe proyecta las formas de presentación árabes B (U+FE80..U+FEFC)
// a su letra base (U+0621..U+064A).
var rangosBaseArabe = []struct {
	desde, hasta, base rune
}{
	{0xFE80, 0xFE80, 'ء'},
	{0xFE81, 0xFE8E, 'ا'},
	{0xFE8F, 0xFE92, 'ب'},
	{0xFE93, 0xFE94, 'ة'},
	{0xFE95, 0xFE98, 'ت'},
	{0xFE99, 0xFE9C, 'ث'},
	{0xFE9D, 0xFEA0, 'ج'},
	{0xFEA1, 0xFEA4, 'ح'},
	{0xFEA5, 0xFEA8, 'خ'},
	{0xFEA9, 0xFEAA, 'د'},
	{0xFEAB, 0xFEAC, 'ذ'},
	{0xFEAD, 0xFEAE, 'ر'},
	{0xFEAF, 0xFEB0, 'ز'},
	{0xFEB1, 0xFEB4, 'س'},
	{0xFEB5, 0xFEB8, 'ش'},
	{0xFEB9, 0xFEBC, 'ص'},
	{0xFEBD, 0xFEC0, 'ض'},
	{0xFEC1, 0xFEC4, 'ط'},
	{0xFEC5, 0xFEC8, 'ظ'},
	{0xFEC9, 0xFECC, 'ع'},
	{0xFECD, 0xFED0, 'غ'},
	{0xFED1, 0xFED4, 'ف'},
	{0xFED5, 0xFED8, 'ق'},
	{0xFED9, 0xFEDC, 'ك'},
	{0xFEDD, 0xFEE0, 'ل'},
	{0xFEE1, 0xFEE4, 'م'},
	{0xFEE5, 0xFEE8, 'ن'},
	{0xFEE9, 0xFEEC, 'ه'},
	{0xFEED, 0xFEEE, 'و'},
	{0xFEEF, 0xFEF4, 'ي'},
	{0xFEF5, 0xFEFC, 'ل'},
}

func baseArabeReserva(r rune) rune {
	if r >= 0x0621 && r <= 0x064A {
		return r
	}
	for _, rg := range rangosBaseArabe {
		if r >= rg.desde && r <= rg.hasta {
			return rg.base
		}
	}
	return r
}

type formaArabeReserva struct {
	trazos [][][2]float64
	anillo *[4]float64 // cx, cy, ext, inn
}

var formasArabeReserva = map[rune]formaArabeReserva{
	'ا': {trazos: [][][2]float64{{{0.30, 0.04}, {0.30, 0.72}}}},
	'ب': {trazos: [][][2]float64{{{0.10, 0.24}, {0.14, 0.08}, {0.48, 0.08}, {0.52, 0.24}}}},
	'ج': {trazos: [][][2]float64{{{0.14, 0.42}, {0.48, 0.42}, {0.20, 0.16}, {0.16, 0.00}, {0.44, -0.08}}}},
	'د': {trazos: [][][2]float64{{{0.24, 0.44}, {0.46, 0.24}, {0.42, 0.08}, {0.14, 0.08}}}},
	'ر': {trazos: [][][2]float64{{{0.42, 0.32}, {0.38, 0.08}, {0.16, -0.10}}}},
	'س': {trazos: [][][2]float64{{{0.08, 0.26}, {0.12, 0.08}, {0.26, 0.08}, {0.28, 0.26}, {0.30, 0.08}, {0.44, 0.08}, {0.48, 0.26}}}},
	'ص': {trazos: [][][2]float64{{{0.08, 0.08}, {0.50, 0.08}, {0.44, 0.28}, {0.24, 0.28}, {0.18, 0.08}}}},
	'ط': {trazos: [][][2]float64{{{0.08, 0.08}, {0.50, 0.08}, {0.42, 0.28}, {0.22, 0.28}, {0.14, 0.08}}, {{0.24, 0.08}, {0.24, 0.68}}}},
	'ع': {trazos: [][][2]float64{{{0.44, 0.44}, {0.20, 0.40}, {0.22, 0.22}, {0.44, 0.20}, {0.16, 0.02}, {0.44, -0.08}}}},
	'ف': {anillo: &[4]float64{0.34, 0.30, 0.14, 0.07}, trazos: [][][2]float64{{{0.46, 0.26}, {0.46, 0.08}, {0.10, 0.08}}}},
	'ك': {trazos: [][][2]float64{{{0.46, 0.68}, {0.46, 0.08}, {0.12, 0.08}, {0.12, 0.22}}}},
	'ل': {trazos: [][][2]float64{{{0.42, 0.72}, {0.42, 0.04}, {0.16, 0.04}, {0.12, 0.18}}}},
	'م': {anillo: &[4]float64{0.34, 0.24, 0.14, 0.07}, trazos: [][][2]float64{{{0.22, 0.20}, {0.14, -0.10}}}},
	'ن': {trazos: [][][2]float64{{{0.12, 0.30}, {0.16, 0.04}, {0.44, 0.04}, {0.48, 0.30}}}},
	'ه': {anillo: &[4]float64{0.30, 0.24, 0.17, 0.10}},
	'و': {anillo: &[4]float64{0.36, 0.32, 0.13, 0.06}, trazos: [][][2]float64{{{0.46, 0.26}, {0.40, 0.04}, {0.16, -0.10}}}},
	'ي': {trazos: [][][2]float64{{{0.46, 0.30}, {0.22, 0.26}, {0.46, 0.08}, {0.20, -0.06}, {0.10, 0.10}}}},
}

var moldeArabeReserva = map[rune]rune{
	'أ': 'ا', 'إ': 'ا', 'آ': 'ا',
	'ت': 'ب', 'ث': 'ب',
	'ح': 'ج', 'خ': 'ج',
	'ذ': 'د', 'ز': 'ر', 'ش': 'س', 'ض': 'ص', 'ظ': 'ط', 'غ': 'ع',
	'ق': 'ف', 'ة': 'ه', 'ى': 'ي',
}

var puntosArabeReserva = map[rune][][2]float64{
	'ب': {{0.31, -0.05}},
	'ت': {{0.24, 0.34}, {0.38, 0.34}},
	'ث': {{0.23, 0.33}, {0.39, 0.33}, {0.31, 0.44}},
	'ج': {{0.32, 0.10}},
	'خ': {{0.32, 0.56}},
	'ذ': {{0.32, 0.56}},
	'ز': {{0.38, 0.46}},
	'ش': {{0.20, 0.40}, {0.36, 0.40}, {0.28, 0.50}},
	'ض': {{0.34, 0.44}},
	'ظ': {{0.40, 0.48}},
	'غ': {{0.32, 0.58}},
	'ف': {{0.34, 0.54}},
	'ق': {{0.27, 0.54}, {0.41, 0.54}},
	'ن': {{0.30, 0.36}},
	'ة': {{0.23, 0.50}, {0.37, 0.50}},
	'ي': {{0.24, -0.14}, {0.36, -0.14}},
}

func contornoArabeReserva(uni rune, pt func(u, v float64) punto) [][]punto {
	if uni >= 0x064B && uni <= 0x065F {
		if uni == 0x0650 || uni == 0x064D {
			return trazoReserva(pt, 0.05, [][2]float64{{0.18, -0.06}, {0.38, -0.14}})
		}
		return trazoReserva(pt, 0.05, [][2]float64{{0.18, 0.72}, {0.38, 0.80}})
	}
	base := baseArabeReserva(uni)
	molde := base
	if m, ok := moldeArabeReserva[base]; ok {
		molde = m
	}
	const g = 0.075
	forma, ok := formasArabeReserva[molde]
	if !ok {
		return trazoReserva(pt, g, [][2]float64{{0.12, 0.10}, {0.32, 0.38}, {0.48, 0.10}})
	}
	var out [][]punto
	if forma.anillo != nil {
		a := forma.anillo
		out = append(out, anilloReserva(pt, a[0], a[1], a[2], a[3], 12)...)
	}
	for _, tr := range forma.trazos {
		out = append(out, trazoReserva(pt, g, tr)...)
	}
	for _, p := range puntosArabeReserva[base] {
		out = append(out, circuloReserva(pt, p[0], p[1], 0.045, 8))
	}
	return out
}
