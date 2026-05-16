/**
 * Mock data for UI development (replace with real API calls).
 * Uses realistic Paraguayan names, markets about local events, etc.
 */

import type {
	DashboardStats,
	FinancialLog,
	LeaderboardEntry,
	Market,
	ModerationAction,
	TokenOperation,
	User
} from './types';

// ─── Markets ──────────────────────────────────────────────────────────────────

export const mockMarkets: Market[] = [
	{
		id: 'm1',
		title: '¿Ganará Paraguay la Copa América 2026?',
		description: 'Mercado sobre el desempeño de la selección paraguaya en la Copa América 2026.',
		category: 'Deportes',
		status: 'open',
		totalVolume: 4_850_000,
		participantCount: 312,
		createdAt: '2026-05-01T10:00:00Z',
		closesAt: '2026-07-20T23:59:59Z',
		outcomes: [
			{ id: 'o1', label: 'Sí, gana', probability: 18 },
			{ id: 'o2', label: 'No gana', probability: 82 }
		]
	},
	{
		id: 'm2',
		title: '¿Subirá el dólar sobre 7.900 ₲ en junio?',
		description: 'Predicción sobre el tipo de cambio USD/PYG al cierre del mes de junio 2026.',
		category: 'Economía',
		status: 'open',
		totalVolume: 12_300_000,
		participantCount: 874,
		createdAt: '2026-05-03T08:00:00Z',
		closesAt: '2026-06-30T23:59:59Z',
		outcomes: [
			{ id: 'o1', label: 'Sí, supera', probability: 44 },
			{ id: 'o2', label: 'No supera', probability: 56 }
		]
	},
	{
		id: 'm3',
		title: '¿Se aprobará la ley de reforma fiscal antes de agosto?',
		description: 'El Congreso tiene hasta agosto para votar la reforma. ¿Pasará?',
		category: 'Política',
		status: 'closed',
		totalVolume: 7_200_000,
		participantCount: 522,
		createdAt: '2026-04-10T09:00:00Z',
		closesAt: '2026-05-14T23:59:59Z',
		outcomes: [
			{ id: 'o1', label: 'Sí aprueba', probability: 33 },
			{ id: 'o2', label: 'No aprueba', probability: 67 }
		]
	},
	{
		id: 'm4',
		title: 'Olimpia vs Cerro Porteño: Campeón Clausura 2026',
		description: 'El clásico define al campeón. ¿Quién levanta el trofeo?',
		category: 'Deportes',
		status: 'resolved',
		totalVolume: 22_000_000,
		participantCount: 1_540,
		createdAt: '2026-03-01T00:00:00Z',
		closesAt: '2026-05-10T18:00:00Z',
		resolvedAt: '2026-05-11T20:00:00Z',
		resolvedOutcome: 'Cerro Porteño',
		outcomes: [
			{ id: 'o1', label: 'Olimpia', probability: 48 },
			{ id: 'o2', label: 'Cerro Porteño', probability: 52 }
		]
	},
	{
		id: 'm5',
		title: '¿Habrá apagón eléctrico nacional en mayo?',
		description: 'Ante la crisis energética, se predice si habrá un corte masivo.',
		category: 'Infraestructura',
		status: 'resolved',
		totalVolume: 3_100_000,
		participantCount: 208,
		createdAt: '2026-04-20T00:00:00Z',
		closesAt: '2026-05-31T23:59:59Z',
		resolvedAt: '2026-05-08T12:00:00Z',
		resolvedOutcome: 'No hubo apagón',
		outcomes: [
			{ id: 'o1', label: 'Sí habrá apagón', probability: 22 },
			{ id: 'o2', label: 'No habrá apagón', probability: 78 }
		]
	}
];

// ─── Users ────────────────────────────────────────────────────────────────────

export const mockUsers: User[] = [
	{
		id: 'u1',
		username: 'jlopez_py',
		email: 'jlopez@correo.com.py',
		role: 'user',
		status: 'active',
		balance: 450_000,
		totalWagered: 3_200_000,
		totalWon: 2_950_000,
		joinedAt: '2026-01-15T00:00:00Z',
		lastActiveAt: '2026-05-15T18:00:00Z'
	},
	{
		id: 'u2',
		username: 'ana_martinez',
		email: 'ana.m@gmail.com',
		role: 'user',
		status: 'active',
		balance: 1_200_000,
		totalWagered: 8_500_000,
		totalWon: 9_100_000,
		joinedAt: '2025-11-02T00:00:00Z',
		lastActiveAt: '2026-05-15T17:30:00Z'
	},
	{
		id: 'u3',
		username: 'carlos_ruiz88',
		email: 'cruiz88@yahoo.com',
		role: 'user',
		status: 'banned',
		balance: 0,
		totalWagered: 500_000,
		totalWon: 0,
		joinedAt: '2026-02-20T00:00:00Z',
		lastActiveAt: '2026-04-01T09:00:00Z',
		banReason: 'Múltiples cuentas detectadas'
	},
	{
		id: 'u4',
		username: 'mod_fernanda',
		email: 'fernanda@guaranimarkets.py',
		role: 'moderator',
		status: 'active',
		balance: 200_000,
		totalWagered: 0,
		totalWon: 0,
		joinedAt: '2025-09-01T00:00:00Z',
		lastActiveAt: '2026-05-15T19:00:00Z'
	},
	{
		id: 'u5',
		username: 'pedro_torres',
		email: 'pedro.t@hotmail.com',
		role: 'user',
		status: 'suspended',
		balance: 80_000,
		totalWagered: 1_100_000,
		totalWon: 750_000,
		joinedAt: '2026-03-10T00:00:00Z',
		lastActiveAt: '2026-05-12T14:00:00Z',
		banReason: 'Comportamiento inapropiado en comentarios'
	}
];

// ─── Leaderboard ──────────────────────────────────────────────────────────────

export const mockLeaderboard: LeaderboardEntry[] = [
	{ rank: 1, userId: 'u2', username: 'ana_martinez', totalWon: 9_100_000, totalWagered: 8_500_000, winRate: 72.4, marketsPlayed: 47 },
	{ rank: 2, userId: 'u8', username: 'gustavo_pds', totalWon: 7_400_000, totalWagered: 6_800_000, winRate: 68.2, marketsPlayed: 38 },
	{ rank: 3, userId: 'u1', username: 'jlopez_py', totalWon: 2_950_000, totalWagered: 3_200_000, winRate: 60.0, marketsPlayed: 25 },
	{ rank: 4, userId: 'u9', username: 'maria_v', totalWon: 2_100_000, totalWagered: 2_300_000, winRate: 58.1, marketsPlayed: 21 },
	{ rank: 5, userId: 'u10', username: 'rodrigo_cas', totalWon: 1_800_000, totalWagered: 2_000_000, winRate: 55.0, marketsPlayed: 18 },
	{ rank: 6, userId: 'u5', username: 'pedro_torres', totalWon: 750_000, totalWagered: 1_100_000, winRate: 40.0, marketsPlayed: 14 },
	{ rank: 7, userId: 'u11', username: 'lucia_re', totalWon: 600_000, totalWagered: 900_000, winRate: 37.5, marketsPlayed: 12 },
	{ rank: 8, userId: 'u12', username: 'hernan_gv', totalWon: 400_000, totalWagered: 700_000, winRate: 33.3, marketsPlayed: 9 }
];

// ─── Financial logs ───────────────────────────────────────────────────────────

export const mockFinancialLogs: FinancialLog[] = [
	{
		id: 'fl1',
		type: 'bet',
		userId: 'u1',
		username: 'jlopez_py',
		marketId: 'm2',
		marketTitle: '¿Subirá el dólar sobre 7.900 ₲ en junio?',
		amount: -100_000,
		balanceBefore: 550_000,
		balanceAfter: 450_000,
		note: 'Apuesta en mercado m2',
		createdAt: '2026-05-15T18:30:00Z'
	},
	{
		id: 'fl2',
		type: 'payout',
		userId: 'u2',
		username: 'ana_martinez',
		marketId: 'm4',
		marketTitle: 'Olimpia vs Cerro Porteño',
		amount: 320_000,
		balanceBefore: 880_000,
		balanceAfter: 1_200_000,
		note: 'Pago por mercado resuelto',
		createdAt: '2026-05-11T21:00:00Z'
	},
	{
		id: 'fl3',
		type: 'token_add',
		userId: 'u1',
		username: 'jlopez_py',
		amount: 500_000,
		balanceBefore: 50_000,
		balanceAfter: 550_000,
		note: 'Recarga manual por admin',
		createdAt: '2026-05-10T10:00:00Z'
	}
];

// ─── Token operations ─────────────────────────────────────────────────────────

export const mockTokenOps: TokenOperation[] = [
	{
		id: 'to1',
		userId: 'u1',
		username: 'jlopez_py',
		type: 'add',
		amount: 500_000,
		reason: 'Bono de bienvenida',
		adminId: 'a1',
		createdAt: '2026-05-10T10:00:00Z'
	},
	{
		id: 'to2',
		userId: 'u3',
		username: 'carlos_ruiz88',
		type: 'remove',
		amount: 150_000,
		reason: 'Reversa por fraude',
		adminId: 'a1',
		createdAt: '2026-04-01T08:30:00Z'
	}
];

// ─── Moderation history ───────────────────────────────────────────────────────

export const mockModeration: ModerationAction[] = [
	{
		id: 'mod1',
		targetUserId: 'u3',
		targetUsername: 'carlos_ruiz88',
		adminId: 'a1',
		adminUsername: 'admin',
		action: 'ban',
		reason: 'Múltiples cuentas detectadas',
		createdAt: '2026-04-01T09:00:00Z'
	},
	{
		id: 'mod2',
		targetUserId: 'u5',
		targetUsername: 'pedro_torres',
		adminId: 'mod_fernanda',
		adminUsername: 'mod_fernanda',
		action: 'suspend',
		reason: 'Comportamiento inapropiado',
		createdAt: '2026-05-12T14:30:00Z'
	}
];

// ─── Dashboard stats ──────────────────────────────────────────────────────────

export const mockStats: DashboardStats = {
	activeMarkets: 2,
	totalVolume: 49_450_000,
	totalUsers: 1_284,
	activeUsers24h: 347,
	marketsCreatedThisWeek: 3,
	revenueThisWeek: 490_000,
	volumeHistory: [
		{ date: '2026-05-09', volume: 3_200_000 },
		{ date: '2026-05-10', volume: 5_800_000 },
		{ date: '2026-05-11', volume: 8_200_000 },
		{ date: '2026-05-12', volume: 6_100_000 },
		{ date: '2026-05-13', volume: 7_400_000 },
		{ date: '2026-05-14', volume: 9_800_000 },
		{ date: '2026-05-15', volume: 8_950_000 }
	],
	userGrowth: [
		{ date: '2026-05-09', users: 1_198 },
		{ date: '2026-05-10', users: 1_215 },
		{ date: '2026-05-11', users: 1_230 },
		{ date: '2026-05-12', users: 1_248 },
		{ date: '2026-05-13', users: 1_261 },
		{ date: '2026-05-14', users: 1_275 },
		{ date: '2026-05-15', users: 1_284 }
	],
	categoryBreakdown: [
		{ category: 'Deportes', count: 8, volume: 26_850_000 },
		{ category: 'Economía', count: 5, volume: 12_300_000 },
		{ category: 'Política', count: 4, volume: 7_200_000 },
		{ category: 'Infraestructura', count: 2, volume: 3_100_000 }
	]
};
