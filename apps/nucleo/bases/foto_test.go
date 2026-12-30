// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases_test

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen/almacenprueba"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// # Lo leído, guardado por revisión (foto.go)
//
// Estas pruebas fallan con lo guardado mal invalidado: que no vea lo que escribe otro
// repositorio sobre el mismo almacén, que dé por bueno lo apuntado tras una escritura
// propia que otro cruzó, que lo de después de escribir no sea lo que da leer el almacén
// de cero, o que quien recibe un registro pueda cambiar lo que leen los demás.

func almacenDeBasesEnDisco(t *testing.T) *almacen.Recursos {
	t.Helper()
	rec, err := almacen.Abrir(context.Background(), t.TempDir(), "bases", "instalacion-1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rec.Cerrar)
	return rec
}

// abrirBasesCon abre Bases como `local/apps/bases` con cfg: el almacén de otro, otro
// Crypto sobre el mismo puerto u otro diario.
func abrirBasesCon(t *testing.T, cfg bases.Config) *bases.Repository {
	t.Helper()
	repo, err := bases.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		t.Fatal("preparar:", err)
	}
	return repo
}

// otraBases es otro repositorio sobre el almacén de rec, con su diario, como el de otro
// proceso: lo que lee al abrir es el almacén leído de cero.
func otraBases(t *testing.T, rec *almacen.Recursos) *bases.Repository {
	t.Helper()
	otro := rec.Config
	otro.Journal = almacenprueba.OtroDiario(t)
	return abrirBasesCon(t, otro)
}

// vistasDeBases es lo que la pantalla le lee a un repositorio: las bases, sus tablas con
// sus campos, las vistas, los registros de cada tabla y de cada vista de dos en dos (con
// el cursor), con búsquedas y con orden, cada registro y la tabla exportada.
type vistasDeBases struct {
	Bases     []api.BasesBase
	Tablas    [][]api.BasesTable
	Vistas    [][]api.BasesView
	Paginas   []api.BasesRecordPage
	Registros []api.BasesRecord
	Exportado []string
}

// lecturasDePrueba son las búsquedas y órdenes de un momento que se leen de cada tabla:
// con acentos y sin ellos, un número y lo que no está en ningún registro.
var lecturasDePrueba = []string{"", "ana", "NÚÑEZ", "nunez", "5", "no está en ningún sitio"}

func leerBases(t *testing.T, repo *bases.Repository) vistasDeBases {
	t.Helper()
	ctx := t.Context()
	var v vistasDeBases
	var err error
	if v.Bases, err = repo.ListBases(ctx); err != nil {
		t.Fatal(err)
	}
	paginas := func(tabla, vista string, l api.BasesLectura) []api.BasesRecord {
		var todos []api.BasesRecord
		cursor := ""
		for {
			p, err := repo.ListRecordsCon(ctx, tabla, vista, cursor, 2, l)
			if err != nil {
				t.Fatal(err)
			}
			v.Paginas = append(v.Paginas, p)
			todos = append(todos, p.Records...)
			if cursor = p.NextCursor; cursor == "" {
				return todos
			}
		}
	}
	for _, b := range v.Bases {
		ts, err := repo.ListTables(ctx, b.ID)
		if err != nil {
			t.Fatal(err)
		}
		v.Tablas = append(v.Tablas, ts)
		for _, tabla := range ts {
			vistas, err := repo.ListViews(ctx, tabla.ID)
			if err != nil {
				t.Fatal(err)
			}
			v.Vistas = append(v.Vistas, vistas)
			for _, q := range lecturasDePrueba {
				paginas(tabla.ID, "", api.BasesLectura{Q: q})
			}
			for _, f := range tabla.Fields {
				paginas(tabla.ID, "", api.BasesLectura{Sort: f.ID + ":desc"})
			}
			for _, vista := range vistas {
				paginas(tabla.ID, vista.ID, api.BasesLectura{})
			}
			for _, rec := range paginas(tabla.ID, "", api.BasesLectura{}) {
				uno, err := repo.GetRecord(ctx, rec.ID)
				if err != nil {
					t.Fatal(err)
				}
				v.Registros = append(v.Registros, uno)
			}
			exportado, err := repo.Export(ctx, tabla.ID, "json")
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(exportado)
			v.Exportado = append(v.Exportado, string(raw))
		}
	}
	return v
}

// basesEnSQLite es el repositorio de Bases sobre la base SQLite de dir (local/tablas),
// como lo abre local/apps/bases.
func basesEnSQLite(t *testing.T, dir string) *bases.Repository {
	t.Helper()
	repo, err := tablas.AbrirRepositorio(t.Context(), dir, "instalacion-1", tablas.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	return repo
}

// dondeReleer son los almacenes de filas de Bases en Sytue Office: abrir da un
// repositorio y cómo abrir otro sobre lo mismo, como el de otro proceso, que lee de cero.
var dondeReleer = []struct {
	nombre string
	abrir  func(t *testing.T) (*bases.Repository, func(*testing.T) *bases.Repository)
}{
	{"en el almacén", func(t *testing.T) (*bases.Repository, func(*testing.T) *bases.Repository) {
		rec := almacenDeBasesEnDisco(t)
		return abrirBasesCon(t, rec.Config), func(t *testing.T) *bases.Repository { return otraBases(t, rec) }
	}},
	{"en SQLite", func(t *testing.T) (*bases.Repository, func(*testing.T) *bases.Repository) {
		dir := t.TempDir()
		return basesEnSQLite(t, dir), func(t *testing.T) *bases.Repository { return basesEnSQLite(t, dir) }
	}},
}

// comoReleerlo falla si lo que lee repo no es lo que lee de cero otro repositorio sobre
// el mismo almacén (el que abre otro), y dice en qué parte.
func comoReleerlo(t *testing.T, otro func(*testing.T) *bases.Repository, repo *bases.Repository, paso string) {
	t.Helper()
	guardado, releido := leerBases(t, repo), leerBases(t, otro(t))
	if reflect.DeepEqual(guardado, releido) {
		return
	}
	g, r := reflect.ValueOf(guardado), reflect.ValueOf(releido)
	for i := range g.NumField() {
		if !reflect.DeepEqual(g.Field(i).Interface(), r.Field(i).Interface()) {
			t.Fatalf("%s: %s no es lo que da releer:\n guardado: %+v\n releído:  %+v", paso, g.Type().Field(i).Name, g.Field(i).Interface(), r.Field(i).Interface())
		}
	}
}

// VISTO EN ROJO con anotarEscritura guardando lo de antes sin la fila escrita: «HTTP 422
// Unprocessable Entity en local:bases» al crear la fórmula, porque lo guardado no tenía el
// campo al que se refiere; compartiendo con lo de después las tablas de antes de escribir
// un registro: «dar de alta: Paginas no es lo que da releer»; aplicando los campos sin
// volver a ordenarlos: «cambiar los campos: Paginas no es lo que da releer»; y
// completando la celda escrita sin el registro recién escrito (mundo.con): «escribir en
// un registro que se enlaza a sí mismo devuelve…».
//
// VISTO EN ROJO (2026-12-06), en SQLite: guardando tras escribir lo de antes sin la fila
// escrita (mutarFilas sin foto.con), «HTTP 422 Unprocessable Entity en local:bases» al
// crear la fórmula, como en el almacén.
//
// Tras cualquier escritura, lo que lee el repositorio (lo guardado con lo escrito encima,
// o lo releído) es lo que lee de cero otro repositorio sobre el mismo almacén: bases,
// tablas, campos de todos los tipos (con fórmulas que suman los enlazados, también de la
// misma tabla), altas, celdas, enlaces, vistas, reordenar y cambiar campos, importar un
// CSV, adjuntos, comentarios y borrar de todo. En el almacén de registros y en la base
// SQLite (dondeReleer).
func TestLoGuardadoDeBasesEsLoQueDaReleer(t *testing.T) {
	for _, donde := range dondeReleer {
		t.Run(donde.nombre, func(t *testing.T) {
			repo, otro := donde.abrir(t)
			loGuardadoEsLoQueDaReleer(t, repo, otro)
		})
	}
}

// loGuardadoEsLoQueDaReleer es TestLoGuardadoDeBasesEsLoQueDaReleer sobre repo, con otro
// para releer de cero.
func loGuardadoEsLoQueDaReleer(t *testing.T, repo *bases.Repository, otro func(*testing.T) *bases.Repository) {
	ctx := t.Context()
	comprobar := func(paso string) {
		t.Helper()
		comoReleerlo(t, otro, repo, paso)
	}
	debe := func(v any, err error) any {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	comprobar("vacío")

	base := debe(repo.CreateBase(ctx, "Tienda")).(api.BasesBase)
	pedidos := debe(repo.CreateTable(ctx, base.ID, "Pedidos")).(api.BasesTable)
	clientes := debe(repo.CreateTable(ctx, base.ID, "Clientes")).(api.BasesTable)
	comprobar("crear la base y las tablas")

	campo := func(tabla string, f api.BasesNewField) api.BasesField {
		t.Helper()
		return debe(repo.CreateField(ctx, tabla, f)).(api.BasesField)
	}
	nombre := campo(clientes.ID, api.BasesNewField{Name: "Nombre", Kind: "text"})
	cliente := campo(pedidos.ID, api.BasesNewField{Name: "Cliente", Kind: "text"})
	importe := campo(pedidos.ID, api.BasesNewField{Name: "Importe", Kind: "number"})
	estado := campo(pedidos.ID, api.BasesNewField{Name: "Estado", Kind: "select", Choices: []string{"nuevo", "hecho"}})
	pagado := campo(pedidos.ID, api.BasesNewField{Name: "Pagado", Kind: "checkbox"})
	comprador := campo(pedidos.ID, api.BasesNewField{Name: "Comprador", Kind: "link", LinkTableID: clientes.ID})
	padre := campo(pedidos.ID, api.BasesNewField{Name: "Padre", Kind: "link", LinkTableID: pedidos.ID})
	fotos := campo(pedidos.ID, api.BasesNewField{Name: "Fotos", Kind: "attachment"})
	doble := campo(pedidos.ID, api.BasesNewField{Name: "Doble", Kind: "formula", Formula: "{" + importe.ID + "}*2"})
	campo(pedidos.ID, api.BasesNewField{Name: "Suma", Kind: "formula", Formula: "SUM({" + padre.ID + "." + importe.ID + "})"})
	comprobar("crear los campos")

	alta := func(tabla string, datos map[string]any, enlaces map[string][]string) api.BasesRecord {
		t.Helper()
		return debe(repo.CreateRecord(ctx, tabla, datos, enlaces)).(api.BasesRecord)
	}
	ana := alta(clientes.ID, map[string]any{nombre.ID: "Ana Núñez"}, nil)
	luis := alta(clientes.ID, map[string]any{nombre.ID: "Luis"}, nil)
	hechos := make([]api.BasesRecord, 0, 7)
	for i := range 7 {
		var enlaces map[string][]string
		if i%2 == 0 {
			enlaces = map[string][]string{comprador.ID: {ana.ID}}
		}
		hechos = append(hechos, alta(pedidos.ID, map[string]any{
			cliente.ID: []string{"Ana", "Luis", "Óscar"}[i%3], importe.ID: 5 * (i + 1),
			estado.ID: []string{"nuevo", "hecho"}[i%2], pagado.ID: i%3 == 0,
		}, enlaces))
	}
	comprobar("dar de alta")

	celda := func(registro, campo string, c api.BasesCell) api.BasesRecord {
		t.Helper()
		res, err := repo.WriteCell(ctx, registro, campo, c, "")
		if err != nil {
			t.Fatal(err)
		}
		return res.Record
	}
	celda(hechos[1].ID, cliente.ID, api.BasesCell{Value: "Beatriz"})
	celda(hechos[2].ID, importe.ID, api.BasesCell{Value: nil})
	celda(hechos[3].ID, comprador.ID, api.BasesCell{Links: []string{luis.ID, ana.ID}})
	celda(hechos[4].ID, padre.ID, api.BasesCell{Links: []string{hechos[4].ID, hechos[5].ID}})
	celda(hechos[0].ID, comprador.ID, api.BasesCell{Links: []string{}})
	comprobar("escribir celdas")
	// El que se enlaza a sí mismo suma lo que acaba de escribir: lo devuelto es lo que
	// da leerlo de cero.
	escrito := celda(hechos[4].ID, importe.ID, api.BasesCell{Value: 1000})
	if fresco, err := otro(t).GetRecord(ctx, hechos[4].ID); err != nil || !reflect.DeepEqual(escrito, fresco) {
		t.Fatalf("escribir en un registro que se enlaza a sí mismo devuelve\n %+v\nde cero es\n %+v (%v)", escrito, fresco, err)
	}
	comprobar("escribir en un registro que se enlaza a sí mismo")

	vista := debe(repo.CreateView(ctx, pedidos.ID, "Grandes", "grid", api.BasesViewConfig{
		Filters: []api.BasesFilter{{Field: importe.ID, Op: "gt", Value: 10}},
		Sort:    []api.BasesSort{{Field: importe.ID, Dir: "desc"}},
	})).(api.BasesView)
	debe(repo.UpdateView(ctx, vista.ID, "Pequeños", api.BasesViewConfig{Filters: []api.BasesFilter{{Field: importe.ID, Op: "lt", Value: 20}}}))
	comprobar("crear y cambiar una vista")

	if err := repo.RenameField(ctx, cliente.ID, "Quién"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetFieldChoices(ctx, estado.ID, []string{"nuevo", "hecho", "anulado"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetFieldFormula(ctx, doble.ID, "{"+importe.ID+"}*3"); err != nil {
		t.Fatal(err)
	}
	comprobar("cambiar los campos")
	actuales, err := repo.ListTables(ctx, base.ID)
	if err != nil {
		t.Fatal(err)
	}
	var orden []string
	for _, tabla := range actuales {
		if tabla.ID == pedidos.ID {
			for _, f := range tabla.Fields {
				orden = append(orden, f.ID)
			}
		}
	}
	slices.Reverse(orden)
	if err := repo.ReorderFields(ctx, pedidos.ID, orden); err != nil {
		t.Fatal(err)
	}
	comprobar("reordenar los campos")

	debe(repo.ImportCSV(ctx, base.ID, "Proveedores", []byte("Nombre,Ciudad,Deuda\nÁlvaro,Cádiz,12.5\nNuria,Lugo,0\n")))
	comprobar("importar un CSV")

	adjunto := debe(repo.UploadAttachment(ctx, hechos[6].ID, fotos.ID, "nota.txt", []byte("hola"))).(api.BasesAttachment)
	comprobar("subir un adjunto")
	if err := repo.DeleteAttachment(ctx, hechos[6].ID, adjunto.ID); err != nil {
		t.Fatal(err)
	}
	debe(repo.CreateComment(ctx, hechos[6].ID, "Revisado", ""))
	comprobar("borrar el adjunto y comentar")

	if err := repo.DeleteRecord(ctx, ana.ID, true); err != nil {
		t.Fatal(err)
	}
	comprobar("borrar un registro enlazado")
	if err := repo.DeleteField(ctx, pagado.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteView(ctx, vista.ID); err != nil {
		t.Fatal(err)
	}
	comprobar("borrar un campo y una vista")
	if err := repo.DeleteTable(ctx, clientes.ID); err != nil {
		t.Fatal(err)
	}
	comprobar("borrar una tabla")
}

// VISTO EN ROJO con PorRevision.De sin mirar la revisión: el alta de Ana, «HTTP 422
// Unprocessable Entity en local:bases», porque lo guardado era de antes de crear el campo.
//
// Otro repositorio sobre el mismo almacén escribe: el primero lo ve en cuanto su motor lo
// ve (un refresco o una escritura suya), no lo que tenía guardado.
func TestBasesVeLoQueEscribeOtroRepositorio(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeBasesEnDisco(t)
	a := abrirBasesCon(t, rec.Config)
	tabla, campo := tablaDePrueba(t, a)
	ana, err := a.CreateRecord(ctx, tabla, map[string]any{campo: "Ana"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := textosDe(t, a, tabla, campo); !slices.Equal(got, []string{"Ana"}) {
		t.Fatal(got)
	}
	b := otraBases(t, rec)
	if _, err := b.WriteCell(ctx, ana.ID, campo, api.BasesCell{Value: "Ana (de B)"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := a.RefreshPrivateData(ctx); err != nil {
		t.Fatal(err)
	}
	if got := textosDe(t, a, tabla, campo); !slices.Equal(got, []string{"Ana (de B)"}) {
		t.Fatal("A no ve lo que escribió B tras refrescar:", got)
	}
	if _, err := b.CreateRecord(ctx, tabla, map[string]any{campo: "Bruno"}, nil); err != nil {
		t.Fatal(err)
	}
	// La escritura de A refresca su catálogo antes de preparar: ve el alta de B.
	if _, err := a.CreateRecord(ctx, tabla, map[string]any{campo: "Carla"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := textosDe(t, a, tabla, campo); !slices.Equal(got, []string{"Ana (de B)", "Bruno", "Carla"}) {
		t.Fatal("A no ve el alta de B tras escribir:", got)
	}
}

// VISTO EN ROJO con anotarEscritura guardando lo de después en la revisión que hubiera,
// sin preguntar a PublishedSince: «A se quedó con lo suyo y no ve lo que B escribió en
// medio: [Ana]».
//
// Si otro escribe mientras A publica su alta, lo de antes con el alta de A no es lo de
// después: A lo relee y ve las dos.
func TestUnaEscrituraCruzadaNoDejaGuardadoLoDeBases(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeBasesEnDisco(t)
	puerto := &almacenprueba.Cruce{Puerto: rec.Puerto}
	conCruce := rec.Config
	conCruce.Crypto = puerto
	a := abrirBasesCon(t, conCruce)
	tabla, campo := tablaDePrueba(t, a)
	if got := textosDe(t, a, tabla, campo); len(got) != 0 {
		t.Fatal(got)
	}
	b := otraBases(t, rec)
	var errB error
	puerto.Antes(func() { _, errB = b.CreateRecord(ctx, tabla, map[string]any{campo: "Bruno"}, nil) })
	if _, err := a.CreateRecord(ctx, tabla, map[string]any{campo: "Ana"}, nil); err != nil {
		t.Fatal(err)
	}
	if errB != nil {
		t.Fatal("B no escribió en medio:", errB)
	}
	if got := textosDe(t, a, tabla, campo); !slices.Equal(got, []string{"Ana", "Bruno"}) {
		t.Fatal("A se quedó con lo suyo y no ve lo que B escribió en medio:", got)
	}
}

// VISTO EN ROJO devolviendo los registros de la página sin copiar: «cambiar la página
// devuelta cambió lo que leen los demás: [Ana (cambiada)]»; y GetRecord sin copiar:
// «cambiar el registro devuelto cambió lo que leen los demás: cambiado.txt».
//
// Lo guardado lo comparten todas las lecturas: quien recibe un registro y cambia sus
// datos, una lista de su celda o sus adjuntos no cambia lo que lee el siguiente.
func TestCambiarUnRegistroDevueltoNoCambiaLoGuardado(t *testing.T) {
	ctx := t.Context()
	repo := abrirBasesCon(t, almacenDeBasesEnDisco(t).Config)
	tabla, campo := tablaDePrueba(t, repo)
	etiquetas, err := repo.CreateField(ctx, tabla, api.BasesNewField{Name: "Etiquetas", Kind: "multiselect", Choices: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	ficheros, err := repo.CreateField(ctx, tabla, api.BasesNewField{Name: "Ficheros", Kind: "attachment"})
	if err != nil {
		t.Fatal(err)
	}
	ana, err := repo.CreateRecord(ctx, tabla, map[string]any{campo: "Ana", etiquetas.ID: []any{"a", "b"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UploadAttachment(ctx, ana.ID, ficheros.ID, "nota.txt", []byte("hola")); err != nil {
		t.Fatal(err)
	}
	pagina, err := repo.ListRecordsCon(ctx, tabla, "", "", 10, api.BasesLectura{})
	if err != nil || len(pagina.Records) != 1 {
		t.Fatal(pagina, err)
	}
	pagina.Records[0].Data[campo] = "Ana (cambiada)"
	pagina.Records[0].Data[etiquetas.ID].([]any)[0] = "cambiada"
	if got := textosDe(t, repo, tabla, campo); !slices.Equal(got, []string{"Ana"}) {
		t.Fatal("cambiar la página devuelta cambió lo que leen los demás:", got)
	}
	uno, err := repo.GetRecord(ctx, ana.ID)
	if err != nil {
		t.Fatal(err)
	}
	uno.Data[etiquetas.ID].([]any)[1] = "cambiada"
	uno.Attachments[ficheros.ID][0].Name = "cambiado.txt"
	otra, err := repo.GetRecord(ctx, ana.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := otra.Data[etiquetas.ID]; !reflect.DeepEqual(got, []any{"a", "b"}) {
		t.Fatal("cambiar el registro devuelto cambió lo que leen los demás:", got)
	}
	if got := otra.Attachments[ficheros.ID][0].Name; got != "nota.txt" {
		t.Fatal("cambiar el registro devuelto cambió lo que leen los demás:", got)
	}
}

// tablaDePrueba es una base con una tabla y un campo de texto: los ids de la tabla y del
// campo.
func tablaDePrueba(t *testing.T, repo *bases.Repository) (string, string) {
	t.Helper()
	ctx := t.Context()
	base, err := repo.CreateBase(ctx, "Prueba")
	if err != nil {
		t.Fatal(err)
	}
	tabla, err := repo.CreateTable(ctx, base.ID, "Personas")
	if err != nil {
		t.Fatal(err)
	}
	campo, err := repo.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Nombre", Kind: "text"})
	if err != nil {
		t.Fatal(err)
	}
	return tabla.ID, campo.ID
}

// textosDe es el campo de texto de cada registro de la tabla, ordenado.
func textosDe(t *testing.T, repo *bases.Repository, tabla, campo string) []string {
	t.Helper()
	p, err := repo.ListRecordsCon(t.Context(), tabla, "", "", 100, api.BasesLectura{})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(p.Records))
	for _, r := range p.Records {
		out = append(out, fmt.Sprint(r.Data[campo]))
	}
	slices.Sort(out)
	return out
}

// VISTO EN ROJO con RefreshPrivateData sin soltar la lista del catálogo guardada
// (records.Repository.listado): «tras refrescar, A no ve la tabla que creó B: [Personas]».
//
// Lo que A ya había listado del catálogo (las tablas de una base) no sobrevive a un
// refresco que trae lo que escribió otro repositorio sobre el mismo almacén: la tabla
// que creó B sale en la siguiente lista de A.
func TestRefrescarTraeLaTablaQueCreoOtroRepositorio(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeBasesEnDisco(t)
	a := abrirBasesCon(t, rec.Config)
	tablaDePrueba(t, a)
	lasBases, err := a.ListBases(ctx)
	if err != nil || len(lasBases) != 1 {
		t.Fatal(lasBases, err)
	}
	base := lasBases[0].ID
	nombres := func() []string {
		t.Helper()
		tablas, err := a.ListTables(ctx, base)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(tablas))
		for _, tabla := range tablas {
			out = append(out, tabla.Name)
		}
		slices.Sort(out)
		return out
	}
	if got := nombres(); !slices.Equal(got, []string{"Personas"}) {
		t.Fatal(got)
	}
	b := otraBases(t, rec)
	if _, err := b.CreateTable(ctx, base, "Proyectos"); err != nil {
		t.Fatal(err)
	}
	if err := a.RefreshPrivateData(ctx); err != nil {
		t.Fatal(err)
	}
	if got := nombres(); !slices.Equal(got, []string{"Personas", "Proyectos"}) {
		t.Fatal("tras refrescar, A no ve la tabla que creó B:", got)
	}
}
