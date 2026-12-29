export interface ApiError extends Error {
  statusCode?: number;
  data?: { error?: { code?: string; message?: string }; message?: string; statusMessage?: string };
}

let refreshInFlight: Promise<boolean> | null = null;

async function tryRefreshSession(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  refreshInFlight = fetch('/api/v1/auth/refresh', {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: '{}',
  })
    .then((r) => r.ok)
    .catch(() => false)
    .finally(() => {
      refreshInFlight = null;
    });
  return refreshInFlight;
}

export async function apiFetch<T = any>(
  url: string,
  init?: (Omit<RequestInit, 'body'> & { body?: any; query?: Record<string, any> })
): Promise<T> {
  const headers: Record<string, string> = {
    ...(init?.headers as Record<string, string> | undefined),
  };
  let targetUrl = url;
  if (init?.query) {
    const params = new URLSearchParams();
    for (const [k, v] of Object.entries(init.query)) {
      if (v !== undefined && v !== null && v !== '') {
        params.set(k, String(v));
      }
    }
    const qs = params.toString();
    if (qs) {
      targetUrl += (targetUrl.includes('?') ? '&' : '?') + qs;
    }
  }
  let body = init?.body;
  if (body !== undefined && body !== null && typeof body !== 'string' && !(body instanceof FormData)) {
    body = JSON.stringify(body);
  }
  if (typeof body === 'string' && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }

  let res = await fetch(targetUrl, {
    credentials: 'include',
    ...init,
    body,
    headers,
  });

  if (res.status === 401 && !targetUrl.includes('/api/v1/auth/')) {
    const refreshed = await tryRefreshSession();
    if (refreshed) {
      res = await fetch(targetUrl, {
        credentials: 'include',
        ...init,
        body,
        headers,
      });
    }
  }

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const msg = data?.error?.message || data?.statusMessage || data?.message || `Erro HTTP ${res.status}`;
    const err = new Error(msg) as ApiError;
    err.statusCode = res.status;
    err.data = data;
    throw err;
  }
  return data as T;
}
