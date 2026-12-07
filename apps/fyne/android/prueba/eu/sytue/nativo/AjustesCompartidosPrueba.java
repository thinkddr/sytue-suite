// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;
import java.io.RandomAccessFile;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.Collections;
import java.util.HashMap;
import java.util.Map;
import java.util.Set;

/**
 * Las reglas de los ajustes compartidos de Sytue Office en Android (AjustesReglas), en la
 * JVM y sin Android: quién puede pedir, a quién se le pide, qué rutas se sirven, y el estado
 * de un árbol fijo, que tiene que ser byte a byte el de
 * nucleo/local/espacio/testdata/estado-android.json (el primer argumento): Go lee ese mismo
 * fichero y comprueba que su `listar` da lo mismo (TestElEstadoDeAndroidEsElMismoEnGoYEnJava).
 * Sin dispositivo: lo que solo Android hace (Binder, PackageManager, el permiso de firma)
 * queda sin probar aquí.
 */
public final class AjustesCompartidosPrueba {
    private static int comprobaciones;

    private static void exigir(boolean valor, String caso) {
        comprobaciones++;
        if (!valor) {
            throw new AssertionError(caso);
        }
    }

    private interface Accion {
        void hacer() throws IOException;
    }

    private static void noExiste(Accion accion, String caso) throws IOException {
        try {
            accion.hacer();
            throw new AssertionError(caso);
        } catch (FileNotFoundException esperado) {
            comprobaciones++;
        }
    }

    static final String CLAVE = String.join("", Collections.nCopies(64, "a"));
    static final String OTRA = String.join("", Collections.nCopies(64, "b"));

    public static void main(String[] argumentos) throws Exception {
        llamantes();
        destinos();
        rutas();
        estado(argumentos[0]);
        System.out.println("AjustesCompartidosPrueba: " + comprobaciones + " comprobaciones en verde");
    }

    // VISTO EN ROJO quitando `!mismaClave(...)` de llamanteValido: «se acepta otra clave de
    // firma». Y dando `esta` por cierto sin compararlo con `llamante`: «se acepta un llamante
    // que no es de su UID».
    private static void llamantes() {
        String docus = "eu.sytue.office.docus";
        String notes = "eu.sytue.office.notes";
        Map<String, Set<String>> firmas = new HashMap<>();
        firmas.put(docus, Collections.singleton(CLAVE));
        firmas.put(notes, Collections.singleton(CLAVE));
        firmas.put("eu.sytue.office.calendar", Collections.singleton(CLAVE));
        firmas.put("eu.sytue.office.mail", Collections.singleton(OTRA));
        firmas.put("eu.sytue.drive", Collections.singleton(CLAVE));
        firmas.put("eu.sytue.office.vacia", Collections.<String>emptySet());
        String[] soloNotes = {notes};
        exigir(AjustesReglas.llamanteValido(notes, docus, soloNotes, firmas), "se rechaza a Notes con la misma clave");
        exigir(!AjustesReglas.llamanteValido("eu.sytue.office.mail", docus, new String[] {"eu.sytue.office.mail"}, firmas),
                "se acepta otra clave de firma");
        exigir(!AjustesReglas.llamanteValido("eu.sytue.drive", docus, new String[] {"eu.sytue.drive"}, firmas),
                "se acepta a la edición conectada");
        exigir(!AjustesReglas.llamanteValido(docus, docus, new String[] {docus}, firmas), "la app se acepta a sí misma");
        exigir(!AjustesReglas.llamanteValido(notes, docus, new String[] {"eu.sytue.office.calendar"}, firmas),
                "se acepta un llamante que no es de su UID");
        exigir(!AjustesReglas.llamanteValido(notes, docus, new String[] {notes, "eu.sytue.office.mail"}, firmas),
                "se acepta un UID compartido con otra clave");
        exigir(!AjustesReglas.llamanteValido("eu.sytue.office.vacia", docus, new String[] {"eu.sytue.office.vacia"}, firmas),
                "se acepta un paquete sin firma");
        exigir(!AjustesReglas.llamanteValido(null, docus, soloNotes, firmas), "se acepta un llamante desconocido");
        exigir(!AjustesReglas.llamanteValido(notes, docus, null, firmas), "se acepta un UID sin paquetes");
        Map<String, Set<String>> sinPropia = new HashMap<>(firmas);
        sinPropia.remove(docus);
        exigir(!AjustesReglas.llamanteValido(notes, docus, soloNotes, sinPropia), "sin su propia clave confía en cualquiera");
        exigir(!AjustesReglas.llamanteValido(notes, "eu.sytue.docus", soloNotes, firmas), "la edición conectada sirve ajustes");
    }

    // VISTO EN ROJO quitando `paquete.equals(paqueteProveedor)` de destinoValido: «se
    // confía en la autoridad de otro paquete» (los secretos irían a quien la cogió).
    private static void destinos() {
        String docus = "eu.sytue.office.docus";
        String notes = "eu.sytue.office.notes";
        Set<String> clave = Collections.singleton(CLAVE);
        exigir(AjustesReglas.destinoValido(notes, docus, notes, AjustesReglas.CLASE, AjustesReglas.PERMISO, true, clave, clave),
                "Notes con la misma clave no es destino");
        exigir(!AjustesReglas.destinoValido(notes, docus, "com.ajena", AjustesReglas.CLASE, AjustesReglas.PERMISO, true, clave, clave),
                "se confía en la autoridad de otro paquete");
        exigir(!AjustesReglas.destinoValido(notes, docus, notes, "com.ajena.Proveedor", AjustesReglas.PERMISO, true, clave, clave),
                "se confía en otra clase de proveedor");
        exigir(!AjustesReglas.destinoValido(notes, docus, notes, AjustesReglas.CLASE, null, true, clave, clave),
                "se confía en un proveedor sin el permiso de firma");
        exigir(!AjustesReglas.destinoValido(notes, docus, notes, AjustesReglas.CLASE, AjustesReglas.PERMISO, false, clave, clave),
                "se confía en un proveedor no exportado");
        exigir(!AjustesReglas.destinoValido(notes, docus, notes, AjustesReglas.CLASE, AjustesReglas.PERMISO, true,
                Collections.singleton(OTRA), clave), "se confía en otra clave de firma");
        exigir(!AjustesReglas.destinoValido(docus, docus, docus, AjustesReglas.CLASE, AjustesReglas.PERMISO, true, clave, clave),
                "la app se pregunta a sí misma");
        exigir(!AjustesReglas.destinoValido("eu.sytue.notes", docus, "eu.sytue.notes", AjustesReglas.CLASE, AjustesReglas.PERMISO,
                true, clave, clave), "la edición conectada es destino");
        exigir(!AjustesReglas.destinoValido(notes, docus, notes, AjustesReglas.CLASE, AjustesReglas.PERMISO, true,
                Collections.<String>emptySet(), Collections.<String>emptySet()), "no tener clave cuenta como la misma clave");
    }

    // VISTO EN ROJO quitando `INSTALACION.equals(ruta)` de rutaValida: «se comparte instalacion».
    private static void rutas() {
        exigir(AjustesReglas.rutaValida("perfil.json"), "perfil.json no se comparte");
        exigir(AjustesReglas.rutaValida("secretos/instalacion"), "solo es privada la instalacion de la raíz");
        exigir(!AjustesReglas.rutaValida("instalacion"), "se comparte instalacion");
        exigir(!AjustesReglas.rutaValida(".perfil.json.123.tmp"), "se comparte un temporal");
        exigir(!AjustesReglas.rutaValida("../fuera.json"), "se comparte una ruta con «..»");
        exigir(!AjustesReglas.rutaValida("/etc/passwd"), "se comparte una ruta absoluta");
        exigir(!AjustesReglas.rutaValida("a//b"), "se comparte un componente vacío");
        exigir(!AjustesReglas.rutaValida("a\\b"), "se comparte una barra invertida");
        exigir(!AjustesReglas.rutaValida("mal\u0001nombre"), "se comparte un carácter de control");
        exigir(!AjustesReglas.rutaValida("ra\uFFFDz"), "se comparte un nombre que no es UTF-8");
        exigir(!AjustesReglas.rutaValida("ra\uD800z"), "se comparte un sustituto suelto");
        exigir(AjustesReglas.rutaValida("ra\uD83D\uDE00z"), "se rechaza un carácter suplementario");
        exigir(AjustesReglas.rutaValida("a/b/c/d/e/f/g/h"), "se rechazan ocho niveles");
        exigir(!AjustesReglas.rutaValida("a/b/c/d/e/f/g/h/i"), "se comparten nueve niveles");
        exigir(!AjustesReglas.rutaValida(String.join("", Collections.nCopies(256, "n"))), "se comparte un nombre de 256 bytes");
        exigir(!AjustesReglas.paqueteValido("eu.sytue.office."), "una app vacía es un paquete de Office");
        exigir(!AjustesReglas.paqueteValido("eu.sytue.office.Docus"), "con mayúsculas es un paquete de Office");
        exigir(!AjustesReglas.paqueteValido("eu.sytue.office.docus.x"), "un subpaquete es un paquete de Office");
    }

    /** El mismo árbol que construye TestElEstadoDeAndroidEsElMismoEnGoYEnJava en Go. */
    private static File arbol() throws IOException {
        File raiz = Files.createTempDirectory("sytue-ajustes").toFile();
        File ajustes = new File(raiz, AjustesReglas.CARPETA);
        escribir(new File(raiz, AjustesReglas.REGISTRO), REGISTRO, 0);
        escribir(new File(ajustes, "perfil.json"), "{\"nombre\":\"Ana\"}\n", 1700000000000L);
        escribir(new File(ajustes, "secretos/0123456789abcdef01234567"), "token-secreto", 1700000001000L);
        escribir(new File(ajustes, "anclas/raiz \"1\".pem"), "-----BEGIN CERTIFICATE-----\n", 1700000002000L);
        escribir(new File(ajustes, "secretos/instalacion"), "y", 1700000003000L);
        escribir(new File(ajustes, "p1/p2/p3/p4/p5/p6/p7/hondo.json"), "{}", 1700000006000L);
        escribir(new File(ajustes, "p1/p2/p3/p4/p5/p6/p7/p8/mas.json"), "{}", 1700000007000L);
        escribir(new File(ajustes, "instalacion"), "id\n", 1700000008000L);
        escribir(new File(ajustes, ".perfil.json.1234.tmp"), "x", 1700000008000L);
        escribir(new File(ajustes, ".oculta/dentro.json"), "x", 1700000008000L);
        escribir(new File(ajustes, "mal\u0001nombre"), "z", 1700000008000L);
        disperso(new File(ajustes, "grande.bin"), AjustesReglas.TOPE + 1, 1700000004000L);
        disperso(new File(ajustes, "justo.bin"), AjustesReglas.TOPE, 1700000005000L);
        Files.createSymbolicLink(new File(ajustes, "enlace.json").toPath(), new File(ajustes, "perfil.json").toPath());
        Files.createSymbolicLink(new File(ajustes, "fuera").toPath(), raiz.toPath());
        return raiz;
    }

    static final String REGISTRO = "{\"formato\":1,\"ficheros\":{\"viejo.json\":{\"v\":1600000000000,"
            + "\"h\":\"" + CLAVE + "\"}}}\n";
    static final long AHORA = 1700000009000L;

    private static void escribir(File f, String contenido, long hora) throws IOException {
        f.getParentFile().mkdirs();
        Files.write(f.toPath(), contenido.getBytes(StandardCharsets.UTF_8));
        if (hora > 0 && !f.setLastModified(hora)) {
            throw new IOException("setLastModified " + f);
        }
    }

    private static void disperso(File f, long tam, long hora) throws IOException {
        try (RandomAccessFile acceso = new RandomAccessFile(f, "rw")) {
            acceso.setLength(tam);
        }
        if (!f.setLastModified(hora)) {
            throw new IOException("setLastModified " + f);
        }
    }

    // VISTO EN ROJO quitando la comprobación de la ruta canónica de `recorrer`: el estado
    // lista «enlace.json» y lo de «fuera/…» y deja de ser el del fichero de contrato.
    private static void estado(String contrato) throws IOException {
        File raiz = arbol();
        String esperado = new String(Files.readAllBytes(new File(contrato).toPath()), StandardCharsets.UTF_8);
        String estado = AjustesReglas.estado(raiz, AHORA) + "\n";
        if (!esperado.equals(estado)) {
            System.err.println(estado);
        }
        exigir(esperado.equals(estado), "el estado del árbol no es el de " + contrato + " (arriba, el que da Java)");

        // Lo que se sirve es lo que se lista; lo demás, no existe.
        exigir(AjustesReglas.fichero(raiz, "perfil.json").isFile(), "no se sirve perfil.json");
        exigir(AjustesReglas.fichero(raiz, "justo.bin").isFile(), "no se sirve un fichero justo en el tope");
        noExiste(() -> AjustesReglas.fichero(raiz, "grande.bin"), "se sirve un fichero que pasa del tope");
        noExiste(() -> AjustesReglas.fichero(raiz, "instalacion"), "se sirve instalacion");
        noExiste(() -> AjustesReglas.fichero(raiz, "enlace.json"), "se sirve un enlace");
        noExiste(() -> AjustesReglas.fichero(raiz, "fuera/ajustes-compartidos.json"), "se sirve una carpeta enlazada");
        noExiste(() -> AjustesReglas.fichero(raiz, "../ajustes-compartidos.json"), "se sirve una ruta con «..»");
        noExiste(() -> AjustesReglas.fichero(raiz, "secretos"), "se sirve una carpeta");
        noExiste(() -> AjustesReglas.fichero(raiz, "no-esta.json"), "se sirve un fichero que no está");

        // Sin carpeta: lo dice, para que Go no lo tome por «lo ha borrado todo».
        File vacia = Files.createTempDirectory("sytue-ajustes-vacia").toFile();
        escribir(new File(vacia, AjustesReglas.REGISTRO), REGISTRO, 0);
        String sinCarpeta = AjustesReglas.estado(vacia, AHORA);
        exigir(sinCarpeta.contains("\"carpeta\":false") && sinCarpeta.endsWith("\"ficheros\":[]}"),
                "no dice que falta la carpeta: " + sinCarpeta);

        // Más ficheros de la cuenta es un error, nunca un listado recortado (VISTO EN ROJO
        // cambiando el `throw` de `recorrer` por un `return`: «se sirve un listado recortado»).
        File muchos = Files.createTempDirectory("sytue-ajustes-muchos").toFile();
        for (int i = 0; i <= AjustesReglas.MAX_FICHEROS; i++) {
            escribir(new File(muchos, "ajustes/f" + i), "", 0);
        }
        try {
            AjustesReglas.estado(muchos, AHORA);
            throw new AssertionError("se sirve un listado recortado");
        } catch (IOException esperado2) {
            comprobaciones++;
        }
    }
}
