import { getSupabase, callEdgeFunction } from './supabase';

export interface Profile {
  id: string;
  username: string;
  display_name: string | null;
  avatar_url: string | null;
  balance: number;
  total_earned: number;
  total_spent: number;
  rank_score: number;
  wins: number;
  losses: number;
  is_verified: boolean;
  is_admin: boolean;
}

export interface AuthState {
  user: import('@supabase/supabase-js').User | null;
  profile: Profile | null;
  loading: boolean;
  error: string | null;
}

let authCallbacks: Array<(state: AuthState) => void> = [];
let currentState: AuthState = { user: null, profile: null, loading: true, error: null };

function notify() {
  for (const cb of authCallbacks) cb(currentState);
}

export function onAuthChange(cb: (state: AuthState) => void) {
  authCallbacks.push(cb);
  cb(currentState);
  return () => {
    authCallbacks = authCallbacks.filter((c) => c !== cb);
  };
}

export function getAuthState(): AuthState {
  return currentState;
}

export async function initAuth() {
  const sb = await getSupabase();
  const { data: { session } } = await sb.auth.getSession();
  currentState = { ...currentState, loading: true };
  notify();

  if (session?.user) {
    currentState = { ...currentState, user: session.user, loading: false };
    await loadProfile();
  } else {
    currentState = { ...currentState, user: null, profile: null, loading: false };
    notify();
  }

  sb.auth.onAuthStateChange(async (event, session) => {
    if (session?.user) {
      currentState = { ...currentState, user: session.user, loading: false };
      await loadProfile();
    } else {
      currentState = { ...currentState, user: null, profile: null, loading: false, error: null };
      notify();
    }
  });
}

async function loadProfile() {
  const sb = await getSupabase();
  const { data: { user } } = await sb.auth.getUser();
  if (!user) return;

  const { data: profile, error } = await sb
    .from('profiles')
    .select('*')
    .eq('id', user.id)
    .single();

  if (error) {
    currentState = { ...currentState, error: error.message };
  } else {
    currentState = { ...currentState, profile: profile as Profile, error: null };
  }
  notify();
}

export async function login(email: string, password: string) {
  currentState = { ...currentState, loading: true, error: null };
  notify();

  const { data, error: edgeError } = await callEdgeFunction<{
    access_token: string;
    refresh_token: string;
    expires_in: number;
    user: import('@supabase/supabase-js').User;
    username?: string;
  }>('auth-login', { email, password });

  if (edgeError || !data) {
    currentState = { ...currentState, loading: false, error: edgeError ?? 'Error al iniciar sesión' };
    notify();
    return false;
  }

  const sb = await getSupabase();
  await sb.auth.setSession({
    access_token: data.access_token,
    refresh_token: data.refresh_token,
  });

  currentState = { ...currentState, loading: false, error: null };
  notify();
  return true;
}

export async function register(email: string, password: string, username: string) {
  currentState = { ...currentState, loading: true, error: null };
  notify();

  const { data, error: edgeError } = await callEdgeFunction<{
    message: string;
    user_id: string;
  }>('auth-register', { email, password, username });

  if (edgeError) {
    currentState = { ...currentState, loading: false, error: edgeError };
    notify();
    return false;
  }

  currentState = { ...currentState, loading: false, error: null };
  notify();
  return true;
}

export async function logout() {
  const { error } = await callEdgeFunction('auth-logout', {});
  const sb = await getSupabase();
  await sb.auth.signOut();
  currentState = { ...currentState, user: null, profile: null, error: error ?? null };
  notify();
}

export async function updateProfile(updates: Partial<Profile>) {
  const { data, error } = await callEdgeFunction<Profile>('profile-update', updates);
  if (error) {
    currentState = { ...currentState, error };
    notify();
    return false;
  }
  if (data) {
    currentState = { ...currentState, profile: data as unknown as Profile, error: null };
    notify();
  }
  return true;
}
