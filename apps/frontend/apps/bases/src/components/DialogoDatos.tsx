/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Obtener datos» (ADR 0103, solo el propietario): de dónde vienen, cómo se entra, qué se
 * trae —con una muestra de verdad antes de crear nada— y cada cuánto se actualiza. Con una
 * tabla que ya se llena de fuera, el mismo asistente cambia cualquiera de esas cosas.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  Button,
  FieldGroup,
  Icon,
  IconButton,
  Input,
  Modal,
  Select,
  Skeleton,
  Textarea,
  Wizard,
  cx,
  useConfirm,
  type WizardStep,
} from '@sytue/ui';
import { HttpError } from '@sytue/api-clients';
import {
  buildConnectionBody,
  esSql,
  sslModes,
  type ConnectionForm,
  type RestAuthType,
} from '@sytue/api-clients/origenes';
import type {
  BasesNewSource,
  BasesPreview,
  BasesSource,
  BasesTable,
} from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import {
  CADENCIAS,
  CLASES,
  CONSULTA_VACIA,
  MOTOR,
  conexionCompleta,
  consultaDe,
  especificacion,
  formularioDe,
  formularioVacio,
  textoDeMuestra,
  type Clase,
  type Consulta,
} from '../lib/origenes.js';

/** Filas de la muestra que se pintan: bastan para reconocer los datos. */
const FILAS_DE_MUESTRA = 20;

const ROTULO_ACCESO: Record<RestAuthType, Parameters<T>[0] | null> = {
  none: 'data.auth.none',
  api_key: 'data.auth.apiKey',
  bearer: 'data.auth.bearer',
  basic: 'data.auth.basic',
  // El nombre del protocolo, que no se traduce.
  oauth2_client_credentials: null,
};

const ROTULO_CADENCIA = new Map<number | null, Parameters<T>[0]>([
  [null, 'data.every.manual'],
  [15, 'data.every.quarter'],
  [60, 'data.every.hour'],
  [1440, 'data.every.day'],
  [10080, 'data.every.week'],
]);

type Paso = 'origen' | 'acceso' | 'consulta' | 'tabla';

export function DialogoDatos(p: {
  t: T;
  baseId: string;
  /** La tabla que se quiere cambiar; sin ella, se crea una nueva. */
  tabla?: BasesTable | undefined;
  onHecho: (tabla: string) => void;
  onCerrar: () => void;
}): JSX.Element {
  const { t, baseId, tabla } = p;
  const { confirmar, dialogo } = useConfirm();
  const [pie, setPie] = useState<HTMLDivElement | null>(null);
  const [paso, setPaso] = useState<Paso>(tabla ? 'consulta' : 'origen');
  const [origenes, setOrigenes] = useState<BasesSource[] | null>(null);
  const [origen, setOrigen] = useState<BasesSource | null>(null);
  const [form, setForm] = useState<ConnectionForm>(() => formularioVacio('rest'));
  const [consulta, setConsulta] = useState<Consulta>(CONSULTA_VACIA);
  /** La muestra y la consulta con la que salió: si se cambia, hay que volver a probar. */
  const [muestra, setMuestra] = useState<{ de: string; datos: BasesPreview } | null>(null);
  const [nombre, setNombre] = useState(tabla?.name ?? '');
  const [clave, setClave] = useState('');
  const [cadencia, setCadencia] = useState<number | null>(1440);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState('');
  /** Lo guardado de la tabla que se cambia, para no pedir otra prueba si no se toca. */
  const [guardada, setGuardada] = useState('');

  useEffect(() => {
    let vivo = true;
    void (async () => {
      try {
        const [lista, feed] = await Promise.all([
          cliente().listSources(baseId),
          tabla ? cliente().getFeed(tabla.id) : null,
        ]);
        if (!vivo) return;
        // Las aplicaciones conectadas por la pasarela todavía no se eligen desde aquí.
        setOrigenes(lista.filter((o) => CLASES.some((c) => c === o.kind)));
        const suyo = feed && lista.find((o) => o.id === feed.source_id);
        if (feed && suyo) {
          const c = consultaDe(suyo.kind, feed.spec);
          setOrigen(suyo);
          setForm(formularioDe(suyo));
          setConsulta(c);
          setGuardada(JSON.stringify(especificacion(suyo.kind, c)));
          setClave(feed.key_column);
          setCadencia(feed.refresh_minutes);
        }
      } catch (e) {
        if (vivo) setError(mensajeDeError(e, t));
      }
    })();
    return () => {
      vivo = false;
    };
  }, [baseId, tabla, t]);

  const spec = especificacion(form.kind, consulta);
  const escrita = JSON.stringify(spec);
  const probada = muestra?.de === escrita;
  const poner = (c: Partial<ConnectionForm>): void => setForm((f) => ({ ...f, ...c }));

  /** Hace algo con el servicio y enseña su fallo. */
  async function hacer(que: () => Promise<void>): Promise<void> {
    setOcupado(true);
    setError('');
    try {
      await que();
    } catch (e) {
      // Lo mal escrito tiene arreglo aquí mismo: se dice qué se espera en ese campo.
      const codigo = e instanceof HttpError ? e.code : '';
      const sql = esSql(form.kind);
      setError(
        codigo === 'source_failed'
          ? sql
            ? `${t('data.error.database')} ${t('data.error.database.action')}`
            : `${t('data.error.api')} ${t('data.error.api.action')}`
          : codigo === 'invalid_input' && paso === 'consulta'
            ? sql
              ? t('data.sql.invalid')
              : `${t('data.notTable')} ${t('data.notTable.action')}`
            : mensajeDeError(e, t),
      );
    } finally {
      setOcupado(false);
    }
  }

  const irA = (x: Paso): void => {
    setError('');
    setPaso(x);
  };

  function nuevo(clase: Clase): void {
    setOrigen(null);
    setForm(formularioVacio(clase));
    setConsulta(CONSULTA_VACIA);
    setMuestra(null);
    irA('acceso');
  }

  function usar(o: BasesSource): void {
    setOrigen(o);
    setForm(formularioDe(o));
    setConsulta(CONSULTA_VACIA);
    setMuestra(null);
    irA('consulta');
  }

  async function borrar(o: BasesSource): Promise<void> {
    const si = await confirmar({
      mensaje: t('data.source.delete', { name: o.name }),
      confirmLabel: t('common.delete'),
      tone: 'danger',
    });
    if (!si) return;
    await hacer(async () => {
      try {
        await cliente().deleteSource(o.id);
      } catch (e) {
        if (!(e instanceof HttpError && e.code === 'referenced')) throw e;
        setError(t('data.source.inUse'));
        return;
      }
      setOrigenes((os) => os?.filter((x) => x.id !== o.id) ?? null);
    });
  }

  const conectar = (): Promise<void> =>
    hacer(async () => {
      if (!origen || JSON.stringify(form) !== JSON.stringify(formularioDe(origen))) {
        const cuerpo = buildConnectionBody(form) as unknown as BasesNewSource;
        const o = origen
          ? await cliente().updateSource(origen.id, cuerpo)
          : await cliente().createSource(baseId, cuerpo);
        setOrigen(o);
        setForm(formularioDe(o));
        setMuestra(null);
        setOrigenes((os) => [...(os ?? []).filter((x) => x.id !== o.id), o]);
      }
      setPaso('consulta');
    });

  const probar = (): Promise<void> =>
    hacer(async () => {
      if (!origen || !spec) return;
      const datos = await cliente().previewSource(origen.id, spec);
      setMuestra({ de: escrita, datos });
      if (!nombre) setNombre(origen.name);
      if (clave && !datos.columns.some((c) => c.name === clave)) setClave('');
    });

  const acabar = (): Promise<void> =>
    hacer(async () => {
      if (!origen || !spec) return;
      const pedido = { spec, key_column: clave, refresh_minutes: cadencia };
      if (tabla) {
        await cliente().updateFeed(tabla.id, pedido);
        await cliente().refreshTable(tabla.id);
        p.onHecho(tabla.id);
      } else {
        const r = await cliente().createFedTable(origen.id, nombre.trim(), pedido);
        p.onHecho(r.table.id);
      }
    });

  const columnas = [
    ...new Set([
      ...(muestra?.datos.columns.map((c) => c.name) ?? []),
      // Al cambiar solo cada cuánto se actualiza no hay muestra: vale la que tenía.
      ...(clave ? [clave] : []),
    ]),
  ];

  const pasos: (WizardStep & { id: Paso })[] = [
    ...(tabla
      ? []
      : [
          {
            id: 'origen' as const,
            title: t('data.step.source'),
            heading: t('data.source.heading'),
            canContinue: origen !== null,
            onNext: () => irA('consulta'),
            content: (
              <Origenes
                t={t}
                origenes={origenes}
                onUsar={usar}
                onNuevo={nuevo}
                onBorrar={(o) => void borrar(o)}
              />
            ),
          },
        ]),
    {
      id: 'acceso',
      title: t('data.step.access'),
      heading: form.kind === 'rest' ? t('data.access.rest') : t('data.access.database'),
      description: t('data.access.help'),
      canContinue: conexionCompleta(form, origen?.has_credentials ?? false),
      nextLabel: t('data.access.next'),
      onNext: conectar,
      content: (
        <Acceso t={t} form={form} onCambiar={poner} guardado={origen?.has_credentials ?? false} />
      ),
    },
    {
      id: 'consulta',
      title: t('data.step.query'),
      heading: t('data.query.heading'),
      canContinue: probada || (guardada !== '' && escrita === guardada),
      onNext: () => irA('tabla'),
      content: (
        <div class="flex flex-col gap-4">
          <CamposDeConsulta
            t={t}
            sql={esSql(form.kind)}
            consulta={consulta}
            onCambiar={setConsulta}
          />
          <div>
            <Button
              variant={probada ? 'secondary' : 'primary'}
              size="sm"
              loading={ocupado}
              disabled={!spec || !origen}
              onClick={() => void probar()}
            >
              {t(probada ? 'data.query.retest' : 'data.query.test')}
            </Button>
          </div>
          {probada && muestra ? <Muestra t={t} datos={muestra.datos} /> : null}
        </div>
      ),
    },
    {
      id: 'tabla',
      title: t('data.step.table'),
      canContinue: nombre.trim() !== '',
      nextLabel: t(tabla ? 'common.save' : 'table.create'),
      onNext: acabar,
      content: (
        <div class="flex flex-col gap-4">
          {tabla ? null : (
            <FieldGroup label={t('table.namePrompt')} htmlFor="dat-tabla" required>
              <Input
                id="dat-tabla"
                value={nombre}
                maxLength={120}
                onInput={(e) => setNombre(e.currentTarget.value)}
              />
            </FieldGroup>
          )}
          <FieldGroup label={t('data.every')} htmlFor="dat-cadencia">
            <Select
              id="dat-cadencia"
              value={String(cadencia ?? '')}
              onChange={(e) =>
                setCadencia(e.currentTarget.value ? Number(e.currentTarget.value) : null)
              }
            >
              {[...new Set<number | null>([...CADENCIAS, cadencia])].map((x) => {
                const rotulo = ROTULO_CADENCIA.get(x);
                return (
                  <option key={String(x)} value={String(x ?? '')}>
                    {rotulo ? t(rotulo) : `${x} min`}
                  </option>
                );
              })}
            </Select>
          </FieldGroup>
          <FieldGroup label={t('data.key')} htmlFor="dat-clave" help={t('data.key.help')}>
            <Select id="dat-clave" value={clave} onChange={(e) => setClave(e.currentTarget.value)}>
              <option value="">{t('view.none')}</option>
              {columnas.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </Select>
          </FieldGroup>
        </div>
      ),
    },
  ];

  return (
    <Modal
      open
      onClose={p.onCerrar}
      title={tabla ? t('data.source') : t('data.get')}
      size="lg"
      dismissable={!ocupado}
      footer={<div ref={setPie} class="flex w-full flex-wrap items-center justify-end gap-2" />}
    >
      <div class="flex flex-col gap-4">
        {error ? (
          <p role="alert" class="text-danger-text text-sm">
            {error}
          </p>
        ) : null}
        {tabla && !origen ? (
          error ? null : (
            <Skeleton height="10rem" />
          )
        ) : (
          <Wizard
            steps={pasos}
            current={Math.max(
              0,
              pasos.findIndex((x) => x.id === paso),
            )}
            onCurrentChange={(i) => {
              const x = pasos[i];
              if (x) irA(x.id);
            }}
            busy={ocupado}
            footerTarget={pie}
            onCancel={p.onCerrar}
          />
        )}
      </div>
      {dialogo}
    </Modal>
  );
}

// --- De dónde ---

function Origenes(p: {
  t: T;
  origenes: readonly BasesSource[] | null;
  onUsar: (o: BasesSource) => void;
  onNuevo: (c: Clase) => void;
  onBorrar: (o: BasesSource) => void;
}): JSX.Element {
  const { t, origenes } = p;
  const tarjeta =
    'border-border bg-surface hover:bg-bg-subtle flex min-w-0 items-start gap-3 rounded-md border p-3 text-start';
  return (
    <div class="flex flex-col gap-4">
      {origenes === null ? <Skeleton height="4rem" /> : null}
      {origenes && origenes.length > 0 ? (
        <section aria-labelledby="dat-ya">
          <h3 id="dat-ya" class="text-text mb-2 text-sm font-semibold">
            {t('data.source.existing')}
          </h3>
          <ul class="flex flex-col gap-2">
            {origenes.map((o) => (
              <li key={o.id} class="flex min-w-0 items-center gap-1">
                <button
                  type="button"
                  class={cx(tarjeta, 'flex-1 items-center')}
                  onClick={() => p.onUsar(o)}
                >
                  <Icon name={esSql(o.kind) ? 'database' : 'globe'} size={18} />
                  <span class="min-w-0">
                    <span class="text-text block truncate text-sm font-medium">{o.name}</span>
                    <span class="text-text-muted text-xs">
                      {esSql(o.kind) ? MOTOR[o.kind] : t('data.source.rest')}
                    </span>
                  </span>
                </button>
                <IconButton
                  label={t('data.source.delete', { name: o.name })}
                  onClick={() => p.onBorrar(o)}
                >
                  <Icon name="trash" size={16} />
                </IconButton>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
      <section aria-labelledby="dat-nuevo">
        <h3 id="dat-nuevo" class="text-text mb-2 text-sm font-semibold">
          {t('data.source.new')}
        </h3>
        <ul class="grid gap-2 sm:grid-cols-2">
          {CLASES.map((c) => (
            <li key={c} class="flex min-w-0">
              <button type="button" class={cx(tarjeta, 'w-full')} onClick={() => p.onNuevo(c)}>
                <Icon name={c === 'rest' ? 'globe' : 'database'} size={18} />
                <span class="min-w-0">
                  <span class="text-text block text-sm font-medium">
                    {c === 'rest' ? t('data.source.rest') : MOTOR[c]}
                  </span>
                  <span class="text-text-muted text-xs">
                    {t(c === 'rest' ? 'data.source.rest.help' : 'data.source.database.help')}
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}

// --- Cómo se entra ---

function Acceso(p: {
  t: T;
  form: ConnectionForm;
  onCambiar: (c: Partial<ConnectionForm>) => void;
  /** Ya hay una credencial guardada: en blanco, se queda esa. */
  guardado: boolean;
}): JSX.Element {
  const { t, form, onCambiar, guardado } = p;
  const sql = esSql(form.kind);
  type Texto = {
    [K in keyof ConnectionForm]: string extends ConnectionForm[K] ? K : never;
  }[keyof ConnectionForm];
  const campo = (
    k: Texto,
    rotulo: string,
    extra: { ayuda?: string; ejemplo?: string; opcional?: boolean; secreto?: boolean } = {},
  ): JSX.Element => (
    <FieldGroup
      label={rotulo}
      htmlFor={`dat-${k}`}
      required={!extra.opcional}
      {...(extra.ayuda ? { help: extra.ayuda } : {})}
    >
      <Input
        id={`dat-${k}`}
        type={extra.secreto ? 'password' : 'text'}
        // Es la credencial de otro servicio: ni la rellena ni la guarda el navegador.
        autoComplete={extra.secreto ? 'new-password' : 'off'}
        autoCapitalize="none"
        spellcheck={false}
        value={form[k]}
        {...(extra.ejemplo ? { placeholder: extra.ejemplo } : {})}
        onInput={(e) => onCambiar({ [k]: e.currentTarget.value })}
      />
    </FieldGroup>
  );
  const secreto = (rotulo: string): JSX.Element =>
    campo('secret', rotulo, {
      secreto: true,
      opcional: guardado || sql,
      ayuda: guardado ? t('data.secret.keep') : t('data.secret.stored'),
    });
  return (
    <div class="flex flex-col gap-4">
      {campo('name', t('data.field.name'), { ayuda: t('data.field.name.help') })}
      {sql ? (
        <>
          <div class="grid gap-4 sm:grid-cols-[1fr_8rem]">
            {campo('host', t('data.field.host'), {
              ayuda: t('data.field.host.help'),
              ejemplo: 'db.example.com',
            })}
            {campo('port', t('data.field.port'), { opcional: true })}
          </div>
          {campo('database', t('data.field.database'))}
          {campo('user', t('data.field.user'), { ayuda: t('data.field.user.help') })}
          {secreto(t('data.secret.password'))}
          <FieldGroup label={t('data.field.sslmode')} htmlFor="dat-ssl">
            <Select
              id="dat-ssl"
              value={form.sslmode}
              onChange={(e) => onCambiar({ sslmode: e.currentTarget.value })}
            >
              {sslModes(form.kind).map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </Select>
          </FieldGroup>
        </>
      ) : (
        <>
          {campo('baseUrl', t('data.field.baseUrl'), {
            ayuda: t('data.field.baseUrl.help'),
            ejemplo: 'https://api.example.com',
          })}
          <FieldGroup label={t('data.field.auth')} htmlFor="dat-auth">
            <Select
              id="dat-auth"
              value={form.authType}
              onChange={(e) => onCambiar({ authType: e.currentTarget.value as RestAuthType })}
            >
              {(Object.entries(ROTULO_ACCESO) as [RestAuthType, Parameters<T>[0] | null][]).map(
                ([a, rotulo]) => (
                  <option key={a} value={a}>
                    {rotulo ? t(rotulo) : 'OAuth 2.0 (client credentials)'}
                  </option>
                ),
              )}
            </Select>
          </FieldGroup>
          {form.authType === 'api_key' ? (
            <>
              <FieldGroup label={t('data.field.apiKeyIn')} htmlFor="dat-apiKeyIn">
                <Select
                  id="dat-apiKeyIn"
                  value={form.apiKeyIn}
                  onChange={(e) =>
                    onCambiar({ apiKeyIn: e.currentTarget.value as 'header' | 'query' })
                  }
                >
                  <option value="header">{t('data.field.apiKeyIn.header')}</option>
                  <option value="query">{t('data.field.apiKeyIn.query')}</option>
                </Select>
              </FieldGroup>
              {campo(
                'apiKeyName',
                t(
                  form.apiKeyIn === 'header'
                    ? 'data.field.apiKeyName.header'
                    : 'data.field.apiKeyName.query',
                ),
                { ejemplo: 'X-API-Key' },
              )}
              {secreto(t('data.secret.apiKey'))}
            </>
          ) : null}
          {form.authType === 'bearer' ? secreto(t('data.secret.token')) : null}
          {form.authType === 'basic' ? (
            <>
              {campo('username', t('data.field.user'))}
              {secreto(t('data.secret.password'))}
            </>
          ) : null}
          {form.authType === 'oauth2_client_credentials' ? (
            <>
              {campo('tokenUrl', t('data.field.tokenUrl'), {
                ayuda: t('data.field.tokenUrl.help'),
                ejemplo: 'https://login.example.com/oauth/token',
              })}
              {campo('clientId', 'Client ID', { ayuda: t('data.field.clientId.help') })}
              {secreto('Client secret')}
              {campo('scope', t('data.field.scope'), {
                ayuda: t('data.field.scope.help'),
                opcional: true,
              })}
              {campo('audience', 'Audience', {
                ayuda: t('data.field.audience.help'),
                opcional: true,
              })}
            </>
          ) : null}
        </>
      )}
    </div>
  );
}

// --- Qué se trae ---

function CamposDeConsulta(p: {
  t: T;
  sql: boolean;
  consulta: Consulta;
  onCambiar: (c: Consulta) => void;
}): JSX.Element {
  const { t, consulta: c, onCambiar } = p;
  if (p.sql)
    return (
      <FieldGroup label={t('data.field.sql')} htmlFor="dat-sql" help={t('data.field.sql.help')}>
        <Textarea
          id="dat-sql"
          rows={7}
          class="font-mono text-sm"
          spellcheck={false}
          autoCapitalize="none"
          placeholder="SELECT id, name, total FROM sales"
          value={c.sql}
          onInput={(e) => onCambiar({ ...c, sql: e.currentTarget.value })}
        />
      </FieldGroup>
    );
  const param = (i: number, cambio: Partial<Consulta['params'][number]>): void =>
    onCambiar({ ...c, params: c.params.map((x, j) => (j === i ? { ...x, ...cambio } : x)) });
  return (
    <>
      <FieldGroup label={t('data.field.path')} htmlFor="dat-path" help={t('data.field.path.help')}>
        <Input
          id="dat-path"
          autoCapitalize="none"
          spellcheck={false}
          placeholder="/v1/records"
          value={c.path}
          onInput={(e) => onCambiar({ ...c, path: e.currentTarget.value })}
        />
      </FieldGroup>
      <fieldset class="flex flex-col gap-2">
        <legend class="text-text mb-1 text-sm font-medium">{t('data.params')}</legend>
        {c.params.map((x, i) => (
          <div key={i} class="flex min-w-0 items-center gap-2">
            <Input
              aria-label={t('data.param.name', { n: i + 1 })}
              value={x.clave}
              onInput={(e) => param(i, { clave: e.currentTarget.value })}
            />
            <Input
              aria-label={t('data.param.value', { n: i + 1 })}
              value={x.valor}
              onInput={(e) => param(i, { valor: e.currentTarget.value })}
            />
            <IconButton
              label={t('data.param.remove', { n: i + 1 })}
              onClick={() => onCambiar({ ...c, params: c.params.filter((_, j) => j !== i) })}
            >
              <Icon name="close" size={14} />
            </IconButton>
          </div>
        ))}
        <div>
          <Button
            variant="ghost"
            size="sm"
            leadingIcon={<Icon name="plus" size={14} />}
            onClick={() => onCambiar({ ...c, params: [...c.params, { clave: '', valor: '' }] })}
          >
            {t('data.param.add')}
          </Button>
        </div>
      </fieldset>
      <FieldGroup
        label={t('data.field.rootPath')}
        htmlFor="dat-raiz"
        help={t('data.field.rootPath.help')}
      >
        <Input
          id="dat-raiz"
          autoCapitalize="none"
          spellcheck={false}
          value={c.rootPath}
          onInput={(e) => onCambiar({ ...c, rootPath: e.currentTarget.value })}
        />
      </FieldGroup>
    </>
  );
}

function Muestra(p: { t: T; datos: BasesPreview }): JSX.Element {
  const { t, datos } = p;
  return (
    <section class="flex flex-col gap-2" aria-label={t('data.preview.ok')}>
      <p role="status" class="text-text text-sm">
        <strong>{t('data.preview.ok')}.</strong> {t('data.preview.help')}
      </p>
      <div
        class="border-border max-h-64 overflow-auto rounded-md border"
        role="region"
        aria-label={t('data.preview.ok')}
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- lo que se desplaza necesita el foco para recorrerse con las flechas
        tabIndex={0}
      >
        <table class="w-full text-start text-sm">
          <thead class="bg-bg-subtle sticky top-0">
            <tr>
              {datos.columns.map((c, i) => (
                <th
                  key={i}
                  scope="col"
                  class="text-text px-3 py-2 text-start font-medium whitespace-nowrap"
                >
                  {c.name}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {datos.rows.slice(0, FILAS_DE_MUESTRA).map((f, i) => (
              <tr key={i} class="border-border-subtle border-t">
                {datos.columns.map((_, j) => (
                  <td key={j} class="text-text max-w-64 truncate px-3 py-1.5">
                    {textoDeMuestra(f[j])}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
