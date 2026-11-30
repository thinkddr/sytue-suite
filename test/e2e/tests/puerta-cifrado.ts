/* SPDX-License-Identifier: Apache-2.0 */
/**
 * LA PUERTA DEL CIFRADO, vista desde un barrido (ADR 0084, 0086).
 *
 * Las apps con datos cifrados (Docus, Calcus, Diapos, Notes, Calendar, Contacts,
 * Drive, Fotos, Mail, One…) montan su vista DENTRO de `PqVaultGate`
 * (`@sytue/shell/matrix`). La puerta solo deja pasar si el puente de Sytue ID abre la
 * bóveda, y el puente abre con la clave de desbloqueo que la página de acceso del IdP
 * deriva de la contraseña al ENTRAR y guarda en este navegador como `CryptoKey` no
 * extraíble, en el IndexedDB `sytue-e2e` de `id.<dominio>`
 * (`services/id/internal/http/e2e/login.js` y `comun.js`).
 *
 * Un contexto de Playwright que arranca de un `storageState` guardado trae las cookies
 * (la sesión) pero NO ese IndexedDB —y una clave no extraíble no se puede serializar—,
 * así que la app responde con su puerta («Volver a entrar en Sytue ID») y la vista no
 * llega a montarse. Es lo correcto en el producto: sin la clave no hay nada que
 * descifrar. Para el barrido era un agujero: medía la puerta como si fuera la app.
 *
 * Se reconoce por `data-sytue-boveda` («abriendo» o «cerrada»), que la puerta pone en
 * la pantalla que tapa la app (o en el esqueleto que enseña mientras abre): no depende
 * del idioma ni de la redacción. Las apps que no guardan nada en la bóveda la abren en
 * segundo plano y nunca la tapan: para ellas la puerta está siempre «abierta». Antes se
 * reconocía por el perfil del cifrado en el texto; desde que el perfil va dentro de
 * «Más información» se mira la marca, y el perfil queda para las puertas desplegadas
 * antes. `PqVaultGate.test.tsx` comprueba esta función contra la puerta de verdad.
 */

/** `pqVaultProfile` de `@sytue/offline/vault`. */
export const PERFIL_CIFRADO = "age-MLKEM768-X25519-v1";

/** Lo que dice `estadoDelCorreo`. */
export interface EstadoDelCorreo {
  /** Por dónde abre Mail el correo: `boveda` (`PqVaultGate`), `matrix`, `retirada` o `dudoso`. */
  almacen: "boveda" | "matrix" | "retirada" | "dudoso";
  /** Si el servicio tiene montada la entrada privada (`private_ingress_ready`), o `dudoso`. */
  entrada: "lista" | "no_lista" | "dudoso";
}

/**
 * Por dónde abre Mail el correo de la cuenta y si el servicio tiene lista su entrada
 * privada. Son las dos preguntas que hace Mail antes de abrir: `elegirAlmacenCorreo`
 * (apps/mail/src/client/almacenCorreo.ts) a la autoridad de Rooms y `mail.capabilities`
 * al estado del almacén privado. De solo lectura.
 *
 * POR QUÉ IMPORTA. Si la cuenta va por Matrix, la puerta de la bóveda no se monta y
 * nada de lo que se mida dice si la bóveda abre: v4.0.2 dejó roto el correo sobre la
 * bóveda (`mail.capacidades…host.authority.revalidate`) y la cuenta de auditoría, que
 * iba por Matrix, lo abría sin problema. Y con la entrada sin montar, ninguna cuenta
 * abre (`…core.entrada_no_lista`, v4.0.4: el piloto no le daba a Mail la autoridad de
 * Rooms). Va a `page.evaluate`: no puede llamar a nada de fuera.
 */
export async function estadoDelCorreo(base: string): Promise<EstadoDelCorreo> {
  const dudoso: EstadoDelCorreo = { almacen: "dudoso", entrada: "dudoso" };
  try {
    const s = await fetch(`${base}/auth/session`, { credentials: "same-origin" });
    const sesion = (await s.json()) as {
      user?: { id?: unknown };
      tenant?: unknown;
      owner?: { generation?: unknown };
    };
    const subject = sesion.user?.id;
    const tenant = sesion.tenant;
    if (typeof subject !== "string" || typeof tenant !== "string") return dudoso;
    const raw = new TextEncoder().encode(JSON.stringify({ tenant, subject, product: "mail" }));
    const ambito =
      "v1." +
      btoa(String.fromCharCode(...raw))
        .replaceAll("+", "-")
        .replaceAll("/", "_")
        .replace(/=+$/u, "");
    const leer = async (ruta: string, cabeceras: Record<string, string> = {}) => {
      const res = await fetch(`${base}/api/${ruta}`, {
        credentials: "same-origin",
        headers: { "X-Sytue-Storage-Scope": ambito, ...cabeceras },
      });
      const body = (await res.json().catch(() => null)) as Record<string, unknown> | null;
      return { res, body };
    };

    let almacen: EstadoDelCorreo["almacen"] = "dudoso";
    const autoridad = await leer("matrix/storage/authority/");
    const usuario = autoridad.body?.user_id;
    const error = autoridad.body?.error as { code?: unknown } | undefined;
    const code = autoridad.body?.code ?? error?.code;
    if (autoridad.res.ok && typeof usuario === "string" && usuario)
      almacen = usuario.endsWith(":sytue-vault") ? "boveda" : "matrix";
    else if (autoridad.res.status === 409 && code === "storage_root_enrollment_required")
      almacen = "boveda";
    else if (autoridad.res.status === 409 && code === "storage_matrix_retired")
      almacen = "retirada";

    // El estado del almacén privado pide la generación de la sesión, como `owner.fetch`.
    let entrada: EstadoDelCorreo["entrada"] = "dudoso";
    const generacion = sesion.owner?.generation;
    if (typeof generacion === "string") {
      const estado = await leer("private-storage/migration", {
        "X-Sytue-Session-Generation": generacion,
      });
      if (estado.res.ok && estado.body)
        entrada = estado.body.private_ingress_ready === true ? "lista" : "no_lista";
    }
    return { almacen, entrada };
  } catch {
    return dudoso;
  }
}

/**
 * - `abierta`: no hay puerta en la página, o ya dejó pasar.
 * - `abriendo`: la puerta está preguntando al puente («Desbloqueando…»).
 * - `cerrada`: la puerta espera que se vuelva a entrar (o no pudo abrir).
 */
export type EstadoPuertaCifrado = "abierta" | "abriendo" | "cerrada";

/**
 * Estado de la puerta en el documento actual. Va a `page.evaluate`, así que no
 * puede tocar nada de fuera: el perfil llega como argumento.
 */
export function estadoPuertaCifrado(perfil: string): EstadoPuertaCifrado {
  const puerta = Array.from(
    document.querySelectorAll("[data-sytue-boveda]"),
  ).find((el) => !el.closest('[role="dialog"], dialog'));
  if (puerta)
    return puerta.getAttribute("data-sytue-boveda") === "abriendo"
      ? "abriendo"
      : "cerrada";
  // Puertas de antes de la marca: el perfil del cifrado en el texto de la pantalla.
  const marca = Array.from(document.querySelectorAll("main p")).find(
    (p) =>
      (p.textContent ?? "").includes(perfil) &&
      !p.closest('[role="dialog"], dialog'),
  );
  if (!marca) return "abierta";
  return marca.parentElement?.querySelector('[role="status"]')
    ? "abriendo"
    : "cerrada";
}

/**
 * Cuántas entradas del espejo de la bóveda hay guardadas en este navegador
 * (`packages/offline/src/vault/record-mirror.ts`): las del espacio
 * `pq-vault-mirror-v1` del almacén cifrado del equipo (base `sytue-offline`, almacén
 * `records`). Solo cuenta claves; el contenido va cifrado y no se lee.
 *
 * La web no dice su versión, y esto distingue «lo desplegado aún no trae el espejo» de
 * «lo trae y no sirve»: sin él, volver a entrar cuesta el historial entero de la bóveda
 * y parece el mismo fallo. `0` si no hay nada (o ni siquiera existe la base, que no se
 * crea desde aquí) y `-1` si no se pudo mirar.
 *
 * Va a `page.evaluate`: no puede tocar nada de fuera.
 */
export function espejoDeLaBovedaGuardado(): Promise<number> {
  return new Promise((resolve) => {
    let nueva = false;
    const abrir = indexedDB.open("sytue-offline");
    abrir.onupgradeneeded = () => {
      nueva = true;
      abrir.transaction?.abort();
    };
    abrir.onerror = () => resolve(nueva ? 0 : -1);
    abrir.onblocked = () => resolve(-1);
    abrir.onsuccess = () => {
      const db = abrir.result;
      if (!db.objectStoreNames.contains("records")) {
        db.close();
        resolve(0);
        return;
      }
      const claves = db
        .transaction("records", "readonly")
        .objectStore("records")
        .getAllKeys();
      claves.onerror = () => {
        db.close();
        resolve(-1);
      };
      claves.onsuccess = () => {
        db.close();
        resolve(
          claves.result.filter((clave) =>
            String(clave).includes("pq-vault-mirror-v1"),
          ).length,
        );
      };
    };
  });
}

/** Lo que se sabe del núcleo que sirve el despliegue (ver `nucleoDesplegado`). */
export interface NucleoDesplegado {
  /** SHA-256 del módulo, el que anuncia su manifiesto. */
  sha256: string;
  bytes: number;
  /** El binario lleva la marca pedida. */
  lleva: boolean;
}

/**
 * Qué núcleo (Wasm) sirve el despliegue para `modulo`, y si lleva `marca`: un texto
 * fijo que solo existe en el binario a partir de una versión (el nombre de un paso
 * nuevo del motivo de fallo, por ejemplo). La web no dice qué versión sirve y un
 * arreglo del núcleo no cambia nada de lo que se ve: esto es lo que dice si ya está
 * desplegado. Baja el módulo entero, sin credenciales, por la misma ruta que el
 * worker. `null` si no se pudo mirar.
 *
 * Va a `page.evaluate`: no puede tocar nada de fuera.
 */
export async function nucleoDesplegado(
  args: [base: string, modulo: string, marca: string],
): Promise<NucleoDesplegado | null> {
  const [base, modulo, marca] = args;
  try {
    const raiz = `${location.origin}${base}/api/client-core/`;
    const manifiesto = await fetch(
      `${raiz}manifest.json?module=${encodeURIComponent(modulo)}`,
      { credentials: "omit", cache: "no-store" },
    );
    if (!manifiesto.ok) return null;
    const datos = (await manifiesto.json()) as { wasm_sha256?: unknown };
    const sha256 = typeof datos.wasm_sha256 === "string" ? datos.wasm_sha256 : "";
    if (!/^[0-9a-f]{64}$/.test(sha256)) return null;
    const binario = await fetch(
      `${raiz}core.wasm?module=${encodeURIComponent(modulo)}&sha256=${sha256}`,
      { credentials: "omit" },
    );
    if (!binario.ok) return null;
    const bytes = new Uint8Array(await binario.arrayBuffer());
    const aguja = new TextEncoder().encode(marca);
    let lleva = false;
    buscar: for (let i = 0; i + aguja.length <= bytes.length; i++) {
      if (bytes[i] !== aguja[0]) continue;
      for (let j = 1; j < aguja.length; j++) {
        if (bytes[i + j] !== aguja[j]) continue buscar;
      }
      lleva = true;
      break;
    }
    return { sha256, bytes: bytes.length, lleva };
  } catch {
    return null;
  }
}
