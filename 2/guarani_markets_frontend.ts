// ============================================================
//  GUARANI MARKETS — Frontend Integration Examples
//  Framework-agnostic TypeScript / React patterns
// ============================================================

// ============================================================
// 1. ENVIRONMENT VARIABLES (.env.local)
// ============================================================
/*
NEXT_PUBLIC_SUPABASE_URL=https://xxxxxxxxxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

# Server-side only (NEVER expose to client)
SUPABASE_SERVICE_ROLE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
CLEANUP_SECRET=your-random-secret-here
SITE_URL=https://guaranimarkets.com
ALLOWED_ORIGIN=https://guaranimarkets.com
*/

// ============================================================
// 2. SUPABASE CLIENT SETUP
// ============================================================
// lib/supabase.ts

import { createClient } from "@supabase/supabase-js";
import type { Database } from "./database.types"; // generated via supabase gen types

export const supabase = createClient<Database>(
  process.env.NEXT_PUBLIC_SUPABASE_URL!,
  process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
  {
    auth: {
      autoRefreshToken: true,
      persistSession: true,
      detectSessionInUrl: true,
      storage: typeof window !== "undefined" ? window.localStorage : undefined,
    },
  }
);

// ============================================================
// 3. DEVICE FINGERPRINT (basic, privacy-respecting)
// ============================================================
// lib/fingerprint.ts

export async function getDeviceFingerprint(): Promise<string> {
  const components = [
    navigator.userAgent,
    navigator.language,
    screen.width + "x" + screen.height,
    screen.colorDepth,
    new Date().getTimezoneOffset(),
    navigator.hardwareConcurrency ?? 0,
    navigator.platform,
  ].join("|");

  const buffer = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(components)
  );
  return Array.from(new Uint8Array(buffer))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

// ============================================================
// 4. AUTH SERVICE
// ============================================================
// lib/auth.ts

const API = process.env.NEXT_PUBLIC_SUPABASE_URL + "/functions/v1";

async function callEdge(
  path: string,
  body: unknown,
  token?: string
): Promise<{ data?: unknown; error?: string }> {
  const fingerprint = await getDeviceFingerprint();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    "apikey": process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
    "x-fingerprint": fingerprint,
  };
  if (token) headers["Authorization"] = `Bearer ${token}`;

  try {
    const res = await fetch(`${API}/${path}`, {
      method: "POST",
      headers,
      body: JSON.stringify(body),
    });
    const json = await res.json();
    if (!res.ok) return { error: json.error ?? "Request failed" };
    return { data: json };
  } catch (e) {
    return { error: "Network error" };
  }
}

// ── Register ──────────────────────────────────────────────
export async function register(
  email: string,
  password: string,
  username: string
) {
  return callEdge("auth-register", { email, password, username });
}

// ── Login ─────────────────────────────────────────────────
export async function login(email: string, password: string) {
  const result = await callEdge("auth-login", { email, password });
  if (result.data) {
    const { access_token, refresh_token } = result.data as {
      access_token: string;
      refresh_token: string;
      expires_in: number;
    };
    // Set session in Supabase client
    await supabase.auth.setSession({ access_token, refresh_token });
  }
  return result;
}

// ── Logout ────────────────────────────────────────────────
export async function logout() {
  const { data: { session } } = await supabase.auth.getSession();
  const result = await callEdge("auth-logout", {}, session?.access_token);
  await supabase.auth.signOut();
  return result;
}

// ── Request password reset ────────────────────────────────
export async function requestPasswordReset(email: string) {
  return callEdge("auth-reset-password", { email });
}

// ── Update profile ────────────────────────────────────────
export async function updateProfile(updates: {
  username?: string;
  display_name?: string;
  bio?: string;
  avatar_url?: string;
}) {
  const { data: { session } } = await supabase.auth.getSession();
  if (!session) return { error: "Not authenticated" };

  const fingerprint = await getDeviceFingerprint();
  const res = await fetch(`${API}/profile-update`, {
    method: "PATCH",
    headers: {
      "Content-Type": "application/json",
      "Authorization": `Bearer ${session.access_token}`,
      "apikey": process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
      "x-fingerprint": fingerprint,
    },
    body: JSON.stringify(updates),
  });
  const json = await res.json();
  if (!res.ok) return { error: json.error };
  return { data: json };
}

// ── Get own profile ───────────────────────────────────────
export async function getMyProfile() {
  const { data, error } = await supabase
    .from("profiles")
    .select("*")
    .single();
  return { data, error };
}

// ── Get leaderboard ───────────────────────────────────────
export async function getLeaderboard(page = 1, limit = 50) {
  const res = await fetch(
    `${API}/get-leaderboard?page=${page}&limit=${limit}`,
    {
      headers: {
        "apikey": process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
      },
    }
  );
  return res.json();
}

// ── Auth state listener ───────────────────────────────────
export function onAuthStateChange(
  callback: (event: string, session: unknown) => void
) {
  return supabase.auth.onAuthStateChange(callback);
}

// ============================================================
// 5. REACT HOOKS
// ============================================================
// hooks/useAuth.ts

import { useState, useEffect, useCallback } from "react";

interface Profile {
  id: string;
  username: string;
  display_name: string | null;
  avatar_url: string | null;
  balance: number;
  rank_score: number;
  wins: number;
  losses: number;
  status: string;
  is_verified: boolean;
}

interface AuthState {
  user: unknown | null;
  profile: Profile | null;
  loading: boolean;
  error: string | null;
}

export function useAuth() {
  const [state, setState] = useState<AuthState>({
    user: null,
    profile: null,
    loading: true,
    error: null,
  });

  useEffect(() => {
    // Initial session check
    supabase.auth.getSession().then(({ data: { session } }) => {
      if (session?.user) {
        setState((s) => ({ ...s, user: session.user }));
        fetchProfile(session.user.id);
      } else {
        setState((s) => ({ ...s, loading: false }));
      }
    });

    // Subscribe to auth changes
    const { data: { subscription } } = supabase.auth.onAuthStateChange(
      async (event, session) => {
        if (session?.user) {
          setState((s) => ({ ...s, user: session.user }));
          await fetchProfile(session.user.id);
        } else {
          setState({ user: null, profile: null, loading: false, error: null });
        }
      }
    );
    return () => subscription.unsubscribe();
  }, []);

  async function fetchProfile(userId: string) {
    const { data, error } = await supabase
      .from("profiles")
      .select("*")
      .eq("id", userId)
      .single();

    setState((s) => ({
      ...s,
      profile: data as Profile | null,
      error: error?.message ?? null,
      loading: false,
    }));
  }

  const signIn = useCallback(async (email: string, password: string) => {
    setState((s) => ({ ...s, loading: true, error: null }));
    const result = await login(email, password);
    if (result.error) {
      setState((s) => ({ ...s, loading: false, error: result.error ?? null }));
      return false;
    }
    return true;
  }, []);

  const signUp = useCallback(
    async (email: string, password: string, username: string) => {
      setState((s) => ({ ...s, loading: true, error: null }));
      const result = await register(email, password, username);
      setState((s) => ({ ...s, loading: false }));
      if (result.error) {
        setState((s) => ({ ...s, error: result.error ?? null }));
        return false;
      }
      return true;
    },
    []
  );

  const signOut = useCallback(async () => {
    await logout();
  }, []);

  return { ...state, signIn, signUp, signOut };
}

// ============================================================
// 6. REACT COMPONENTS (minimal, style-agnostic)
// ============================================================

// components/LoginForm.tsx
import React, { useState } from "react";

export function LoginForm({ onSuccess }: { onSuccess: () => void }) {
  const { signIn, loading, error } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFormError(null);
    const ok = await signIn(email, password);
    if (ok) onSuccess();
    else setFormError(error ?? "Login failed");
  }

  return (
    <form onSubmit={handleSubmit}>
      <input
        type="email"
        placeholder="Email"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        required
        autoComplete="email"
      />
      <input
        type="password"
        placeholder="Password"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        required
        minLength={8}
        autoComplete="current-password"
      />
      {formError && <p role="alert" style={{ color: "red" }}>{formError}</p>}
      <button type="submit" disabled={loading}>
        {loading ? "Signing in..." : "Sign in"}
      </button>
    </form>
  );
}

// components/RegisterForm.tsx
export function RegisterForm({ onSuccess }: { onSuccess: () => void }) {
  const { signUp, loading } = useAuth();
  const [form, setForm] = useState({ email: "", password: "", username: "" });
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setMessage(null);
    const ok = await signUp(form.email, form.password, form.username);
    if (ok) {
      setMessage("Check your email to verify your account!");
    } else {
      setError("Registration failed. Try again.");
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <input
        type="text"
        placeholder="Username"
        value={form.username}
        onChange={(e) => setForm((f) => ({ ...f, username: e.target.value }))}
        pattern="[a-zA-Z0-9_.-]{3,30}"
        required
      />
      <input
        type="email"
        placeholder="Email"
        value={form.email}
        onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
        required
        autoComplete="email"
      />
      <input
        type="password"
        placeholder="Password (min 8 chars)"
        value={form.password}
        onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))}
        required
        minLength={8}
        autoComplete="new-password"
      />
      {error && <p role="alert" style={{ color: "red" }}>{error}</p>}
      {message && <p role="status" style={{ color: "green" }}>{message}</p>}
      <button type="submit" disabled={loading}>
        {loading ? "Creating account..." : "Create account"}
      </button>
    </form>
  );
}

// ============================================================
// 7. DATABASE TYPES (generated by Supabase CLI)
// ============================================================
// Run: supabase gen types typescript --project-id <your-project-id> > lib/database.types.ts
// Below is a simplified version for reference:

export interface Database {
  public: {
    Tables: {
      profiles: {
        Row: {
          id: string;
          username: string;
          display_name: string | null;
          avatar_url: string | null;
          bio: string | null;
          balance: number;
          total_earned: number;
          total_spent: number;
          rank_score: number;
          wins: number;
          losses: number;
          draws: number;
          win_streak: number;
          best_streak: number;
          total_trades: number;
          status: "active" | "suspended" | "banned" | "pending_verification";
          is_verified: boolean;
          email_verified_at: string | null;
          is_admin: boolean;
          registration_ip: string | null;
          created_at: string;
          updated_at: string;
          last_seen_at: string;
        };
        Insert: Partial<Database["public"]["Tables"]["profiles"]["Row"]>;
        Update: Partial<Database["public"]["Tables"]["profiles"]["Row"]>;
      };
      ip_logs: {
        Row: {
          id: number;
          user_id: string | null;
          ip_address: string;
          user_agent: string | null;
          event_type: string;
          success: boolean;
          metadata: Record<string, unknown>;
          created_at: string;
        };
        Insert: Omit<Database["public"]["Tables"]["ip_logs"]["Row"], "id" | "created_at">;
        Update: never;
      };
    };
    Views: {
      leaderboard: {
        Row: {
          id: string;
          username: string;
          display_name: string | null;
          avatar_url: string | null;
          rank_score: number;
          wins: number;
          losses: number;
          draws: number;
          win_streak: number;
          best_streak: number;
          total_trades: number;
          balance: number;
          position: number;
        };
      };
    };
    Functions: {
      check_rate_limit: {
        Args: {
          p_identifier: string;
          p_action: string;
          p_max_attempts?: number;
          p_window_minutes?: number;
        };
        Returns: {
          allowed: boolean;
          attempts?: number;
          remaining?: number;
          blocked_until?: string;
          retry_after_seconds?: number;
        };
      };
      check_multiaccount: {
        Args: {
          p_fingerprint: string;
          p_ip: string;
          p_user_id: string;
        };
        Returns: {
          suspicious: boolean;
          reasons: string[];
          accounts_by_fingerprint: number;
          accounts_by_ip: number;
        };
      };
    };
  };
}
