export interface RuntimeConfig {
  api_base_url: string;
  workers_base_url: string;
  supabase_url: string;
  supabase_anon_key: string;
  admin_api_key: string;
}

let cached: RuntimeConfig | null = null;
let loadPromise: Promise<RuntimeConfig> | null = null;

const FALLBACKS = (typeof import.meta !== 'undefined' && import.meta.env
  ? {
      api_base_url: import.meta.env.VITE_API_URL ?? '',
      workers_base_url: import.meta.env.VITE_WORKERS_URL ?? '',
      supabase_url: import.meta.env.VITE_SUPABASE_URL ?? '',
      supabase_anon_key: import.meta.env.VITE_SUPABASE_ANON_KEY ?? '',
      admin_api_key: import.meta.env.VITE_ADMIN_API_KEY ?? '',
    }
  : { api_base_url: '', workers_base_url: '', supabase_url: '', supabase_anon_key: '', admin_api_key: '' }) as RuntimeConfig;

const DEFAULTS: RuntimeConfig = {
  api_base_url: 'http://localhost:8080/api/v1',
  workers_base_url: '',
  supabase_url: '',
  supabase_anon_key: '',
  admin_api_key: '',
};

async function fetchConfig(): Promise<RuntimeConfig> {
  try {
    const res = await fetch('/runtime-config.json');
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const json = await res.json();
    return {
      api_base_url: json.api_base_url || FALLBACKS.api_base_url || DEFAULTS.api_base_url,
      workers_base_url: json.workers_base_url || FALLBACKS.workers_base_url || DEFAULTS.workers_base_url,
      supabase_url: json.supabase_url || FALLBACKS.supabase_url || DEFAULTS.supabase_url,
      supabase_anon_key: json.supabase_anon_key || FALLBACKS.supabase_anon_key || DEFAULTS.supabase_anon_key,
      admin_api_key: json.admin_api_key || FALLBACKS.admin_api_key || DEFAULTS.admin_api_key,
    };
  } catch {
    return { ...FALLBACKS };
  }
}

export async function ensureConfig(): Promise<RuntimeConfig> {
  if (cached) return cached;
  if (loadPromise) return loadPromise;
  loadPromise = fetchConfig().then((cfg) => {
    cached = cfg;
    return cfg;
  });
  return loadPromise;
}

export function getConfig(): RuntimeConfig {
  if (!cached) throw new Error('Runtime config not loaded. Call ensureConfig() first.');
  return cached;
}
