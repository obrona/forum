import axios from 'axios'

export const api = axios.create({
  baseURL: import.meta.env.VITE_BACKEND_URL
});


interface FastAPIValidationError {
  loc: (string | number)[];
  msg: string;
  type: string;
}

export function formatDetail(detail: unknown): string | null {
  if (typeof detail === 'string') return detail;
  if (Array.isArray(detail)) {
    return (detail as FastAPIValidationError[])
      .map(e => `${e.loc[e.loc.length - 1]}: ${e.msg}`)
      .join('\n');
  }
  return null;
}

export function getErrorMessage(err: unknown): string {
  if (axios.isAxiosError(err)) {
    const msg = formatDetail(err.response?.data?.detail);
    if (msg) return msg;
    if (!err.response) return 'Cannot reach the server';
    return err.message;
  }
  return err instanceof Error ? err.message : 'Something went wrong';
}
