// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/widgets/fuentes"
)

// TestNadiePublicaWidgetsDesdeLaVista: el widget nativo de cada app lo publica SOLO su
// Publicador (apps/nucleo/widgets/publicador.go), con una Fuente que no depende de la
// pantalla. Hasta el 2026-11-06 lo publicaban las cargas de cada pantalla con lo que
// tuvieran a la vista, y el widget de Calendar enseñaba el mes que se estuviera
// mirando (ADR 0078, enmienda). Una publicación nueva desde una pantalla pone esto en
// rojo.
func TestNadiePublicaWidgetsDesdeLaVista(t *testing.T) {
	publicar := regexp.MustCompile(`\bPublicarDetalle\(|\.Publicar\(|\bPublishDetail\(`)
	permitidos := []string{"nucleo/widgets/publicador.go", "nucleo/widgets/widgets.go"}
	for _, raiz := range []string{"..", filepath.Join("..", "..", "nucleo")} {
		err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
				return err
			}
			abs, _ := filepath.Abs(ruta)
			for _, p := range permitidos {
				if strings.HasSuffix(filepath.ToSlash(abs), p) {
					return nil
				}
			}
			fuente, err := os.ReadFile(ruta)
			if err != nil {
				return err
			}
			for n, linea := range strings.Split(string(fuente), "\n") {
				if publicar.MatchString(linea) && !strings.HasPrefix(strings.TrimSpace(linea), "//") {
					t.Errorf("%s:%d publica un widget fuera del Publicador: %s", ruta, n+1, strings.TrimSpace(linea))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestLosCmdUsanLaFuenteRegistrada: cada `cmd` monta su widget con Suite.FuenteWidget,
// que es fuentes.Registrada de su producto: la MISMA Fuente que lee el refresco sin
// ventana de Android, que no corre ningún `main`. Una Fuente montada a mano en un `cmd`
// haría que el widget enseñara una cosa con la app abierta y otra con ella cerrada.
//
// VISTO EN ROJO con `s.PublicadorWidget(fuentes.Mail(...))` en cmd/mail.
//
// Con el `main` ya en `secciones/<app>` (apps/fyne/conjunto), el widget lo monta el
// Seccion.Widget de allí, y es lo que se lee junto al `main`.
func TestLosCmdUsanLaFuenteRegistrada(t *testing.T) {
	mains, err := filepath.Glob(filepath.Join("..", "cmd", "*", "main.go"))
	if err != nil || len(mains) < 15 {
		t.Fatalf("no encuentro los cmd: %v (%d)", err, len(mains))
	}
	propia := regexp.MustCompile(`\bfuentes\.[A-Z][A-Za-z]*\(`)
	montan := 0
	for _, ruta := range mains {
		principal, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		fuente := string(principal)
		for _, f := range ficherosDeApp(t, filepath.Base(filepath.Dir(ruta))) {
			if strings.Contains(filepath.ToSlash(f), "/secciones/") {
				texto, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				fuente += "\n" + string(texto)
			}
		}
		if m := propia.FindString(fuente); m != "" {
			t.Errorf("%s construye su Fuente a mano (%s): usa s.FuenteWidget(t)", ruta, m)
		}
		if strings.Contains(fuente, "s.PublicadorWidget(s.FuenteWidget(") {
			montan++
		}
	}
	if montan != 15 {
		t.Fatalf("%d cmd montan el widget con FuenteWidget; son quince", montan)
	}
}

// sinAvisoDeEscritura son los `cmd` con widget que no envuelven ningún cliente con
// ClienteConAviso, y por qué. Uno nuevo con widget o lo envuelve o se apunta aquí.
var sinAvisoDeEscritura = map[string]string{
	// Su widget lo mueve el vivo del buzón (AvisarWidget), no sus escrituras.
	"mail": "vivo de Mail",
}

// vistasAjenas son las vistas por la API que abren el repositorio de OTRO producto, con
// el constructor de su cliente. ClienteConAviso envuelve solo los clientes del producto
// propio (sesion/widgets.go): con el de la app avisaría a SU widget, y el del otro
// producto lo publica su propia app. Una entrada que ya no se usa también es un fallo.
// VISTO EN ROJO con la libreta de Mail abierta con s.ClienteConAviso (entrada sin usar)
// y con api.NewNotes en su lugar (ajena sin apuntar).
var vistasAjenas = map[string]string{
	// La libreta de Contacts del buzón (cmd/mail/libreta.go): las sugerencias de Para,
	// CC y CCO, «Elegir de Contactos» y «Añadir a Contactos».
	"mail": "api.NewContacts",
	// El calendario de la agenda de «Hoy» y del widget de One (cmd/hub,
	// calendarioDeLaCuenta): One solo lo lee.
	"hub": "api.NewCalendars",
}

// TestLasVistasPorLaAPIAvisanAlWidget: una app de registros con la fuente del
// servidor en `legacy` monta su vista sobre la API (cifrado.AplicacionRegistros) y
// escribe con el cliente del campo `API`. Ese cliente tiene que ser el de
// ClienteConAviso: si no, crear un evento, un contacto o una nota no vuelve a publicar
// el widget, y al salir a la pantalla de inicio no queda nada pendiente que publicar.
// Es el fallo del dueño «siguen sin actualizarse» (2026-11-24): solo Rooms lo pasaba.
//
// VISTO EN ROJO con `api.NewCalendars(s.URL("calendar"), cuenta.HTTP(), nil)` en
// cmd/calendar: «cmd/calendar: el cliente api.NewCalendars de la vista por la API no
// avisa al widget».
func TestLasVistasPorLaAPIAvisanAlWidget(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "cmd", "*"))
	if err != nil {
		t.Fatal(err)
	}
	conVistaAPI := 0
	ajenasVistas := map[string]string{}
	for _, dir := range dirs {
		app := filepath.Base(dir)
		var widget, aviso bool
		for _, ruta := range ficherosDeApp(t, app) {
			texto, err := os.ReadFile(ruta)
			if err != nil {
				t.Fatal(err)
			}
			widget = widget || strings.Contains(string(texto), "s.PublicadorWidget(")
			// Drive y CertiPDF escriben en el Drive privado, que no pasa por HTTP: avisan
			// con api.Drive.ConAviso / api.PDF.ConAviso (TestElDrivePrivadoAvisaAlWidget).
			aviso = aviso || strings.Contains(string(texto), ".ClienteConAviso(") ||
				strings.Contains(string(texto), ".ConAviso(s.AvisarEscritura)") ||
				strings.Contains(string(texto), ".ConAviso(h.suite.AvisarEscritura)")
			f, err := parser.ParseFile(token.NewFileSet(), ruta, texto, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				campo, ok := n.(*ast.KeyValueExpr)
				if !ok {
					return true
				}
				nombre, ok := campo.Key.(*ast.Ident)
				vista, esFuncion := campo.Value.(*ast.FuncLit)
				if !ok || nombre.Name != "API" || !esFuncion {
					return true
				}
				conVistaAPI++
				ast.Inspect(vista.Body, func(n ast.Node) bool {
					if llamada, ok := n.(*ast.CallExpr); ok && clienteDeCuentaSinAviso(llamada) {
						if ajena, ok := vistasAjenas[app]; ok && ajena == expresion(llamada.Fun) {
							ajenasVistas[app] = ajena
							return true
						}
						t.Errorf("cmd/%s: el cliente %s de la vista por la API no avisa al widget: pásale s.ClienteConAviso(…)", app, expresion(llamada.Fun))
					}
					return true
				})
				return false
			})
		}
		if _, exento := sinAvisoDeEscritura[app]; widget && !aviso && !exento {
			t.Errorf("cmd/%s publica un widget y ninguna de sus escrituras le avisa (ClienteConAviso)", app)
		}
	}
	if conVistaAPI < 11 {
		t.Fatalf("solo %d vistas por la API; las apps de registros son once", conVistaAPI)
	}
	if !slices.Equal(slices.Sorted(maps.Keys(sinAvisoDeEscritura)), []string{"mail"}) {
		t.Fatal("la lista de excepciones ha cambiado: revisa por qué esa app no avisa")
	}
	if !maps.Equal(ajenasVistas, vistasAjenas) {
		t.Errorf("vistas por la API de otro producto: vistas %v, apuntadas %v", ajenasVistas, vistasAjenas)
	}
}

// clienteDeCuentaSinAviso: `api.NewX(…, cuenta.HTTP(), cliente, …)` cuyo cliente no
// es una llamada a ClienteConAviso.
func clienteDeCuentaSinAviso(llamada *ast.CallExpr) bool {
	sel, ok := llamada.Fun.(*ast.SelectorExpr)
	if !ok || !strings.HasPrefix(sel.Sel.Name, "New") {
		return false
	}
	if paquete, ok := sel.X.(*ast.Ident); !ok || paquete.Name != "api" {
		return false
	}
	for i, arg := range llamada.Args {
		sesion, ok := arg.(*ast.CallExpr)
		if !ok || expresion(sesion.Fun) != "cuenta.HTTP" || i+1 >= len(llamada.Args) {
			continue
		}
		cliente, ok := llamada.Args[i+1].(*ast.CallExpr)
		return !ok || !strings.HasSuffix(expresion(cliente.Fun), ".ClienteConAviso")
	}
	return false
}

func expresion(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return expresion(v.X) + "." + v.Sel.Name
	}
	return "?"
}

// TestElDrivePrivadoAvisaAlWidget: Drive y CertiPDF escriben en el Drive privado (la
// bóveda o Matrix), que no pasa por HTTP ni por ClienteConAviso. Hasta el 2026-11-24
// subir, renombrar, borrar o firmar no volvía a publicar su widget. Cada fachada privada
// de sus `cmd` sale con ConAviso(…AvisarEscritura): la de la pantalla de Drive (y la que
// sirve al proveedor de documentos del sistema), la de «Combinar PDF» y la de CertiPDF.
// Se lee todo lo que monta cada app (ficherosDeApp): su `cmd` y, si ya la tiene, su
// sección.
func TestElDrivePrivadoAvisaAlWidget(t *testing.T) {
	for app, quiero := range map[string][]string{
		"drive": {
			"clientesDrivePrivado(s.URL(\"drive\"), bound, repo, s.AvisarEscritura)",
			"data, err = account.WithPrivateData(repo)", "data = data.ConAviso(onWrite)",
			"screen.ConPDF(pdf.ConAviso(s.AvisarEscritura))",
		},
		"certipdf": {
			"WithPrivateDrive(repository)", "pdf = pdf.ConAviso(h.suite.AvisarEscritura)",
		},
	} {
		texto := codigoDeApp(t, app)
		for _, q := range quiero {
			if !strings.Contains(texto, q) {
				t.Errorf("cmd/%s no dice %q: sus escrituras en el Drive privado no avisan al widget", app, q)
			}
		}
		privadas := strings.Count(texto, "WithPrivateData(") + strings.Count(texto, "WithPrivateDrive(")
		if avisos := strings.Count(texto, ".ConAviso("); avisos < privadas {
			t.Errorf("cmd/%s: %d fachadas privadas y solo %d con ConAviso", app, privadas, avisos)
		}
	}
}

// planesCompartidos son las apps de registros cuyo plan de Matrix vive en `cifrado`
// porque otro `cmd` abre el mismo repositorio: la llamada con la que su `cmd` le pasa su
// AvisarEscritura y el fichero del plan. VISTO EN ROJO con cmd/contacts pasándole nil y
// con el plan de cifrado poniendo `OnWrite: nil`.
var planesCompartidos = map[string]struct{ llamada, fichero string }{
	"contacts": {
		"cifrado.NewContactsApplicationPlan(ctx, resources, s, s.AvisarEscritura)",
		filepath.Join("..", "cifrado", "contacts_application.go"),
	},
	// El calendario lo abre también One, para su agenda (ADR 0078, enmienda del
	// 2026-12-05).
	"calendar": {
		"cifrado.NewCalendarApplicationPlan(ctx, resources, s, s.AvisarEscritura)",
		filepath.Join("..", "cifrado", "calendar_application.go"),
	},
	// Bases, el ERP y Notes los abre también One, para la actividad reciente (ADR 0078,
	// enmienda del 2026-12-06). VISTO EN ROJO (2026-12-06) con cmd/bases y cmd/notes
	// pasándole nil: «cmd/notes: sus escrituras en el repositorio privado no avisan al
	// widget (OnWrite)», y lo mismo cmd/bases.
	"bases": {
		"cifrado.NewBasesApplicationPlan(ctx, resources, s, s.AvisarEscritura)",
		filepath.Join("..", "cifrado", "registros_de_one.go"),
	},
	"erp": {
		"cifrado.NewERPApplicationPlan(ctx, resources, s, string(l), s.AvisarEscritura)",
		filepath.Join("..", "cifrado", "registros_de_one.go"),
	},
	"notes": {
		"cifrado.NewNotesApplicationPlan(ctx, resources, suite, suite.AvisarEscritura, nuevoNotepads(resources))",
		filepath.Join("..", "cifrado", "registros_de_one.go"),
	},
}

// TestLasAppsDeRegistrosEnMatrixLeenYAvisanDesdeSuRepositorio: con la cuenta en Matrix,
// una app de registros lee y escribe en su repositorio privado, que no pasa por HTTP. Su
// widget tiene que leer ESE repositorio (Suite.WidgetDesdeRegistrosPrivados, al montar
// la vista de Matrix) y cada escritura aceptada en él tiene que avisarle
// (cifrado.RecordApplicationConfig.OnWrite = AvisarEscritura). Hasta el 2026-11-25 el
// widget leía la fuente del servidor, congelada, y ninguna escritura le avisaba.
//
// Contacts no arma su plan en su `cmd`: lo comparte con Mail, que abre la misma libreta
// (cifrado.NewContactsApplicationPlan, planesCompartidos). Ahí el `cmd` tiene que pasarle
// SU AvisarEscritura, y el plan, ponerlo en OnWrite.
func TestLasAppsDeRegistrosEnMatrixLeenYAvisanDesdeSuRepositorio(t *testing.T) {
	apps := map[string]string{
		"bases": "bases", "calendar": "calendar", "cast": "cast", "contacts": "contacts", "erp": "erp",
		"notes": "notes", "photos": "photos", "docus": "docs", "calcus": "sheets", "diapos": "slides",
	}
	for app, producto := range apps {
		if !fuentes.DeRegistros(producto) {
			t.Errorf("%s no es una app de registros para el widget", producto)
		}
		texto := codigoDeApp(t, app)
		if !strings.Contains(texto, ".WidgetDesdeRegistrosPrivados(") {
			t.Errorf("cmd/%s no monta su widget sobre el repositorio privado", app)
		}
		avisa := regexp.MustCompile(`OnWrite:\s*suite\.AvisarEscritura|OnWrite:\s*onWrite`).MatchString(texto) &&
			strings.Contains(texto, "suite.AvisarEscritura")
		if plan, ok := planesCompartidos[app]; ok {
			compartido, err := os.ReadFile(plan.fichero)
			if err != nil {
				t.Fatal(err)
			}
			avisa = strings.Contains(texto, plan.llamada) &&
				regexp.MustCompile(`OnWrite:\s*onWrite,`).MatchString(string(compartido))
		}
		if !avisa {
			t.Errorf("cmd/%s: sus escrituras en el repositorio privado no avisan al widget (OnWrite)", app)
		}
	}
	for _, producto := range []string{"drive", "pdf", "mail", "rooms", "one"} {
		if fuentes.DeRegistros(producto) {
			t.Errorf("%s no es una app de registros", producto)
		}
	}
}
