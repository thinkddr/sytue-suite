// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/xmlpy"
)

const (
	espacioAndroid = "http://schemas.android.com/apk/res/android"
	attr           = "{" + espacioAndroid + "}"
	nombre         = attr + "name"
	espacioTools   = "{http://schemas.android.com/tools}"
)

var registrados = map[string]string{espacioAndroid: "android"}

// declarado es lo que un AAR pide al manifiesto de la app: la clave (la etiqueta,
// `queries/<etiqueta>` o `application@<atributo>`) y el nombre.
type declarado struct{ clave, nombre string }

// componentes es lo que entra en el manifiesto de la app, de lo que declaran los AAR.
// Las meta-datos `com.google.firebase.components:*` del servicio de descubrimiento son
// los registradores de componentes de ML Kit: van todos los que declaren los AAR del
// árbol.
var componentes = map[declarado]bool{
	// ML Kit se inicializa con este proveedor (MlKitContext) antes que nada de la app.
	{"provider", "com.google.mlkit.common.internal.MlKitInitProvider"}: true,
	// Y encuentra sus componentes por las meta-datos de este servicio (no se arranca nunca).
	{"service", "com.google.mlkit.common.internal.MlKitComponentDiscoveryService"}: true,
	// La versión de Play Services con la que se compiló basement, que él mismo comprueba.
	{"meta-data", "com.google.android.gms.version"}: true,
	// La Prompt API se enlaza con el servicio de AICore: su permiso y verlo (Android 11+).
	{"uses-permission", "com.google.android.apps.aicore.service.BIND_SERVICE"}: true,
	{"queries/package", "com.google.android.aicore"}:                           true,
}

// descartados es lo que se deja fuera a sabiendas, con su porqué en la cabecera y en
// docs/operations.md.
var descartados = map[declarado]bool{
	// El transporte de registros de Google (métricas de uso de ML Kit): sin su servicio de
	// descubrimiento no hay canal, y sin sus servicios de programación no se sube nada. Y
	// sin ellos sobran el estado de la red que pedía.
	{"service", "com.google.android.datatransport.runtime.backends.TransportBackendDiscovery"}:                               true,
	{"service", "com.google.android.datatransport.runtime.scheduling.jobscheduling.JobInfoSchedulerService"}:                 true,
	{"receiver", "com.google.android.datatransport.runtime.scheduling.jobscheduling.AlarmManagerSchedulerBroadcastReceiver"}: true,
	{"uses-permission", "android.permission.ACCESS_NETWORK_STATE"}:                                                           true,
	// INTERNET ya lo pide la app (manifiesto de empaquetar.sh): no se duplica.
	{"uses-permission", "android.permission.INTERNET"}: true,
	// El diálogo de «actualiza Play Services» de play-services-base: la app no lo abre
	// nunca (Ajustes dice en su lugar qué falta).
	{"activity", "com.google.android.gms.common.api.GoogleApiActivity"}: true,
	// androidx.startup arranca EmojiCompat (vistas de appcompat) y ProcessLifecycleOwner:
	// nada del camino de la Prompt API los usa, y la ventana es la de Fyne.
	{"provider", "androidx.startup.InitializationProvider"}: true,
	// androidx.core: el permiso propio de ContextCompat.registerReceiver sin exportar en
	// Android < 13 (ML Kit GenAI no registra receptores) y su fábrica de componentes.
	{"permission", "${applicationId}.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION"}:      true,
	{"uses-permission", "${applicationId}.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION"}: true,
	{"application@appComponentFactory", "androidx.core.app.CoreComponentFactory"}:    true,
}

// declaracion es una de las de un AAR, con su elemento.
type declaracion struct {
	declarado
	elemento *xmlpy.Elemento
}

func valorDe(e *xmlpy.Elemento, n string) string {
	v, _ := e.Valor(n)
	return v
}

// declaraciones es todo lo que un AAR pide al manifiesto de la app; falla si algo no
// está revisado en componentes ni en descartados.
func declaraciones(manifiesto []byte, origen string) (string, []declaracion, error) {
	raiz, err := xmlpy.Analizar(manifiesto)
	if err != nil {
		return "", nil, fmt.Errorf("el manifiesto de %s: %w", origen, err)
	}
	paquete := valorDe(raiz, "package")
	var salida []declaracion
	anadir := func(clave, n string, e *xmlpy.Elemento) {
		salida = append(salida, declaracion{declarado{clave, n}, e})
	}
	for _, e := range raiz.Hijos {
		switch e.Etiqueta {
		case "uses-sdk": // el mínimo y el objetivo los fija empaquetar.sh
		case "uses-permission", "permission":
			anadir(e.Etiqueta, valorDe(e, nombre), e)
		case "queries":
			for _, q := range e.Hijos {
				n, ok := q.Valor(nombre)
				if !ok {
					n = valorDe(q, attr+"authorities")
				}
				anadir("queries/"+q.Etiqueta, n, q)
			}
		case "application":
			for _, a := range e.Atributos {
				if !strings.HasPrefix(a.Nombre, espacioTools) {
					anadir("application@"+strings.ReplaceAll(a.Nombre, attr, ""), a.Valor, e)
				}
			}
			for _, c := range e.Hijos {
				n := valorDe(c, nombre)
				if strings.HasPrefix(n, ".") {
					n = paquete + n
				}
				anadir(c.Etiqueta, n, c)
			}
		default:
			anadir(e.Etiqueta, "", e)
		}
	}
	for _, d := range salida {
		if !componentes[d.declarado] && !descartados[d.declarado] {
			return "", nil, salir("%s declara %s «%s», que no está revisado (componentes o descartados de "+
				"tools/android-mlkit): mira qué hace antes de meterlo o dejarlo fuera.", origen, d.clave, d.nombre)
		}
	}
	return paquete, salida, nil
}

// sinTools es una copia de un elemento sin los atributos del espacio `tools` (los usa
// solo Gradle), ni texto ni cola.
func sinTools(e *xmlpy.Elemento) *xmlpy.Elemento {
	copia := xmlpy.Nuevo(e.Etiqueta)
	for _, a := range e.Atributos {
		if !strings.HasPrefix(a.Nombre, espacioTools) {
			copia.Atributos = append(copia.Atributos, a)
		}
	}
	for _, h := range e.Hijos {
		copia.Anadir(sinTools(h))
	}
	return copia
}

// servicios junta los META-INF/services de un JAR (ServiceLoader) por nombre, sin
// comentarios ni líneas repetidas.
type servicios struct {
	orden  []string
	lineas map[string][]string
}

func (s *servicios) leer(jar []byte) error {
	z, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		return err
	}
	ultimo := ultimos(z.File)
	for _, f := range z.File {
		n := f.Name
		if !strings.HasPrefix(n, "META-INF/services/") || strings.HasSuffix(n, "/") {
			continue
		}
		datos, err := leerZip(ultimo[n])
		if err != nil {
			return err
		}
		if !utf8.Valid(datos) {
			return fmt.Errorf("%s no es UTF-8", n)
		}
		clave := n[len("META-INF/services/"):]
		if _, ok := s.lineas[clave]; !ok {
			s.orden = append(s.orden, clave)
			s.lineas[clave] = []string{}
		}
		for _, l := range comopython.Lineas(string(datos)) {
			l, _, _ = strings.Cut(l, "#")
			l = comopython.Recortar(l)
			if l != "" && !contiene(s.lineas[clave], l) {
				s.lineas[clave] = append(s.lineas[clave], l)
			}
		}
	}
	return nil
}

func contiene(l []string, x string) bool {
	for _, y := range l {
		if y == x {
			return true
		}
	}
	return false
}

// ultimos es `ZipFile.read(nombre)`: con un nombre repetido, la última entrada.
func ultimos(fs []*zip.File) map[string]*zip.File {
	m := map[string]*zip.File{}
	for _, f := range fs {
		m[f.Name] = f
	}
	return m
}

func leerZip(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	return io.ReadAll(r)
}

// recogido es lo que preparar junta de los AAR para el manifiesto.
type recogido struct {
	permisos, consultas []string
	aplicacion          []*xmlpy.Elemento
	servicio            *xmlpy.Elemento
	registradores       map[string]string
}

func (r *recogido) anadir(d declaracion) error {
	switch d.clave {
	case "uses-permission":
		if !contiene(r.permisos, d.nombre) {
			r.permisos = append(r.permisos, d.nombre)
		}
	case "queries/package":
		if !contiene(r.consultas, d.nombre) {
			r.consultas = append(r.consultas, d.nombre)
		}
	case "service":
		if r.servicio == nil {
			r.servicio = sinTools(d.elemento)
		}
		for _, m := range d.elemento.Todos("meta-data") {
			n, ok1 := m.Valor(nombre)
			v, ok2 := m.Valor(attr + "value")
			if !ok1 || !ok2 {
				return fmt.Errorf("%s declara una meta-data sin nombre o sin valor", d.nombre)
			}
			r.registradores[n] = v
		}
	default:
		for _, x := range r.aplicacion {
			if valorDe(x, nombre) == d.nombre {
				return nil
			}
		}
		r.aplicacion = append(r.aplicacion, sinTools(d.elemento))
	}
	return nil
}

// preparar deja en salida lo que d8, aapt2 y javac necesitan de ML Kit, sin red.
func (m *mlkit) preparar(cache, salida string) error {
	if err := os.RemoveAll(salida); err != nil {
		return err
	}
	for _, d := range []string{"jars", "res", "rtxt"} {
		if err := comopython.CrearCarpetas(filepath.Join(salida, d)); err != nil {
			return err
		}
	}
	filas, err := leerFijado(rutaFijado(m.fyne))
	if err != nil {
		return err
	}
	p := &preparacion{salida: salida, r: &recogido{registradores: map[string]string{}}, s: &servicios{lineas: map[string][]string{}}}
	for _, f := range filas {
		if f.tipo == "pom" {
			continue
		}
		fichero := filepath.Join(cache, f.fichero())
		if !enCache(fichero, f.suma) {
			return salir("falta %s:%s:%s en la caché %s (o no casa su suma): `bajar` primero.", f.grupo, f.artefacto, f.version, ruta(cache))
		}
		if f.tipo == "jar" {
			err = p.jar(f, fichero)
		} else {
			err = p.aar(f, fichero)
		}
		if err != nil {
			return err
		}
	}
	if err := p.r.comprobar(); err != nil {
		return err
	}
	if err := escribir(filepath.Join(salida, "manifiesto.xml"), xmlpy.Documento(p.r.manifiesto(), registrados)); err != nil {
		return err
	}
	if err := p.s.escribir(filepath.Join(salida, "servicios", "META-INF", "services")); err != nil {
		return err
	}
	jars, _ := filepath.Glob(filepath.Join(salida, "jars", "*.jar"))
	rtxt, _ := filepath.Glob(filepath.Join(salida, "rtxt", "*.txt"))
	fmt.Fprintf(m.salida, "ML Kit: %d JAR, %d bibliotecas con recursos, %d con R, %d registradores, permisos %s\n",
		len(jars), p.conRecursos, len(rtxt), len(p.r.registradores), strings.Join(p.r.permisos, " "))
	return nil
}

// escribir deja cada servicio en carpeta, con sus líneas.
func (s *servicios) escribir(carpeta string) error {
	for _, clave := range s.orden {
		var b strings.Builder
		for _, l := range s.lineas[clave] {
			b.WriteString(l + "\n")
		}
		if err := comopython.CrearCarpetas(carpeta); err != nil {
			return err
		}
		if err := escribir(filepath.Join(carpeta, clave), []byte(b.String())); err != nil {
			return err
		}
	}
	return nil
}

// preparacion es lo que `preparar` lleva de una biblioteca a la siguiente.
type preparacion struct {
	salida      string
	r           *recogido
	s           *servicios
	conRecursos int // los AAR con recursos hasta ahora
}

// jar copia un JAR tal cual y junta sus servicios.
func (p *preparacion) jar(f fila, fichero string) error {
	datos, err := os.ReadFile(fichero) //nolint:gosec // G304: de la caché, con su suma comprobada.
	if err != nil {
		return err
	}
	if err := escribir(filepath.Join(p.salida, "jars", f.artefacto+"-"+f.version+".jar"), datos); err != nil {
		return err
	}
	return p.s.leer(datos)
}

// aar saca de un AAR sus JAR, sus recursos (en res/<n>-<artefacto>, con n el número de
// AAR con recursos hasta él), su R.txt y lo que pide al manifiesto.
func (p *preparacion) aar(f fila, fichero string) error {
	z, err := zip.OpenReader(fichero)
	if err != nil {
		return err
	}
	defer func() { _ = z.Close() }()
	ultimo := ultimos(z.File)
	nombres := make([]string, 0, len(ultimo))
	for k := range ultimo {
		nombres = append(nombres, k)
	}
	sort.Strings(nombres)
	origen := f.grupo + ":" + f.artefacto + ":" + f.version
	if err := p.jarsDe(f, origen, nombres, ultimo); err != nil {
		return err
	}
	manifiesto, ok := ultimo["AndroidManifest.xml"]
	if !ok {
		return fmt.Errorf("%s no trae AndroidManifest.xml", origen)
	}
	datos, err := leerZip(manifiesto)
	if err != nil {
		return err
	}
	paquete, decl, err := declaraciones(datos, origen)
	if err != nil {
		return err
	}
	if err := p.recursos(f, nombres, ultimo); err != nil {
		return err
	}
	// La R de la biblioteca: los símbolos que su código ve (los de su R.txt), con los
	// identificadores de la tabla final, que pone tools/android-widgets al enlazar.
	if rtxt, ok := ultimo["R.txt"]; ok {
		datos, err := leerZip(rtxt)
		if err != nil {
			return err
		}
		if len(bytes.Trim(datos, " \t\n\r\v\f")) > 0 {
			if err := escribir(filepath.Join(p.salida, "rtxt", paquete+".txt"), datos); err != nil {
				return err
			}
		}
	}
	for _, d := range decl {
		if !componentes[d.declarado] {
			continue
		}
		if err := p.r.anadir(d); err != nil {
			return err
		}
	}
	return nil
}

// jarsDe copia el classes.jar y los libs/*.jar de un AAR, en orden, y junta sus
// servicios; para en el primer fichero de jni/ (código nativo, que no está previsto).
func (p *preparacion) jarsDe(f fila, origen string, nombres []string, ultimo map[string]*zip.File) error {
	for _, x := range nombres {
		if strings.HasPrefix(x, "jni/") {
			return salir("%s trae código nativo (%s): no está previsto.", origen, x)
		}
		esLib := strings.HasPrefix(x, "libs/") && strings.HasSuffix(x, ".jar")
		if x != "classes.jar" && !esLib {
			continue
		}
		datos, err := leerZip(ultimo[x])
		if err != nil {
			return err
		}
		sufijo := ""
		if esLib {
			sufijo = "-" + raizDe(path.Base(x))
		}
		if err := escribir(filepath.Join(p.salida, "jars", f.artefacto+"-"+f.version+sufijo+".jar"), datos); err != nil {
			return err
		}
		if err := p.s.leer(datos); err != nil {
			return err
		}
	}
	return nil
}

// recursos extrae los res/ de un AAR, si trae alguno, en su carpeta numerada.
func (p *preparacion) recursos(f fila, nombres []string, ultimo map[string]*zip.File) error {
	var res []string
	for _, x := range nombres {
		if strings.HasPrefix(x, "res/") && !strings.HasSuffix(x, "/") {
			res = append(res, x)
		}
	}
	if len(res) == 0 {
		return nil
	}
	p.conRecursos++
	destino := filepath.Join(p.salida, "res", fmt.Sprintf("%02d-%s", p.conRecursos, f.artefacto))
	for _, x := range res {
		if err := extraerA(ultimo[x], filepath.Join(destino, filepath.FromSlash(x[len("res/"):]))); err != nil {
			return err
		}
	}
	return nil
}

// raizDe es el `Path(nombre).stem` de un «*.jar»: sin la extensión, salvo que no haya
// nada delante (para Python, «.jar» es un fichero oculto sin extensión).
func raizDe(base string) string {
	if base == ".jar" {
		return base
	}
	return strings.TrimSuffix(base, ".jar")
}

func extraerA(f *zip.File, destino string) error {
	datos, err := leerZip(f)
	if err != nil {
		return err
	}
	if err := comopython.CrearCarpetas(filepath.Dir(destino)); err != nil {
		return err
	}
	return escribir(destino, datos)
}

func escribir(ruta string, datos []byte) error {
	return comopython.Escribir(ruta, datos)
}

// comprobar exige que el árbol declare justo los componentes revisados y algún
// registrador de ML Kit.
func (r *recogido) comprobar() error {
	hallado := map[declarado]bool{}
	for _, p := range r.permisos {
		hallado[declarado{"uses-permission", p}] = true
	}
	for _, q := range r.consultas {
		hallado[declarado{"queries/package", q}] = true
	}
	for _, x := range r.aplicacion {
		hallado[declarado{x.Etiqueta, valorDe(x, nombre)}] = true
	}
	if r.servicio != nil {
		hallado[declarado{"service", valorDe(r.servicio, nombre)}] = true
	}
	faltan, sobran := diferencia(componentes, hallado), diferencia(hallado, componentes)
	if len(faltan) > 0 || len(sobran) > 0 {
		return salir("el árbol ya no declara %s (o declara %s): ¿ha cambiado el arranque de ML Kit?", reprPares(faltan), reprPares(sobran))
	}
	for k := range r.registradores {
		if strings.HasPrefix(k, "com.google.firebase.components:") {
			return nil
		}
	}
	return errSalida{"ningún AAR del árbol registra componentes de ML Kit: ¿ha cambiado el arranque?"}
}

func diferencia(a, b map[declarado]bool) []declarado {
	var salida []declarado
	for k := range a {
		if !b[k] {
			salida = append(salida, k)
		}
	}
	sort.Slice(salida, func(i, j int) bool {
		if salida[i].clave != salida[j].clave {
			return salida[i].clave < salida[j].clave
		}
		return salida[i].nombre < salida[j].nombre
	})
	return salida
}

// reprPares es `repr(sorted(pares))` de Python: [('clave', 'nombre'), …].
func reprPares(pares []declarado) string {
	partes := make([]string, 0, len(pares))
	for _, p := range pares {
		partes = append(partes, "("+comopython.Repr(p.clave)+", "+comopython.Repr(p.nombre)+")")
	}
	return "[" + strings.Join(partes, ", ") + "]"
}

// manifiesto es el de manifiesto.xml: los permisos, las consultas, lo de <application>
// y el servicio de descubrimiento con TODOS los registradores, en orden.
func (r *recogido) manifiesto() *xmlpy.Elemento {
	r.servicio.Hijos = nil
	claves := make([]string, 0, len(r.registradores))
	for k := range r.registradores {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		r.servicio.Sub("meta-data", xmlpy.Atributo{Nombre: nombre, Valor: k}, xmlpy.Atributo{Nombre: attr + "value", Valor: r.registradores[k]})
	}
	raiz := xmlpy.Nuevo("manifest")
	for _, p := range r.permisos {
		raiz.Sub("uses-permission", xmlpy.Atributo{Nombre: nombre, Valor: p})
	}
	q := raiz.Sub("queries")
	for _, c := range r.consultas {
		q.Sub("package", xmlpy.Atributo{Nombre: nombre, Valor: c})
	}
	app := raiz.Sub("application")
	for _, e := range append(r.aplicacion, r.servicio) {
		app.Anadir(e)
	}
	return raiz
}
