import { ensureConfig } from './runtime';

export interface Market {
  id: string;
  title: string;
  description: string;
  category: string;
  status: 'open' | 'paused' | 'resolving' | 'resolved' | 'cancelled';
  pool_yes: number;
  pool_no: number;
  yes_percentage: number;
  no_percentage: number;
  total_volume: number;
  fee_bps: number;
  created_at: string;
  closes_at: string;
  resolved_at: string | null;
  outcome: string | null;
  odds_yes_bps: number;
  odds_no_bps: number;
}

export interface MarketSnapshot {
  market_id: string;
  odds_yes_bps: number;
  odds_no_bps: number;
  pool_yes: number;
  pool_no: number;
  total_volume: number;
  bet_count: number;
  last_bet_at: string | null;
}

export interface Bet {
  id: string;
  market_id: string;
  account_id: string;
  side: 'yes' | 'no';
  amount_in: number;
  shares: number;
  odds_yes_bps: number;
  odds_no_bps: number;
  status: 'pending' | 'confirmed' | 'won' | 'lost' | 'refunded';
  payout_amount: number | null;
  created_at: string;
}

export interface AMMQuote {
  side: 'yes' | 'no';
  amount_in: number;
  amount_net: number;
  fee_amount: number;
  shares: number;
  odds_yes_bps: number;
  odds_no_bps: number;
  price_impact_bps: number;
}

export interface Account {
  id: string;
  display_name: string;
  balance: number;
  created_at: string;
}

export interface LeaderboardEntry {
  rank: number;
  username: string;
  score: number;
  wins: number;
  trades: number;
  win_rate: number;
}

async function apiBase(): Promise<string> {
  const cfg = await ensureConfig();
  return cfg.api_base_url;
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const base = await apiBase();
  const res = await fetch(`${base}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: 'Error del servidor' }));
    throw new Error(body.error ?? `HTTP ${res.status}`);
  }
  return res.json();
}

export async function fetchMarkets(status?: string): Promise<Market[]> {
  const params = status ? `?status=${status}` : '';
  return request<Market[]>(`/markets${params}`);
}

export async function fetchMarketById(id: string): Promise<Market> {
  return request<Market>(`/markets/${id}`);
}

export async function fetchMarketSnapshot(id: string): Promise<MarketSnapshot> {
  return request<MarketSnapshot>(`/markets/${id}/snapshot`);
}

export async function fetchOdds(marketId?: string) {
  const path = marketId ? `/poll/markets/${marketId}/odds` : '/poll/odds';
  return request(path);
}

export async function placeBet(
  accountId: string,
  marketId: string,
  side: 'yes' | 'no',
  amount: number
): Promise<Bet> {
  return request<Bet>('/bets', {
    method: 'POST',
    body: JSON.stringify({ market_id: marketId, account_id: accountId, side, amount_in: amount }),
    headers: { 'X-Account-ID': accountId },
  });
}

export async function getQuote(
  marketId: string,
  side: 'yes' | 'no',
  amount: number
): Promise<AMMQuote> {
  return request<AMMQuote>('/bets/quote', {
    method: 'POST',
    body: JSON.stringify({ market_id: marketId, side, amount_in: amount }),
  });
}

export async function fetchAccount(id: string): Promise<Account> {
  return request<Account>(`/accounts/${id}`, {
    headers: { 'X-Account-ID': id },
  });
}

export async function fetchAccountBets(id: string): Promise<Bet[]> {
  return request<Bet[]>(`/accounts/${id}/bets`, {
    headers: { 'X-Account-ID': id },
  });
}

export async function fetchLeaderboard(): Promise<LeaderboardEntry[]> {
  return request<LeaderboardEntry[]>('/leaderboard');
}
