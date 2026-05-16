import type {
  ApiResponse,
  CreateMarketPayload,
  DashboardStats,
  FinancialLog,
  LeaderboardEntry,
  Market,
  ModerationAction,
  PaginatedResponse,
  ResolveMarketPayload,
  TokenOperation,
  User
} from './types';
import { ensureConfig } from './runtime';

function getToken(): string {
  if (typeof localStorage === 'undefined') return '';
  return localStorage.getItem('gm_token') ?? '';
}

async function supabaseFetch<T>(path: string): Promise<{ data?: T; error?: string }> {
  const cfg = await ensureConfig();
  const token = getToken();
  try {
    const res = await fetch(`${cfg.supabase_url}/rest/v1/${path}`, {
      headers: {
        'Content-Type': 'application/json',
        apikey: cfg.supabase_anon_key,
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({ error: 'Error' }));
      return { error: body.error ?? `HTTP ${res.status}` };
    }
    return { data: await res.json() };
  } catch (err) {
    return { error: (err as Error).message };
  }
}

async function apiRequest<T>(path: string, options: RequestInit = {}): Promise<ApiResponse<T>> {
  const cfg = await ensureConfig();
  const token = getToken();
  const isAdmin = cfg.admin_api_key && path.startsWith('/admin/');
  try {
    const res = await fetch(`${cfg.api_base_url}${path}`, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(isAdmin ? { 'X-API-Key': cfg.admin_api_key } : {}),
        ...options.headers,
      },
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({ error: 'Error desconocido' }));
      return { ok: false, error: body.error ?? `HTTP ${res.status}` };
    }
    const json = await res.json();
    return { ok: true, data: json.data ?? json };
  } catch (err) {
    return { ok: false, error: (err as Error).message };
  }
}

async function supabaseRpc<T>(name: string, params: Record<string, unknown> = {}): Promise<{ data?: T; error?: string }> {
  const cfg = await ensureConfig();
  const token = getToken();
  try {
    const res = await fetch(`${cfg.supabase_url}/rest/v1/rpc/${name}`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        apikey: cfg.supabase_anon_key,
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify(params),
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({ error: 'Error' }));
      return { error: body.error ?? `HTTP ${res.status}` };
    }
    return { data: await res.json() };
  } catch (err) {
    return { error: (err as Error).message };
  }
}

export const auth = {
  login: async (email: string, password: string) => {
    const cfg = await ensureConfig();
    try {
      const res = await fetch(`${cfg.supabase_url}/functions/v1/auth-login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', apikey: cfg.supabase_anon_key },
        body: JSON.stringify({ email, password }),
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({ error: 'Error de autenticación' }));
        return { ok: false, error: body.error ?? `HTTP ${res.status}` } as const;
      }
      const data = await res.json();
      localStorage.setItem('gm_token', data.access_token);
      return { ok: true, data: { token: data.access_token, user: data.user } } as const;
    } catch (err) {
      return { ok: false, error: (err as Error).message } as const;
    }
  },
  logout: () => {
    localStorage.removeItem('gm_token');
    localStorage.removeItem('gm_admin');
  },
};

export const dashboard = {
  getStats: async (): Promise<ApiResponse<DashboardStats>> => {
    const { data: markets, error: mErr } = await apiRequest<{ success: boolean; data: Market[] }>('/markets?limit=100');
    const { data: users } = await supabaseFetch<any[]>('profiles?select=id,created_at&limit=1000');
    if (mErr) return { ok: false, error: mErr };
    const mList = Array.isArray(markets) ? markets : [];
    const totalVolume = mList.reduce((sum: number, m: any) => sum + (m.pool_yes + m.pool_no || 0), 0);
    return {
      ok: true,
      data: {
        activeMarkets: mList.filter((m: any) => m.status === 'open').length,
        totalVolume: totalVolume,
        totalUsers: users?.length ?? 0,
        activeUsers24h: users?.length ?? 0,
        marketsCreatedThisWeek: mList.filter((m: any) => {
          const d = new Date(m.created_at); const w = Date.now() - 604800000;
          return d.getTime() > w;
        }).length,
        revenueThisWeek: 0,
        volumeHistory: [],
        userGrowth: [],
        categoryBreakdown: [],
      },
    };
  },
};

export const markets = {
  list: async (page = 1, status?: string): Promise<ApiResponse<PaginatedResponse<Market>>> => {
    const q = `/markets?limit=20&offset=${(page - 1) * 20}${status ? `&status=${status}` : ''}`;
    const { ok, data, error } = await apiRequest<{ success: boolean; data: Market[]; meta?: { count: number } }>(q);
    if (!ok) return { ok: false, error: error ?? 'Error' };
    const list = data?.data || [];
    return {
      ok: true,
      data: { data: list, total: data?.meta?.count ?? list.length, page, perPage: 20 },
    };
  },
  get: async (id: string): Promise<ApiResponse<Market>> => {
    const { ok, data, error } = await apiRequest<{ success: boolean; data: Market }>(`/markets/${id}`);
    if (!ok) return { ok: false, error: error ?? 'Error' };
    return { ok: true, data: data?.data ?? (data as unknown as Market) };
  },
  create: async (payload: CreateMarketPayload): Promise<ApiResponse<Market>> => {
    return apiRequest<Market>('/admin/markets', {
      method: 'POST',
      body: JSON.stringify({
        title: payload.title,
        description: payload.description,
        category: payload.category,
        initial_liquidity: 1000,
        fee_bps: 650,
        closes_at: payload.closesAt,
      }),
    });
  },
  close: async (id: string): Promise<ApiResponse<Market>> => {
    return apiRequest<Market>(`/markets/${id}/pause`, { method: 'POST' });
  },
  resolve: async (id: string, payload: ResolveMarketPayload): Promise<ApiResponse<Market>> => {
    return apiRequest<Market>(`/markets/${id}/resolve`, {
      method: 'POST',
      body: JSON.stringify({ outcome: payload.outcomeId === 'yes' ? 'yes' : 'no', actor_id: 'admin' }),
    });
  },
  delete: async (id: string): Promise<ApiResponse<{ ok: boolean }>> => {
    return apiRequest<{ ok: boolean }>(`/markets/${id}/cancel`, { method: 'POST' });
  },
};

export const users = {
  list: async (page = 1, search?: string): Promise<ApiResponse<PaginatedResponse<User>>> => {
    const { data, error } = await supabaseFetch<any[]>('profiles?select=*&limit=20');
    if (error) return { ok: false, error };
    const list = (data ?? []).map((p: any) => ({
      id: p.id,
      username: p.username ?? 'sin-usuario',
      email: p.username ?? '',
      role: p.is_admin ? 'admin' as const : 'user' as const,
      status: p.status ?? 'active' as const,
      balance: p.balance ?? 0,
      totalWagered: p.total_spent ?? 0,
      totalWon: p.total_earned ?? 0,
      joinedAt: p.created_at,
      lastActiveAt: p.updated_at ?? p.created_at,
    }));
    return { ok: true, data: { data: list, total: list.length, page, perPage: 20 } };
  },
  get: async (id: string): Promise<ApiResponse<User>> => {
    const { data, error } = await supabaseFetch<any>(`profiles?id=eq.${id}&select=*&limit=1`);
    if (error) return { ok: false, error };
    const p = data?.[0];
    if (!p) return { ok: false, error: 'Usuario no encontrado' };
    return {
      ok: true,
      data: {
        id: p.id, username: p.username ?? '', email: p.username ?? '', role: p.is_admin ? 'admin' : 'user',
        status: p.status ?? 'active', balance: p.balance ?? 0, totalWagered: p.total_spent ?? 0,
        totalWon: p.total_earned ?? 0, joinedAt: p.created_at, lastActiveAt: p.updated_at ?? p.created_at,
      },
    };
  },
  ban: async (id: string, reason: string): Promise<ApiResponse<User>> => {
    const { data, error } = await supabaseRpc('admin_ban_user', { p_user_id: id, p_reason: reason });
    if (error) return { ok: false, error };
    return { ok: true, data: data as unknown as User };
  },
  unban: async (id: string): Promise<ApiResponse<User>> => {
    const { data, error } = await supabaseRpc('admin_unban_user', { p_user_id: id });
    if (error) return { ok: false, error };
    return { ok: true, data: data as unknown as User };
  },
  suspend: async (id: string, hours: number, reason: string): Promise<ApiResponse<User>> => {
    const { data, error } = await supabaseRpc('admin_suspend_user', {
      p_user_id: id, p_hours: hours, p_reason: reason,
    });
    if (error) return { ok: false, error };
    return { ok: true, data: data as unknown as User };
  },
};

export const tokens = {
  add: async (userId: string, amount: number, reason: string): Promise<ApiResponse<TokenOperation>> => {
    const { ok, error } = await apiRequest(`/accounts/${userId}/deposit`, {
      method: 'POST',
      body: JSON.stringify({ amount, idempotency_key: `admin-add-${userId}-${Date.now()}` }),
    });
    if (!ok) return { ok: false, error: error ?? 'Error' };
    return { ok: true, data: { id: '', userId, username: '', type: 'add', amount, reason, adminId: '', createdAt: new Date().toISOString() } };
  },
  remove: async (userId: string, amount: number, reason: string): Promise<ApiResponse<TokenOperation>> => {
    return supabaseRpc<TokenOperation>('admin_remove_tokens', {
      p_user_id: userId, p_amount: amount, p_reason: reason,
    }).then(r => r.error ? { ok: false, error: r.error } : { ok: true, data: r.data as TokenOperation });
  },
  history: async (userId?: string, page = 1): Promise<ApiResponse<PaginatedResponse<TokenOperation>>> => {
    const path = userId ? `?userId=${userId}&page=${page}` : `?page=${page}`;
    const { data, error } = await supabaseFetch<any[]>(`token_operations${path}`);
    if (error) return { ok: false, error };
    return { ok: true, data: { data: data ?? [], total: data?.length ?? 0, page, perPage: 20 } };
  },
};

export const leaderboard = {
  get: async (period: 'all' | '7d' | '30d' = 'all'): Promise<ApiResponse<LeaderboardEntry[]>> => {
    const { data, error } = await supabaseFetch<any[]>('leaderboard?limit=50');
    if (error) return { ok: false, error };
    const list: LeaderboardEntry[] = (data ?? []).map((e: any, i: number) => ({
      rank: i + 1,
      userId: e.id ?? '',
      username: e.username ?? '',
      totalWon: e.total_earned ?? 0,
      totalWagered: e.total_spent ?? 0,
      winRate: e.wins && e.wins + (e.losses ?? 0) > 0 ? (e.wins / (e.wins + (e.losses ?? 0))) * 100 : 0,
      marketsPlayed: e.total_trades ?? 0,
    }));
    return { ok: true, data: list };
  },
};

export const financialLogs = {
  list: async (page = 1, type?: string, userId?: string): Promise<ApiResponse<PaginatedResponse<FinancialLog>>> => {
    const { data, error } = await supabaseFetch<any[]>('ledger_entries?limit=20&order=created_at.desc');
    if (error) return { ok: false, error };
    return {
      ok: true,
      data: {
        data: (data ?? []).map((e: any) => ({
          id: e.id, type: e.entry_type ?? 'bet', userId: e.account_id ?? '',
          username: '', marketId: e.market_id, marketTitle: '', amount: e.amount ?? 0,
          balanceBefore: 0, balanceAfter: e.balance_after ?? 0, note: e.note ?? '',
          createdAt: e.created_at,
        })),
        total: data?.length ?? 0, page, perPage: 20,
      },
    };
  },
};

export const moderation = {
  history: async (page = 1): Promise<ApiResponse<PaginatedResponse<ModerationAction>>> => {
    const { data, error } = await supabaseFetch<any[]>('ip_logs?limit=20&order=created_at.desc');
    if (error) return { ok: false, error };
    return {
      ok: true,
      data: {
        data: (data ?? []).map((l: any) => ({
          id: l.id ?? '', targetUserId: '', targetUsername: l.user_id ?? '',
          adminId: '', adminUsername: 'system', action: l.event_type === 'login_failed' ? 'warn' as const : 'suspend' as const,
          reason: l.metadata?.reason ?? l.event_type ?? '', createdAt: l.created_at,
        })),
        total: data?.length ?? 0, page, perPage: 20,
      },
    };
  },
};
