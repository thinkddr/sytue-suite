// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package catalogos

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/internal/testsource"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// catalogo es, por SUBÁRBOL de `apps/fyne`, qué catálogo de app ve el código que hay
// ahí. Lo que no case con ninguna fila solo ve el común (`i18n.Common()`), que es lo
// correcto para `ui`, `tema` e `iconos`: piezas de la suite, no de un producto.
//
// El prefijo más LARGO gana. Cada lista es la composición real en su cmd:
// Hub carga Console antes de Portal para el catálogo OAuth nativo compartido.
var catalogo = map[string][]string{
	// El panel compartido carga Mail para cuentas y recibe el catálogo de su app.
	"vinculados": {"mail", "calendar", "contacts", "notes"},
	// Las acciones del icono de cada app: la de Drive y la de Rooms salen de su catálogo.
	"ventana":      {"drive", "rooms"},
	"apps/mail":    {"mail"},
	"apps/hub":     {"console", "portal"},
	"apps/drive":   {"drive"},
	"apps/photos":  {"photos"},
	"apps/rooms":   {"rooms"},
	"cmd/rooms":    {"rooms"},
	"apps/notes":   {"notes"},
	"cmd/mail":     {"mail"},
	"cmd/hub":      {"console", "portal"},
	"cmd/drive":    {"drive"},
	"cmd/photos":   {"photos"},
	"cmd/notes":    {"notes"},
	"calendario":   {"calendar"},
	"contactos":    {"contacts"},
	"cmd/calendar": {"calendar"},
	"cmd/contacts": {"contacts"},
	"apps/erp":     {"erp"},
	"cmd/erp":      {"erp"},
	"apps/cast":    {"cast"},
	"cmd/cast":     {"cast"},
	"apps/bases":   {"bases"},
	"cmd/bases":    {"bases"},
	// Los cuatro editores comparten el catálogo de la ofimática (`@sytue/office`).
	"diapos":        {"office"},
	"editor":        {"office"},
	"lectura":       {"office"},
	"calcus":        {"office"},
	"apps/certipdf": {"office"},
	"cmd/docus":     {"office"},
	"cmd/diapos":    {"office"},
	"cmd/calcus":    {"office"},
	"cmd/certipdf":  {"office"},
	// Lo de cada `cmd/<app>` que pasa a sección (`apps/fyne/conjunto`): el mismo catálogo
	// que su `cmd`, que es el que conjunto.Solo carga (Seccion.Traductor). Las filas de las
	// que aún no existen no estorban: así el que mueve una app no toca esta tabla.
	"secciones/bases":    {"bases"},
	"secciones/erp":      {"erp"},
	"secciones/docus":    {"office"},
	"secciones/calcus":   {"office"},
	"secciones/diapos":   {"office"},
	"secciones/certipdf": {"office"},
	"secciones/notes":    {"notes"},
	"secciones/drive":    {"drive"},
	"secciones/photos":   {"photos"},
	"secciones/cast":     {"cast"},
	"secciones/contacts": {"contacts"},
	"secciones/mail":     {"mail"},
	"secciones/hub":      {"console", "portal"},
	// Sytue Office, la edición local (PLAN-EDICION-LOCAL §5.14): cada app, el catálogo de
	// su par conectado. Sus textos PROPIOS (Ajustes, cuentas, nube…) no tienen web: van
	// en tablas `map[string][2]string` de su paquete, que clavesPropias da de alta.
	"local/apps/docus":    {"office"},
	"local/apps/calcus":   {"office"},
	"local/apps/diapos":   {"office"},
	"local/apps/certipdf": {"office"},
	"local/apps/mail":     {"mail"},
	"local/apps/calendar": {"calendar"},
	"local/apps/contacts": {"contacts"},
	"local/apps/notes":    {"notes"},
	"local/apps/photos":   {"photos"},
	"local/apps/rooms":    {"rooms"},
	"local/apps/cast":     {"cast"},
	"local/apps/bases":    {"bases"},
	"local/apps/erp":      {"erp"},
	"local/apps/drive":    {"drive"},
}

// fuenteWeb es dónde está en la web el catálogo de un directorio: el de una app, en
// esa app; el de la ofimática, en su paquete (`apps/frontend/packages/office`), que es
// el que comparten Docus, Calcus, Diapos y CertiPDF. La misma regla, en
// `scripts/gen-i18n.ts`.
func fuenteWeb(app string) string {
	if app == "office" {
		return "apps/frontend/packages/office"
	}
	return "apps/frontend/apps/" + app
}

// TestLosCatalogosSonLosDeLaWeb comprueba que cada catálogo embebido es la copia
// GENERADA de su `messages/en.ts` y no una edición a mano: las mismas claves que la
// web, y ni una de más.
//
// El directorio se llama como la app de la WEB justo para esto: la fuente con la que
// comparar sale del nombre, sin tabla que mantener.
//
// VISTO EN ROJO (2026-09-22, en el piloto): añadiendo `"zzz.inventada": "x"` a
// `mail/en.json` el test dice que esa clave no está en en.ts; y borrando
// `"action.add"` de `docs/en.json`, que hay que regenerar. Deshechos los dos.
func TestLosCatalogosSonLosDeLaWeb(t *testing.T) {
	apps := appsEmbebidas(t)
	if len(apps) < 4 {
		t.Fatalf("solo se ven %d catálogos (%v): el embed ha dejado de recogerlos", len(apps), apps)
	}
	// La web declara las claves entre comillas simples y con dos espacios de sangría:
	// `  'reader.subject':`.
	re := regexp.MustCompile(`(?m)^ {2}'([^']+)':`)
	for _, app := range apps {
		t.Run(app, func(t *testing.T) {
			fuente := webref.Read(t, fuenteWeb(app)+"/src/i18n/messages/en.ts")
			web := map[string]bool{}
			for _, m := range re.FindAllStringSubmatch(fuente, -1) {
				web[m[1]] = true
			}
			if len(web) < 100 {
				t.Fatalf("solo se han leído %d claves de %s/en.ts: el patrón ya no vale", len(web), app)
			}
			nuestro := claves(t, de(app), "en.json")
			for k := range nuestro {
				if !web[k] {
					t.Errorf("la clave %q no está en en.ts: el catálogo se ha editado a mano", k)
				}
			}
			for k := range web {
				if !nuestro[k] {
					t.Errorf("la clave %q está en en.ts y no en el JSON: regenerar con\n"+
						"  `bun apps/fyne/scripts/gen-i18n.ts %s` EN LINUX", k, app)
				}
			}
		})
	}
}

// TestLosIdiomasDeUnCatalogoTienenLoMismo: a un idioma al que le falte una clave se le
// cae al inglés en silencio, y eso es media pantalla en otro idioma sin que nada avise.
// Lo que NO se exige es que estén los 26: un idioma que la web todavía no tenga no se
// escribe a propósito (`i18n.New` carga siempre el inglés de respaldo).
func TestLosIdiomasDeUnCatalogoTienenLoMismo(t *testing.T) {
	for _, app := range appsEmbebidas(t) {
		sub := de(app)
		en := claves(t, sub, "en.json")
		for _, l := range i18n.Locales {
			if l == i18n.Default {
				continue
			}
			if _, err := fs.Stat(sub, string(l)+".json"); err != nil {
				continue // ese idioma no está generado todavía: cae al inglés
			}
			otro := claves(t, sub, string(l)+".json")
			for c := range en {
				if !otro[c] {
					t.Errorf("%s: a %s le falta %q", app, l, c)
				}
			}
			for c := range otro {
				if !en[c] {
					t.Errorf("%s: %s tiene %q y el inglés no", app, l, c)
				}
			}
		}
	}
}

// pendientes son las claves que el código nativo pide HOY y no existen en ningún
// catálogo. No son deuda teórica: `i18n.Translator.T` devuelve la clave cuando no la
// encuentra, así que cada una de estas SALE EN PANTALLA tal cual, con su punto y todo.
//
// Eran 59 el 2026-09-22, el día que este guardián se escribió. Quedan CINCO, y las
// otras 54 no se arreglaron escribiendo cadenas nuevas: se arreglaron apuntando al
// nombre que la clave ya tenía en la web. El editor nativo se había inventado un
// espacio de nombres entero —`ribbon.bold`, `ribbon.group.fuente`, `panel.close`,
// `estado.error.titulo`— para cosas que en `apps/frontend/packages/office` ya se llaman
// `format.bold`, `group.font`, `rail.close` y `editor.error.title`. Inventar la clave
// era el error; escribir la cadena habría sido duplicar la que ya existe.
//
// Tres de las cinco que quedan son NOMBRES ACCESIBLES de contenedor (`rail.label`,
// `header.label`, `status.label`). No tienen cadena en la web y no es un descuido: allí
// el carril, la cabecera y la barra de estado son `<aside>`, `<header>` y `<footer>`, y
// su nombre lo da el rol del landmark, no un texto. Fyne no tiene landmarks, así que
// aquí hace falta una cadena de verdad — y escribirla es una decisión de producto sobre
// la web, no un renombrado. Las otras dos (`panel.soon.*`) son el hueco de los cinco
// paneles que el port todavía no pinta y que en la web sí están.
//
// Se compara POR IGUALDAD: esta lista también se pone en rojo cuando una clave se
// resuelve y nadie borra su fila, que es como una lista de excepciones se convierte en
// un sitio donde esconder cosas.
var pendientes = map[string]string{
	"header.label":      "editor/cabecera.go",
	"panel.soon.texto":  "editor/marco.go",
	"panel.soon.titulo": "editor/marco.go",
	"rail.label":        "editor/carril.go",
	"status.label":      "editor/estado.go",
}

// TestLasClavesQueElCodigoPideExisten es el guardián de i18n de TODO `apps/fyne`.
//
// Por qué hace falta: `i18n.Translator.T` no explota con una clave que no existe —la
// devuelve tal cual— así que un dedazo no se ve al compilar ni al pasar los tests de
// píxel; se ve al abrir esa pantalla, en el idioma de esa persona. Es el mismo motivo
// por el que `tokens` entra en pánico con un color desconocido.
//
// Por qué CENTRAL y no uno por app: porque uno por app es lo que estaba pasando —el
// Hub escribió el suyo, Diapos el suyo con la lista a mano— y con diecisiete apps por
// delante eso son diecisiete copias que divergen (`docs/CONVENTIONS.md` §13.2). Aquí
// una app nueva no tiene que escribir nada: en cuanto su paquete existe, se le mira.
//
// Cómo encuentra las claves: todo literal de cadena con FORMA de clave en los `.go` que
// no son de test. Es más ancho que buscar solo las llamadas a `T(...)`, y a propósito:
// así entran también las tablas de claves —`ClaveTitulo()` del Hub, `claves` de
// Diapos— que una búsqueda por llamada no ve. Lo que no puede ver ninguna de las dos es
// una clave compuesta en tiempo de ejecución.
//
// VISTO EN ROJO (2026-09-22, en el piloto): cambiando `list.region` por `list.regionX`
// en `apps/mail/bandeja.go`, el test lo nombra con su fichero. Deshecho.
func TestLasClavesQueElCodigoPideExisten(t *testing.T) {
	comun := i18n.Common()
	porApp := map[string]map[string]bool{}
	for _, app := range appsEmbebidas(t) {
		porApp[app] = claves(t, de(app), "en.json")
	}
	delComun := claves(t, comun, "en.json")

	for prefijo, apps := range catalogo {
		for _, app := range apps {
			if _, hay := porApp[app]; !hay {
				t.Fatalf("la fila %q apunta al catálogo %q, que no está embebido: el guardián\n"+
					"  daría por buena cualquier clave de ese subárbol", prefijo, app)
			}
		}
	}

	propias := clavesPropias(t)
	faltan := map[string]string{}
	vistas := 0
	for _, u := range clavesDelArbol(t) {
		vistas++
		if delComun[u.clave] || propias[filepath.ToSlash(filepath.Dir(u.fichero))][u.clave] {
			continue
		}
		if slices.ContainsFunc(appDe(u.fichero), func(app string) bool { return porApp[app][u.clave] }) {
			continue
		}
		faltan[u.clave] = u.fichero
	}
	if vistas < 200 {
		t.Fatalf("solo se han visto %d claves en apps/fyne: el buscador está mirando el árbol equivocado", vistas)
	}

	for c, donde := range faltan {
		if _, sabido := pendientes[c]; !sabido {
			t.Errorf("%s pide la clave %q y no está en ningún catálogo: saldría en pantalla tal cual.\n"+
				"  Las claves no se inventan: se escriben en apps/frontend/apps/<app>/src/i18n/messages\n"+
				"  y se regeneran con `bun apps/fyne/scripts/gen-i18n.ts <app>` EN LINUX.", donde, c)
		}
	}
	// Por igualdad, como el resto de listas de excepciones del repositorio: una fila
	// que ya no corresponde a ninguna clave rota es una excepción huérfana esperando a
	// que alguien la reutilice sin pensar.
	for c, quien := range pendientes {
		if _, sigue := faltan[c]; !sigue {
			t.Errorf("pendientes guarda %q (%s) y esa clave ya existe: bórrala de la lista.", c, quien)
		}
	}
}

// ---- Ayudantes ----

// usoDeClave es una clave literal y el fichero, relativo a `apps/fyne`, donde aparece.
type usoDeClave struct{ clave, fichero string }

// formaDeClave es la de las claves de `@sytue/i18n`: minúscula inicial, camelCase y al
// menos un punto («reader.plainTextOnly», «slides.box.chart»).
var formaDeClave = regexp.MustCompile(`^[a-z][A-Za-z0-9]*(\.[A-Za-z0-9_]+)+$`)

// noSonClaves son las extensiones que la forma de clave no distingue de una: un
// «en.json» es indistinguible de «grupo.subgrupo» mirando solo el texto. «.dll» es el de
// las bibliotecas de Windows que se cargan en Go puro («mfplat.dll», en
// `video/sistema/mediafoundation`).
var noSonClaves = []string{".json", ".png", ".pdf", ".p12", ".pem", ".svg", ".go", ".ts", ".tsx", ".css", ".xml", ".toml", ".jar", ".dll", ".eu", ".com", ".org", ".io", ".us", ".example"}

// literalesQueNoSonClaves son identificadores de almacenamiento que tienen la forma
// de una clave i18n, pero no se pasan al traductor. Mantenerlos fuera evita que el
// guardián pida inventar un texto que nunca se mostraría en pantalla.
var literalesQueNoSonClaves = map[string]bool{
	"calendar.recordatorios.anunciados": true,
	// Los modelos de Odoo que «Importar desde otro programa» pide al servicio
	// (`apps/erp/importar_desde.go`): son las claves de sus mapeos, no se traducen.
	"product.product": true,
	"crm.lead":        true,
	// El tipo de aviso que Rooms le manda al Hub por un directo (`rooms/avisosdirectos.go`).
	"rooms.message": true,
	// Los tipos de aviso que el Hub no deja callar (`hub.TiposCriticos`, copia de
	// `tiposCriticos` de services/hub): se comparan con el `type` de cada aviso.
	"pages.order.oversold":       true,
	"pages.payment.duplicated":   true,
	"pages.erp.failed":           true,
	"pages.store.busy":           true,
	"pages.withdrawal.requested": true,
	"rooms.report":               true,
	"cast.report":                true,
	"mail.inbound.deferred":      true,
	// El tipo del aviso del Hub que desbloquea en vivo la franja de solo lectura
	// (`peticion.Opciones.Concedido`): se compara con el `type` que llega, no se
	// traduce. Su título sale de `notifications.kind.<tipo>` del catálogo común.
	"calendar.access.granted": true,
	"drive.access.granted":    true,
	"erp.access.granted":      true,
	"mail.access.granted":     true,
	"notes.access.granted":    true,
	// Claves de `fyne.Preferences` (`sesion/actualizar.go`, `ui/importar.go`): se
	// guardan, no se traducen.
	"actualizacion.enLaCampana": true,
	"import.plegado":            true,
	// La preferencia «PDF accesible» de Docs (`editor/servicio.go`), con la clave del
	// `localStorage` de la web: se guarda, no se traduce.
	"sytue.docs.pdfAccesible": true,
	// Claves del almacén por persona de Calendar (`calendario/preferencias.go`): la
	// vista y los calendarios ocultos de cada uno, como el `localStorage` de la web.
	"sytue.calendar.vista":   true,
	"sytue.calendar.ocultos": true,
	"sytue.calendar.ajustes": true,
	// Y sus conjuntos de calendarios y plantillas de evento (`calendario/guardados.go`).
	"sytue.calendar.conjuntos":  true,
	"sytue.calendar.plantillas": true,
	// El tamaño de las notas del moderador de Diapos (`diapos/moderador.go`), con la
	// clave del `localStorage` de la web.
	"sytue.slides.notesSize": true,
	// Los segundos del avance automático de Diapos en este dispositivo
	// (`diapos/herramientas.go`, `ClaveAvance`): se guarda, no se traduce.
	"diapos.avance": true,
	// El orden de «Álbumes» en Photos (`apps/photos/orden_albumes.go`), con la clave
	// del `localStorage` de la web.
	"sytue.photos.ordenAlbumes": true,
	// El orden y la vista de la lista de Drive (`apps/drive/orden.go`), con las claves
	// del `localStorage` de la web (`lib/orden.ts`).
	"sytue.drive.orden": true,
	"sytue.drive.vista": true,
	// Lo que Mail recuerda en el dispositivo (`apps/mail/en_el_dispositivo.go`), con las
	// claves del `localStorage` de la web (`client/enElDispositivo.ts`).
	"sytue.mail.densidad":          true,
	"sytue.mail.fijadas":           true,
	"sytue.mail.seguimiento":       true,
	"sytue.mail.busquedas":         true,
	"sytue.mail.firmas":            true,
	"sytue.mail.dominios":          true,
	"sytue.mail.marcarLeido":       true,
	"sytue.mail.tamanoTexto":       true,
	"sytue.mail.respuesta":         true,
	"sytue.mail.copiaParaMi":       true,
	"sytue.mail.importantes":       true,
	"sytue.mail.recordatorios":     true,
	"sytue.mail.nombresDeBusqueda": true,
	// El orden de la libreta de Contacts (`contactos/orden.go`), «ordenar por
	// apellido», como el `localStorage` de la web (`client/orden.ts`).
	"sytue.contacts.orden": true,
	// Y los vistos recientemente y los duplicados descartados (`contactos/recuerdos.go`).
	"sytue.contacts.vistos":    true,
	"sytue.contacts.distintos": true,
	// «Deshacer el envío», «Lectura» y remitentes de confianza de Mail en este dispositivo
	// (`apps/mail/preferencias.go`, `secciones/mail/imagenes_remotas.go`), con las claves
	// del `localStorage` de la web (`client/ajustesDelDispositivo.ts`): se guardan, no se
	// traducen.
	"sytue.mail.undoSend":       true,
	"sytue.mail.lectura":        true,
	"sytue.mail.trustedSenders": true,
	// La última carpeta elegida (`apps/mail/carpeta_recordada.go`), con la clave de la
	// web (`components/carpetaRecordada.ts`).
	"sytue.mail.carpeta": true,
	// Tipos de aviso del Hub (`sesion/actualizar.go`, `ui/barraavisos.go`): se mandan o
	// se comparan con el `type`; el título sale de `notifications.kind.<tipo>`.
	"one.update.available":  true,
	"mail.message.received": true,
	// Los que llevan botones en el aviso del sistema (`ui/accionesaviso.go`).
	"calendar.reminder.due": true,
	"rooms.mention":         true,
	// El programa que abre la carpeta de Drive de Windows (`cmd/hub/nube.go`).
	"explorer.exe": true,
	// Acciones del flujo de cambios de Bases (`apps/bases/tiemporeal.go`): se comparan
	// con el `action` que llega por el tiempo real para decidir qué releer.
	"base.update":   true,
	"record.create": true,
	"record.update": true,
	"record.link":   true,
	"record.delete": true,
	// Los códigos cortos de por qué no abrió la bóveda (`cifrado/codigo_fallo.go`), los
	// mismos que `vaultFailureCode` de la web: se enseñan tal cual en «Más información»
	// y van al registro; no se traducen.
	"drive.not_ready":        true,
	"drive.conflict":         true,
	"drive.conflict.roots":   true,
	"drive.source":           true,
	"drive.closed":           true,
	"drive.copy_in_progress": true,
	"drive.vault_not_empty":  true,
	"vault.signin":           true,
	"vault.wrong":            true,
	"vault.identity":         true,
	"vault.closed":           true,
	"vault.changed":          true,
	"vault.copy":             true,
	// Soltar al vaciar: la fuente ya no estaba en la época que se vio (409
	// private_storage_release_stale, api.ErrFuenteCambiada) y no se soltó nada.
	"source.changed": true,
	// Soltar al vaciar durante una fusión de la organización (503
	// private_storage_admission_closed, api.ErrFusionEnCurso): no se soltó nada
	// y basta con esperar a que termine.
	"source.merging": true,
	// La clave de firma que no es la activa en Sytue ID, sin más detalle (con él,
	// `vault.unavailable.<check>` se compone y no es un literal).
	"vault.unavailable.signing": true,
	"auth.changed":              true,
	"auth.login":                true,
	"auth.work":                 true,
	"auth.legacy_key":           true,
	"offline.paused":            true,
	"offline.store":             true,
	"offline.shared":            true,
	"offline.key":               true,
	"matrix.sso":                true,
	"matrix.denied":             true,
	"matrix.recovery":           true,
	"matrix.recovery_exists":    true,
	"matrix.identity":           true,
	"matrix.store":              true,
	"matrix.in_use":             true,
	"matrix.device_lost":        true,
	"matrix.closed":             true,
	"matrix.not_ready":          true,
	"matrix.unverified":         true,
	"matrix.token":              true,
	// El ejemplo de «ruta de los datos» de una API en Calcus (`calcus/traer_datos_pasos.go`):
	// lo que se teclea, igual en todos los idiomas.
	"data.items": true,
}

// tablaDeTiposDeAviso es la de «Por tipo» del Hub: qué tipos de aviso calla cada fila. Se
// comparan con el `type` que llega y no se traducen; que sean los de la web lo mira
// `TestLosTiposDeAvisosSonLosDeLaWeb`.
const tablaDeTiposDeAviso = "apps/hub/avisos_tipos.go"

// esTipoDeAviso: el campo `Tipos` de una fila o la tabla `TiposPartidos`. El resto de ese
// fichero, sus rótulos incluidos, se mira como cualquier otro.
func esTipoDeAviso(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.KeyValueExpr:
		campo, ok := n.Key.(*ast.Ident)
		return ok && campo.Name == "Tipos"
	case *ast.ValueSpec:
		return n.Names[0].Name == "TiposPartidos"
	}
	return false
}

// clavesDelArbol recorre `apps/fyne` y devuelve cada literal con forma de clave con el
// fichero donde está. Los `_test.go` quedan fuera: un test usa claves inventadas a
// propósito, para comprobar que el respaldo funciona.
func clavesDelArbol(t *testing.T) []usoDeClave {
	t.Helper()
	var usos []usoDeClave
	fset := token.NewFileSet()
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if d.Name() == "testdata" || d.Name() == "locales" || d.Name() == "build" {
				return fs.SkipDir
			}
			return nil
		case !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go"):
			return nil
		}
		source, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		supportOnly, err := testsource.IntegrationOnly(source)
		if err != nil {
			return err
		}
		if supportOnly {
			return nil
		}
		arbol, err := parser.ParseFile(fset, p, source, 0)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("..", p)
		rel = filepath.ToSlash(rel)
		ast.Inspect(arbol, func(n ast.Node) bool {
			if rel == tablaDeTiposDeAviso && esTipoDeAviso(n) {
				return false
			}
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			v, err := strconv.Unquote(lit.Value)
			if err != nil || !formaDeClave.MatchString(v) {
				return true
			}
			// `eu.sytue.calendar` es el identificador de paquete de `app.NewWithID`, en
			// DNS inverso: tiene forma de clave y no lo es. Va por prefijo y no por una
			// lista de TLD al principio, porque `io.button` —importar y exportar— SÍ es
			// una clave del catálogo de Contacts. Los nombres de D-Bus (`org.freedesktop.…`,
			// el portal de Wayland en `llamada/camara`) son lo mismo.
			if strings.HasPrefix(v, "eu.sytue.") || strings.HasPrefix(v, "org.freedesktop.") ||
				literalesQueNoSonClaves[v] ||
				slices.ContainsFunc(noSonClaves, func(e string) bool { return strings.HasSuffix(v, e) }) {
				return true
			}
			usos = append(usos, usoDeClave{v, rel})
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("recorriendo apps/fyne: %v", err)
	}
	return usos
}

// appDe dice qué catálogo de app ve un fichero, por el prefijo más largo de
// `catalogo`. Vacío = solo ve el común, que es lo correcto para `ui`, `tema` e
// `iconos`.
func appDe(fichero string) []string {
	var mejor []string
	largo := -1
	for prefijo, app := range catalogo {
		if strings.HasPrefix(fichero, prefijo+"/") && len(prefijo) > largo {
			mejor, largo = app, len(prefijo)
		}
	}
	return mejor
}

// abrirlos es cada catálogo por su directorio. appsEmbebidas la ata a los que hay.
var abrirlos = map[string]func() fs.FS{
	"bases": Bases, "calendar": Calendar, "cast": Cast, "console": Console, "contacts": Contacts,
	"drive": Drive, "erp": ERP, "mail": Mail, "notes": Notes, "office": Docs,
	"photos": Photos, "portal": Portal, "rooms": Rooms,
}

func de(app string) fs.FS { return abrirlos[app]() }

// appsEmbebidas son los directorios con catálogo que hay en la carpeta, que es la lista de
// verdad y no una escrita a mano al lado. Que el binario lleve los mismos lo mira
// TestSeEmbebeLaCarpetaEntera.
func appsEmbebidas(t *testing.T) []string {
	t.Helper()
	ingleses, err := filepath.Glob("*/en.json")
	if err != nil {
		t.Fatal(err)
	}
	apps := make([]string, 0, len(ingleses))
	for _, f := range ingleses {
		apps = append(apps, filepath.Dir(f))
	}
	slices.Sort(apps)
	if !slices.Equal(apps, slices.Sorted(maps.Keys(abrirlos))) {
		t.Fatalf("en la carpeta hay %v y se abren %v", apps, slices.Sorted(maps.Keys(abrirlos)))
	}
	return apps
}

// TestSeEmbebeLaCarpetaEntera: cada función abre SU carpeta, entera. Con las apps en
// variables sueltas es fácil copiar la línea de al lado, y ninguna otra prueba lo nota: las
// claves del catálogo equivocado también existen. Vale igual para los comprimidos
// (`go test -tags comprimido`).
//
// VISTO EN ROJO abriendo `portal` en Console.
func TestSeEmbebeLaCarpetaEntera(t *testing.T) {
	for _, app := range appsEmbebidas(t) {
		en, err := filepath.Glob(app + "/*.json")
		if err != nil {
			t.Fatal(err)
		}
		dentro, err := fs.Glob(de(app), "*.json")
		if err != nil || len(dentro) != len(en) {
			t.Errorf("%s: se embeben %d idiomas y hay %d (%v)", app, len(dentro), len(en), err)
		}
		for _, f := range en {
			quiero, err := os.ReadFile(f) //nolint:gosec // G304: la carpeta de este paquete.
			if err != nil {
				t.Fatal(err)
			}
			if got, err := fs.ReadFile(de(app), filepath.Base(f)); err != nil || !bytes.Equal(got, quiero) {
				t.Errorf("%s no es el que se embebe (%v)", f, err)
			}
		}
	}
}

func claves(t *testing.T, sub fs.FS, fichero string) map[string]bool {
	t.Helper()
	datos, err := fs.ReadFile(sub, fichero)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(datos, &m); err != nil {
		t.Fatalf("%s: %v", fichero, err)
	}
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

// clavesPropias son las claves de las tablas de textos PROPIAS de Sytue Office, por
// directorio: los `map[string][2]string` (español, inglés) de `local/` (con sus apps), `cmd-local/`, `ui/textos_modo.go` y `subida/`. Es
// el «catálogo local» de PLAN-EDICION-LOCAL §5.14, dado de alta aquí en vez de colarlo
// en `pendientes`: una clave de esas tablas no sale en pantalla tal cual, porque la
// traduce su propia tabla. Se leen del árbol sintáctico, no de una lista a mano.
func clavesPropias(t *testing.T) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	for _, raiz := range []string{
		filepath.Join("..", "local"), filepath.Join("..", "cmd-local"),
		filepath.Join("..", "ui", "textos_modo.go"), // sin cuenta en las apps de siempre (ADR 0116)
		filepath.Join("..", "subida"),               // y copiar luego a la cuenta lo guardado sin ella
	} {
		err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, 0)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel("..", filepath.Dir(ruta))
			dir := filepath.ToSlash(rel)
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				m, ok := lit.Type.(*ast.MapType)
				if !ok || !esIdent(m.Key, "string") {
					return true
				}
				v, ok := m.Value.(*ast.ArrayType)
				if !ok || v.Len == nil || !esIdent(v.Elt, "string") {
					return true
				}
				for _, e := range lit.Elts {
					kv, ok := e.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					if b, ok := kv.Key.(*ast.BasicLit); ok && b.Kind == token.STRING {
						if out[dir] == nil {
							out[dir] = map[string]bool{}
						}
						out[dir][strings.Trim(b.Value, "`\"")] = true
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func esIdent(e ast.Expr, nombre string) bool {
	i, ok := e.(*ast.Ident)
	return ok && i.Name == nombre
}
