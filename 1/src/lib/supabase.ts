import { createClient, type SupabaseClient } from '@supabase/supabase-js';
import { ensureConfig } from './runtime';

let client: SupabaseClient | null = null;
let initPromise: Promise<SupabaseClient> | null = null;

async function initClient(): Promise<SupabaseClient> {
  if (client) return client;
  const cfg = await ensureConfig();
  const url = cfg.supabase_url || 'https://placeholder.supabase.co';
  const anonKey = cfg.supabase_anon_key || 'placeholder-key';
  client = createClient(url, anonKey, {
    auth: {
      autoRefreshToken: true,
      persistSession: true,
      storage: typeof localStorage !== 'undefined' ? localStorage : undefined,
    },
  });
  return client;
}

export function getSupabase(): Promise<SupabaseClient> {
  if (initPromise) return initPromise;
  initPromise = initClient();
  return initPromise;
}

export async function callEdgeFunction<T>(
  name: string,
  body?: Record<string, unknown>
): Promise<{ data?: T; error?: string }> {
  const cfg = await ensureConfig();
  const sb = await getSupabase();
  const url = `${cfg.supabase_url}/functions/v1/${name}`;
  const token = (await sb.auth.getSession()).data.session?.access_token;

  try {
    const res = await fetch(url, {
      method: body ? 'POST' : 'GET',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        apikey: cfg.supabase_anon_key,
      },
      body: body ? JSON.stringify(body) : undefined,
    });

    if (!res.ok) {
      const err = await res.json().catch(() => ({ error: 'Error desconocido' }));
      return { error: err.error ?? `HTTP ${res.status}` };
    }

    const data = await res.json();
    return { data };
  } catch (err) {
    return { error: (err as Error).message };
  }
}
