// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileNotFoundException;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.Map;
import java.util.Set;
import java.util.TreeMap;

/**
 * Las reglas de los ajustes compartidos de Sytue Office en Android (AjustesCompartidos), sin
 * nada de Android para que se prueben en la JVM (AjustesCompartidosPrueba).
 *
 * Qué se comparte y cómo se fusiona lo decide Go (apps/nucleo/local/espacio/compartir.go):
 * aquí solo se sirve lo que hay en la carpeta de una app, porque el proveedor contesta
 * aunque su Go no esté cargado. Lo que se lista sigue las MISMAS reglas que `listar` en Go
 * (nombres, profundidad, tope, enlaces, `instalacion`), y las ata el mismo fichero de
 * prueba, nucleo/local/espacio/testdata/estado-android.json: si una cambia sin la otra, Go
 * leería como borrado lo que Java no lista.
 *
 * Y quién puede pedir y a quién se le pide: solo apps de la edición firmadas con la MISMA
 * clave que esta. Los secretos (tokens de las cuentas, claves de IA) van en estos ficheros.
 */
final class AjustesReglas {
    static final String PREFIJO = "eu.sytue.office.";
    static final String CLASE = "eu.sytue.nativo.AjustesCompartidos";
    static final String PERMISO = "eu.sytue.office.permission.AJUSTES";
    static final String SUFIJO = ".sytue.ajustes";
    static final String CARPETA = "ajustes";
    static final String REGISTRO = "ajustes-compartidos.json";
    static final String INSTALACION = "instalacion";
    static final long TOPE = 8L << 20;
    static final int MAX_FICHEROS = 1024;
    static final int MAX_PROFUNDIDAD = 8;
    static final int MAX_RUTA = 1024;
    // El estado vuelve en un Bundle, y una transacción de Binder no pasa de 1 MB (en UTF-16).
    static final int MAX_ESTADO = 256 * 1024;

    private AjustesReglas() {}

    /** Un paquete de Sytue Office: `eu.sytue.office.<app>`, en minúsculas. */
    static boolean paqueteValido(String paquete) {
        if (paquete == null || !paquete.startsWith(PREFIJO) || paquete.length() > PREFIJO.length() + 32) {
            return false;
        }
        String app = paquete.substring(PREFIJO.length());
        if (app.isEmpty()) {
            return false;
        }
        for (int i = 0; i < app.length(); i++) {
            char c = app.charAt(i);
            if (c < 'a' || c > 'z') {
                return false;
            }
        }
        return true;
    }

    /** La misma clave: el mismo conjunto, no vacío, de certificados de firma (SHA-256). */
    static boolean mismaClave(Set<String> a, Set<String> b) {
        return a != null && b != null && !a.isEmpty() && a.equals(b);
    }

    /**
     * Quien llama a este proveedor: un paquete de la edición, distinto de esta app, que el
     * sistema da para el UID de Binder, y TODOS los paquetes de ese UID (un sharedUserId
     * los junta) de la edición y con la misma clave que esta. `firmas` son los certificados
     * de cada paquete, incluida esta app (propio).
     */
    static boolean llamanteValido(String llamante, String propio, String[] delUid, Map<String, Set<String>> firmas) {
        if (!paqueteValido(propio) || !paqueteValido(llamante) || llamante.equals(propio)
                || delUid == null || delUid.length == 0 || firmas == null) {
            return false;
        }
        Set<String> propias = firmas.get(propio);
        boolean esta = false;
        for (String paquete : delUid) {
            if (!paqueteValido(paquete) || !mismaClave(propias, firmas.get(paquete))) {
                return false;
            }
            esta |= llamante.equals(paquete);
        }
        return esta;
    }

    /**
     * A quién se le piden los ajustes: un paquete de la edición, distinto de esta app, cuyo
     * proveedor `<paquete>.sytue.ajustes` es de ese paquete, es esta clase, está exportado
     * y protegido con el permiso de firma, y que está firmado con la misma clave.
     */
    static boolean destinoValido(String paquete, String propio, String paqueteProveedor, String claseProveedor,
            String permisoProveedor, boolean exportado, Set<String> firmasPar, Set<String> propias) {
        return paqueteValido(propio) && paqueteValido(paquete) && !paquete.equals(propio)
                && paquete.equals(paqueteProveedor) && CLASE.equals(claseProveedor)
                && PERMISO.equals(permisoProveedor) && exportado && mismaClave(propias, firmasPar);
    }

    /** Un componente de ruta que se comparte (como `nombreValido` en Go). */
    static boolean nombreValido(String nombre) {
        if (nombre == null || nombre.isEmpty() || nombre.charAt(0) == '.'
                || nombre.getBytes(StandardCharsets.UTF_8).length > 255) {
            return false;
        }
        for (int i = 0; i < nombre.length(); i++) {
            char c = nombre.charAt(i);
            if (c < 0x20 || c == 0x7f || c == '/' || c == '\\' || c == '\uFFFD'
                    || (Character.isSurrogate(c) && !parDeSustitutos(nombre, i))) {
                return false;
            }
            if (Character.isHighSurrogate(c)) {
                i++;
            }
        }
        return true;
    }

    private static boolean parDeSustitutos(String s, int i) {
        return Character.isHighSurrogate(s.charAt(i)) && i + 1 < s.length()
                && Character.isLowSurrogate(s.charAt(i + 1));
    }

    /** Una ruta relativa con «/» que se comparte (como `rutaValida` en Go). */
    static boolean rutaValida(String ruta) {
        if (ruta == null || ruta.getBytes(StandardCharsets.UTF_8).length > MAX_RUTA || INSTALACION.equals(ruta)) {
            return false;
        }
        String[] partes = ruta.split("/", -1);
        if (partes.length > MAX_PROFUNDIDAD) {
            return false;
        }
        for (String parte : partes) {
            if (!nombreValido(parte)) {
                return false;
            }
        }
        return true;
    }

    /**
     * El estado de la app cuya raíz es `raiz` (`<filesDir>/fyne`): su hora, si
     * existe su carpeta de ajustes, el registro que dejó su Go, tal cual, y los ficheros que
     * se comparten, por orden de ruta, con su huella y su hora. El formato lo lee `estadoDe`
     * en Go.
     */
    static String estado(File raiz, long ahora) throws IOException {
        File carpeta = new File(raiz, CARPETA);
        StringBuilder json = new StringBuilder(4096);
        json.append("{\"formato\":1,\"ahora\":").append(ahora).append(",\"carpeta\":").append(carpeta.isDirectory());
        json.append(",\"manifiesto\":");
        cadena(json, leerRegistro(new File(raiz, REGISTRO)));
        json.append(",\"ficheros\":[");
        if (carpeta.isDirectory()) {
            TreeMap<String, File> ficheros = new TreeMap<>();
            File base = carpeta.getCanonicalFile();
            recorrer(base, base, "", ficheros);
            boolean primero = true;
            for (Map.Entry<String, File> f : ficheros.entrySet()) {
                if (!primero) {
                    json.append(',');
                }
                primero = false;
                json.append("{\"r\":");
                cadena(json, f.getKey());
                long tam = f.getValue().length();
                if (tam <= TOPE) {
                    json.append(",\"h\":\"").append(huella(f.getValue())).append('"');
                }
                json.append(",\"m\":").append(f.getValue().lastModified());
                if (tam > TOPE) {
                    json.append(",\"g\":true");
                }
                json.append('}');
            }
        }
        json.append("]}");
        if (json.length() > MAX_ESTADO) {
            throw new IOException("El estado de los ajustes es demasiado grande");
        }
        return json.toString();
    }

    /**
     * El fichero que se sirve para `ruta`: uno normal, dentro de la carpeta (sin «..» ni
     * enlaces), que se comparte y no pasa del tope. Cualquier otra cosa, no existe.
     */
    static File fichero(File raiz, String ruta) throws IOException {
        if (!rutaValida(ruta)) {
            throw new FileNotFoundException("No es un ajuste compartido");
        }
        File base = new File(raiz, CARPETA).getCanonicalFile();
        File f = new File(base, ruta);
        if (!f.getCanonicalPath().equals(f.getPath()) || !f.isFile() || f.length() > TOPE) {
            throw new FileNotFoundException("No es un ajuste compartido");
        }
        return f;
    }

    // Lo mismo que `listar` en Go: lo que no es válido no se lista (y una carpeta que no lo
    // es no se recorre), los enlaces tampoco, y pasar de MAX_FICHEROS es un error, nunca un
    // listado recortado.
    private static void recorrer(File base, File dir, String prefijo, TreeMap<String, File> salida) throws IOException {
        File[] hijos = dir.listFiles();
        if (hijos == null) {
            throw new IOException("No se puede leer la carpeta de ajustes");
        }
        for (File hijo : hijos) {
            String ruta = prefijo.isEmpty() ? hijo.getName() : prefijo + "/" + hijo.getName();
            if (!rutaValida(ruta) || !hijo.getCanonicalPath().equals(new File(base, ruta).getPath())) {
                continue;
            }
            if (hijo.isDirectory()) {
                recorrer(base, hijo, ruta, salida);
            } else if (hijo.isFile()) {
                if (salida.size() >= MAX_FICHEROS) {
                    throw new IOException("Demasiados ficheros en los ajustes");
                }
                salida.put(ruta, hijo);
            }
        }
    }

    private static String leerRegistro(File registro) throws IOException {
        if (!registro.isFile()) {
            return "";
        }
        if (registro.length() > MAX_ESTADO) {
            throw new IOException("El registro de los ajustes es demasiado grande");
        }
        try (InputStream entrada = new FileInputStream(registro)) {
            return new String(leer(entrada, (int) registro.length()), StandardCharsets.UTF_8);
        }
    }

    private static byte[] leer(InputStream entrada, int esperado) throws IOException {
        byte[] datos = new byte[Math.max(esperado, 0)];
        int leido = 0;
        while (leido < datos.length) {
            int n = entrada.read(datos, leido, datos.length - leido);
            if (n < 0) {
                break;
            }
            leido += n;
        }
        if (leido != datos.length) {
            byte[] corto = new byte[leido];
            System.arraycopy(datos, 0, corto, 0, leido);
            return corto;
        }
        return datos;
    }

    static String huella(File f) throws IOException {
        try (InputStream entrada = new FileInputStream(f)) {
            MessageDigest sha = MessageDigest.getInstance("SHA-256");
            byte[] trozo = new byte[16384];
            for (int n; (n = entrada.read(trozo)) > 0; ) {
                sha.update(trozo, 0, n);
            }
            byte[] suma = sha.digest();
            char[] hex = new char[suma.length * 2];
            final char[] cifras = "0123456789abcdef".toCharArray();
            for (int i = 0; i < suma.length; i++) {
                hex[2 * i] = cifras[(suma[i] & 255) >>> 4];
                hex[2 * i + 1] = cifras[suma[i] & 15];
            }
            return new String(hex);
        } catch (NoSuchAlgorithmException imposible) {
            throw new IllegalStateException("Sin SHA-256", imposible);
        }
    }

    /** Una cadena JSON: comillas, barra invertida y controles escapados; lo demás, tal cual. */
    static void cadena(StringBuilder json, String s) {
        json.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == '"' || c == '\\') {
                json.append('\\').append(c);
            } else if (c < 0x20 || c == 0x7f || c == ' ' || c == ' ') {
                final char[] cifras = "0123456789abcdef".toCharArray();
                json.append("\\u").append(cifras[(c >>> 12) & 15]).append(cifras[(c >>> 8) & 15])
                        .append(cifras[(c >>> 4) & 15]).append(cifras[c & 15]);
            } else {
                json.append(c);
            }
        }
        json.append('"');
    }
}
