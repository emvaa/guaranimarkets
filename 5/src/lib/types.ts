// ─── Market ──────────────────────────────────────────────────────────────────

export type MarketStatus = 'open' | 'closed' | 'resolved' | 'disputed';

export type MarketOutcome = {
	id: string;
	label: string;
	probability: number; // 0–100
};

export type Market = {
	id: string;
	title: string;
	description: string;
	category: string;
	status: MarketStatus;
	totalVolume: number;
	participantCount: number;
	createdAt: string;
	closesAt: string;
	resolvedAt?: string;
	resolvedOutcome?: string;
	outcomes: MarketOutcome[];
};

export type CreateMarketPayload = {
	title: string;
	description: string;
	category: string;
	closesAt: string;
	outcomes: { label: string }[];
};

export type ResolveMarketPayload = {
	outcomeId: string;
};

// ─── User ─────────────────────────────────────────────────────────────────────

export type UserRole = 'user' | 'moderator' | 'admin';
export type UserStatus = 'active' | 'suspended' | 'banned';

export type User = {
	id: string;
	username: string;
	email: string;
	role: UserRole;
	status: UserStatus;
	balance: number;
	totalWagered: number;
	totalWon: number;
	joinedAt: string;
	lastActiveAt: string;
	banReason?: string;
};

// ─── Token operations ─────────────────────────────────────────────────────────

export type TokenOpType = 'add' | 'remove';

export type TokenOperation = {
	id: string;
	userId: string;
	username: string;
	type: TokenOpType;
	amount: number;
	reason: string;
	adminId: string;
	createdAt: string;
};

// ─── Financial log ────────────────────────────────────────────────────────────

export type FinancialLogType =
	| 'bet'
	| 'payout'
	| 'token_add'
	| 'token_remove'
	| 'market_fee'
	| 'refund';

export type FinancialLog = {
	id: string;
	type: FinancialLogType;
	userId: string;
	username: string;
	marketId?: string;
	marketTitle?: string;
	amount: number;
	balanceBefore: number;
	balanceAfter: number;
	note: string;
	createdAt: string;
};

// ─── Leaderboard ──────────────────────────────────────────────────────────────

export type LeaderboardEntry = {
	rank: number;
	userId: string;
	username: string;
	totalWon: number;
	totalWagered: number;
	winRate: number;
	marketsPlayed: number;
};

// ─── Stats ────────────────────────────────────────────────────────────────────

export type DashboardStats = {
	activeMarkets: number;
	totalVolume: number;
	totalUsers: number;
	activeUsers24h: number;
	marketsCreatedThisWeek: number;
	revenueThisWeek: number;
	volumeHistory: { date: string; volume: number }[];
	userGrowth: { date: string; users: number }[];
	categoryBreakdown: { category: string; count: number; volume: number }[];
};

// ─── API response ─────────────────────────────────────────────────────────────

export type ApiResponse<T> =
	| { ok: true; data: T }
	| { ok: false; error: string };

export type PaginatedResponse<T> = {
	data: T[];
	total: number;
	page: number;
	perPage: number;
};

// ─── Moderation ───────────────────────────────────────────────────────────────

export type ModerationAction = {
	id: string;
	targetUserId: string;
	targetUsername: string;
	adminId: string;
	adminUsername: string;
	action: 'ban' | 'unban' | 'suspend' | 'warn' | 'token_add' | 'token_remove';
	reason: string;
	createdAt: string;
};

// ─── Navigation ───────────────────────────────────────────────────────────────

export type NavItem = {
	href: string;
	label: string;
	icon: string;
	badge?: number;
};
