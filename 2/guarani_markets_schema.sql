-- ============================================================
--  GUARANI MARKETS — AUTH & USER SYSTEM
--  Backend Architect: Senior Supabase / PostgreSQL
--  Version: 1.0.0  |  Supabase Free Tier Optimized
-- ============================================================

-- ============================================================
-- 0. EXTENSIONS
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm"; -- fuzzy username search

-- ============================================================
-- 1. ENUMS
-- ============================================================
CREATE TYPE public.user_status AS ENUM (
  'active',
  'suspended',
  'banned',
  'pending_verification'
);

CREATE TYPE public.session_status AS ENUM (
  'active',
  'expired',
  'revoked'
);

CREATE TYPE public.auth_event_type AS ENUM (
  'login_success',
  'login_failed',
  'logout',
  'password_reset_requested',
  'password_reset_completed',
  'email_verified',
  'account_suspended',
  'account_banned',
  'token_refreshed'
);

-- ============================================================
-- 2. PROFILES TABLE (extends auth.users)
-- ============================================================
CREATE TABLE public.profiles (
  id                  UUID         PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
  username            TEXT         NOT NULL,
  display_name        TEXT,
  avatar_url          TEXT,
  bio                 TEXT         CHECK (char_length(bio) <= 300),

  -- Virtual currency
  balance             BIGINT       NOT NULL DEFAULT 1000,   -- starts with 1000 guaraníes virtuales
  total_earned        BIGINT       NOT NULL DEFAULT 0,
  total_spent         BIGINT       NOT NULL DEFAULT 0,

  -- Leaderboard stats
  rank_score          BIGINT       NOT NULL DEFAULT 0,
  wins                INTEGER      NOT NULL DEFAULT 0,
  losses              INTEGER      NOT NULL DEFAULT 0,
  draws               INTEGER      NOT NULL DEFAULT 0,
  win_streak          INTEGER      NOT NULL DEFAULT 0,
  best_streak         INTEGER      NOT NULL DEFAULT 0,
  total_trades        INTEGER      NOT NULL DEFAULT 0,

  -- Status & flags
  status              public.user_status NOT NULL DEFAULT 'pending_verification',
  is_verified         BOOLEAN      NOT NULL DEFAULT FALSE,
  email_verified_at   TIMESTAMPTZ,
  is_admin            BOOLEAN      NOT NULL DEFAULT FALSE,

  -- Anti-multiaccount fingerprint (hashed)
  device_fingerprint  TEXT,            -- hashed on client before sending
  registration_ip     INET,

  -- Timestamps
  created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  last_seen_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  -- Constraints
  CONSTRAINT username_length CHECK (char_length(username) BETWEEN 3 AND 30),
  CONSTRAINT username_format CHECK (username ~ '^[a-zA-Z0-9_.-]+$'),
  CONSTRAINT balance_non_negative CHECK (balance >= 0)
);

-- Unique username (case-insensitive)
CREATE UNIQUE INDEX profiles_username_lower_idx
  ON public.profiles (LOWER(username));

-- Fast leaderboard queries
CREATE INDEX profiles_rank_score_idx
  ON public.profiles (rank_score DESC)
  WHERE status = 'active';

-- Trigram index for username search
CREATE INDEX profiles_username_trgm_idx
  ON public.profiles USING GIN (username gin_trgm_ops);

-- ============================================================
-- 3. IP LOG TABLE
-- ============================================================
CREATE TABLE public.ip_logs (
  id            BIGSERIAL    PRIMARY KEY,
  user_id       UUID         REFERENCES public.profiles(id) ON DELETE SET NULL,
  ip_address    INET         NOT NULL,
  user_agent    TEXT,
  event_type    public.auth_event_type NOT NULL,
  success       BOOLEAN      NOT NULL DEFAULT TRUE,
  metadata      JSONB        DEFAULT '{}',
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Indexes for security queries
CREATE INDEX ip_logs_user_id_idx    ON public.ip_logs (user_id, created_at DESC);
CREATE INDEX ip_logs_ip_event_idx   ON public.ip_logs (ip_address, event_type, created_at DESC);
CREATE INDEX ip_logs_created_at_idx ON public.ip_logs (created_at DESC);

-- ============================================================
-- 4. RATE LIMITING TABLE (replaces Redis on free tier)
-- ============================================================
CREATE TABLE public.rate_limits (
  id            BIGSERIAL    PRIMARY KEY,
  identifier    TEXT         NOT NULL,  -- ip:action or user_id:action
  action        TEXT         NOT NULL,
  attempts      INTEGER      NOT NULL DEFAULT 1,
  window_start  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  blocked_until TIMESTAMPTZ,
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  CONSTRAINT rate_limits_unique UNIQUE (identifier, action)
);

CREATE INDEX rate_limits_identifier_idx ON public.rate_limits (identifier, action);
CREATE INDEX rate_limits_window_idx     ON public.rate_limits (window_start);

-- ============================================================
-- 5. SESSIONS TABLE (extended tracking)
-- ============================================================
CREATE TABLE public.user_sessions (
  id              UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id         UUID         NOT NULL REFERENCES public.profiles(id) ON DELETE CASCADE,
  supabase_session_id TEXT,       -- maps to Supabase's internal session
  ip_address      INET,
  user_agent      TEXT,
  device_info     JSONB        DEFAULT '{}',
  status          public.session_status NOT NULL DEFAULT 'active',
  created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  last_active_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  expires_at      TIMESTAMPTZ  NOT NULL DEFAULT (NOW() + INTERVAL '7 days'),
  revoked_at      TIMESTAMPTZ
);

CREATE INDEX user_sessions_user_id_idx  ON public.user_sessions (user_id, status);
CREATE INDEX user_sessions_expires_idx  ON public.user_sessions (expires_at) WHERE status = 'active';

-- ============================================================
-- 6. ANTI-MULTIACCOUNT TABLE
-- ============================================================
CREATE TABLE public.account_fingerprints (
  id                  BIGSERIAL    PRIMARY KEY,
  user_id             UUID         NOT NULL REFERENCES public.profiles(id) ON DELETE CASCADE,
  fingerprint_hash    TEXT         NOT NULL,  -- SHA-256 of device fingerprint
  ip_address          INET         NOT NULL,
  first_seen_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  last_seen_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  seen_count          INTEGER      NOT NULL DEFAULT 1,

  CONSTRAINT fingerprint_user_unique UNIQUE (user_id, fingerprint_hash)
);

CREATE INDEX fingerprints_hash_idx    ON public.account_fingerprints (fingerprint_hash);
CREATE INDEX fingerprints_ip_idx      ON public.account_fingerprints (ip_address);

-- ============================================================
-- 7. LEADERBOARD VIEW (materialized-style using view + index)
-- ============================================================
CREATE VIEW public.leaderboard AS
SELECT
  p.id,
  p.username,
  p.display_name,
  p.avatar_url,
  p.rank_score,
  p.wins,
  p.losses,
  p.draws,
  p.win_streak,
  p.best_streak,
  p.total_trades,
  p.balance,
  RANK() OVER (ORDER BY p.rank_score DESC, p.wins DESC, p.created_at ASC) AS position
FROM public.profiles p
WHERE p.status = 'active'
  AND p.is_verified = TRUE;

-- ============================================================
-- 8. FUNCTIONS & TRIGGERS
-- ============================================================

-- 8a. Auto-update updated_at
CREATE OR REPLACE FUNCTION public.set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$;

CREATE TRIGGER profiles_updated_at
  BEFORE UPDATE ON public.profiles
  FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER rate_limits_updated_at
  BEFORE UPDATE ON public.rate_limits
  FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- 8b. Auto-create profile on auth.users insert
CREATE OR REPLACE FUNCTION public.handle_new_user()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
DECLARE
  v_username TEXT;
  v_counter  INTEGER := 0;
  v_base     TEXT;
BEGIN
  -- Generate unique username from email
  v_base := LOWER(REGEXP_REPLACE(SPLIT_PART(NEW.email, '@', 1), '[^a-zA-Z0-9_]', '_', 'g'));
  v_base := SUBSTRING(v_base FROM 1 FOR 25);
  v_username := v_base;

  -- Ensure uniqueness
  WHILE EXISTS (SELECT 1 FROM public.profiles WHERE LOWER(username) = LOWER(v_username)) LOOP
    v_counter := v_counter + 1;
    v_username := v_base || v_counter::TEXT;
  END LOOP;

  INSERT INTO public.profiles (id, username, display_name, registration_ip)
  VALUES (
    NEW.id,
    v_username,
    COALESCE(NEW.raw_user_meta_data->>'display_name', v_username),
    (NEW.raw_user_meta_data->>'ip_address')::INET
  );

  RETURN NEW;
END;
$$;

CREATE TRIGGER on_auth_user_created
  AFTER INSERT ON auth.users
  FOR EACH ROW EXECUTE FUNCTION public.handle_new_user();

-- 8c. Sync email verification status
CREATE OR REPLACE FUNCTION public.handle_user_verified()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
BEGIN
  IF NEW.email_confirmed_at IS NOT NULL AND OLD.email_confirmed_at IS NULL THEN
    UPDATE public.profiles
    SET
      is_verified       = TRUE,
      email_verified_at = NOW(),
      status            = 'active'
    WHERE id = NEW.id;
  END IF;
  RETURN NEW;
END;
$$;

CREATE TRIGGER on_auth_user_verified
  AFTER UPDATE ON auth.users
  FOR EACH ROW EXECUTE FUNCTION public.handle_user_verified();

-- 8d. Rate limit check function (used by Edge Functions)
CREATE OR REPLACE FUNCTION public.check_rate_limit(
  p_identifier  TEXT,
  p_action      TEXT,
  p_max_attempts INTEGER DEFAULT 5,
  p_window_minutes INTEGER DEFAULT 15
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER AS $$
DECLARE
  v_record    public.rate_limits%ROWTYPE;
  v_now       TIMESTAMPTZ := NOW();
  v_window    TIMESTAMPTZ := v_now - (p_window_minutes || ' minutes')::INTERVAL;
BEGIN
  SELECT * INTO v_record
  FROM public.rate_limits
  WHERE identifier = p_identifier AND action = p_action
  FOR UPDATE;

  -- No record yet → insert fresh
  IF NOT FOUND THEN
    INSERT INTO public.rate_limits (identifier, action, attempts, window_start)
    VALUES (p_identifier, p_action, 1, v_now)
    ON CONFLICT (identifier, action) DO UPDATE
      SET attempts = rate_limits.attempts + 1,
          updated_at = v_now;
    RETURN jsonb_build_object('allowed', TRUE, 'attempts', 1, 'remaining', p_max_attempts - 1);
  END IF;

  -- Currently blocked
  IF v_record.blocked_until IS NOT NULL AND v_record.blocked_until > v_now THEN
    RETURN jsonb_build_object(
      'allowed', FALSE,
      'blocked_until', v_record.blocked_until,
      'retry_after_seconds', EXTRACT(EPOCH FROM (v_record.blocked_until - v_now))::INTEGER
    );
  END IF;

  -- Window expired → reset
  IF v_record.window_start < v_window THEN
    UPDATE public.rate_limits
    SET attempts = 1, window_start = v_now, blocked_until = NULL, updated_at = v_now
    WHERE identifier = p_identifier AND action = p_action;
    RETURN jsonb_build_object('allowed', TRUE, 'attempts', 1, 'remaining', p_max_attempts - 1);
  END IF;

  -- Increment and check
  UPDATE public.rate_limits
  SET
    attempts     = attempts + 1,
    blocked_until = CASE WHEN attempts + 1 >= p_max_attempts
                         THEN v_now + (p_window_minutes || ' minutes')::INTERVAL
                         ELSE NULL END,
    updated_at   = v_now
  WHERE identifier = p_identifier AND action = p_action;

  IF v_record.attempts + 1 >= p_max_attempts THEN
    RETURN jsonb_build_object(
      'allowed', FALSE,
      'blocked_until', v_now + (p_window_minutes || ' minutes')::INTERVAL,
      'retry_after_seconds', p_window_minutes * 60
    );
  END IF;

  RETURN jsonb_build_object(
    'allowed', TRUE,
    'attempts', v_record.attempts + 1,
    'remaining', p_max_attempts - v_record.attempts - 1
  );
END;
$$;

-- 8e. Log IP event
CREATE OR REPLACE FUNCTION public.log_auth_event(
  p_user_id    UUID,
  p_ip         TEXT,
  p_user_agent TEXT,
  p_event_type public.auth_event_type,
  p_success    BOOLEAN DEFAULT TRUE,
  p_metadata   JSONB   DEFAULT '{}'
)
RETURNS VOID LANGUAGE plpgsql SECURITY DEFINER AS $$
BEGIN
  INSERT INTO public.ip_logs (user_id, ip_address, user_agent, event_type, success, metadata)
  VALUES (p_user_id, p_ip::INET, p_user_agent, p_event_type, p_success, p_metadata);
END;
$$;

-- 8f. Detect suspicious multi-account pattern
CREATE OR REPLACE FUNCTION public.check_multiaccount(
  p_fingerprint TEXT,
  p_ip          TEXT,
  p_user_id     UUID
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER AS $$
DECLARE
  v_accounts_by_fp  INTEGER;
  v_accounts_by_ip  INTEGER;
  v_suspicious      BOOLEAN := FALSE;
  v_reason          TEXT[] := '{}';
BEGIN
  -- Count accounts sharing fingerprint (excluding current user)
  SELECT COUNT(DISTINCT user_id) INTO v_accounts_by_fp
  FROM public.account_fingerprints
  WHERE fingerprint_hash = p_fingerprint
    AND user_id != p_user_id;

  -- Count accounts from same IP (last 24h)
  SELECT COUNT(DISTINCT user_id) INTO v_accounts_by_ip
  FROM public.ip_logs
  WHERE ip_address = p_ip::INET
    AND event_type = 'login_success'
    AND created_at > NOW() - INTERVAL '24 hours'
    AND user_id != p_user_id;

  IF v_accounts_by_fp >= 2 THEN
    v_suspicious := TRUE;
    v_reason := array_append(v_reason, 'device_fingerprint_shared');
  END IF;

  IF v_accounts_by_ip >= 5 THEN
    v_suspicious := TRUE;
    v_reason := array_append(v_reason, 'ip_too_many_accounts');
  END IF;

  -- Upsert fingerprint record
  INSERT INTO public.account_fingerprints (user_id, fingerprint_hash, ip_address)
  VALUES (p_user_id, p_fingerprint, p_ip::INET)
  ON CONFLICT (user_id, fingerprint_hash) DO UPDATE
    SET last_seen_at = NOW(),
        seen_count   = account_fingerprints.seen_count + 1;

  RETURN jsonb_build_object(
    'suspicious', v_suspicious,
    'reasons', to_jsonb(v_reason),
    'accounts_by_fingerprint', v_accounts_by_fp,
    'accounts_by_ip', v_accounts_by_ip
  );
END;
$$;

-- 8g. Cleanup old data (call via pg_cron or scheduled Edge Function)
CREATE OR REPLACE FUNCTION public.cleanup_old_data()
RETURNS VOID LANGUAGE plpgsql SECURITY DEFINER AS $$
BEGIN
  -- Delete IP logs older than 90 days
  DELETE FROM public.ip_logs WHERE created_at < NOW() - INTERVAL '90 days';

  -- Delete expired/reset rate limits older than 1 day
  DELETE FROM public.rate_limits
  WHERE updated_at < NOW() - INTERVAL '1 day'
    AND (blocked_until IS NULL OR blocked_until < NOW());

  -- Expire old sessions
  UPDATE public.user_sessions
  SET status = 'expired'
  WHERE expires_at < NOW() AND status = 'active';
END;
$$;

-- ============================================================
-- 9. ROW LEVEL SECURITY (RLS)
-- ============================================================

ALTER TABLE public.profiles             ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.ip_logs              ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.rate_limits          ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.user_sessions        ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.account_fingerprints ENABLE ROW LEVEL SECURITY;

-- ── PROFILES ────────────────────────────────────────────────

-- Public can read basic profile info (for leaderboard, etc.)
CREATE POLICY "profiles_public_read"
  ON public.profiles FOR SELECT
  USING (status = 'active' AND is_verified = TRUE);

-- User can read their own profile (regardless of status)
CREATE POLICY "profiles_own_read"
  ON public.profiles FOR SELECT
  USING (auth.uid() = id);

-- User can update their own profile (restricted columns)
CREATE POLICY "profiles_own_update"
  ON public.profiles FOR UPDATE
  USING (auth.uid() = id)
  WITH CHECK (
    auth.uid() = id
    -- Prevent users from changing these sensitive fields
    AND is_admin = (SELECT is_admin FROM public.profiles WHERE id = auth.uid())
    AND status   = (SELECT status   FROM public.profiles WHERE id = auth.uid())
    AND balance  = (SELECT balance  FROM public.profiles WHERE id = auth.uid())
  );

-- Only service role / admins can insert (done via trigger)
CREATE POLICY "profiles_service_insert"
  ON public.profiles FOR INSERT
  WITH CHECK (FALSE); -- handled by trigger with SECURITY DEFINER

-- ── IP LOGS ─────────────────────────────────────────────────

-- Users see only their own logs
CREATE POLICY "ip_logs_own_read"
  ON public.ip_logs FOR SELECT
  USING (auth.uid() = user_id);

-- No direct insert from client (Edge Function handles it)
CREATE POLICY "ip_logs_no_client_insert"
  ON public.ip_logs FOR INSERT
  WITH CHECK (FALSE);

-- ── RATE LIMITS ──────────────────────────────────────────────

-- No client access (Edge Functions only via service role)
CREATE POLICY "rate_limits_deny_all"
  ON public.rate_limits FOR ALL
  USING (FALSE);

-- ── USER SESSIONS ────────────────────────────────────────────

CREATE POLICY "sessions_own_read"
  ON public.user_sessions FOR SELECT
  USING (auth.uid() = user_id);

CREATE POLICY "sessions_own_revoke"
  ON public.user_sessions FOR UPDATE
  USING (auth.uid() = user_id)
  WITH CHECK (auth.uid() = user_id AND status = 'revoked');

CREATE POLICY "sessions_no_client_insert"
  ON public.user_sessions FOR INSERT
  WITH CHECK (FALSE);

-- ── ACCOUNT FINGERPRINTS ─────────────────────────────────────

-- No client access
CREATE POLICY "fingerprints_deny_all"
  ON public.account_fingerprints FOR ALL
  USING (FALSE);

-- ── LEADERBOARD VIEW ─────────────────────────────────────────
-- Views inherit RLS from base tables, leaderboard is already filtered

-- ============================================================
-- 10. GRANT PERMISSIONS
-- ============================================================

-- anon role: can read public profiles and leaderboard view
GRANT SELECT ON public.profiles  TO anon;
GRANT SELECT ON public.leaderboard TO anon;

-- authenticated role
GRANT SELECT, UPDATE ON public.profiles      TO authenticated;
GRANT SELECT          ON public.ip_logs      TO authenticated;
GRANT SELECT, UPDATE  ON public.user_sessions TO authenticated;
GRANT SELECT          ON public.leaderboard  TO authenticated;

-- service_role handles everything else (Edge Functions use this)

-- ============================================================
-- 8h. Admin: Ban user
CREATE OR REPLACE FUNCTION public.admin_ban_user(
  p_user_id UUID,
  p_reason TEXT DEFAULT ''
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
BEGIN
  UPDATE public.profiles
  SET status = 'banned',
      updated_at = NOW()
  WHERE id = p_user_id;

  INSERT INTO public.ip_logs (user_id, ip_address, user_agent, event_type, success, metadata)
  VALUES (p_user_id, '0.0.0.0'::INET, '', 'account_banned', TRUE,
    jsonb_build_object('reason', p_reason, 'action', 'ban', 'admin_id', auth.uid()));

  RETURN jsonb_build_object('success', TRUE, 'user_id', p_user_id, 'action', 'banned');
END;
$$;

-- 8i. Admin: Unban user
CREATE OR REPLACE FUNCTION public.admin_unban_user(
  p_user_id UUID
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
BEGIN
  UPDATE public.profiles
  SET status = 'active',
      updated_at = NOW()
  WHERE id = p_user_id;

  INSERT INTO public.ip_logs (user_id, ip_address, user_agent, event_type, success, metadata)
  VALUES (p_user_id, '0.0.0.0'::INET, '', 'login_success', TRUE,
    jsonb_build_object('action', 'unban', 'admin_id', auth.uid()));

  RETURN jsonb_build_object('success', TRUE, 'user_id', p_user_id, 'action', 'unbanned');
END;
$$;

-- 8j. Admin: Suspend user
CREATE OR REPLACE FUNCTION public.admin_suspend_user(
  p_user_id UUID,
  p_hours INTEGER DEFAULT 24,
  p_reason TEXT DEFAULT ''
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
BEGIN
  UPDATE public.profiles
  SET status = 'suspended',
      updated_at = NOW()
  WHERE id = p_user_id;

  INSERT INTO public.ip_logs (user_id, ip_address, user_agent, event_type, success, metadata)
  VALUES (p_user_id, '0.0.0.0'::INET, '', 'account_suspended', TRUE,
    jsonb_build_object('reason', p_reason, 'hours', p_hours, 'admin_id', auth.uid()));

  RETURN jsonb_build_object('success', TRUE, 'user_id', p_user_id, 'action', 'suspended', 'hours', p_hours);
END;
$$;

-- 8k. Credit user (add funds)
CREATE OR REPLACE FUNCTION public.credit_user(
  p_user_id UUID,
  p_amount BIGINT,
  p_reason TEXT DEFAULT ''
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
BEGIN
  UPDATE public.profiles
  SET balance = balance + p_amount,
      updated_at = NOW()
  WHERE id = p_user_id;

  RETURN jsonb_build_object('success', TRUE, 'user_id', p_user_id, 'amount', p_amount, 'reason', p_reason);
END;
$$;

-- 8l. Debit user (remove funds)
CREATE OR REPLACE FUNCTION public.debit_user(
  p_user_id UUID,
  p_amount BIGINT,
  p_reason TEXT DEFAULT ''
)
RETURNS JSONB LANGUAGE plpgsql SECURITY DEFINER
SET search_path = public AS $$
BEGIN
  UPDATE public.profiles
  SET balance = GREATEST(balance - p_amount, 0),
      updated_at = NOW()
  WHERE id = p_user_id;

  RETURN jsonb_build_object('success', TRUE, 'user_id', p_user_id, 'amount', p_amount, 'reason', p_reason);
END;
$$;

-- ============================================================
-- 11. INITIAL DATA / SEED
-- ============================================================

-- No seed needed; profiles created via trigger on auth.users insert
-- Add a system admin note:
COMMENT ON TABLE public.profiles IS
  'Guarani Markets user profiles. Balance in virtual Guaraníes (PYG ficticio). 
   Admins set via is_admin=true using service role only.';

COMMENT ON COLUMN public.profiles.balance IS
  'Virtual currency balance in Guaraníes ficticios. NOT real money.';

COMMENT ON COLUMN public.profiles.rank_score IS
  'Composite leaderboard score. Updated by game/trade resolution functions.';
