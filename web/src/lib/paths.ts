const base = import.meta.env.BASE_URL.replace(/\/$/, '');

export const home = `${base}/`;

export function asset(path: string): string {
  if (!path) return path;
  if (/^(?:[a-z]+:)?\/\//i.test(path) || path.startsWith('data:')) return path;
  return `${base}/${path.replace(/^\/+/, '')}`;
}
