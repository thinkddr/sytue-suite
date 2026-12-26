// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package builder

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"k8s.io/client-go/kubernetes/fake"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// El Dockerfile se pide a BuildKit por su carpeta y su nombre. Con la ruta entera en
// `filename` no lo encontraba en ningún proyecto con receta nuestra ni en un monorepo.
func TestBuildKitEncuentraElDockerfile(t *testing.T) {
	for _, c := range []struct{ nombre, sub, dockerfile, contexto, receta, fichero string }{
		{"receta nuestra", "", generatedDockerfilePath, "/workspace", "/workspace", "Dockerfile.sytue"},
		{"receta nuestra en un subdirectorio", "apps/web", generatedDockerfilePath, "/workspace/apps/web", "/workspace", "Dockerfile.sytue"},
		{"Dockerfile del repositorio", "", "Dockerfile", "/workspace", "/workspace", "Dockerfile"},
		{
			"Dockerfile del subdirectorio", "apps/web", DockerfileFor(domain.FrameworkDocker, domain.Project{RootDir: "apps/web"}),
			"/workspace/apps/web", "/workspace/apps/web", "Dockerfile",
		},
	} {
		args := buildctlArgs(KanikoRequest{ContextSub: c.sub, Dockerfile: c.dockerfile, Destination: "rg/x:t"}, "main")
		for _, a := range []string{"--local=context=" + c.contexto, "--local=dockerfile=" + c.receta, "--opt=filename=" + c.fichero} {
			if !slices.Contains(args, a) {
				t.Errorf("%s: falta %q en %q", c.nombre, a, args)
			}
		}
	}
}

// buildkitd no guarda su estado dentro del contexto que está leyendo, y tiene un /tmp.
func TestElConstructorNoEscribeEnElContexto(t *testing.T) {
	job := newKubeJobClientFor(fake.NewSimpleClientset(), KubeJobConfig{}).buildJob(JobSpec{Name: "b", Namespace: "ns"})
	build := containerByName(job.Spec.Template.Spec.InitContainers, "build")
	for _, e := range build.Env {
		if (e.Name == "HOME" || e.Name == "XDG_RUNTIME_DIR") && strings.HasPrefix(e.Value, "/workspace") {
			t.Errorf("%s=%s está dentro del contexto", e.Name, e.Value)
		}
	}
	if m := mountByName(build.VolumeMounts, "tmp"); m == nil || m.MountPath != "/tmp" {
		t.Error("buildctl-daemonless.sh necesita /tmp y el rootfs es de solo lectura")
	}
}

// La imagen en la que se compila trae lo que los comandos usan.
func TestLaImagenTraeLasHerramientasDelProyecto(t *testing.T) {
	const node, bun = "FROM node:24", "FROM oven/bun"
	for _, c := range []struct {
		install, build, base string
		copiaBun             bool
	}{
		{"", "", bun, false},
		{"npm ci", "npm run build", node, false},
		{"pnpm install --frozen-lockfile", "pnpm run build", node, false},
		{"yarn install", "yarn build", node, false},
		{"bun install", "bunx vite build", bun, false},
		{"bun install", "npm run build", node, true},
		{"bun install", "cd web&&npx vite build", node, true},
		{"bun install", "echo npm-run-all", bun, false},
	} {
		df, err := GenerateDockerfile(domain.FrameworkNode, domain.Project{InstallCmd: c.install, BuildCommand: c.build})
		if err != nil {
			t.Fatal(err)
		}
		if i := strings.Index(df, "\n"); !strings.HasPrefix(df[i+1:], c.base) {
			t.Errorf("%q + %q: no parte de %s:\n%s", c.install, c.build, c.base, df)
		}
		if got := strings.Contains(df, "COPY --from=oven/bun"); got != c.copiaBun {
			t.Errorf("%q + %q: trae bun = %v", c.install, c.build, got)
		}
	}
}

// Un sitio cuya salida es la raíz del repositorio no publica el historial de git.
func TestUnSitioEstaticoNoPublicaSuHistorial(t *testing.T) {
	df, err := GenerateDockerfile(domain.FrameworkStatic, domain.Project{})
	if err != nil {
		t.Fatal(err)
	}
	quita, copia := strings.Index(df, "RUN rm -rf /app/.git /app/Dockerfile.sytue"), strings.Index(df, `COPY --from=build ["/app/.",`)
	if quita < 0 || copia < 0 || quita > copia {
		t.Errorf("el .git tiene que quitarse antes de copiar la salida:\n%s", df)
	}
}

// Las variables que no son secretas se declaran en la receta; si no, BuildKit las ignora.
func TestLasVariablesLleganALaCompilacion(t *testing.T) {
	for _, fw := range []domain.Framework{domain.FrameworkNode, domain.FrameworkGo} {
		df, err := GenerateDockerfile(fw, domain.Project{}, "VITE_API_URL")
		if err != nil {
			t.Fatal(err)
		}
		if arg, run := strings.Index(df, "ARG VITE_API_URL\n"), strings.Index(df, "COPY . ."); arg < 0 || arg > run {
			t.Errorf("%s: falta declarar la variable antes de compilar:\n%s", fw, df)
		}
	}
	job := newKubeJobClientFor(fake.NewSimpleClientset(), KubeJobConfig{}).buildpacksJob(JobSpec{
		Name: "b", Namespace: "ns", BuildEnv: map[string]string{"VITE_API_URL": "https://api.ejemplo.eu"},
	})
	for _, nombre := range []string{"cnb-build"} {
		m := mountByName(containerByName(job.Spec.Template.Spec.InitContainers, nombre).VolumeMounts, "build-env")
		if m == nil || m.MountPath != "/platform/env/VITE_API_URL" || m.SubPath != "VITE_API_URL" {
			t.Errorf("%s no recibe las variables: %+v", nombre, m)
		}
	}
}

// NODE_ENV=production se declara después de instalar: antes, npm y pnpm se dejan fuera las
// dependencias de desarrollo y no hay con qué compilar.
func TestNODEENVNoSeComeLasDependencias(t *testing.T) {
	df, err := GenerateDockerfile(domain.FrameworkNode, domain.Project{InstallCmd: "npm ci", BuildCommand: "npm run build"}, "API", "NODE_ENV")
	if err != nil {
		t.Fatal(err)
	}
	last := -1
	for _, s := range []string{"ARG API\n", "RUN npm ci\n", "ARG NODE_ENV\n", "RUN npm run build\n"} {
		i := strings.Index(df, s)
		if i <= last {
			t.Errorf("%q falta o está fuera de sitio:\n%s", s, df)
		}
		last = i
	}
}

// Una orden de varias líneas corre entera y para en la primera que falla.
func TestUnaOrdenDeVariasLineas(t *testing.T) {
	if got := runStep(" npm ci \r\n"); got != "RUN npm ci\n" {
		t.Errorf("una sola línea: %q", got)
	}
	for _, c := range []struct {
		nombre, orden string
		bien          bool
	}{
		{"todas bien", runStep("echo uno > a\r\necho dos >> a"), true},
		{"falla la primera", runStep("false\necho dos > a"), false},
		{"falla la primera, en Go", runStep(goBuildCmd("false\ntouch /out/app")), false},
	} {
		guion, ok := strings.CutPrefix(c.orden, "RUN <<'ORDEN'\n")
		guion, fin := strings.CutSuffix(guion, "\nORDEN\n")
		if !ok || !fin {
			t.Fatalf("%s: %q", c.nombre, c.orden)
		}
		dir := t.TempDir()
		cmd := exec.CommandContext(t.Context(), "sh", "-c", strings.NewReplacer("/out", dir+"/out", "/tmp/antes", dir+"/antes").Replace(guion))
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); (err == nil) != c.bien {
			t.Errorf("%s: %v %s", c.nombre, err, out)
		}
		if got, _ := os.ReadFile(filepath.Join(dir, "a")); c.bien && string(got) != "uno\ndos\n" {
			t.Errorf("%s: %q", c.nombre, got)
		}
	}
}

// goBuildCmd, ejecutado de verdad sobre proyectos con la forma que tienen los de verdad.
func TestCompilarUnProyectoDeGo(t *testing.T) {
	if testing.Short() {
		t.Skip("compila")
	}
	const programa = "package main\n\nfunc main() { println(\"hola\") }\n"
	for _, c := range []struct {
		nombre, comando string
		ficheros        map[string]string
		falla           string
	}{
		{"programa en la raíz y paquetes aparte", "", map[string]string{
			"main.go": programa, "interno/a.go": "package interno\n", "herramientas/gen/main.go": programa,
		}, ""},
		{"un solo programa en cmd", "", map[string]string{"cmd/web/main.go": programa, "interno/a.go": "package interno\n"}, ""},
		{"dos programas", "", map[string]string{"cmd/web/main.go": programa, "cmd/cola/main.go": programa}, "ejemplo.eu/x/cmd/cola"},
		{"dos programas y uno elegido", "go build ./cmd/web", map[string]string{"cmd/web/main.go": programa, "cmd/cola/main.go": programa}, ""},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			dir, out := t.TempDir(), t.TempDir()
			c.ficheros["go.mod"] = "module ejemplo.eu/x\n\ngo 1.21\n"
			for f, txt := range c.ficheros {
				p := filepath.Join(dir, f)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(txt), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			script := strings.NewReplacer("/out", out, "/tmp/antes", filepath.Join(out, "antes")).Replace(goBuildCmd(c.comando))
			cmd := exec.CommandContext(t.Context(), "sh", "-c", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
			salida, err := cmd.CombinedOutput()
			if c.falla != "" {
				if err == nil || !strings.Contains(string(salida), c.falla) {
					t.Fatalf("tenía que decir qué programas hay: %v\n%s", err, salida)
				}
				return
			}
			if err != nil {
				t.Fatalf("no compila: %v\n%s", err, salida)
			}
			if got, err := exec.CommandContext(t.Context(), filepath.Join(out, "app")).CombinedOutput(); err != nil || string(got) != "hola\n" {
				t.Errorf("el programa no corre: %q, %v", got, err)
			}
		})
	}
}

// gitCloneScript, ejecutado contra un repositorio de verdad: por rama, por etiqueta, por
// commit entero y por el commit abreviado que se copia de cualquier pantalla.
func TestSeClonaPorRamaEtiquetaYCommit(t *testing.T) {
	origen := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{
			"-c", "user.name=prueba", "-c", "user.email=prueba@ejemplo.eu", "-c", "commit.gpgsign=false", "-C", origen,
		}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	escribe := func(txt string) string {
		if err := os.WriteFile(filepath.Join(origen, "v"), []byte(txt), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "v")
		git("commit", "-q", "-m", txt)
		return git("rev-parse", "HEAD")
	}
	git("init", "-q", "-b", "main")
	primero := escribe("uno")
	git("tag", "v1.0.0")
	escribe("dos")

	for ref, quiero := range map[string]string{"main": "dos", "v1.0.0": "uno", primero: "uno", primero[:7]: "uno", "0123abc": ""} {
		dir := t.TempDir()
		cmd := exec.CommandContext(t.Context(), "sh", "-c", gitCloneScript)
		cmd.Env = append(os.Environ(), "WORKSPACE="+dir, "HTTPS_REPO=file://"+origen, "GIT_REF="+ref, "GIT_CONFIG_GLOBAL=/dev/null", "TERMINATION_LOG="+dir+"/.commit")
		salida, err := cmd.CombinedOutput()
		if quiero == "" {
			if err == nil || !strings.Contains(string(salida), "No existe 0123abc") {
				t.Errorf("un commit que no existe tiene que decirlo: %v\n%s", err, salida)
			}
			continue
		}
		got, _ := os.ReadFile(filepath.Join(dir, "v"))
		if err != nil || string(got) != quiero {
			t.Errorf("%s: %q, %v; se esperaba %q\n%s", ref, got, err, quiero, salida)
		}
		dicho, _ := os.ReadFile(filepath.Join(dir, ".commit"))
		if m := commitRe.FindStringSubmatch(string(dicho)); len(m) != 3 || m[2] != quiero || (quiero == "uno" && m[1] != primero) {
			t.Errorf("%s: dice que ha compilado %q", ref, dicho)
		}
	}
}

// La configuración del sitio, en un nginx de verdad si lo hay (SYTUE_TEST_NGINX=/ruta/al/binario).
func TestLasDireccionesDeUnSitio(t *testing.T) {
	for _, spa := range []bool{false, true} {
		if c := siteConf(spa); strings.Contains(c, "listen 8080;") || !strings.Contains(c, "absolute_redirect off;") {
			t.Fatalf("el puerto se pone al arrancar y las redirecciones son relativas:\n%s", c)
		}
	}
	receta, err := GenerateDockerfile(domain.FrameworkStatic, domain.Project{AppPort: 3000})
	if err != nil || !strings.Contains(receta, `CMD ["sh", "-c", "echo \"listen ${PORT:-8080};\" > /tmp/listen.conf && exec nginx`) {
		t.Fatalf("la imagen arranca en el puerto que le den: %v\n%s", err, receta)
	}
	bin := os.Getenv("SYTUE_TEST_NGINX")
	if bin == "" {
		t.Skip("sin SYTUE_TEST_NGINX")
	}
	sitio := t.TempDir()
	for f, txt := range map[string]string{"index.html": "inicio", "precios/index.html": "precios", "contacto.html": "contacto"} {
		p := filepath.Join(sitio, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(txt), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pide := func(spa bool, ruta string) (int, string, string) {
		t.Helper()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		puerto := ln.Addr().(*net.TCPAddr).Port
		_ = ln.Close()
		dir := t.TempDir()
		conf := filepath.Join(dir, "nginx.conf")
		cuerpo := "daemon off;\nmaster_process off;\npid " + dir + "/pid;\nerror_log stderr;\nevents {}\nhttp {\naccess_log off;\n" +
			"client_body_temp_path " + dir + "/a;\nproxy_temp_path " + dir + "/b;\nfastcgi_temp_path " + dir + "/c;\n" +
			"uwsgi_temp_path " + dir + "/d;\nscgi_temp_path " + dir + "/e;\n" +
			strings.NewReplacer("/usr/share/nginx/html", sitio, "/tmp/", dir+"/").Replace(siteConf(spa)) + "}\n"
		if err := os.WriteFile(conf, []byte(cuerpo), 0o644); err != nil {
			t.Fatal(err)
		}
		ctx, para := context.WithCancel(t.Context())
		defer para()
		// La misma orden que lleva la imagen, con el puerto que dé la plataforma ese día.
		orden := strings.NewReplacer("/tmp/", dir+"/", "exec nginx -g 'daemon off;'", "exec "+bin+" -c "+conf+" -p "+dir).Replace(siteStart)
		cmd := exec.CommandContext(ctx, "sh", "-c", orden)
		cmd.Env = append(os.Environ(), "PORT="+strconv.Itoa(puerto))
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { para(); _ = cmd.Wait() }()
		cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		for range 200 {
			res, err := cl.Get("http://127.0.0.1:" + strconv.Itoa(puerto) + ruta)
			if err != nil {
				time.Sleep(20 * time.Millisecond)
				continue
			}
			txt, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			return res.StatusCode, res.Header.Get("Location"), string(txt)
		}
		t.Fatal("nginx no contesta")
		return 0, "", ""
	}
	for _, c := range []struct {
		spa        bool
		ruta       string
		codigo     int
		loc, texto string
	}{
		{false, "/", 200, "", "inicio"},
		{false, "/precios", 301, "/precios/", ""},
		{false, "/precios/", 200, "", "precios"},
		{false, "/contacto", 200, "", "contacto"},
		{false, "/pedidos/12", 404, "", ""},
		{true, "/pedidos/12", 200, "", "inicio"},
		{true, "/contacto", 200, "", "contacto"},
		{true, "/assets/no.js", 404, "", ""},
	} {
		codigo, loc, texto := pide(c.spa, c.ruta)
		if codigo != c.codigo || loc != c.loc || (c.texto != "" && texto != c.texto) {
			t.Errorf("spa=%v %s = %d %q %.60q; se esperaba %d %q %q", c.spa, c.ruta, codigo, loc, texto, c.codigo, c.loc, c.texto)
		}
	}
	if err := os.WriteFile(filepath.Join(sitio, "404.html"), []byte("aquí no hay nada"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, spa := range []bool{false, true} {
		if codigo, _, texto := pide(spa, "/pedidos/12"); codigo != 404 || texto != "aquí no hay nada" {
			t.Errorf("spa=%v con 404.html propio: %d %q", spa, codigo, texto)
		}
	}
}
