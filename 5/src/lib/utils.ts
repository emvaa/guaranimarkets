import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

/** Merge class names safely (clsx + tailwind-merge) */
export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

/** Format number as PYG (Guaraní) */
export function formatCurrency(amount: number): string {
	return new Intl.NumberFormat('es-PY', {
		style: 'decimal',
		maximumFractionDigits: 0
	}).format(amount) + ' ₲';
}

/** Format number with K/M abbreviation */
export function formatCompact(n: number): string {
	if (n >= 1_000_000) return (n / 1_000_000).toFixed(1) + 'M';
	if (n >= 1_000) return (n / 1_000).toFixed(1) + 'K';
	return String(n);
}

/** Format ISO date string to readable date */
export function formatDate(iso: string): string {
	return new Date(iso).toLocaleDateString('es-PY', {
		day: '2-digit',
		month: 'short',
		year: 'numeric'
	});
}

/** Format ISO date string to relative time */
export function formatRelative(iso: string): string {
	const diff = Date.now() - new Date(iso).getTime();
	const minutes = Math.floor(diff / 60_000);
	const hours = Math.floor(diff / 3_600_000);
	const days = Math.floor(diff / 86_400_000);

	if (minutes < 1) return 'Ahora';
	if (minutes < 60) return `Hace ${minutes}m`;
	if (hours < 24) return `Hace ${hours}h`;
	if (days < 30) return `Hace ${days}d`;
	return formatDate(iso);
}

/** Format date + time */
export function formatDateTime(iso: string): string {
	return new Date(iso).toLocaleString('es-PY', {
		day: '2-digit',
		month: 'short',
		year: 'numeric',
		hour: '2-digit',
		minute: '2-digit'
	});
}

/** Format percentage */
export function formatPct(n: number, decimals = 1): string {
	return `${n.toFixed(decimals)}%`;
}

/** Return CSS class for market status badge */
export function statusBadgeClass(status: string): string {
	const map: Record<string, string> = {
		open: 'badge-open',
		closed: 'badge-closed',
		resolved: 'badge-resolved',
		disputed: 'badge-disputed',
		active: 'badge-open',
		suspended: 'badge-closed',
		banned: 'badge-banned'
	};
	return map[status] ?? 'badge-resolved';
}

/** Capitalize first letter */
export function capitalize(s: string): string {
	return s.charAt(0).toUpperCase() + s.slice(1);
}

/** Generate a random avatar color from username */
export function avatarColor(username: string): string {
	const colors = [
		'#2563eb',
		'#7c3aed',
		'#db2777',
		'#059669',
		'#d97706',
		'#dc2626',
		'#0891b2'
	];
	let hash = 0;
	for (const c of username) hash = ((hash << 5) - hash + c.charCodeAt(0)) | 0;
	return colors[Math.abs(hash) % colors.length];
}

/** Clamp number */
export function clamp(n: number, min: number, max: number): number {
	return Math.min(Math.max(n, min), max);
}

/** Sleep (for loading simulations) */
export function sleep(ms: number): Promise<void> {
	return new Promise((r) => setTimeout(r, ms));
}
