// SPDX-License-Identifier: Apache-2.0
package bases

import (
	"cmp"
	"encoding/json"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Un valor indefinido se mantiene separado del cero hasta la presentación.
// Las filas de cada grupo conservan el orden de la vista, incluso con paginación.
type planAnalisis struct {
	x, y, grupo                               api.BasesField
	tramo, medida, orden, modo, filtro, busca string
	meta, paso, percentil                     float64
	limite                                    int
}

type filaAnalisis struct {
	nombre           string
	n                int
	valor, resultado float64
}

func sumaSerie(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}

func mediaSerie(xs []float64) float64 { return sumaSerie(xs) / float64(len(xs)) }

func percentil(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	i := float64(len(xs)-1) * p / 100
	a, b := xs[int(i)], xs[int(math.Ceil(i))]
	return a + (b-a)*(i-math.Floor(i))
}

func limitesSerie(xs []float64) (float64, float64, float64) {
	a, b := percentil(xs, 25), percentil(xs, 75)
	iqr := b - a
	return iqr, a - 1.5*iqr, b + 1.5*iqr
}

func estadistico(m string, xs []float64, meta, p float64) float64 {
	n := len(xs)
	switch m {
	case "positive", "negative", "zero", "above", "below", "rate":
		return contarSerie(m, xs, meta)
	}
	if n == 0 {
		return math.NaN()
	}
	switch m {
	case "sum":
		return sumaSerie(xs)
	case "avg":
		return mediaSerie(xs)
	case "min":
		return slices.Min(xs)
	case "max":
		return slices.Max(xs)
	case "first":
		return xs[0]
	case "last":
		return xs[n-1]
	case "change":
		return xs[n-1] - xs[0]
	case "growth":
		return 100 * (xs[n-1] - xs[0]) / math.Abs(xs[0])
	case "variance", "sd", "cv", "sem", "rms", "abs":
		return dispersionSerie(m, xs)
	default:
		return cuantilesSerie(m, xs, p)
	}
}

func contarSerie(m string, xs []float64, meta float64) float64 {
	var k float64
	for _, x := range xs {
		if m == "zero" && x == 0 || m == "positive" && x > 0 || m == "negative" && x < 0 || m == "below" && x < meta || (m == "above" || m == "rate") && x >= meta {
			k++
		}
	}
	if m == "rate" {
		return 100 * k / float64(len(xs))
	}
	return k
}

func dispersionSerie(m string, xs []float64) float64 {
	n := len(xs)
	prom := mediaSerie(xs)
	var varianza, rms, abs float64
	for _, x := range xs {
		varianza += (x - prom) * (x - prom)
		rms += x * x
		abs += math.Abs(x)
	}
	varianza /= float64(n)
	switch m {
	case "variance":
		return varianza
	case "sd":
		return math.Sqrt(varianza)
	case "cv":
		return 100 * math.Sqrt(varianza) / math.Abs(prom)
	case "sem":
		return math.Sqrt(varianza / float64(n))
	case "rms":
		return math.Sqrt(rms / float64(n))
	case "abs":
		return abs
	}
	return math.NaN()
}

func cuantilesSerie(m string, xs []float64, p float64) float64 {
	n := len(xs)
	s := slices.Clone(xs)
	slices.Sort(s)
	iqr, menor, mayor := limitesSerie(s)
	switch m {
	case "median":
		return percentil(s, 50)
	case "mode":
		moda, veces, racha := math.NaN(), 1, 1
		for i := 1; i < n; i++ {
			if s[i] == s[i-1] {
				racha++
			} else {
				racha = 1
			}
			if racha > veces {
				veces, moda = racha, s[i]
			}
		}
		return moda
	case "range":
		return s[n-1] - s[0]
	case "mad":
		med := percentil(s, 50)
		for i, x := range s {
			s[i] = math.Abs(x - med)
		}
		slices.Sort(s)
		return percentil(s, 50)
	case "iqr":
		return iqr
	case "percentile":
		return percentil(s, p)
	case "outliers":
		var k float64
		for _, x := range xs {
			if x < menor || x > mayor {
				k++
			}
		}
		return k
	case "trimmed":
		return mediaSerie(s[n/10 : n-n/10])
	}
	return math.NaN()
}

func parejas(m string, xs, ys []float64) float64 {
	if len(xs) == 0 || len(xs) != len(ys) {
		return math.NaN()
	}
	x, y, n := mediaSerie(xs), mediaSerie(ys), float64(len(xs))
	var vx, vy, cov, prod, mae, mse float64
	for i, a := range xs {
		b := ys[i]
		vx += (a - x) * (a - x)
		vy += (b - y) * (b - y)
		cov += (a - x) * (b - y)
		prod += a * b
		mae += math.Abs(a - b)
		mse += (a - b) * (a - b)
	}
	vx /= n
	vy /= n
	cov /= n
	switch m {
	case "corr":
		return cov / math.Sqrt(vx*vy)
	case "r2":
		return cov * cov / (vx * vy)
	case "cov":
		return cov
	case "slope":
		return cov / vx
	case "intercept":
		return y - x*(cov/vx)
	case "weighted":
		if slices.Min(ys) < 0 {
			return math.NaN()
		}
		return prod / sumaSerie(ys)
	case "product":
		return prod
	case "ratio":
		return sumaSerie(xs) / sumaSerie(ys)
	case "diff":
		return sumaSerie(xs) - sumaSerie(ys)
	case "mae":
		return mae / n
	case "rmse":
		return math.Sqrt(mse / n)
	}
	return math.NaN()
}

func datoAnalisis(r api.BasesRecord, c api.BasesField) any {
	switch c.Kind {
	case api.BasesKindAttachment:
		nombres := make([]string, 0, len(r.Attachments[c.ID]))
		for _, a := range r.Attachments[c.ID] {
			nombres = append(nombres, a.Name)
		}
		return nombres
	case api.BasesKindLink:
		return r.Links[c.ID]
	case api.BasesKindMultiselect:
		return copiatabla.Cadenas(r.Data[c.ID])
	}
	return r.Data[c.ID]
}

func presenteAnalisis(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case []string:
		return len(x) > 0
	default:
		return true
	}
}

func (p planAnalisis) medir(rs []api.BasesRecord) float64 {
	if p.medida == "count" {
		return float64(len(rs))
	}
	var xs, px, py []float64
	var llenas float64
	distintos := map[string]bool{}
	for _, r := range rs {
		v := datoAnalisis(r, p.x)
		if !presenteAnalisis(v) {
			continue
		}
		llenas++
		switch p.medida {
		case "distinct", "unique", "repeat":
			if lista, ok := v.([]string); ok {
				copia := slices.Clone(lista)
				slices.Sort(copia)
				v = copia
			}
			k, _ := json.Marshal(v)
			distintos[string(k)] = true
		default:
			if x, ok := v.(float64); ok {
				xs = append(xs, x)
				if y, ok := r.Data[p.y.ID].(float64); ok {
					px = append(px, x)
					py = append(py, y)
				}
			}
		}
	}
	d := float64(len(distintos))
	switch p.medida {
	case "filled":
		return llenas
	case "empty":
		return float64(len(rs)) - llenas
	case "coverage":
		return 100 * llenas / float64(len(rs))
	case "distinct":
		return d
	case "unique":
		return 100 * d / llenas
	case "repeat":
		return llenas - d
	case "corr", "r2", "cov", "slope", "intercept", "weighted", "product", "ratio", "diff", "mae", "rmse":
		return parejas(p.medida, px, py)
	default:
		return estadistico(p.medida, xs, p.meta, p.percentil)
	}
}

func (p planAnalisis) claves(r api.BasesRecord, t func(string, ...i18n.Vars) string) []string {
	if p.grupo.ID == "" {
		return []string{t("report.total")}
	}
	v := datoAnalisis(r, p.grupo)
	switch a := v.(type) {
	case []string:
		return a
	case bool:
		if a {
			return []string{t("view.checked")}
		}
		return []string{t("view.unchecked")}
	case nil:
		return nil
	}
	s := textoDeValor(v)
	if s == "" {
		return nil
	}
	switch p.tramo {
	case "month":
		s = s[:min(7, len(s))]
	case "year":
		s = s[:min(4, len(s))]
	case "quarter":
		if len(s) >= 7 {
			m, _ := strconv.Atoi(s[5:7])
			s = s[:4] + " · " + t("report.quarter", i18n.Vars{"n": (m + 2) / 3})
		}
	case "bins":
		if x, ok := v.(float64); ok {
			a := math.Floor(x/p.paso) * p.paso
			s = "[" + textoDeValor(a) + ", " + textoDeValor(a+p.paso) + ")"
		}
	case "length":
		s = strconv.Itoa(len([]rune(s)))
	case "prefix":
		runes := []rune(s)
		s = string(runes[:min(int(p.paso), len(runes))])
	case "domain":
		s = strings.ToLower(s[strings.LastIndex(s, "@")+1:])
	case "host":
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = strings.ToLower(u.Hostname())
		}
	}
	return []string{s}
}

func validoAnalisis(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func (p planAnalisis) agrupar(rs []api.BasesRecord, t func(string, ...i18n.Vars) string) []filaAnalisis {
	var orden []string
	grupos := map[string][]api.BasesRecord{}
	for _, r := range rs {
		keys := p.claves(r, t)
		if len(keys) == 0 {
			keys = []string{""}
		}
		vistos := map[string]bool{}
		for _, k := range keys {
			if vistos[k] {
				continue
			}
			vistos[k] = true
			if _, ok := grupos[k]; !ok {
				orden = append(orden, k)
			}
			grupos[k] = append(grupos[k], r)
		}
	}
	out := make([]filaAnalisis, 0, len(orden))
	for _, k := range orden {
		n := p.medir(grupos[k])
		if !validoAnalisis(n) {
			n = math.NaN()
		}
		nombre := k
		if k == "" {
			nombre = t("board.noValue")
		}
		out = append(out, filaAnalisis{nombre, len(grupos[k]), n, math.NaN()})
	}
	return out
}

func (p planAnalisis) presentar(grupos []filaAnalisis) []filaAnalisis {
	filas := make([]filaAnalisis, 0, len(grupos))
	var xs []float64
	q := buscar.Plegar(strings.TrimSpace(p.busca))
	for _, g := range grupos {
		if q != "" && !strings.Contains(buscar.Plegar(g.nombre), q) {
			continue
		}
		filas = append(filas, g)
		if validoAnalisis(g.valor) {
			xs = append(xs, g.valor)
		}
	}
	slices.Sort(xs)
	_, menor, mayor := limitesSerie(xs)
	prom := mediaSerie(xs)
	filas = slices.DeleteFunc(filas, func(g filaAnalisis) bool {
		x := g.valor
		switch p.filtro {
		case "empty":
			return validoAnalisis(x)
		case "filled":
			return !validoAnalisis(x)
		case "repeat":
			return g.n <= 1
		case "single":
			return g.n != 1
		case "gt":
			return !(x > p.meta)
		case "lt":
			return !(x < p.meta)
		case "eq":
			return x != p.meta
		case "mean":
			return !(x > prom)
		case "low":
			return !(x < prom)
		case "outliers":
			return !(x < menor || x > mayor)
		}
		return false
	})
	p.ordenar(filas)
	xs = xs[:0]
	for _, g := range filas {
		if validoAnalisis(g.valor) {
			xs = append(xs, g.valor)
		}
	}
	if len(xs) > 0 {
		p.transformar(filas, xs)
	}
	if p.limite > 0 {
		filas = filas[:min(len(filas), p.limite)]
	}
	return filas
}

func (p planAnalisis) ordenar(filas []filaAnalisis) {
	slices.SortStableFunc(filas, func(a, b filaAnalisis) int {
		switch p.orden {
		case "az", "za":
			if p.orden == "za" {
				a, b = b, a
			}
			return cmp.Compare(buscar.Plegar(a.nombre), buscar.Plegar(b.nombre))
		case "asc", "desc":
			if !validoAnalisis(a.valor) {
				if !validoAnalisis(b.valor) {
					return 0
				}
				return 1
			}
			if !validoAnalisis(b.valor) {
				return -1
			}
			if p.orden == "desc" {
				return cmp.Compare(b.valor, a.valor)
			}
			return cmp.Compare(a.valor, b.valor)
		case "size":
			return b.n - a.n
		}
		return 0
	})
}

type referenciaSerie struct {
	total, avg, primero, sd, minimo, maximo, acum float64
	rangos                                        map[float64]int
}

func (p planAnalisis) transformar(filas []filaAnalisis, xs []float64) {
	ref := referenciaSerie{total: sumaSerie(xs), avg: mediaSerie(xs), primero: xs[0]}
	if p.modo == "z" {
		ref.sd = estadistico("sd", xs, 0, 0)
	}
	if p.modo == "rank" || p.modo == "normalize" {
		slices.Sort(xs)
		ref.minimo, ref.maximo = xs[0], xs[len(xs)-1]
		ref.rangos = make(map[float64]int, len(xs))
		for i, x := range xs {
			ref.rangos[x] = len(xs) - i
		}
	}
	for i, g := range filas {
		if !validoAnalisis(g.valor) {
			continue
		}
		ref.acum += g.valor
		z := p.transformado(filas, i, &ref)
		if validoAnalisis(z) {
			filas[i].resultado = z
		}
	}
}

func (p planAnalisis) transformado(filas []filaAnalisis, i int, r *referenciaSerie) float64 {
	x := filas[i].valor
	previo := math.NaN()
	if i > 0 {
		previo = filas[i-1].valor
	}
	z := x
	switch p.modo {
	case "share":
		z = 100 * x / r.total
	case "running":
		z = r.acum
	case "pareto":
		z = 100 * r.acum / r.total
	case "delta":
		z = x - previo
	case "relative":
		z = 100 * (x - previo) / math.Abs(previo)
	case "moving":
		z = mediaMovil(filas[max(0, i-2) : i+1])
	case "rank":
		z = float64(r.rangos[x])
	case "z":
		z = (x - r.avg) / r.sd
	case "index":
		z = 100 * x / r.primero
	case "target":
		z = x - p.meta
	case "attain":
		z = 100 * x / p.meta
	case "center":
		z = x - r.avg
	case "normalize":
		z = 100 * (x - r.minimo) / (r.maximo - r.minimo)
	case "abs":
		z = math.Abs(x)
	}
	return z
}

func mediaMovil(filas []filaAnalisis) float64 {
	var total, n float64
	for _, f := range filas {
		if validoAnalisis(f.valor) {
			total += f.valor
			n++
		}
	}
	return total / n
}
