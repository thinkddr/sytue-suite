// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Reutilizar diapositivas de otra presentación
//
// Es `slides/reutilizar.ts`, que cuenta las reglas; los casos (`diapos-reutilizar.json`) son los
// mismos que recorre la web. Todo entra con ids nuevos; las notas, la transición y las
// animaciones van con las diapositivas; las secciones, si se piden; los comentarios no van en el
// contenido (comentarios.go), y la protección se queda en la otra. «Conservar el tema de origen» escribe en ellas lo que daba aquel tema y trae
// su patrón y su disposición como una disposición más.

// opcionesReutilizar es `OpcionesReutilizar`.
type opcionesReutilizar struct {
	tras      int
	conservar bool
	titulo    string
	nuevoID   func() string
	// secciones trae las suyas: es el nombre de la que toman las que no están en ninguna.
	secciones string
	// serie son las disposiciones de una presentación que no lleva las suyas.
	serie func() []Diseno
}

const (
	// letraDocumento es la de los documentos que no eligen otra.
	letraDocumento = "Figtree"
	maxDecor       = 200
	maxLineas      = 100
)

var (
	reTrozoHTML = regexp.MustCompile(`<[^>]*>|[^<]+`)
	reDeBloque  = regexp.MustCompile(`(?i)^</?(?:p|h[1-6]|li|ul|ol|div|blockquote|pre|table|thead|tbody|tfoot|tr|td|th|colgroup|col|caption|figure|figcaption|hr)\b`)
	reAbreSalto = regexp.MustCompile(`(?i)^<br\b`)
)

// conEstilo pone un estilo al texto de cada párrafo; el que ya diga el suyo, manda.
func conEstilo(html, estilo string) string {
	if estilo == "" {
		return html
	}
	var out strings.Builder
	dentro := false
	for _, x := range reTrozoHTML.FindAllString(html, -1) {
		switch {
		case reDeBloque.MatchString(x):
			if dentro {
				out.WriteString("</span>")
			}
			dentro = false
		case !dentro && strings.TrimSpace(x) != "" && !reAbreSalto.MatchString(x):
			out.WriteString(`<span style="` + estilo + `">`)
			dentro = true
		}
		out.WriteString(x)
	}
	if dentro {
		out.WriteString("</span>")
	}
	return out.String()
}

// conLetraDe escribe en la caja lo que falta para que se lea con `d` como se leía con `o`.
func conLetraDe(c Caja, o, d Visuales) Caja {
	if !seEscribe(c) || c.HTML == "" {
		return c
	}
	var css []string
	if a, b := hexDe(tintaDe(c, o.Tinta)), hexDe(tintaDe(c, d.Tinta)); a != b {
		css = append(css, "color:"+a)
	}
	if a, b := cmp.Or(o.Familia, letraDocumento), cmp.Or(d.Familia, letraDocumento); a != b {
		css = append(css, "font-family:"+a)
	}
	c.HTML = conEstilo(c.HTML, strings.Join(css, ";"))
	return c
}

// disenosO son las disposiciones de la presentación o, si no lleva, las de serie.
func (m *Modelo) disenosO(serie func() []Diseno) []Diseno {
	if m.Patron != nil && m.Patron.Disenos != nil {
		return m.Patron.Disenos
	}
	return serie()
}

func (m *Modelo) cajasDelPatron() []Caja {
	if m.Patron == nil {
		return nil
	}
	return m.Patron.Cajas
}

// conIDs es la misma disposición con ids de `id` en lo que lleva.
func (d Diseno) conIDs(id func() string) Diseno {
	d.Cajas, d.Decor, d.Conectores = slices.Clone(d.Cajas), slices.Clone(d.Decor), slices.Clone(d.Conectores)
	for i := range d.Cajas {
		d.Cajas[i].ID = id()
	}
	for i := range d.Decor {
		d.Decor[i].ID = id()
	}
	for i := range d.Conectores {
		d.Conectores[i].ID = id()
	}
	return d
}

// firma es la disposición sin sus ids, para saber si ya está.
func (d Diseno) firma() string {
	d = d.conIDs(func() string { return "" })
	d.ID = ""
	b, _ := json.Marshal(d) //nolint:errchkjson // son cadenas, números y JSON ya leído
	return string(b)
}

// reutilizar son las diapositivas y el patrón de `destino` con las `indices` de `origen` (en el
// orden de allí) detrás de la `tras`, y en cuál se ha convertido cada una. No toca ninguna de las
// dos.
func reutilizar(destino, origen *Modelo, indices []int, op opcionesReutilizar) ([]Diapo, *Patron, map[string]string) {
	elegidas := slices.DeleteFunc(slices.Clone(indices), func(i int) bool { return !origen.valida(i) })
	slices.Sort(elegidas)
	elegidas = slices.Compact(elegidas)
	pos := min(max(op.tras+1, 0), len(destino.Diapos))
	suyas, deAqui := origen.disenosO(op.serie), destino.disenosO(op.serie)
	disenos := slices.Clone(deAqui)
	nuevas := make([]Diapo, 0, len(elegidas))
	ids := make(map[string]string, len(elegidas))
	secciones, anterior := origen.Secciones(), -1
	for _, i := range elegidas {
		s := origen.Diapos[i]
		nueva := copiaDeOtra(s, elegidas, pos, op.nuevoID)
		var suya *Diseno
		if k := slices.IndexFunc(suyas, func(d Diseno) bool { return d.ID == s.Diseno }); s.Diseno != "" && k >= 0 {
			suya = &suyas[k]
			if k := slices.IndexFunc(deAqui, func(d Diseno) bool { return d.Nombre == suya.Nombre }); k >= 0 {
				nueva.Diseno = deAqui[k].ID
			}
		}
		if op.conservar {
			nueva, disenos = conAspectoDe(origen, i, destino, nueva, suya, disenos, op)
		}
		if k := indiceSeccion(secciones, i); op.secciones != "" && k != anterior {
			nueva.Seccion, anterior = cmp.Or(secciones[k].Nombre, op.secciones), k
		}
		ids[s.ID] = nueva.ID
		nuevas = append(nuevas, nueva)
	}
	patron := destino.Patron
	if len(disenos) != len(deAqui) {
		patron = &Patron{Cajas: append([]Caja{}, destino.cajasDelPatron()...), Disenos: disenos}
	}
	return insertarConSecciones(destino.Diapos, pos, nuevas, op.secciones), patron, ids
}

// indiceSeccion es en cuál de esas secciones está la diapositiva `i`; -1 si no hay.
func indiceSeccion(ss []Seccion, i int) int {
	k := len(ss) - 1
	for k >= 0 && ss[k].Desde > i {
		k--
	}
	return k
}

// conAspectoDe es `nueva` como se veía la `i` de `origen`: escribe en ella lo que da aquel tema y
// deja en `disenos` lo que llevaba detrás, con los marcadores de `suya`.
func conAspectoDe(origen *Modelo, i int, destino *Modelo, nueva Diapo, suya *Diseno, disenos []Diseno, op opcionesReutilizar) (Diapo, []Diseno) {
	si, sola := true, *destino
	sola.Diapos = nil
	s, antes, deTema := origen.Diapos[i], origen.Visuales(i), sola.Visuales(-1)
	if (s.Fondo == "" || s.Fondo == "transparent") && antes.Fondo != deTema.Fondo {
		nueva.Fondo = hexDe(antes.Fondo)
	}
	sola.Diapos = []Diapo{nueva}
	ahora := sola.Visuales(0)
	for k, c := range nueva.Cajas {
		nueva.Cajas[k] = conLetraDe(c, antes, ahora)
	}
	decor, lineas := detrasDe(origen, i)
	if len(decor) == 0 && len(lineas) == 0 {
		// No llevaba nada detrás: que tampoco lo lleve aquí.
		if len(sola.cajasPatron(0)) > 0 || len(sola.ConectoresDiseno(0)) > 0 {
			nueva.SinPatron = &si
		}
		return nueva, disenos
	}
	for k, c := range decor {
		decor[k] = conLetraDe(c, antes, ahora)
	}
	propia := Diseno{Nombre: op.titulo, Cajas: []Caja{}, Decor: decor, Conectores: lineas, SinPatron: true}
	if suya != nil {
		propia.Nombre, propia.Cajas = cmp.Or(suya.Nombre, op.titulo), suya.Cajas
	}
	propia.Nombre = recortarNombre(propia.Nombre)
	firma := propia.firma()
	switch k := slices.IndexFunc(disenos, func(d Diseno) bool { return d.firma() == firma }); {
	case k >= 0:
		nueva.Diseno = disenos[k].ID
	case len(disenos) >= MaxDisenos:
		// Sin sitio para otra disposición, lo de detrás entra como cajas de la diapositiva.
		for k := range decor {
			decor[k].ID = op.nuevoID()
		}
		nueva.Cajas, nueva.SinPatron, nueva.Diseno = append(decor, nueva.Cajas...), &si, ""
	default:
		propia.ID = idDeDiseno(disenos)
		disenos = append(disenos, propia.conIDs(op.nuevoID))
		nueva.Diseno = propia.ID
	}
	return nueva, disenos
}

// copiaDeOtra es la diapositiva con ids nuevos, sin su sección ni su disposición. Un enlace a otra
// diapositiva la sigue si está entre las elegidas, que entran desde `pos`; si no, se quita.
func copiaDeOtra(s Diapo, elegidas []int, pos int, id func() string) Diapo {
	d := s
	ids, grupos := map[string]string{}, map[string]string{}
	d.Cajas = make([]Caja, len(s.Cajas))
	for k, c := range s.Cajas {
		nuevo := id()
		ids[c.ID] = nuevo
		c.ID = nuevo
		if c.Grupo != "" {
			if grupos[c.Grupo] == "" {
				grupos[c.Grupo] = id()
			}
			c.Grupo = grupos[c.Grupo]
		}
		var n int
		if len(c.Accion) > 0 && json.Unmarshal(c.Accion, &n) == nil {
			c.Accion = nil
			if a := slices.Index(elegidas, n-1); a >= 0 {
				c.Accion = json.RawMessage(strconv.Itoa(pos + a + 1))
			}
		}
		d.Cajas[k] = c
	}
	d.ID, d.Seccion, d.Diseno = id(), "", ""
	d.Conectores = nil
	for _, c := range s.Conectores {
		c.Desde, c.Hasta = remapear(c.Desde, ids), remapear(c.Hasta, ids)
		c.ID = id()
		d.Conectores = append(d.Conectores, c)
	}
	return d
}

// detrasDe es lo que se pinta detrás de la diapositiva `i`, con los campos {n} y {total} sin
// sustituir: lo del patrón, lo de su disposición y sus líneas.
func detrasDe(m *Modelo, i int) ([]Caja, []Conector) {
	if s := m.Diapos[i].SinPatron; s != nil && *s {
		return nil, nil
	}
	var cajas []Caja
	d := m.disenoDe(i)
	if d == nil || !d.SinPatron {
		cajas = slices.Clone(m.cajasDelPatron())
	}
	if d == nil {
		return cajas, nil
	}
	cajas = append(cajas, d.Decor...)
	return cajas[:min(len(cajas), maxDecor)], d.Conectores[:min(len(d.Conectores), maxLineas)]
}

// idDeDiseno es `nextLayoutId`.
func idDeDiseno(ds []Diseno) string {
	for n := 1; ; n++ {
		id := fmt.Sprintf("diseno-%d", n)
		if !slices.ContainsFunc(ds, func(d Diseno) bool { return d.ID == id }) {
			return id
		}
	}
}

// errSinDiapositivas: lo que se ha leído no es una presentación.
var errSinDiapositivas = errors.New("diapos: no hay diapositivas que reutilizar")

// leerOtra lee la presentación de la que se cogen diapositivas.
func leerOtra(contenido string) (*Modelo, error) {
	m, err := Leer([]byte(contenido))
	if err != nil {
		return nil, err
	}
	if len(m.Diapos) == 0 {
		return nil, errSinDiapositivas
	}
	return m, nil
}

// insertarReutilizadas inserta diapositivas de otra presentación detrás de la activa y dice en cuál
// se ha convertido cada una; nil si no caben en un guardado, que además lo dice.
func (e *Editor) insertarReutilizadas(o *Modelo, titulo string, indices []int, conservar, secciones bool) map[string]string {
	op := opcionesReutilizar{
		tras: e.activa, conservar: conservar, titulo: titulo, nuevoID: uuid,
		serie: func() []Diseno { return (&Modelo{}).Disenos(e.t) },
	}
	if secciones {
		op.secciones = e.t("slides.section.default")
	}
	nuevo := *e.m
	var ids map[string]string
	nuevo.Diapos, nuevo.Patron, ids = reutilizar(e.m, o, indices, op)
	if !nuevo.cabe() {
		e.avisar("slides.reuse.failed", "slides.msg.dupeFailed.detail")
		return nil
	}
	if len(ids) > 0 {
		e.cambiar(func() {
			e.m.Diapos, e.m.Patron = nuevo.Diapos, nuevo.Patron
			e.activa++
		}, true)
	}
	return ids
}

// traerComentarios lleva los hilos de las diapositivas insertadas a las de aquí.
func (e *Editor) traerComentarios(de []api.DocComment, ids map[string]string) {
	cs := comentariosParaLlevar(de, ids, func(id string) string { return e.rotuloDiapo(e.m.indiceDe(id) + 1) })
	if len(cs) == 0 {
		return
	}
	e.lanzar()(func() {
		ctx, cancelar := context.WithTimeout(context.Background(), time.Minute)
		defer cancelar()
		err := e.Otras.Traer(ctx, cs)
		fyne.Do(func() {
			if err != nil {
				slog.Warn("diapos: no se pudieron traer los comentarios", "error", err)
				e.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, e.t("slides.reuse.commentsFailed"), ""))
			}
			if e.Otras.AlTraer != nil {
				e.Otras.AlTraer()
			}
		})
	})
}

// otras son las presentaciones de la persona de las que coger diapositivas, sin la abierta.
func (a *App) otras(ab *abierta) *OtrasPresentaciones {
	svc := a.Slides
	docs := svc.Docs()
	return &OtrasPresentaciones{
		Listar: func(ctx context.Context, q, cursor string) (api.PaginaSuite, error) {
			ds, mas, err := docs.List(ctx, api.DocsFilter{Kind: api.DocSlides, Query: q, Cursor: cursor})
			out := api.PaginaSuite{Cursor: mas}
			for _, d := range ds {
				if d.ID != ab.id {
					// Una fila sin URL no se puede elegir.
					out.Elegibles = append(out.Elegibles, api.Elegible{ID: d.ID, Nombre: d.Title, URL: d.ID})
				}
			}
			return out, err
		},
		Leer: func(ctx context.Context, id string) (string, error) {
			c, err := svc.Content(ctx, id)
			return c.Modelo, err
		},
		Medios:      func(id string) *Medios { return mediosDelDocumento(docs, id) },
		Comentarios: func(ctx context.Context, id string) ([]api.DocComment, error) { return docs.Comments(ctx, id, false) },
		Traer: func(ctx context.Context, cs []api.ImportadoComentario) error {
			_, err := docs.ImportComments(ctx, ab.id, cs)
			return err
		},
		AlTraer: func() {
			if ab.comentarios != nil {
				ab.comentarios.Recargar()
			}
		},
	}
}
