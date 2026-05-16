// ============================================================
//  GUARANI MARKETS — EDGE FUNCTIONS
//  Deploy to: supabase/functions/
//  Runtime: Deno (Supabase Edge Functions)
// ============================================================

// ============================================================
// FILE: supabase/functions/_shared/cors.ts
// ============================================================
export const corsHeaders = {
  "Access-Control-Allow-Origin": Deno.env.get("ALLOWED_ORIGIN") ?? "*",
  "Access-Control-Allow-Headers":
    "authorization, x-client-info, apikey, content-type, x-fingerprint",
  "Access-Control-Allow-Methods": "POST, GET, OPTIONS",
};

export function handleCors(req: Request): Response | null {
  if (req.method === "OPTIONS") {
    return new Response("ok", { headers: corsHeaders });
  }
  return null;
}

// ============================================================
// FILE: supabase/functions/_shared/supabase.ts
// ============================================================
import { createClient } from "https://esm.sh/@supabase/supabase-js@2";

export function getServiceClient() {
  return createClient(
    Deno.env.get("SUPABASE_URL")!,
    Deno.env.get("SUPABASE_SERVICE_ROLE_KEY")!,
    { auth: { persistSession: false } }
  );
}

export function getUserClient(authHeader: string) {
  return createClient(
    Deno.env.get("SUPABASE_URL")!,
    Deno.env.get("SUPABASE_ANON_KEY")!,
    {
      auth: { persistSession: false },
      global: { headers: { Authorization: authHeader } },
    }
  );
}

export function getClientIP(req: Request): string {
  return (
    req.headers.get("x-real-ip") ||
    req.headers.get("x-forwarded-for")?.split(",")[0].trim() ||
    "unknown"
  );
}

export function errorResponse(message: string, status = 400) {
  return new Response(JSON.stringify({ error: message }), {
    status,
    headers: { "Content-Type": "application/json", ...corsHeaders },
  });
}

export function successResponse(data: unknown, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { "Content-Type": "application/json", ...corsHeaders },
  });
}

// ============================================================
// FILE: supabase/functions/auth-register/index.ts
// ============================================================
/*
  POST /functions/v1/auth-register
  Body: { email, password, username, fingerprint? }
  
  Flow:
  1. Rate limit by IP
  2. Validate username uniqueness
  3. Check anti-multiaccount
  4. Create auth.users via Supabase Auth
  5. Profile created automatically by trigger
  6. Log event
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, getClientIP, errorResponse, successResponse } from "../_shared/supabase.ts";

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const supa = getServiceClient();
  const ip = getClientIP(req);
  const userAgent = req.headers.get("user-agent") ?? "";
  const fingerprint = req.headers.get("x-fingerprint") ?? "";

  let body: { email: string; password: string; username: string };
  try {
    body = await req.json();
  } catch {
    return errorResponse("Invalid JSON body");
  }

  const { email, password, username } = body;

  // ── 1. Input validation ───────────────────────────────────
  if (!email || !password || !username) {
    return errorResponse("email, password, and username are required");
  }
  if (!/^[a-zA-Z0-9_.-]{3,30}$/.test(username)) {
    return errorResponse("Username must be 3-30 chars, letters/numbers/_/./- only");
  }
  if (password.length < 8) {
    return errorResponse("Password must be at least 8 characters");
  }

  // ── 2. Rate limit: 3 registrations per IP per hour ───────
  const { data: rateCheck } = await supa.rpc("check_rate_limit", {
    p_identifier: `ip:${ip}`,
    p_action: "register",
    p_max_attempts: 3,
    p_window_minutes: 60,
  });
  if (!rateCheck?.allowed) {
    return errorResponse(`Too many registration attempts. Try again in ${rateCheck?.retry_after_seconds ?? 3600}s`, 429);
  }

  // ── 3. Username uniqueness check ─────────────────────────
  const { data: existing } = await supa
    .from("profiles")
    .select("id")
    .ilike("username", username)
    .single();

  if (existing) {
    return errorResponse("Username already taken");
  }

  // ── 4. Create user via Supabase Auth ─────────────────────
  const { data: authData, error: authError } = await supa.auth.admin.createUser({
    email,
    password,
    email_confirm: false, // require email verification
    user_metadata: {
      username,
      display_name: username,
      ip_address: ip,
    },
  });

  if (authError || !authData.user) {
    return errorResponse(authError?.message ?? "Registration failed", 500);
  }

  // ── 5. Update profile username (trigger creates it, but we set the requested one) ─
  await supa
    .from("profiles")
    .update({ username })
    .eq("id", authData.user.id);

  // ── 6. Anti-multiaccount check (async, don't block) ──────
  if (fingerprint) {
    const { data: multiCheck } = await supa.rpc("check_multiaccount", {
      p_fingerprint: fingerprint,
      p_ip: ip,
      p_user_id: authData.user.id,
    });
    if (multiCheck?.suspicious) {
      // Flag for review but don't block (configurable)
      console.warn(`[MULTIACCOUNT] User ${authData.user.id} flagged:`, multiCheck.reasons);
    }
  }

  // ── 7. Log event ─────────────────────────────────────────
  await supa.rpc("log_auth_event", {
    p_user_id: authData.user.id,
    p_ip: ip,
    p_user_agent: userAgent,
    p_event_type: "login_success",
    p_success: true,
    p_metadata: { action: "register" },
  });

  return successResponse({
    message: "Registration successful. Please verify your email.",
    user_id: authData.user.id,
  }, 201);
});

// ============================================================
// FILE: supabase/functions/auth-login/index.ts
// ============================================================
/*
  POST /functions/v1/auth-login
  Body: { email, password, fingerprint? }
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, getUserClient, getClientIP, errorResponse, successResponse } from "../_shared/supabase.ts";

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const supa = getServiceClient();
  const ip = getClientIP(req);
  const userAgent = req.headers.get("user-agent") ?? "";
  const fingerprint = req.headers.get("x-fingerprint") ?? "";

  let body: { email: string; password: string };
  try {
    body = await req.json();
  } catch {
    return errorResponse("Invalid JSON body");
  }

  const { email, password } = body;
  if (!email || !password) return errorResponse("email and password required");

  // ── 1. Rate limit: 5 attempts per IP per 15 min ───────────
  const { data: ipRate } = await supa.rpc("check_rate_limit", {
    p_identifier: `ip:${ip}`,
    p_action: "login",
    p_max_attempts: 5,
    p_window_minutes: 15,
  });
  if (!ipRate?.allowed) {
    return errorResponse(`Too many login attempts. Blocked for ${ipRate?.retry_after_seconds}s`, 429);
  }

  // ── 2. Also rate limit per email ─────────────────────────
  const { data: emailRate } = await supa.rpc("check_rate_limit", {
    p_identifier: `email:${email}`,
    p_action: "login",
    p_max_attempts: 10,
    p_window_minutes: 30,
  });
  if (!emailRate?.allowed) {
    return errorResponse("Account temporarily locked. Check your email or wait 30 minutes.", 429);
  }

  // ── 3. Authenticate ───────────────────────────────────────
  const anonClient = getUserClient(`Bearer ${Deno.env.get("SUPABASE_ANON_KEY")}`);
  const { data: authData, error: authError } = await anonClient.auth.signInWithPassword({
    email,
    password,
  });

  if (authError || !authData.user) {
    // Log failed attempt
    await supa.rpc("log_auth_event", {
      p_user_id: null,
      p_ip: ip,
      p_user_agent: userAgent,
      p_event_type: "login_failed",
      p_success: false,
      p_metadata: { email, reason: authError?.message },
    });
    // Generic error (don't reveal if email exists)
    return errorResponse("Invalid email or password", 401);
  }

  // ── 4. Check profile status ───────────────────────────────
  const { data: profile } = await supa
    .from("profiles")
    .select("status, is_verified")
    .eq("id", authData.user.id)
    .single();

  if (profile?.status === "banned") {
    return errorResponse("Account banned. Contact support.", 403);
  }
  if (profile?.status === "suspended") {
    return errorResponse("Account suspended. Contact support.", 403);
  }

  // ── 5. Anti-multiaccount ──────────────────────────────────
  if (fingerprint) {
    await supa.rpc("check_multiaccount", {
      p_fingerprint: fingerprint,
      p_ip: ip,
      p_user_id: authData.user.id,
    });
  }

  // ── 6. Record session ─────────────────────────────────────
  await supa.from("user_sessions").insert({
    user_id: authData.user.id,
    supabase_session_id: authData.session?.access_token?.substring(0, 32),
    ip_address: ip,
    user_agent: userAgent,
    device_info: { fingerprint_present: !!fingerprint },
  });

  // ── 7. Update last_seen ───────────────────────────────────
  await supa.from("profiles")
    .update({ last_seen_at: new Date().toISOString() })
    .eq("id", authData.user.id);

  // ── 8. Log success ────────────────────────────────────────
  await supa.rpc("log_auth_event", {
    p_user_id: authData.user.id,
    p_ip: ip,
    p_user_agent: userAgent,
    p_event_type: "login_success",
    p_success: true,
    p_metadata: {},
  });

  return successResponse({
    access_token: authData.session?.access_token,
    refresh_token: authData.session?.refresh_token,
    expires_in: authData.session?.expires_in,
    user: {
      id: authData.user.id,
      email: authData.user.email,
      username: profile ? undefined : null,
    },
  });
});

// ============================================================
// FILE: supabase/functions/auth-logout/index.ts
// ============================================================
/*
  POST /functions/v1/auth-logout
  Headers: Authorization: Bearer <access_token>
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, getUserClient, getClientIP, errorResponse, successResponse } from "../_shared/supabase.ts";

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const authHeader = req.headers.get("authorization") ?? "";
  if (!authHeader) return errorResponse("No authorization header", 401);

  const supa = getServiceClient();
  const userClient = getUserClient(authHeader);
  const ip = getClientIP(req);

  const { data: { user } } = await userClient.auth.getUser();
  if (!user) return errorResponse("Invalid session", 401);

  // Revoke session in our table
  await supa.from("user_sessions")
    .update({ status: "revoked", revoked_at: new Date().toISOString() })
    .eq("user_id", user.id)
    .eq("status", "active");

  // Sign out from Supabase Auth
  await userClient.auth.signOut();

  await supa.rpc("log_auth_event", {
    p_user_id: user.id,
    p_ip: ip,
    p_user_agent: req.headers.get("user-agent") ?? "",
    p_event_type: "logout",
    p_success: true,
    p_metadata: {},
  });

  return successResponse({ message: "Logged out successfully" });
});

// ============================================================
// FILE: supabase/functions/auth-reset-password/index.ts
// ============================================================
/*
  POST /functions/v1/auth-reset-password
  Body: { email }   → sends reset email
  
  POST /functions/v1/auth-reset-password (with token in URL)
  Body: { password }  → sets new password
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, getClientIP, errorResponse, successResponse } from "../_shared/supabase.ts";

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const supa = getServiceClient();
  const ip = getClientIP(req);
  const body = await req.json();

  // Rate limit password resets
  const { data: rateCheck } = await supa.rpc("check_rate_limit", {
    p_identifier: `ip:${ip}`,
    p_action: "password_reset",
    p_max_attempts: 3,
    p_window_minutes: 60,
  });
  if (!rateCheck?.allowed) {
    return errorResponse("Too many reset attempts. Try again later.", 429);
  }

  if (body.email) {
    // Request reset
    const { error } = await supa.auth.admin.generateLink({
      type: "recovery",
      email: body.email,
      options: {
        redirectTo: `${Deno.env.get("SITE_URL")}/auth/reset-password`,
      },
    });
    // Always return success to prevent email enumeration
    return successResponse({
      message: "If that email exists, a reset link has been sent.",
    });
  }

  return errorResponse("Invalid request");
});

// ============================================================
// FILE: supabase/functions/profile-update/index.ts
// ============================================================
/*
  PATCH /functions/v1/profile-update
  Headers: Authorization: Bearer <access_token>
  Body: { username?, display_name?, bio?, avatar_url? }
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, getUserClient, getClientIP, errorResponse, successResponse } from "../_shared/supabase.ts";

const ALLOWED_FIELDS = ["username", "display_name", "bio", "avatar_url"];

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const authHeader = req.headers.get("authorization") ?? "";
  if (!authHeader) return errorResponse("Unauthorized", 401);

  const supa = getServiceClient();
  const userClient = getUserClient(authHeader);

  const { data: { user } } = await userClient.auth.getUser();
  if (!user) return errorResponse("Invalid session", 401);

  const body = await req.json();

  // Filter to only allowed fields
  const updates: Record<string, string> = {};
  for (const field of ALLOWED_FIELDS) {
    if (body[field] !== undefined) updates[field] = body[field];
  }

  if (Object.keys(updates).length === 0) {
    return errorResponse("No valid fields to update");
  }

  // Validate username if changing
  if (updates.username) {
    if (!/^[a-zA-Z0-9_.-]{3,30}$/.test(updates.username)) {
      return errorResponse("Invalid username format");
    }
    const { data: taken } = await supa
      .from("profiles")
      .select("id")
      .ilike("username", updates.username)
      .neq("id", user.id)
      .single();
    if (taken) return errorResponse("Username already taken");
  }

  const { data, error } = await supa
    .from("profiles")
    .update(updates)
    .eq("id", user.id)
    .select()
    .single();

  if (error) return errorResponse(error.message, 500);
  return successResponse({ profile: data });
});

// ============================================================
// FILE: supabase/functions/get-leaderboard/index.ts
// ============================================================
/*
  GET /functions/v1/get-leaderboard?page=1&limit=50
  Public endpoint — no auth required
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, errorResponse, successResponse } from "../_shared/supabase.ts";

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const url = new URL(req.url);
  const page = Math.max(1, parseInt(url.searchParams.get("page") ?? "1"));
  const limit = Math.min(100, Math.max(10, parseInt(url.searchParams.get("limit") ?? "50")));
  const offset = (page - 1) * limit;

  const supa = getServiceClient();

  const { data, error, count } = await supa
    .from("leaderboard")
    .select("*", { count: "exact" })
    .range(offset, offset + limit - 1);

  if (error) return errorResponse(error.message, 500);

  return successResponse({
    data,
    pagination: {
      page,
      limit,
      total: count,
      pages: Math.ceil((count ?? 0) / limit),
    },
  });
});

// ============================================================
// FILE: supabase/functions/cleanup/index.ts
// ============================================================
/*
  POST /functions/v1/cleanup
  Called by Supabase Cron (or external scheduler)
  Requires: x-cleanup-secret header
*/
import { corsHeaders, handleCors } from "../_shared/cors.ts";
import { getServiceClient, errorResponse, successResponse } from "../_shared/supabase.ts";

Deno.serve(async (req: Request) => {
  const cors = handleCors(req);
  if (cors) return cors;

  const secret = req.headers.get("x-cleanup-secret");
  if (secret !== Deno.env.get("CLEANUP_SECRET")) {
    return errorResponse("Forbidden", 403);
  }

  const supa = getServiceClient();
  await supa.rpc("cleanup_old_data");

  return successResponse({ message: "Cleanup completed", timestamp: new Date().toISOString() });
});
