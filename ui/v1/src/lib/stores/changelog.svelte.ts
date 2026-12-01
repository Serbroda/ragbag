/**
 * What's new: which release the user has read about. Kept in localStorage per user and device, like the other
 * "new since the last visit" marks: no table for a dot. The first time (a new account, a new device) everything
 * counts as read, so nobody is greeted with the news of years.
 */
export const changelog = $state({
	/** The newest release with news, as the server names it (feature flag `changelog`); '' until known. */
	latest: '',
	/** The newest release the user has seen the news of. */
	seen: '',
});

let storageKey: string | null = null;

export function initChangelog(userId: string, latest: string) {
	storageKey = `changelog-seen:${userId}`;
	let stored = '';
	try {
		stored = localStorage.getItem(storageKey) ?? '';
	} catch {
		// Unavailable storage: nothing is marked as new
	}
	changelog.latest = latest;
	changelog.seen = stored || latest;
	if (!stored) save();
}

/** Whether a release came out that the user has not read about yet. */
export function hasNews(): boolean {
	return newerVersion(changelog.latest, changelog.seen);
}

export function markChangelogSeen(version: string) {
	if (!newerVersion(version, changelog.seen)) return;
	changelog.seen = version;
	save();
}

function save() {
	if (!storageKey || !changelog.seen) return;
	try {
		localStorage.setItem(storageKey, changelog.seen);
	} catch {
		// Unavailable storage: marked again after the next load
	}
}

/** Whether version a ("v0.10.0") is a later release than b ("v0.9.2"); anything else counts as older. */
export function newerVersion(a: string, b: string): boolean {
	const x = numbers(a);
	const y = numbers(b);
	for (let i = 0; i < 3; i++) {
		if (x[i] !== y[i]) return x[i] > y[i];
	}
	return false;
}

function numbers(version: string): number[] {
	const parts = version.replace(/^v/, '').split('.').map(Number);
	return parts.length === 3 && parts.every(Number.isInteger) ? parts : [-1, -1, -1];
}
