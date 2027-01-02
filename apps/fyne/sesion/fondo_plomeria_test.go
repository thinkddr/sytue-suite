// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
)

// TestLosCmdCarganTrasLaEscena: iOS lanza la app sin escena para refrescar su widget y
// corre el `main` entero (fondo.go). Lo que ese `main` hace al arrancar —sin contar lo
// que espera a un gesto o a un AlCambiar, que la suite retiene hasta la escena— no puede
// cargar la pantalla, entrar ni lanzar rutinas: todo eso va dentro de CuandoHayaEscena.
//
// Se sigue el flujo del `main` de cada `cmd/<app>`: sus sentencias, las funciones
// locales que llama, las funciones del paquete `main` y los literales que se invocan en
// el acto. No se entra en los literales que se guardan (un botón, AlAbrirURL, AlVolver)
// ni en los de AlCambiar.
//
// Un `main` que ejecuta su sección (`conjunto.Solo`, `apps/fyne/conjunto`) se sigue
// igual por los tres sitios por los que pasa ahora: lo que el `main` hace antes, el
// esqueleto de conjunto.SoloCon y lo que la sección hace en él antes de la escena —su
// Traductor, su Widget, su Montar y la Barra de la Montada que devuelve—. Lo que va en
// Montada.Arrancar es lo que SoloCon corre ya con escena, y no se recorre.
//
// Es una lista POSITIVA: de los valores de otros paquetes —la app, la ventana, la barra,
// la pantalla de cada producto— antes de la escena solo se llama a lo de
// permitidoAntesDeLaEscena (construir, configurar, registrar receptores, montar y
// arrancar el bucle). Cualquier otro método, como `p.MostrarPortada`, `c.Reloj` o
// `c.Cargar`, se marca: una carga con otro nombre no se cuela. Las funciones de paquete
// (los constructores) y los métodos del propio `main`, cuyo cuerpo se recorre, sí.
//
// VISTO EN ROJO: con `p.MostrarPortada(...)` de cmd/certipdf fuera de CuandoHayaEscena;
// y con un `go` en el Montar de secciones/bases.
func TestLosCmdCarganTrasLaEscena(t *testing.T) {
	cmds, err := filepath.Glob(filepath.Join("..", "cmd", "*"))
	if err != nil {
		t.Fatal(err)
	}
	vistos := 0
	for _, dir := range cmds {
		fallos, conSuite := cargasAntesDeLaEscena(t, dir)
		if !conSuite {
			continue // el demo no abre sesión
		}
		vistos++
		for _, f := range fallos {
			t.Errorf("%s: %s, fuera de CuandoHayaEscena: corre también con la app lanzada solo para el widget", dir, f)
		}
	}
	if vistos != 15 {
		t.Fatalf("se han mirado %d cmd con sesión, y la suite tiene quince", vistos)
	}
}

// cargasAntesDeLaEscena devuelve lo que el `main` de dir hace al arrancar sin esperar a
// la escena, y si abre la sesión de la suite (él mismo o la sección que ejecuta).
func cargasAntesDeLaEscena(t *testing.T, dir string) (fallos []string, conSuite bool) {
	t.Helper()
	fset := token.NewFileSet()
	p := leerPaquete(t, fset, dir)
	if p.principal == nil {
		return nil, false
	}
	if suite, _ := suiteDe(p.principal.Body, nil); suite != "" {
		return p.recorrer(p.principal.Body, suite, ""), true
	}
	seccion := seccionQueEjecuta(t, p)
	if seccion == "" {
		return nil, false
	}
	// Una sección suelta: lo que el `main` hace antes de dársela a conjunto.Solo (sin
	// sesión todavía), el esqueleto de SoloCon y lo que la sección hace dentro de él.
	fallos = p.recorrer(p.principal.Body, "", "")
	c := leerPaquete(t, fset, filepath.Join("..", "conjunto"))
	solo, ok := c.funciones["SoloCon"]
	if !ok {
		t.Fatal("conjunto ya no tiene SoloCon: el `main` de las secciones sueltas está en otro sitio")
	}
	suite, _ := suiteDe(solo.Body, nil)
	fallos = append(fallos, c.recorrer(solo.Body, suite, "")...)
	sec := leerPaquete(t, fset, filepath.Join("..", filepath.FromSlash(seccion)))
	entradas := sec.entradas()
	if len(entradas) == 0 {
		t.Fatalf("%s no declara con qué se monta (conjunto.Seccion{Montar: …})", seccion)
	}
	for _, e := range entradas {
		fallos = append(fallos, sec.recorrer(e.cuerpo, e.suite, e.contexto)...)
	}
	sort.Strings(fallos)
	return fallos, true
}

// paquete es lo que el recorrido necesita de un paquete: sus funciones y métodos (por
// nombre), los paquetes que importa (nombre → ruta), su `main` si lo tiene y sus
// ficheros, sin las pruebas.
type paquete struct {
	fset      *token.FileSet
	funciones map[string]*ast.FuncDecl
	paquetes  map[string]string
	principal *ast.FuncDecl
	ficheros  []*ast.File
}

func leerPaquete(t *testing.T, fset *token.FileSet, dir string) *paquete {
	t.Helper()
	ficheros, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	p := &paquete{fset: fset, funciones: map[string]*ast.FuncDecl{}, paquetes: map[string]string{}}
	for _, nombre := range ficheros {
		if strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		fuente, err := os.ReadFile(nombre)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, nombre, fuente, 0)
		if err != nil {
			t.Fatal(err)
		}
		p.ficheros = append(p.ficheros, f)
		for _, im := range f.Imports {
			ruta, _ := strconv.Unquote(im.Path.Value)
			p.paquetes[nombreImportado(im)] = ruta
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				if fd.Recv == nil && fd.Name.Name == "main" {
					p.principal = fd
				} else {
					p.funciones[fd.Name.Name] = fd
				}
			}
		}
	}
	return p
}

// recorrer devuelve lo que cuerpo hace antes de la escena: suite es la variable con la
// sesión de la suite y contexto la del *conjunto.Contexto (vacías si no las hay).
func (p *paquete) recorrer(cuerpo ast.Node, suite, contexto string) []string {
	r := &recorrido{
		fset: p.fset, suite: suite, contexto: contexto, paquetes: p.paquetes,
		funciones: p.funciones, locales: map[string]*ast.FuncLit{}, hechos: map[string]bool{},
	}
	r.mirar(cuerpo, false)
	return r.fallos
}

// moduloFyne es la ruta de los paquetes de apps/fyne.
const moduloFyne = "git.sytue.eu/sytue/one/apps/fyne/"

// seccionQueEjecuta es el directorio, relativo a apps/fyne, de la sección que el `main`
// da a conjunto.Solo o conjunto.SoloCon (`secciones/bases` de `bases.Seccion`), o "" si
// no ejecuta ninguna.
func seccionQueEjecuta(t *testing.T, p *paquete) string {
	t.Helper()
	dir := ""
	ast.Inspect(p.principal.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) == 0 || !esSelector(c.Fun, "conjunto", "Solo") && !esSelector(c.Fun, "conjunto", "SoloCon") {
			return true
		}
		if s, ok := c.Args[len(c.Args)-1].(*ast.SelectorExpr); ok {
			if id, ok := s.X.(*ast.Ident); ok && strings.HasPrefix(p.paquetes[id.Name], moduloFyne) {
				dir = strings.TrimPrefix(p.paquetes[id.Name], moduloFyne)
				return false
			}
		}
		t.Fatalf("%s: no sé de qué paquete es la sección que se ejecuta", p.fset.Position(c.Pos()))
		return false
	})
	return dir
}

// entrada es una función de una sección que conjunto.SoloCon llama antes de la escena.
type entrada struct {
	cuerpo          *ast.BlockStmt
	suite, contexto string
}

// entradas son el Traductor, el Widget y el Montar del conjunto.Seccion que declara el
// paquete, y la Barra y el Bucle de cada conjunto.Montada que construye (que cierran
// sobre la suite de Montar). Arrancar, AlActivar y los demás corren con escena.
func (p *paquete) entradas() []entrada {
	var es, deMontada []entrada
	for _, f := range p.ficheros {
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			switch {
			case esSelector(lit.Type, "conjunto", "Seccion"):
				for _, campo := range []string{"Traductor", "Widget", "Montar"} {
					if tipo, cuerpo := p.funcionDe(valorDe(lit, campo)); cuerpo != nil {
						suite, contexto := suiteDe(cuerpo, tipo)
						es = append(es, entrada{cuerpo, suite, contexto})
					}
				}
			case esSelector(lit.Type, "conjunto", "Montada"):
				for _, campo := range []string{"Barra", "Bucle"} {
					if _, cuerpo := p.funcionDe(valorDe(lit, campo)); cuerpo != nil {
						deMontada = append(deMontada, entrada{cuerpo: cuerpo})
					}
				}
			}
			return true
		})
	}
	for i := range deMontada {
		for _, e := range es {
			if e.contexto != "" {
				deMontada[i].suite, deMontada[i].contexto = e.suite, e.contexto
			}
		}
	}
	return append(es, deMontada...)
}

// valorDe es el valor del campo `campo` de un literal con claves, o nil.
func valorDe(lit *ast.CompositeLit, campo string) ast.Expr {
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == campo {
				return kv.Value
			}
		}
	}
	return nil
}

// funcionDe es la firma y el cuerpo de una función del paquete dada como valor: un
// literal, una función o un método propio. Una de otro paquete (`bases.Traductor`) no
// se recorre, como no se recorren los constructores.
func (p *paquete) funcionDe(e ast.Expr) (*ast.FuncType, *ast.BlockStmt) {
	switch x := e.(type) {
	case *ast.FuncLit:
		return x.Type, x.Body
	case *ast.Ident:
		if fd, ok := p.funciones[x.Name]; ok {
			return fd.Type, fd.Body
		}
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok && p.paquetes[id.Name] != "" {
			return nil, nil
		}
		if fd, ok := p.funciones[x.Sel.Name]; ok && fd.Recv != nil {
			return fd.Type, fd.Body
		}
	}
	return nil, nil
}

// suiteDe es la variable con la sesión de la suite en cuerpo —la que se asigna de
// sesion.Abrir o del Suite del contexto, o el parámetro *sesion.Suite— y la del
// parámetro *conjunto.Contexto de tipo, si lo hay.
func suiteDe(cuerpo ast.Node, tipo *ast.FuncType) (suite, contexto string) {
	if tipo != nil && tipo.Params != nil {
		for _, campo := range tipo.Params.List {
			estrella, ok := campo.Type.(*ast.StarExpr)
			if !ok || len(campo.Names) == 0 {
				continue
			}
			switch {
			case esSelector(estrella.X, "sesion", "Suite"):
				suite = campo.Names[0].Name
			case esSelector(estrella.X, "conjunto", "Contexto"):
				contexto = campo.Names[0].Name
			}
		}
	}
	ast.Inspect(cuerpo, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || len(a.Lhs) != len(a.Rhs) {
			return true
		}
		for i, rhs := range a.Rhs {
			id, ok := a.Lhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			if c, ok := rhs.(*ast.CallExpr); ok && esSelector(c.Fun, "sesion", "Abrir") ||
				contexto != "" && esSelector(rhs, contexto, "Suite") {
				suite = id.Name
			}
		}
		return true
	})
	return suite, contexto
}

func esSelector(e ast.Expr, x, sel string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != sel {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	return ok && (x == "" || id.Name == x)
}

// nombreImportado es el nombre con que un fichero usa un import: el suyo si lo renombra;
// si no, el último elemento de la ruta que no es una versión (`fyne.io/fyne/v2` es `fyne`).
func nombreImportado(im *ast.ImportSpec) string {
	if im.Name != nil {
		return im.Name.Name
	}
	ruta, _ := strconv.Unquote(im.Path.Value)
	nombre := path.Base(ruta)
	if len(nombre) > 1 && nombre[0] == 'v' && strings.Trim(nombre[1:], "0123456789") == "" {
		nombre = path.Base(path.Dir(ruta))
	}
	return nombre
}

// permitidoAntesDeLaEscena son los métodos de valores de otros paquetes a los que un
// `main` puede llamar con la app lanzada solo para el widget: ninguno lee de la red ni
// carga una pantalla. Añadir uno aquí pide mirar qué hace.
func permitidoAntesDeLaEscena(metodo string) bool {
	switch metodo {
	case
		// la app, la ventana y su lienzo
		"NewWindow", "SetContent", "Resize", "SetPadded", "SetMainMenu", "SetOnClosed", "SetCloseIntercept",
		"SetOnDropped", "SetOnTypedRune", "Settings", "SetTheme", "ThemeVariant", "Canvas",
		"Metadata", "Driver", "Device", "IsMobile", "Orientation",
		"SetTitle",
		// sincronización en memoria (sync.Mutex)
		"Lock", "Unlock",
		// el bucle de la app: lo que espera a la escena ya está apuntado. Bucle es el
		// propio de una sección suelta (Montada.Bucle), que se recorre aparte
		"ShowAndRun", "Run", "Quit", "Bucle",
		// textos y estado ya leído; Nombre es el de una marca (iconos.Producto)
		"T", "Locale", "Dentro", "Organizacion", "Nombre",
		// los pasos de una sección en conjunto.SoloCon: el catálogo, el widget nativo y la
		// barra. Sus cuerpos se recorren aparte (entradas), con la suite de la sección
		"Traductor", "Widget", "Barra",
		// la barra de la suite (ui.BarraSuite) y sus opciones
		"Montar", "Objeto", "Atajos", "Avisos", "Desplazable", "ClaveTitulo",
		"CederAtajoSi", "CallarAvisosSi", "AlActuarEnAviso",
		// ui.BarraSuite.PonerMenu: la barra de menús de macOS, que no pide nada; en el iPhone, que
		// es quien lanza sin escena, no hace nada
		"PonerMenu",
		// cifrado.DriveOficina: pone su franja, vacía, encima de la app. El Drive de la bóveda
		// no se abre hasta que alguien pulsa «Guardar en Drive»
		"Envolver",
		// enganches de cada producto, sin red: guardan lo que se les da
		"Portada", "PonerAbrir", "ImportarAlAbrir", "Conexion", "CambiarSesion",
		// la bandeja del Hub: lee lo ya cargado y apunta receptores; Refresh repinta el menú
		"AccesosBandeja", "RecientesBandeja", "AlCambiarHoy", "AlCambiarSinLeer", "Refresh":
		return true
	}
	// Con y Con…: las opciones de la vista del Hub y de la barra (ConDrive, ConCuenta…),
	// que solo guardan.
	return metodo == "Con" || len(metodo) > 3 && strings.HasPrefix(metodo, "Con") && unicode.IsUpper(rune(metodo[3]))
}

type recorrido struct {
	fset      *token.FileSet
	suite     string
	contexto  string
	paquetes  map[string]string
	funciones map[string]*ast.FuncDecl
	locales   map[string]*ast.FuncLit
	hechos    map[string]bool
	fallos    []string
}

func (r *recorrido) fallo(n ast.Node, que string) {
	p := r.fset.Position(n.Pos())
	// Relativo a apps/fyne: con una sección suelta, el fallo puede estar en el `main`, en
	// conjunto o en la sección.
	r.fallos = append(r.fallos, filepath.ToSlash(strings.TrimPrefix(p.Filename, ".."+string(filepath.Separator)))+":"+strconv.Itoa(p.Line)+" "+que)
}

// cuerpo recorre una vez cada función local o del paquete en cada contexto.
func (r *recorrido) cuerpo(clave string, n ast.Node, tras bool) {
	if n == nil {
		return
	}
	k := clave + map[bool]string{true: "|tras", false: "|antes"}[tras]
	if r.hechos[k] {
		return
	}
	r.hechos[k] = true
	r.mirar(n, tras)
}

// mirar recorre n sabiendo si corre ya con escena (`tras`).
func (r *recorrido) mirar(n ast.Node, tras bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, rhs := range x.Rhs {
				if lit, ok := rhs.(*ast.FuncLit); ok && i < len(x.Lhs) {
					if id, ok := x.Lhs[i].(*ast.Ident); ok {
						r.locales[id.Name] = lit
						continue
					}
				}
				r.mirar(rhs, tras)
			}
			return false
		case *ast.FuncLit:
			return false // se guarda para luego: un gesto, una URL, AlCambiar…
		case *ast.GoStmt:
			if !tras {
				r.fallo(x, "lanza una rutina")
				return false
			}
			r.llamada(x.Call, tras)
			return false
		case *ast.CallExpr:
			r.llamada(x, tras)
			return false
		}
		return true
	})
}

func (r *recorrido) llamada(c *ast.CallExpr, tras bool) {
	if f, ok := c.Fun.(*ast.SelectorExpr); ok && f.Sel.Name == "CuandoHayaEscena" && r.esSuite(f.X) {
		for _, a := range c.Args {
			r.argumento(a, true)
		}
		return
	}
	switch f := c.Fun.(type) {
	case *ast.FuncLit:
		r.mirar(f.Body, tras)
	case *ast.Ident:
		if lit, ok := r.locales[f.Name]; ok {
			r.cuerpo("local:"+f.Name, lit.Body, tras)
		} else if fd, ok := r.funciones[f.Name]; ok {
			r.cuerpo("func:"+f.Name, fd.Body, tras)
		}
	case *ast.SelectorExpr:
		id, _ := f.X.(*ast.Ident)
		esSuite := r.esSuite(f.X)
		esPaquete := id != nil && r.paquetes[id.Name] != ""
		// Un método propio con el nombre de una función de otro paquete (Contexto.Abrir y
		// sesion.Abrir) no es esa función.
		fd, propio := r.funciones[f.Sel.Name]
		propio = propio && fd.Recv != nil && !esPaquete
		switch {
		case !tras && !esSuite && f.Sel.Name == "Arrancar":
			r.fallo(c, "arranca la pantalla ("+nombreDe(f)+")")
		case !tras && esSuite && f.Sel.Name == "Entrar":
			r.fallo(c, "abre el inicio de sesión")
		case !tras && !esSuite && !esPaquete && !propio && !permitidoAntesDeLaEscena(f.Sel.Name):
			r.fallo(c, "llama a "+nombreDe(f)+", que no está en permitidoAntesDeLaEscena")
		}
		if propio {
			r.cuerpo("metodo:"+f.Sel.Name, fd.Body, tras)
		}
		r.mirar(f.X, tras)
	}
	for _, a := range c.Args {
		r.mirar(a, tras)
	}
}

// esSuite dice si e es la sesión de la suite: su variable o, en una sección, el Suite
// de su contexto (`c.Suite`).
func (r *recorrido) esSuite(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return r.suite != "" && x.Name == r.suite
	case *ast.SelectorExpr:
		return r.contexto != "" && esSelector(x, r.contexto, "Suite")
	}
	return false
}

// argumento recorre lo que se pasa a CuandoHayaEscena: un literal, una función local o
// un método del paquete.
func (r *recorrido) argumento(a ast.Expr, tras bool) {
	switch x := a.(type) {
	case *ast.FuncLit:
		r.mirar(x.Body, tras)
	case *ast.Ident:
		if lit, ok := r.locales[x.Name]; ok {
			r.cuerpo("local:"+x.Name, lit.Body, tras)
		}
	}
}

func nombreDe(s *ast.SelectorExpr) string {
	if id, ok := s.X.(*ast.Ident); ok {
		return id.Name + "." + s.Sel.Name
	}
	return s.Sel.Name
}

// TestLosRefrescosDelWidgetVanAlMismoRitmo: «continuo» con la app al fondo o cerrada es
// lo que dejan las plataformas, y las tres piezas lo piden igual: la tarea de refresco de
// iOS (CadaRefrescoEnFondo), la relectura de la línea de tiempo de WidgetKit
// (SytueWidgetTimeline.reread) y el trabajo periódico de Android (RefrescoReglas.CADA_MS),
// cada 15 min, que es el mínimo de JobScheduler y lo que Apple recomienda. Antes, iOS
// pedía 30 min, la línea de tiempo no se releía hasta la caducidad (`.atEnd`, 24 h) y
// Android iba cada hora.
func TestLosRefrescosDelWidgetVanAlMismoRitmo(t *testing.T) {
	if CadaRefrescoEnFondo != 15*time.Minute {
		t.Fatalf("iOS pide el refresco cada %s; quiero 15 min", CadaRefrescoEnFondo)
	}
	fuentes := map[string]string{
		filepath.Join("..", "xcode", "widgets", "Snapshot.swift"):                              "static let reread: TimeInterval = 15 * 60",
		filepath.Join("..", "xcode", "widgets", "Widgets.swift"):                               "policy: .after(SytueWidgetTimeline.rereadDate(now: date, expiry: expiry))",
		filepath.Join("..", "android", "java", "eu", "sytue", "nativo", "RefrescoReglas.java"): "static final long CADA_MS = 15L * 60 * 1000;",
	}
	for ruta, quiero := range fuentes {
		texto, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(texto), quiero) {
			t.Errorf("%s no dice %q", ruta, quiero)
		}
	}
	widgets, err := os.ReadFile(filepath.Join("..", "xcode", "widgets", "Widgets.swift"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(widgets), "policy: .atEnd") {
		t.Error("Widgets.swift vuelve a `.atEnd`: lo publicado al fondo no se vería hasta la caducidad")
	}
}
