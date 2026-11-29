export const API_URL = import.meta.env.VITE_API_URL ?? 'https://utile.space/api';
// Only in `vite dev`. The old `import.meta.env.DEBUG ?? true` was always true, because Vite
// exposes only VITE_-prefixed variables, so production logged every Battleships message.
export const DEBUG = import.meta.env.DEV;
export const PUBLIC_URL = import.meta.env.VITE_PUBLIC_URL ?? 'https://utile.space';
