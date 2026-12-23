// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command vaciar-bucket vacía por completo un bucket S3 versionado, incluidas
// versiones antiguas y marcas de borrado.
//
//	go run ./tools/vaciar-bucket <bucket>
//
// Credenciales: SYTUE_S3_ACCESS_KEY / SYTUE_S3_SECRET_KEY (o AWS_ACCESS_KEY_ID /
// AWS_SECRET_ACCESS_KEY). Región: SCW_DEFAULT_REGION, fr-par por defecto.
//
// Existe porque borrar los objetos de un bucket versionado NO lo deja vacío: las
// versiones anteriores y las marcas de borrado siguen ahí y S3 responde
// BucketNotEmpty al intentar destruirlo. `force_destroy` de OpenTofu tampoco
// resuelve el caso concreto de un renombrado: como el nombre fuerza reemplazo, el
// borrado se ejecuta con el valor que hay en el ESTADO —false—, no con el nuevo.
//
// Solo biblioteca estándar y firma SigV4 a mano (tools/internal/sigv4), a
// propósito: la máquina desde la que se opera no tiene aws-cli, rclone ni boto3,
// y una recuperación no es el momento de instalar una cadena de dependencias
// nueva. Antes era deploy/sytue-git/bin/vaciar-bucket.py; los mensajes y los
// códigos de salida son los mismos.
package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/sigv4"
)

// espacioS3 es el espacio de nombres XML del protocolo S3: una cadena, no se le
// hace ninguna petición.
const espacioS3 = "http://s3.amazonaws.com/doc/2006-03-01/"

// trabajadores son los borrados en paralelo.
const trabajadores = 8

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr, nuevoCliente()))
}

// cliente habla con el Object Storage. En pruebas, base apunta a un servidor local.
type cliente struct {
	base  string // https://s3.<región>.scw.cloud
	host  string // s3.<región>.scw.cloud, lo que entra en la firma
	cred  sigv4.Credenciales
	http  *http.Client
	ahora func() time.Time
}

func nuevoCliente() *cliente {
	region := os.Getenv("SCW_DEFAULT_REGION")
	if region == "" {
		region = "fr-par"
	}
	host := "s3." + region + ".scw.cloud"
	return &cliente{
		base: "https://" + host,
		host: host,
		cred: sigv4.Credenciales{Region: region},
		// Tope siempre: una llamada saliente sin límite es la que deja la
		// herramienta colgada sin fallar, que es peor que fallar.
		http:  &http.Client{Timeout: 60 * time.Second, CheckRedirect: sinRedirecciones},
		ahora: time.Now,
	}
}

func sinRedirecciones(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// errorHTTP es una respuesta que no es 2xx; se imprime como lo hacía urllib.
type errorHTTP struct {
	codigo int
	razon  string
	cuerpo []byte
}

func (e *errorHTTP) Error() string { return fmt.Sprintf("HTTP Error %d: %s", e.codigo, e.razon) }

// peticion firma y envía; ruta va sin codificar y consulta como pares clave-valor.
func (c *cliente) peticion(metodo, ruta string, consulta map[string]string) ([]byte, error) {
	rutaCodificada := comopython.Citar(ruta, "/")
	claves := make([]string, 0, len(consulta))
	for k := range consulta {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	pares := make([]string, 0, len(claves))
	for _, k := range claves {
		pares = append(pares, comopython.Citar(k, "")+"="+comopython.Citar(consulta[k], ""))
	}
	canonica := strings.Join(pares, "&")

	url := c.base + rutaCodificada
	if canonica != "" {
		url += "?" + canonica
	}
	// G704: el host es el Object Storage de Scaleway de la región del operador
	// (s3.<región>.scw.cloud) y la ruta, el bucket de la línea de órdenes.
	req, err := http.NewRequestWithContext(context.Background(), metodo, url, http.NoBody) //nolint:gosec // G704: ver arriba.
	if err != nil {
		return nil, err
	}
	// Los bytes de la URL tienen que ser los mismos que se firmaron.
	req.URL.RawPath = rutaCodificada
	req.URL.RawQuery = canonica
	sigv4.Firmar(sigv4.Peticion{Metodo: metodo, Host: c.host, Ruta: rutaCodificada, Consulta: canonica},
		c.cred, c.ahora()).Poner(req.Header)

	resp, err := c.http.Do(req) //nolint:gosec // G704: la URL de arriba, sin redirecciones.
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	cuerpo, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		razon := strings.TrimPrefix(resp.Status, strconv.Itoa(resp.StatusCode)+" ")
		return nil, &errorHTTP{codigo: resp.StatusCode, razon: razon, cuerpo: cuerpo}
	}
	return cuerpo, nil
}

// nodo es un elemento XML con sus hijos y su texto, lo justo para recorrer la
// respuesta de ListObjectVersions.
type nodo struct {
	nombre xml.Name
	texto  string
	hijos  []*nodo
}

func leerXML(datos []byte) (*nodo, error) {
	d := xml.NewDecoder(bytes.NewReader(datos)) //nolint:gosec // G709: árbol de elementos y texto, sin tipos ni entidades externas; respuesta de nuestro Object Storage.
	var pila []*nodo
	var raiz *nodo
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &nodo{nombre: t.Name}
			if len(pila) > 0 {
				padre := pila[len(pila)-1]
				padre.hijos = append(padre.hijos, n)
			} else if raiz == nil {
				raiz = n
			}
			pila = append(pila, n)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		case xml.CharData:
			// Como ElementTree, el texto es lo que hay antes del primer hijo.
			if n := len(pila); n > 0 && len(pila[n-1].hijos) == 0 {
				pila[n-1].texto += string(t)
			}
		}
	}
	if raiz == nil {
		return nil, errors.New("respuesta XML vacía")
	}
	return raiz, nil
}

// Scaleway devuelve los <Version> y <DeleteMarker> con `xmlns=""`, es decir,
// anulando el espacio de nombres que declara la raíz. Un parser que busque el
// nombre cualificado —lo correcto contra AWS— no encuentra NINGUNO y devuelve
// cero en silencio: el bucket parece vacío y el borrado falla luego con
// BucketNotEmpty sin que nada explique por qué. Se busca por nombre local, sin
// espacio o con el de S3.
func (n *nodo) hijosLlamados(nombre string) []*nodo {
	var salida []*nodo
	for _, h := range n.hijos {
		if h.nombre.Local == nombre && (h.nombre.Space == "" || h.nombre.Space == espacioS3) {
			salida = append(salida, h)
		}
	}
	return salida
}

func (n *nodo) textoDe(nombre string) string {
	if hs := n.hijosLlamados(nombre); len(hs) > 0 {
		return hs[0].texto
	}
	return ""
}

type objeto struct{ clave, version string }

// listar devuelve TODO lo que hay: versiones y marcas de borrado.
func (c *cliente) listar(bucket string) ([]objeto, error) {
	var objetos []objeto
	marcaClave, marcaVersion := "", ""
	for {
		consulta := map[string]string{"versions": "", "max-keys": "1000"}
		if marcaClave != "" {
			consulta["key-marker"] = marcaClave
		}
		if marcaVersion != "" {
			consulta["version-id-marker"] = marcaVersion
		}
		datos, err := c.peticion(http.MethodGet, "/"+bucket, consulta)
		if err != nil {
			return nil, err
		}
		raiz, err := leerXML(datos)
		if err != nil {
			return nil, err
		}
		for _, etiqueta := range []string{"Version", "DeleteMarker"} {
			for _, n := range raiz.hijosLlamados(etiqueta) {
				objetos = append(objetos, objeto{n.textoDe("Key"), n.textoDe("VersionId")})
			}
		}
		if raiz.textoDe("IsTruncated") != "true" {
			return objetos, nil
		}
		marcaClave = raiz.textoDe("NextKeyMarker")
		marcaVersion = raiz.textoDe("NextVersionIdMarker")
	}
}

// borrarTodo borra en paralelo y devuelve los fallos, «clave: error».
func (c *cliente) borrarTodo(bucket string, objetos []objeto) []string {
	tareas := make(chan objeto)
	var (
		mu     sync.Mutex
		fallos []string
		grupo  sync.WaitGroup
	)
	for range trabajadores {
		grupo.Go(func() {
			for o := range tareas {
				_, err := c.peticion(http.MethodDelete, "/"+bucket+"/"+o.clave, map[string]string{"versionId": o.version})
				if err != nil {
					mu.Lock()
					fallos = append(fallos, o.clave+": "+err.Error())
					mu.Unlock()
				}
			}
		})
	}
	for _, o := range objetos {
		tareas <- o
	}
	close(tareas)
	grupo.Wait()
	return fallos
}

func ejecutar(args []string, salida, errores io.Writer, c *cliente) int {
	if len(args) != 1 {
		fmt.Fprintln(errores, "uso: vaciar-bucket <bucket>")
		return 1
	}
	bucket := args[0]

	c.cred.Acceso = primeraNoVacia("SYTUE_S3_ACCESS_KEY", "AWS_ACCESS_KEY_ID")
	c.cred.Secreto = primeraNoVacia("SYTUE_S3_SECRET_KEY", "AWS_SECRET_ACCESS_KEY")
	if c.cred.Acceso == "" || c.cred.Secreto == "" {
		fmt.Fprintln(errores, "faltan las credenciales S3 (SYTUE_S3_ACCESS_KEY/SECRET_KEY)")
		return 1
	}

	objetos, err := c.listar(bucket)
	var e *errorHTTP
	switch {
	case errors.As(err, &e) && e.codigo == http.StatusNotFound:
		fmt.Fprintf(salida, "%s no existe; nada que vaciar\n", bucket)
		return 0
	case errors.As(err, &e):
		fmt.Fprintf(errores, "no se pudo listar %s: %d %s\n", bucket, e.codigo, primeros(comopython.DecodificarUTF8(e.cuerpo), 300))
		return 1
	case err != nil:
		fmt.Fprintf(errores, "no se pudo listar %s: %v\n", bucket, err)
		return 1
	}

	if len(objetos) == 0 {
		fmt.Fprintf(salida, "%s ya está vacío\n", bucket)
		return 0
	}

	fmt.Fprintf(salida, "%s: %d versiones y marcas por borrar\n", bucket, len(objetos))
	if fallos := c.borrarTodo(bucket, objetos); len(fallos) > 0 {
		for _, f := range fallos[:min(len(fallos), 10)] {
			fmt.Fprintf(errores, "  fallo: %s\n", f)
		}
		fmt.Fprintf(errores, "%d borrados fallaron; %s sigue sin estar vacío\n", len(fallos), bucket)
		return 1
	}
	fmt.Fprintf(salida, "%s vaciado por completo\n", bucket)
	return 0
}

func primeraNoVacia(nombres ...string) string {
	for _, n := range nombres {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}

// primeros son los n primeros caracteres de s, como s[:n] en Python.
func primeros(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
