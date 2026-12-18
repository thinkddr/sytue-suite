/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Serialización JSON canónica compatible con Matrix / another-json (cero dependencias):
 * claves de objeto ordenadas lexicográficamente (UTF-16), sin espacios en blanco y con
 * caracteres de control escapados de forma determinista.
 */
function escapeString(value: string): string {
  let out = '';
  for (let i = 0; i < value.length; i++) {
    const ch = value[i]!;
    const code = value.charCodeAt(i);
    if (ch === '"') out += '\\"';
    else if (ch === '\\') out += '\\\\';
    else if (code === 0x08) out += '\\b';
    else if (code === 0x09) out += '\\t';
    else if (code === 0x0a) out += '\\n';
    else if (code === 0x0c) out += '\\f';
    else if (code === 0x0d) out += '\\r';
    else if (code < 0x20) out += `\\U${code.toString(16).padStart(4, '0').toUpperCase()}`;
    else out += ch;
  }
  return out;
}

export function canonicalJsonStringify(value: unknown): string {
  switch (typeof value) {
    case 'string':
      return `"${escapeString(value)}"`;
    case 'number':
      return Number.isFinite(value) ? String(value) : 'null';
    case 'boolean':
      return String(value);
    case 'object': {
      if (value === null) return 'null';
      if (Array.isArray(value)) {
        return `[${value.map((item) => canonicalJsonStringify(item)).join(',')}]`;
      }
      const obj = value as Record<string, unknown>;
      const keys = Object.keys(obj).sort();
      return `{${keys.map((k) => `"${escapeString(k)}":${canonicalJsonStringify(obj[k])}`).join(',')}}`;
    }
    default:
      throw new Error(`Cannot stringify: ${typeof value}`);
  }
}
