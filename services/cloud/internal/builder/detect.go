// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package builder

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// DetectFramework decide el framework efectivo de un proyecto. Si el proyecto lo
// declara explícitamente, se respeta; con 'auto' se deduce de la configuración
// (build_command/output_dir) y, en su defecto, el builder inspecciona el repo en
// el Job de Kaniko (heurística de ficheros) — esa parte la hace el script de
// preparación del contexto. Aquí resolvemos la parte determinable sin clonar.
func DetectFramework(p domain.Project) domain.Framework {
	if p.Framework != "" && p.Framework != domain.FrameworkDetect {
		return p.Framework
	}
	switch {
	case strings.Contains(strings.ToLower(p.BuildCommand), "astro"):
		return domain.FrameworkAstro
	case p.OutputDir != "" && p.BuildCommand != "":
		return domain.FrameworkNode
	default:
		// 'auto' real: el contexto de build ejecuta el detector por ficheros
		// (astro.config.*, go.mod, package.json, Dockerfile, index.html).
		return domain.FrameworkDetect
	}
}

// ResolveBuildStrategy decide CÓMO construir un proyecto. Si el proyecto declara
// una estrategia explícita se respeta (override del usuario); con 'auto' (vacío)
// aplica el default razonable: solo 'auto' (framework sin resolver) usa Cloud
// Native Buildpacks, que auto-detectan el lenguaje SIN Dockerfile. Los frameworks
// gestionados (docker/astro/static/node/go) conservan su Dockerfile afinado
// —propio para 'docker', generado por GenerateDockerfile para el resto— vía
// Kaniko, que es lo que ya construían; optar por CNB en ellos es explícito
// (build_strategy='buildpacks'). La decisión se toma aquí (sin clonar) porque
// selecciona la forma del Job.
func ResolveBuildStrategy(p domain.Project, fw domain.Framework) domain.BuildStrategy {
	if p.BuildStrategy == domain.BuildStrategyDockerfile || p.BuildStrategy == domain.BuildStrategyBuildpacks {
		return p.BuildStrategy
	}
	if fw == domain.FrameworkDetect {
		return domain.BuildStrategyBuildpacks
	}
	return domain.BuildStrategyDockerfile
}

// DetectScript es el fragmento shell que corre dentro del initContainer de
// preparación del contexto para deducir el framework por ficheros del repo
// cuando es 'auto'. Devuelve la cadena para SYTUE_FRAMEWORK. Clean-room: lógica
// propia, sin código de terceros.
const DetectScript = `
detect_framework() {
  if [ -f Dockerfile ]; then echo docker; return; fi
  if ls astro.config.* >/dev/null 2>&1; then echo astro; return; fi
  if [ -f go.mod ]; then echo go; return; fi
  if [ -f package.json ]; then echo node; return; fi
  if [ -f index.html ]; then echo static; return; fi
  echo static
}
`

// generatedDockerfileName es el nombre del Dockerfile que Sytue Cloud genera y
// materializa (ConfigMap) para frameworks gestionados; también es la clave del
// ConfigMap y el subPath del montaje.
const generatedDockerfileName = "Dockerfile.sytue"

// generatedDockerfilePath es la ruta absoluta —dentro del /workspace compartido—
// donde el builder materializa el Dockerfile generado y que Kaniko lee vía
// --dockerfile. Debe coincidir con el MountPath del ConfigMap en kubeclient.go.
const generatedDockerfilePath = "/workspace/" + generatedDockerfileName

// DockerfileFor devuelve la ruta o el contenido de Dockerfile a usar. Para
// proyectos 'docker' se usa el Dockerfile del repo; para el resto, Sytue Cloud
// genera un Dockerfile estándar por framework (build reproducible, rootless,
// imagen mínima). El builder materializa este contenido en el contexto.
func DockerfileFor(fw domain.Framework, p domain.Project) string {
	if fw == domain.FrameworkDocker {
		// Ruta relativa al contexto; respeta root_dir.
		if p.RootDir != "" {
			return strings.TrimRight(p.RootDir, "/") + "/Dockerfile"
		}
		return "Dockerfile"
	}
	// Para frameworks gestionados se materializa /workspace/Dockerfile.sytue.
	return generatedDockerfilePath
}

// GenerateDockerfile produce un Dockerfile estándar para el framework dado. Son
// plantillas propias (clean-room) con imágenes base permisivas y contenedor
// final rootless/distroless o nginx estático.
//
// `vars` son los nombres de las variables del proyecto que la compilación puede leer: sin
// declararlas, un `VITE_API_URL` valía en la app en marcha y quedaba vacío en la web ya
// compilada, que es donde se usa.
func GenerateDockerfile(fw domain.Framework, p domain.Project, vars ...string) (string, error) {
	args, late := "", ""
	for _, v := range vars {
		if v == "NODE_ENV" {
			// Después de instalar: con NODE_ENV=production npm y pnpm se dejan fuera las
			// dependencias de desarrollo, que es donde está el compilador del sitio.
			late = "ARG NODE_ENV\n"
			continue
		}
		args += "ARG " + v + "\n"
	}
	build := firstNonEmpty(p.BuildCommand, defaultBuildCmd(fw))
	install := firstNonEmpty(p.InstallCmd, defaultInstallCmd(fw))
	out := firstNonEmpty(p.OutputDir, defaultOutputDir(fw))

	switch fw {
	case domain.FrameworkAstro, domain.FrameworkStatic, domain.FrameworkNode:
		// SSG/estático: se compila con las herramientas que pide el proyecto y se sirve
		// con un servidor estático mínimo. `.git` y nuestra receta se quitan al final: una
		// web cuya salida es la propia raíz los publicaba, con el historial entero dentro.
		dir := "/app/" + strings.Trim(out, "/")
		origen, err := json.Marshal([]string{dir, "/usr/share/nginx/html"})
		if err != nil {
			return "", fmt.Errorf("builder: directorio de salida: %w", err)
		}
		return fmt.Sprintf(`# Generado por Sytue DevX — NO editar
%sWORKDIR /app
%sCOPY . .
%s%s%s%s
RUN rm -rf /app/.git /app/%s
FROM nginxinc/nginx-unprivileged:stable AS run
COPY <<'SITIO' /etc/nginx/conf.d/default.conf
%sSITIO
COPY --from=build %s
EXPOSE %d
CMD ["sh", "-c", %q]
`, nodeToolchain(install+"\n"+build), args, runStep(install), late, runStep(build), analyticsInjectStep(dir), generatedDockerfileName,
			siteConf(fw == domain.FrameworkNode), origen, p.EffectiveAppPort(), siteStart), nil
	case domain.FrameworkGo:
		return fmt.Sprintf(`# Generado por Sytue DevX — NO editar
FROM golang:1.27.5@sha256:ccd523e6cd65ed286bca5101102192dae1e801ee758c6a9cc4fe2555664e460c AS build
WORKDIR /src
%s%sCOPY . .
%sFROM gcr.io/distroless/static:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
EXPOSE %d
ENTRYPOINT ["/app"]
`, args, late, runStep(goBuildCmd(p.BuildCommand)), p.EffectiveAppPort()), nil
	default:
		return "", fmt.Errorf("builder: sin plantilla de Dockerfile para framework %q", fw)
	}
}

// runStep es la instrucción que corre una orden del proyecto. Una de varias líneas —pegada
// tal cual del README— va como un guion que para al primer fallo: puesta en un RUN
// corriente, la segunda línea se leía como otra instrucción del Dockerfile.
func runStep(cmd string) string {
	cmd = strings.TrimSpace(strings.ReplaceAll(cmd, "\r\n", "\n"))
	if !strings.Contains(cmd, "\n") {
		return "RUN " + cmd + "\n"
	}
	return "RUN <<'ORDEN'\nset -e\n" + cmd + "\nORDEN\n"
}

const (
	bunImage = "oven/bun:1.5.0@sha256:01967713f1169462f5d7a800801b3371a1061262bb44b9425a9049cee5d8eed8"
	// nodeImage es Node 24, la última línea que trae corepack: con él salen pnpm y yarn en
	// la versión que fija el `packageManager` del proyecto.
	nodeImage = "node:24-bookworm@sha256:64af3819f9275802414d7cdc38c27e9d82bd564dec4d4da87d008255d36c63b4"
)

// toolRe reconoce los programas que un comando llama por su nombre.
var toolRe = regexp.MustCompile(`(^|[\s;&|(])(node|npm|npx|pnpm|pnpx|yarn|corepack|bun|bunx)([\s;&|)]|$)`)

// nodeToolchain es el principio del Dockerfile de un proyecto de Node: la imagen que trae
// lo que sus comandos usan. Con la de Bun para todos, el `npm ci` que ponemos nosotros
// mismos al ver un package-lock.json acababa en «npm: not found».
func nodeToolchain(cmds string) string {
	uses := map[string]bool{}
	for _, m := range toolRe.FindAllStringSubmatch(strings.ReplaceAll(cmds, " ", "  "), -1) {
		uses[strings.TrimSuffix(m[2], "x")] = true
	}
	bun := uses["bun"]
	delete(uses, "bun")
	if len(uses) == 0 {
		return "FROM " + bunImage + " AS build\n"
	}
	head := "FROM " + nodeImage + " AS build\n"
	if bun {
		head += "COPY --from=" + bunImage + " /usr/local/bin/bun /usr/local/bin/bun\n"
	}
	return head + "ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0\nRUN corepack enable\n"
}

// siteStart arranca nginx en el puerto que tenga el proyecto AHORA. Escrito al construir,
// cambiar el puerto en los ajustes o volver a una versión anterior al cambio dejaba el sitio
// escuchando en otro, y las copias nuevas no llegaban a estar listas. Solo se escribe en
// /tmp: el resto del disco es de solo lectura.
const siteStart = `echo "listen ${PORT:-8080};" > /tmp/listen.conf && exec nginx -g 'daemon off;'`

// siteConf es la configuración de nginx de un sitio estático. El puerto lo pone siteStart.
//
//   - absolute_redirect off: detrás del enrutador, `/precios` contestaba con una
//     redirección a `http://<sitio>:8080/precios/`, que desde fuera no existe.
//   - `/precios` sirve también `precios.html`, y lo que no existe, el 404.html del sitio.
//   - spa: una aplicación de una sola página sin 404.html contesta su index a cualquier
//     dirección suya, que es lo que hace que recargar en `/pedidos/12` funcione. Lo que
//     lleva extensión sigue dando 404: un script que falta no puede volver como HTML.
func siteConf(spa bool) string {
	rest := "=404"
	extra := ""
	if spa {
		rest = "@app"
		extra = `
  location ~ \.[A-Za-z0-9]+$ {
    try_files $uri =404;
  }
  location @app {
    error_page 404 /404.html;
    error_page 418 = @index;
    if (!-f $document_root/404.html) {
      return 418;
    }
    return 404;
  }
  location @index {
    try_files /index.html =404;
  }`
	}
	return fmt.Sprintf(`server {
  include /tmp/listen.conf;
  root /usr/share/nginx/html;
  index index.html;
  absolute_redirect off;
  server_tokens off;
  gzip on;
  gzip_vary on;
  gzip_proxied any;
  gzip_types text/css text/plain text/xml application/javascript application/json application/manifest+json application/xml image/svg+xml;
  error_page 404 /404.html;
  location / {
    try_files $uri $uri.html $uri/ %s;
  }%s
}
`, rest, extra)
}

// goBuildCmd compila el programa de un proyecto de Go en /out/app.
//
// `go build -o /out/app ./...` falla en cuanto el proyecto tiene más de un paquete, que
// son casi todos. Se busca el programa: el de la raíz o, si no, el único que haya. Con
// varios no se elige por nadie: se dice cuáles hay y cómo escoger. Un comando propio manda,
// y se recoge lo que deje.
func goBuildCmd(custom string) string {
	if custom = strings.TrimSpace(custom); custom != "" {
		// Una de varias líneas va suelta y no dentro de una lista con &&, donde `set -e` no
		// para al fallar la primera.
		then := " && "
		if strings.Contains(custom, "\n") {
			then = "\n"
		}
		return strings.Join([]string{
			`mkdir -p /out && touch /tmp/antes && export CGO_ENABLED=0`, custom,
			`{ [ -f /out/app ] || mv "$(find . -type f -perm -u+x -newer /tmp/antes -not -path './.git/*' | head -n 1)" /out/app; }`,
		}, then)
	}
	return `mkdir -p /out && p="$(go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./... | sed '/^$/d')" && ` +
		`r="$(go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' . 2>/dev/null || true)" && p="${r:-$p}" && ` +
		`if [ "$(printf '%s\n' "$p" | grep -c .)" -ne 1 ]; then ` +
		`echo "No se sabe que programa desplegar. Hay:" >&2; printf '%s\n' "$p" >&2; ` +
		`echo "Elige uno con el comando de build, por ejemplo: go build -o /out/app ./cmd/web" >&2; exit 1; fi && ` +
		`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/app "$p"`
}

// AnalyticsTag es la etiqueta que mide un sitio con Sytue Analytics. Se sirve
// desde el dominio del propio sitio —el Ingress del proyecto enruta /_sytue al
// colector (controller.applyIngress)—, así que no hay CORS, no hay dominio que
// un bloqueador pueda vetar y el cliente no toca su CSP.
const AnalyticsTag = `<script defer src="/_sytue/s.js"></script>`

// analyticsInjectStep es el paso de build que cablea Sytue Analytics en TODO el
// HTML que produce la app, sin que nadie pegue nada en su plantilla.
//
// Se inyecta SIEMPRE, esté la analítica activa o no, y eso es lo que hace que el
// complemento se encienda con un clic: quien decide si se mide es el colector
// —devuelve 404 en /_sytue/s.js si el hostname no está dado de alta
// (analyticshttp.serveScript)—, no esta etiqueta. Al revés, inyectar solo cuando
// está activa convertiría «activar la analítica» en «reconstruir y redesplegar la
// app», que es justo la fricción que el complemento viene a quitar.
//
// Tres detalles que no son de estilo:
//
//   - **Idempotente.** El `grep -q` salta el fichero que ya la trae: un usuario
//     que la pegó a mano en su plantilla contaría cada visita DOS veces, y una
//     analítica que miente es peor que no tenerla.
//   - **POSIX, no GNU.** Ni `sed -i` (BSD lo escribe distinto) ni `xargs -r` (BSD
//     no lo tiene): así el paso se puede EJECUTAR en el test desde cualquier
//     máquina en vez de solo leerse, y un test que solo se salta no comprueba nada.
//   - **El texto viaja como argumento**, no incrustado en el script: lleva comillas
//     dobles, y meterlas dentro del `sh -c` es la vía directa a un Dockerfile que
//     no parsea.
//
// Un HTML sin `</head>` se queda sin medir y no falla la build: es HTML legal,
// pero romper el despliegue de alguien por una etiqueta de analítica sería
// exactamente la prioridad al revés.
func analyticsInjectStep(dir string) string {
	return "RUN " + analyticsInjectCmd(dir)
}

// analyticsInjectCmd es el comando suelto, sin el `RUN`, para poder ejecutarlo tal
// cual en el test.
//
// El directorio sale de `output_dir`, que lo escribe el cliente, así que va
// entrecomillado: uno con un espacio —«mi salida»— partiría el `find` y dejaría
// la build rota por una etiqueta de analítica. Que el cliente ya pueda ejecutar
// lo que quiera en SU build (`RUN <build_command>`) no es razón para interpolar
// sin comillas: el día que este Dockerfile se genere para otra cosa, la costumbre
// es lo que queda.
func analyticsInjectCmd(dir string) string {
	return fmt.Sprintf(
		`find %s -name '*.html' -exec sh -c `+
			`'grep -q "$2" "$1" || { sed "s#</head>#$3</head>#" "$1" > "$1.sytue" && mv "$1.sytue" "$1"; }' `+
			`_ {} '/_sytue/s.js' '%s' ';'`,
		shellQuote(dir), AnalyticsTag,
	)
}

// shellQuote entrecomilla para `sh`: comillas simples, y las comillas simples de
// dentro se cierran, se escapan y se reabren ('\” es el idioma POSIX).
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func defaultBuildCmd(fw domain.Framework) string {
	switch fw {
	case domain.FrameworkAstro:
		return "bun run build"
	case domain.FrameworkNode:
		return "bun run build"
	default:
		return "true"
	}
}

func defaultInstallCmd(fw domain.Framework) string {
	switch fw {
	case domain.FrameworkAstro, domain.FrameworkNode:
		return "bun install --frozen-lockfile"
	default:
		return "true"
	}
}

func defaultOutputDir(fw domain.Framework) string {
	switch fw {
	case domain.FrameworkAstro:
		return "dist"
	case domain.FrameworkNode:
		return "dist"
	default:
		return "."
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
