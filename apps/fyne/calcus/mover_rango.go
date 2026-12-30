// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"maps"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// MoverRango es `moverRango` de mover-rango.ts: cortar y pegar. El rango `rc` de la hoja `de`
// va a la esquina `a` de la activa: sus celdas con su formato, sus combinadas, sus reglas y
// validaciones, sus tablas y minigráficos, las que se vigilan y —dentro de la misma hoja— lo que leían los
// gráficos. Los objetos se van si caben enteros en lo cortado. false si no cabe en la hoja.
func (l *Libro) MoverRango(de int, rc formula.Rect, a Celda) bool {
	if de < 0 || de >= len(l.f.hojas) {
		return false
	}
	aHoja := l.f.activa
	k := formula.Corte{
		Hoja: l.f.hojas[de].nombre, Rect: rc, AHoja: l.f.hojas[aHoja].nombre,
		DC: a.C - rc.C1, DF: a.F - rc.R1,
	}
	destino := formula.Rect{C1: a.C, R1: a.F, C2: rc.C2 + k.DC, R2: rc.R2 + k.DF}
	if destino.C2 >= MaxColumnas || destino.R2 >= MaxFilas {
		return false
	}
	if de == aHoja && k.DC == 0 && k.DF == 0 {
		return true
	}
	l.anotar()
	for i := range l.f.hojas {
		seguirCorte(&l.f.hojas[i], k, i == de)
	}
	s, d := &l.f.hojas[de], &l.f.hojas[aHoja]
	s.celdas, d.celdas = llevarCeldas(s.celdas, d.celdas, k, destino, de == aHoja)
	s.formatos, d.formatos = llevarCeldas(s.formatos, d.formatos, k, destino, de == aHoja)
	s.estilos, d.estilos = llevarCeldas(s.estilos, d.estilos, k, destino, de == aHoja)
	llevarObjetos(s, d, k, destino, de == aHoja)
	for i, n := range l.f.nombres {
		base := n.Sheet
		if base == "" {
			base = l.f.hojas[0].nombre
		}
		if ref := k.Seguir("="+n.Ref, base, base)[1:]; ref != n.Ref {
			l.f.nombres = slices.Clone(l.f.nombres)
			l.f.nombres[i].Ref = ref
		}
	}
	l.rehacerMotor()
	return true
}

// seguirCorte cambia las fórmulas de una hoja: las de sus celdas, las de sus reglas y el
// origen de sus tablas dinámicas. `propia`: es la hoja de la que se corta.
func seguirCorte(h *hojaLibro, k formula.Corte, propia bool) {
	viva := func(r formula.Rect) string {
		if propia && k.Rect.Dentro(r) {
			return k.AHoja
		}
		return h.nombre
	}
	for c, html := range h.celdas {
		h.celdas[c] = k.SeguirEnCelda(html, h.nombre, viva(formula.Rect{C1: c.C, R1: c.F, C2: c.C, R2: c.F}))
	}
	seguir := func(rango, f string) string {
		r, _ := formula.ParseRangeRef(rango)
		return k.Seguir(f, h.nombre, viva(r))
	}
	h.condiciones, h.validaciones = slices.Clone(h.condiciones), slices.Clone(h.validaciones)
	for i, x := range h.condiciones {
		h.condiciones[i].Formula = seguir(x.Rango, x.Formula)
	}
	for i, x := range h.validaciones {
		h.validaciones[i].Formula = seguir(x.Rango, x.Formula)
	}
	h.dinamicas = slices.Clone(h.dinamicas)
	for i := range h.dinamicas {
		seguirDinamica(&h.dinamicas[i], h.nombre, k, propia)
	}
	h.graficos = mapear(h.graficos, func(g Grafico) Grafico {
		if !g.DeHoja(h.nombre, k.Hoja) {
			return g
		}
		// Las cantidades de sus barras de error son de la hoja de los datos: si el corte los lleva a
		// hojas distintas, los datos van, y ellas no pueden quedarse ni irse solas.
		datos, va, misma := g.Range, k.Lleva(g.Range), k.Hoja == k.AHoja
		g, _ = g.ConRangos(func(ref string) (string, bool) {
			switch {
			case k.Lleva(ref) && (va || misma):
				return k.Correr(ref), true
			case va && !misma && ref != datos:
				return "", false
			}
			return ref, true
		})
		if va {
			g.Sheet = k.AHoja
			if k.AHoja == h.nombre {
				g.Sheet = ""
			}
		}
		return g
	})
}

func seguirDinamica(p *analisis.Dinamica, hoja string, k formula.Corte, propia bool) {
	origen := p.SourceSheet
	if origen == "" {
		origen = hoja
	}
	if origen == k.Hoja && k.Lleva(p.Source) {
		p.Source, p.SourceSheet = k.Correr(p.Source), k.AHoja
		if k.AHoja == hoja {
			p.SourceSheet = ""
		}
	}
	if !propia || k.Hoja != k.AHoja {
		return
	}
	if p.Range == "" {
		p.Anchor = k.Corrido(p.Anchor)
	} else if k.Lleva(p.Range) {
		p.Anchor, p.Range = k.Correr(p.Anchor), k.Correr(p.Range)
	}
}

// llevarCeldas parte un mapa en lo que se queda y lo que hay donde cae lo cortado, que es el
// mismo si no se cambia de hoja.
func llevarCeldas[T any](s, d map[Celda]T, k formula.Corte, destino formula.Rect, misma bool) (quedan, alli map[Celda]T) {
	en := func(r formula.Rect, c Celda) bool {
		return c.C >= r.C1 && c.C <= r.C2 && c.F >= r.R1 && c.F <= r.R2
	}
	quedan, van := make(map[Celda]T, len(s)), map[Celda]T{}
	for c, x := range s {
		if en(k.Rect, c) {
			van[Celda{C: c.C + k.DC, F: c.F + k.DF}] = x
		} else {
			quedan[c] = x
		}
	}
	alli = quedan
	if !misma {
		alli = maps.Clone(d)
	}
	maps.DeleteFunc(alli, func(c Celda, _ T) bool { return en(destino, c) })
	maps.Copy(alli, van)
	return quedan, alli
}

// llevar lleva los objetos cuyo rango (`de`) cabe en lo cortado. En la misma hoja cada uno
// conserva su puesto: el orden es la prioridad.
func llevar[T any](s, d []T, k formula.Corte, misma bool, de func(T) string, con func(T) T) (quedan, alli []T) {
	if misma {
		return mapear(s, con), mapear(s, con)
	}
	alli = slices.Clone(d)
	for _, x := range s {
		if k.Lleva(de(x)) {
			alli = append(alli, con(x))
		} else {
			quedan = append(quedan, x)
		}
	}
	return quedan, alli
}

// sinRepetidas deja la primera de cada una.
func sinRepetidas(xs []string) []string {
	var out []string
	for _, x := range xs {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

func llevarObjetos(s, d *hojaLibro, k formula.Corte, destino formula.Rect, misma bool) {
	s.condiciones, d.condiciones = llevar(s.condiciones, d.condiciones, k, misma,
		func(x ReglaCond) string { return x.Rango },
		func(x ReglaCond) ReglaCond { x.Rango = k.Corrido(x.Rango); return x })
	s.validaciones, d.validaciones = llevar(s.validaciones, d.validaciones, k, misma,
		func(x Validacion) string { return x.Rango },
		func(x Validacion) Validacion { x.Rango = k.Corrido(x.Rango); return x })
	tablas := s.tablas
	s.tablas, d.tablas = llevar(s.tablas, d.tablas, k, misma,
		func(x TablaFmt) string { return x.Range },
		func(x TablaFmt) TablaFmt { x.Range = k.Corrido(x.Range); return x })
	llevarExternas(s, d, tablas, misma)
	// Lo que tapa una combinada no se ve: donde cae lo cortado no queda ninguna de antes.
	u := fusionDe(destino)
	d.fusiones = slices.DeleteFunc(slices.Clone(d.fusiones), func(m string) bool {
		r, ok := formula.ParseRangeRef(m)
		return ok && tocan(fusionDe(r), u) && (!misma || !k.Rect.Dentro(r))
	})
	s.fusiones, d.fusiones = llevar(s.fusiones, d.fusiones, k, misma, strings.Clone, k.Corrido)
	// Una celda sigue a la vista en la ventana de inspección vaya donde vaya. La que ya se vigilaba
	// donde cae se queda: es la misma, y una sola.
	s.vigiladas, d.vigiladas = llevar(s.vigiladas, d.vigiladas, k, misma, strings.Clone, k.Corrido)
	d.vigiladas = sinRepetidas(d.vigiladas)
	s.minis, d.minis = llevar(s.minis, d.minis, k, misma,
		func(x Minigrafico) string {
			if k.Lleva(x.Range) {
				return x.Cell
			}
			return "" // sus datos se quedan: él también
		},
		func(x Minigrafico) Minigrafico { x.Cell, x.Range = k.Corrido(x.Cell), k.Corrido(x.Range); return x })
	if misma {
		// Los títulos son filas y columnas enteras: solo se mueve el área.
		if p := s.impresion; p != nil && p.Area != "" {
			s.impresion = s.impresionCon(strings.Join(mapear(strings.Split(p.Area, ","), k.Corrido), ","))
		}
	}
}
