/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se compila el proyecto: tipo de aplicación, carpeta, comandos y salida.
 *
 * Se elegían en el alta y ya no se podían cambiar, así que mover la aplicación de carpeta
 * dentro del repositorio obligaba a crear otro proyecto. Deciden qué código se ejecuta, y
 * por eso el control-plane los reserva a quien administra: a los demás les contesta 403 y
 * aquí se dice.
 */
import { useState } from 'preact/hooks';
import {
  Button,
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  FieldGroup,
  Input,
  Select,
  ToastProvider,
  useAvisoAlSalir,
  useToast,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { BuildSettings } from '../lib/types.js';
import { useT } from '../i18n/index.js';
import {
  postBff,
  notifyDemoIfNeeded,
  demoDesc,
  motivoDelFallo,
  type BffOk,
} from '../lib/bff-client.js';

/** Los tipos que entiende el compilador; los nombres propios no se traducen. */
const TIPOS: Record<string, string> = {
  astro: 'Astro',
  node: 'Node.js',
  go: 'Go',
  docker: 'Dockerfile',
};

/** Cada campo del formulario con el nombre que tiene en el control-plane. */
const CLAVES = {
  framework: 'framework',
  rootDir: 'root_dir',
  installCommand: 'install_command',
  buildCommand: 'build_command',
  outputDir: 'output_dir',
} as const satisfies Record<keyof BuildSettings, string>;
const CAMPOS = Object.keys(CLAVES) as (keyof BuildSettings)[];

/** Carpeta relativa y sin salir del repositorio: la misma forma que exige el BFF. */
const carpetaValida = (v: string): boolean =>
  !v.startsWith('/') && !v.includes('\\') && !v.split('/').includes('..');

interface Props {
  project: string;
  build: BuildSettings;
  live: boolean;
  /** Idioma ya negociado en el servidor (llega por props, nunca se detecta aquí). */
  locale: Locale;
}

export default function BuildPanel(props: Props) {
  return (
    <ToastProvider>
      <Inner {...props} />
    </ToastProvider>
  );
}

function Inner({ project, build, live, locale }: Props) {
  const t = useT(locale);
  const toast = useToast();
  const inicial: BuildSettings = { ...build, framework: build.framework || 'auto' };
  const [saved, setSaved] = useState(inicial);
  const [draft, setDraft] = useState(inicial);
  const [errors, setErrors] = useState<{ rootDir?: string; outputDir?: string }>({});
  const [busy, setBusy] = useState(false);

  // Solo lo que ha cambiado: lo ausente es «no lo toques» para el control-plane.
  const patch = Object.fromEntries(
    CAMPOS.filter((c) => draft[c].trim() !== saved[c]).map((c) => [CLAVES[c], draft[c].trim()]),
  );
  const dirty = Object.keys(patch).length > 0;
  useAvisoAlSalir(dirty);
  const poner = (c: keyof BuildSettings, v: string) => setDraft((d) => ({ ...d, [c]: v }));

  async function save(e: Event) {
    e.preventDefault();
    const malas = (['rootDir', 'outputDir'] as const).filter(
      (c) => !carpetaValida(draft[c].trim()),
    );
    setErrors(Object.fromEntries(malas.map((c) => [c, t('build.error.dir')])));
    if (malas.length > 0 || !dirty) return;
    setBusy(true);
    try {
      const res = await postBff<BffOk>('/api/project-runtime', { project, ...patch });
      const limpio = Object.fromEntries(
        CAMPOS.map((c) => [c, draft[c].trim()]),
      ) as unknown as BuildSettings;
      setSaved(limpio);
      setDraft(limpio);
      notifyDemoIfNeeded(t, toast, res.live);
      toast.notify({
        tone: 'success',
        title: t('runtime.saved'),
        ...demoDesc(t, res.live, t('source.saved.desc')),
      });
    } catch (err) {
      toast.notify({
        tone: 'danger',
        title: t('env.save.fail'),
        description: motivoDelFallo(t, err),
      });
    } finally {
      setBusy(false);
    }
  }

  const campo = (
    c: 'rootDir' | 'installCommand' | 'buildCommand' | 'outputDir',
    label: string,
    placeholder: string,
    help?: string,
  ) => {
    const error = c === 'rootDir' || c === 'outputDir' ? errors[c] : undefined;
    return (
      <FieldGroup
        label={label}
        htmlFor={`build-${c}`}
        {...(help ? { help } : {})}
        {...(error ? { error } : {})}
      >
        <Input
          id={`build-${c}`}
          value={draft[c]}
          placeholder={placeholder}
          class="font-mono"
          invalid={Boolean(error)}
          onInput={(e) => poner(c, e.currentTarget.value)}
        />
      </FieldGroup>
    );
  };

  return (
    <Card class="mt-6">
      <CardHeader>
        <CardTitle as="h2">{t('build.title')}</CardTitle>
      </CardHeader>
      <CardBody>
        <form class="flex flex-col gap-4" onSubmit={(e) => void save(e)}>
          <div class="grid gap-4 sm:grid-cols-2">
            <FieldGroup label={t('projects.field.framework')} htmlFor="build-framework">
              <Select
                id="build-framework"
                value={draft.framework}
                onChange={(e) => poner('framework', e.currentTarget.value)}
              >
                <option value="auto">{t('framework.auto')}</option>
                <option value="static">{t('framework.static')}</option>
                {Object.entries(TIPOS).map(([valor, nombre]) => (
                  <option key={valor} value={valor}>
                    {nombre}
                  </option>
                ))}
              </Select>
            </FieldGroup>
            {campo(
              'rootDir',
              t('projects.field.rootDir'),
              'apps/web',
              t('projects.field.rootDir.help'),
            )}
            {campo('installCommand', t('projects.build.install'), 'npm install')}
            {campo('buildCommand', t('projects.build.command'), 'npm run build')}
            {campo('outputDir', t('projects.build.output'), 'dist')}
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <Button type="submit" variant="primary" loading={busy} disabled={!live || !dirty}>
              {t('common.saveChanges')}
            </Button>
            {dirty ? (
              <Button
                type="button"
                variant="ghost"
                disabled={busy}
                onClick={() => {
                  setDraft(saved);
                  setErrors({});
                }}
              >
                {t('runtime.discard')}
              </Button>
            ) : null}
            <p class="text-text-muted text-sm">{t('source.applyNote')}</p>
          </div>
        </form>
      </CardBody>
    </Card>
  );
}
