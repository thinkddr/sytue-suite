// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/dominio"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// # Lo leído, guardado por revisión
//
// Leer registros era leer el catálogo entero del motor y descodificar cada registro, cada
// campo y cada ficha de adjunto (mundo) en cada página, cada búsqueda y al preparar cada
// escritura, así que todo crecía con la base entera: con 20.000 registros, la página
// siguiente costaba 434 ms, buscar 561 y escribir una celda 417 (la prueba de carga del
// almacén, carga_test.go).
//
// Como en Calendar y Contacts, el repositorio guarda lo descodificado con la revisión del
// catálogo de la que salió (records.PorRevision), que sube con cada cabeza nueva:
//
//   - Mientras la revisión no cambie, se usa lo guardado sin leer nada.
//   - Tras una escritura propia de un registro o un campo que el motor confirma como el
//     único cambio (records.Repository.PublishedSince), lo de la revisión nueva es lo de
//     antes con esa fila. Se apunta encima sin copiar nada (pendientes) y se aplica de una
//     vez la próxima vez que alguien lee: importar un CSV fila a fila no copia todos los
//     registros en cada fila.
//   - Si la revisión cambió por otra cosa (otro repositorio sobre el mismo almacén, el
//     «Traer» del Hub, otro dispositivo), o lo escrito fue un adjunto, se relee.
//
// Sobre filas (filas.go) es lo mismo con la revisión del almacén de filas, que confirma
// sola que una escritura propia es el único cambio: solo sube en uno si nadie más
// escribió entre medias.
//
// De cada tabla se guardan además sus registros ya completos y pasados al dominio
// (tablas), que solo dependen de lo leído: una página, una vista o una búsqueda solo
// filtran y ordenan.
//
// Lo guardado no se modifica nunca: lo comparten todas las lecturas, y los registros que
// salen del repositorio son copias (copiarRegistro).

// foto es lo leído del catálogo en una revisión.
type foto struct {
	mundo  mundo
	campos []api.BasesField // los vivos, por su posición (ordenarCampos)
	// pendientes son las escrituras propias de después de leerlo, la última primero.
	pendientes *pendiente
	// tablas son los registros de cada tabla hechos de mundo; los comparten las fotos
	// con el mismo mundo.
	tablas *tablas
}

// tablas guarda, la primera vez que se lee cada tabla, sus registros.
type tablas struct {
	mu  sync.Mutex
	por map[string]*tablaLeida
}

// tablaLeida son los registros de una tabla como los lee la pantalla (completos: con
// sus fórmulas, sus adjuntos y sin enlaces rotos) y como los filtra y ordena el dominio.
type tablaLeida struct {
	registros []dominio.Registro
	completos map[string]api.BasesRecord
	// textos es el texto buscable de cada registro (dominio.TextoBuscable), plegado la
	// primera vez que se busca.
	plegar sync.Once
	textos []string
}

// candidatos son los registros que pueden casar con la búsqueda: todos si no hay, y si
// la hay, los que tienen su aguja en el texto buscable. Los demás no la cumplen, así que
// FiltrarYOrdenar da con estos lo mismo que con todos, sin plegar cada valor cada vez.
func (t *tablaLeida) candidatos(busqueda string) []dominio.Registro {
	if strings.TrimSpace(busqueda) == "" {
		return t.registros
	}
	t.plegar.Do(func() {
		t.textos = make([]string, len(t.registros))
		for i, r := range t.registros {
			t.textos[i] = dominio.TextoBuscable(r)
		}
	})
	aguja := dominio.AgujaDe(busqueda)
	var out []dominio.Registro
	for i, r := range t.registros {
		if strings.Contains(t.textos[i], aguja) {
			out = append(out, r)
		}
	}
	return out
}

func fotoDe(m mundo, campos []api.BasesField) foto {
	return foto{mundo: m, campos: campos, tablas: &tablas{por: map[string]*tablaLeida{}}}
}

// tabla son los registros de la tabla, hechos ahora si es la primera vez.
func (f foto) tabla(id string) *tablaLeida {
	f.tablas.mu.Lock()
	defer f.tablas.mu.Unlock()
	if t, ok := f.tablas.por[id]; ok {
		return t
	}
	t := &tablaLeida{completos: map[string]api.BasesRecord{}}
	for _, rec := range f.mundo.registros {
		if rec.TableID != id {
			continue
		}
		c := f.mundo.completo(rec)
		t.completos[c.ID] = c
		t.registros = append(t.registros, registroDe(c))
	}
	f.tablas.por[id] = t
	return t
}

// camposDe son los campos vivos de la tabla, por su posición, copiados.
func (f foto) camposDe(tabla string) []api.BasesField {
	// Ya van por su posición: los de una tabla, también.
	var out []api.BasesField
	for _, c := range f.campos {
		if c.TableID == tabla {
			c.Choices = slices.Clone(c.Choices)
			c.Default = copiarValor(c.Default)
			out = append(out, c)
		}
	}
	return out
}

// pendiente es una escritura propia de un registro o de un campo, ya descodificada.
type pendiente struct {
	anterior *pendiente
	vivo     bool
	registro *api.BasesRecord
	campo    *api.BasesField
}

// leida es lo que hay en el catálogo ahora: lo guardado si sigue valiendo (con sus
// escrituras pendientes ya aplicadas) o lo que se lee ahora, que se guarda.
func (r *Repository) leida(parent context.Context) (foto, error) {
	if r.filas != nil {
		return r.leidaDeFilas(parent)
	}
	ctx, done, err := r.core.Start(parent)
	if err != nil {
		return foto{}, err
	}
	defer done()
	// La revisión se mira ANTES de leer: si el catálogo cambia mientras se lee, lo leído
	// queda con una revisión vieja y la próxima vez se relee, nunca al revés.
	revision, err := r.core.CatalogRevision()
	if err != nil {
		return foto{}, err
	}
	if f, ok := r.fotos.De(revision); ok {
		if f.pendientes != nil {
			f = f.aplicar()
			r.fotos.Poner(revision, f)
		}
		return f, nil
	}
	f, err := r.leerFoto(ctx)
	if err != nil {
		return foto{}, err
	}
	r.fotos.Poner(revision, f)
	return f, nil
}

// leerFoto lee del catálogo, en una pasada, los campos, los registros y las fichas de
// adjunto vivos.
func (r *Repository) leerFoto(ctx context.Context) (foto, error) {
	catalog, err := r.core.Catalog()
	if err != nil {
		return foto{}, err
	}
	return leerFotoDe(ctx, catalog)
}

// leerFotoDe es leerFoto sobre catalog.
func leerFotoDe(ctx context.Context, catalog records.Catalog) (foto, error) {
	entries, err := catalog.Entries()
	if err != nil {
		return foto{}, err
	}
	vivas := slices.DeleteFunc(entries, func(entry records.Entry) bool {
		return entry.State != "live" || entry.Kind != "field" && entry.Kind != "record" && entry.Kind != "file"
	})
	// Leer y descodificar cada fila no depende de las demás: se reparten entre los
	// núcleos, como al validar el catálogo, y se juntan después en su orden, con el primer
	// error en ese orden, como cuando se leían una a una. Era la mayor parte de la primera
	// pantalla con 20.000 registros (prueba de carga del almacén, §5.6).
	leidas := make([]filaDeFoto, len(vivas))
	paralelo.Repartir(len(vivas), func(i int) {
		raw, err := catalog.ReadJSON(ctx, vivas[i])
		leidas[i] = descodificarFila(vivas[i].Kind, raw, err)
	})
	return componerFoto(ctx, leidas)
}

// componerFoto es la foto de las filas vivas leídas (campos, registros y fichas de
// adjunto), en el orden del catálogo: por su clase y su id.
func componerFoto(ctx context.Context, leidas []filaDeFoto) (foto, error) {
	m := mundo{registros: map[string]api.BasesRecord{}, adjuntos: map[string]map[string][]api.BasesAttachment{}}
	var campos []api.BasesField
	var fichas []fichaAdjunto
	for _, l := range leidas {
		switch {
		case l.err != nil:
			return foto{}, l.err
		case l.campo != nil:
			campos = append(campos, *l.campo)
		case l.registro != nil:
			m.registros[l.registro.ID] = *l.registro
		case l.ficha != nil:
			fichas = append(fichas, *l.ficha)
		}
	}
	if err := ctx.Err(); err != nil {
		return foto{}, err
	}
	ordenarCampos(campos)
	m.campos = agrupar(campos)
	slices.SortFunc(fichas, func(a, b fichaAdjunto) int { return a.CreatedAt.Compare(b.CreatedAt) })
	for _, f := range fichas {
		if m.adjuntos[f.RecordID] == nil {
			m.adjuntos[f.RecordID] = map[string][]api.BasesAttachment{}
		}
		m.adjuntos[f.RecordID][f.FieldID] = append(m.adjuntos[f.RecordID][f.FieldID], f.BasesAttachment)
	}
	return fotoDe(m, campos), nil
}

// filaDeFoto es una fila viva del catálogo leída para la foto: un campo, un registro o
// una ficha de adjunto, o el error al leerla.
type filaDeFoto struct {
	campo    *api.BasesField
	registro *api.BasesRecord
	ficha    *fichaAdjunto
	err      error
}

// descodificarFila descodifica el JSON leído de una fila según su clase (err, el de
// leerla). Lo leído se borra después.
func descodificarFila(kind string, raw []byte, err error) filaDeFoto {
	switch kind {
	case "field":
		c, err := descodificar[api.BasesField](raw, err)
		return filaDeFoto{campo: &c, err: err}
	case "record":
		rec, err := descodificar[api.BasesRecord](raw, err)
		return filaDeFoto{registro: &rec, err: err}
	default:
		f, err := descodificar[fichaAdjunto](raw, err)
		return filaDeFoto{ficha: &f, err: err}
	}
}

// descodificar es raw como T (err, el de leerlo).
func descodificar[T any](raw []byte, err error) (T, error) {
	var v T
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(raw, &v)
	clear(raw)
	if err != nil {
		return v, ErrBases
	}
	return v, nil
}

// agrupar son los campos de cada tabla, en el orden de campos.
func agrupar(campos []api.BasesField) map[string][]dominio.Campo {
	out := map[string][]dominio.Campo{}
	for _, f := range campos {
		out[f.TableID] = append(out[f.TableID], campoDe(f))
	}
	return out
}

// guardada es lo guardado de la revisión actual, sin leer nada: lo de antes de una
// escritura que va a empezar.
func (r *Repository) guardada() (uint64, foto, bool) {
	revision, err := r.core.CatalogRevision()
	if err != nil {
		return 0, foto{}, false
	}
	f, ok := r.fotos.De(revision)
	return revision, f, ok
}

// anotarEscritura guarda, como lo de después de escribir kind/id con raw, lo de antes
// (f, de la revisión antes) con esa fila, si el motor confirma que es lo único que ha
// cambiado: es lo que daría releer. Si no, no guarda nada y la próxima lectura relee.
func (r *Repository) anotarEscritura(antes uint64, f foto, kind, id string, raw []byte) {
	if kind == "" {
		// Una operación cortada que el motor retoma sin preparar: se relee.
		return
	}
	revision, ok := r.core.PublishedSince(antes, kind, id, raw)
	if !ok {
		return
	}
	if f, ok = f.con(kind, id, raw); ok {
		r.fotos.Poner(revision, f)
	}
}

// con es f con la fila kind/id escrita con raw, apuntada para aplicarla al leer. false si
// no se sabe aplicar y hay que releer.
func (f foto) con(kind, id string, raw []byte) (foto, bool) {
	switch kind {
	case "record", "field":
	case "base", "table", "view", "comment":
		// No están en lo leído: queda igual.
		return f, true
	default:
		// Las fichas de adjunto se escriben con su fichero, pocas veces: se relee.
		return foto{}, false
	}
	estado, err := records.EstadoDe(raw)
	if err != nil {
		return foto{}, false
	}
	p := &pendiente{anterior: f.pendientes, vivo: estado == "live"}
	if kind == "record" {
		var rec api.BasesRecord
		if json.Unmarshal(raw, &rec) != nil || rec.ID != id {
			return foto{}, false
		}
		p.registro = &rec
	} else {
		var c api.BasesField
		if json.Unmarshal(raw, &c) != nil || c.ID != id {
			return foto{}, false
		}
		p.campo = &c
	}
	f.pendientes, f.tablas = p, nil
	return f, true
}

// aplicar es f con sus escrituras pendientes aplicadas en orden, sin tocar f: se copian
// una vez los registros (si alguna es de un registro) y los campos (si alguna es de un
// campo).
func (f foto) aplicar() foto {
	var orden []*pendiente
	for p := f.pendientes; p != nil; p = p.anterior {
		orden = append(orden, p)
	}
	slices.Reverse(orden)
	m, campos := f.mundo, f.campos
	registros, copiados, camposCambian := m.registros, false, false
	for _, p := range orden {
		switch {
		case p.registro != nil:
			if !copiados {
				registros, copiados = maps.Clone(registros), true
				if registros == nil {
					registros = map[string]api.BasesRecord{}
				}
			}
			if p.vivo {
				registros[p.registro.ID] = *p.registro
			} else {
				delete(registros, p.registro.ID)
			}
		case p.campo != nil:
			campos = slices.DeleteFunc(slices.Clone(campos), func(c api.BasesField) bool { return c.ID == p.campo.ID })
			if p.vivo {
				campos = append(campos, *p.campo)
			}
			camposCambian = true
		}
	}
	m.registros = registros
	if camposCambian {
		ordenarCampos(campos)
		m.campos = agrupar(campos)
	}
	return fotoDe(m, campos)
}

// copiarRegistro es rec sin nada compartido con lo guardado: quien lo recibe puede
// cambiar sus mapas sin cambiar lo que leen los demás.
func copiarRegistro(rec api.BasesRecord) api.BasesRecord {
	if rec.Data != nil {
		datos := make(map[string]any, len(rec.Data))
		for k, v := range rec.Data {
			datos[k] = copiarValor(v)
		}
		rec.Data = datos
	}
	if rec.Links != nil {
		enlaces := make(map[string][]string, len(rec.Links))
		for k, ids := range rec.Links {
			enlaces[k] = slices.Clone(ids)
		}
		rec.Links = enlaces
	}
	if rec.Attachments != nil {
		adjuntos := make(map[string][]api.BasesAttachment, len(rec.Attachments))
		for k, as := range rec.Attachments {
			adjuntos[k] = slices.Clone(as)
		}
		rec.Attachments = adjuntos
	}
	return rec
}

// copiarValor copia un valor del cable: los objetos y las listas de JSON se copian; lo
// demás (texto, número, booleano, nulo) no se puede cambiar desde fuera.
func copiarValor(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = copiarValor(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = copiarValor(e)
		}
		return out
	default:
		return v
	}
}
