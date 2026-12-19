/** Utilidad de clases condicionales para los componentes de @sytue/ui (cero dependencias). */
export interface ClassSignalLike {
  readonly value: string | number | bigint | boolean | null | undefined;
  readonly peek: () => string | number | bigint | boolean | null | undefined;
}

export type ClassDictionary = Record<string, unknown>;
export type ClassArray = readonly ClassValue[];
export type ClassValue =
  | string
  | number
  | bigint
  | boolean
  | null
  | undefined
  | ClassSignalLike
  | ClassDictionary
  | ClassArray;

function isClassArray(value: ClassValue): value is ClassArray {
  return Array.isArray(value);
}

function isSignalLike(value: object): value is ClassSignalLike {
  return 'value' in value && typeof (value as { peek?: unknown }).peek === 'function';
}

function appendClass(value: ClassValue, out: string[]): void {
  if (!value) return;
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'bigint') {
    out.push(String(value));
    return;
  }
  if (isClassArray(value)) {
    for (const item of value) appendClass(item, out);
    return;
  }
  if (typeof value === 'object') {
    if (isSignalLike(value)) {
      appendClass(value.value, out);
      return;
    }
    for (const [key, active] of Object.entries(value)) {
      if (active) out.push(key);
    }
  }
}

export function cx(...inputs: ClassValue[]): string {
  const out: string[] = [];
  for (const input of inputs) appendClass(input, out);
  return out.join(' ');
}
