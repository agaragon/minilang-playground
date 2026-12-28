const PREFIX = '#code=';

/** Encodes source as a URL fragment, which browsers never send to the server. */
export function toHash(source: string): string {
  const bytes = new TextEncoder().encode(source);
  const binary = Array.from(bytes, (byte) => String.fromCharCode(byte)).join('');
  const base64 = btoa(binary);
  return PREFIX + base64.replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '');
}

/** Returns null when hash does not hold valid shared code. */
export function fromHash(hash: string): string | null {
  if (!hash.startsWith(PREFIX)) {
    return null;
  }
  try {
    const binary = atob(hash.slice(PREFIX.length).replaceAll('-', '+').replaceAll('_', '/'));
    const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0));
    const source = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
    return source.replaceAll('\r\n', '\n');
  } catch {
    return null;
  }
}
