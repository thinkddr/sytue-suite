// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

// Unas columnas iguales, como las de `column-count` en CSS: lo que llevan se reparte para que acaben a la
// par, sin partir un cuadro ni dejar solo un renglón de un párrafo.

// ColumnasFlujo son unos bloques en N columnas, separadas por un hueco.
type ColumnasFlujo struct {
	N       int
	Hueco   float64
	Bloques []BloqueCuadro
}

// solos son los renglones de un párrafo que como poco van juntos a cada lado de un corte.
const solos = 2

// columnas maqueta unas. Van enteras, como en la web; las que no caben en una página siguen en otra.
func (r *repartoFlujo) columnas(b *BloqueFlujo, x, ancho float64) {
	q := b.Columnas
	r.d.listas = nil
	r.separar(b.Antes)
	r.despejar()
	paso1 := (ancho + q.Hueco) / float64(q.N)
	c := r.d.colocar(r.d.contenedor(), q.Bloques, x, max(paso1-q.Hueco, 1))
	cortes := c.cortes(r.util(r.en))
	for desde := 0; desde < len(c.pasos); {
		fines, alto := c.repartir(cortes, desde, q.N, r.util(r.en))
		r.parrafo(r.d.enColumnas(&c, desde, fines, paso1, alto), &BloqueFlujo{Entero: true})
		desde = fines[len(fines)-1]
	}
	r.margen = b.Despues
}

// cortes son los pasos delante de los que se puede pasar a otra columna, y el final. Lo que cabe en ese
// alto y no se parte es un cuadro de texto.
func (c *colocado) cortes(cabe float64) []int {
	var out []int
	fondo := 0.0 // hasta dónde llegan los cuadros y lo que flota desde los de encima
	for i := 0; i < len(c.pasos); {
		fin := i + 1
		for fin < len(c.pasos) && !c.pasos[fin].nuevo {
			fin++
		}
		for k := i; k < fin; k++ {
			p := &c.pasos[k]
			dentro := k > i && (k-i < solos || fin-k < solos)
			pegado := k == i && k > 0 && c.pasos[k-1].pegado
			if k > 0 && !dentro && !pegado && fondo <= p.y+solape {
				out = append(out, k)
			}
			fondo = max(fondo, p.y+max(p.alto, p.cuelga))
			for _, m := range p.marcos {
				if u := &c.pasos[k+m.n-1]; m.entero && c.mide(k, k+m.n) <= cabe {
					fondo = max(fondo, u.y+u.alto+u.debajo)
				}
			}
		}
		i = fin
	}
	return append(out, len(c.pasos))
}

// llenar reparte desde ese paso en n columnas de ese alto: el final de cada una.
func (c *colocado) llenar(cortes []int, desde, n int, alto float64) []int {
	fines := make([]int, 0, n)
	k := 0
	for len(fines) < n && desde < len(c.pasos) {
		fin := 0
		for ; k < len(cortes); k++ {
			if cortes[k] <= desde {
				continue
			}
			if fin > 0 && c.mide(desde, cortes[k]) > alto {
				break
			}
			fin = cortes[k]
		}
		fines, desde = append(fines, fin), fin
	}
	return fines
}

// mide es el alto de unos pasos seguidos, sin el margen que los separa de los de encima.
func (c *colocado) mide(desde, hasta int) float64 {
	fondo := 0.0
	for _, p := range c.pasos[desde:hasta] {
		fondo = max(fondo, p.y+max(p.alto, p.cuelga)+p.debajo)
	}
	return fondo - c.arribaDe(desde)
}

// arribaDe es el borde de arriba de un paso con los de sus recuadros. El primero guarda su margen.
func (c *colocado) arribaDe(i int) float64 {
	if i == 0 {
		return 0
	}
	y := c.pasos[i].y
	for _, m := range c.pasos[i].marcos {
		y = min(y, c.pasos[i].y-m.antes)
	}
	return y
}

// repartir elige el alto de las columnas: el menor con el que cabe lo que queda o, si no cabe, el que hay.
func (c *colocado) repartir(cortes []int, desde, n int, hay float64) (fines []int, alto float64) {
	fines = c.llenar(cortes, desde, n, hay)
	if fines[len(fines)-1] == len(c.pasos) {
		poco, mucho := 0.0, hay
		for mucho-poco > 0.1 {
			medio := (poco + mucho) / 2
			if f := c.llenar(cortes, desde, n, medio); f[len(f)-1] == len(c.pasos) {
				fines, mucho = f, medio
			} else {
				poco = medio
			}
		}
	}
	for _, fin := range fines {
		alto = max(alto, c.mide(desde, fin))
		desde = fin
	}
	return fines, alto
}

// enColumnas pone los pasos en sus columnas, que empiezan cada tanto. Es un solo paso: no se parte.
func (d *Doc) enColumnas(c *colocado, desde int, fines []int, cada, alto float64) colocado {
	out := paso{alto: alto, nuevo: true}
	for k, i := 0, desde; k < len(fines); k++ {
		y := c.arribaDe(i)
		for ; i < fines[k]; i++ {
			p := &c.pasos[i]
			out.notas = append(out.notas, p.notas...)
			for _, b := range p.bases {
				out.bases = append(out.bases, baseLinea{baja: p.y - y + b.baja, columna: cada * float64(k)})
			}
		}
	}
	out.pinta = func(arriba float64) {
		i := desde
		for k, fin := range fines {
			y := arriba + c.arribaDe(i)
			d.Grupo(Grupo{Matriz: Matriz{1, 0, 0, 1, cada * float64(k), 0}, Opacidad: 1}, func() { c.pintarDe(y, i, fin) })
			i = fin
		}
	}
	return colocado{alto: alto, pasos: []paso{out}}
}
