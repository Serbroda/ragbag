<script lang="ts">
	import type { ReleaseNotesDto } from 'ragbag-frontend-sdk';
	import { ArrowLeftOutline } from 'flowbite-svelte-icons';
	import { errorMessage, getChangelog } from '../api/client';
	import { p } from '../router';
	import { changelog, initChangelog, markChangelogSeen, newerVersion } from '../stores/changelog.svelte';
	import { loadMe, session } from '../stores/spaces.svelte';
	import Logo from '../components/Logo.svelte';

	/**
	 * What's new: the releases from CHANGELOG.md of this server's version, newest first. Notes for people running
	 * an instance are shown to instance admins only. Opening the page marks everything as read.
	 */
	let releases = $state<ReleaseNotesDto[] | null>(null);
	let error = $state('');
	/** What had been read before the page opened: newer releases keep their "New" mark while it is shown. */
	let seenBefore = $state<string | null>(null);

	const admin = $derived(session.me?.instanceAdmin ?? false);
	const shown = $derived((releases ?? []).filter((release) => release.html || (admin && release.operatorsHtml)));

	async function load() {
		try {
			// Opened directly (reload, link): the session is not there yet
			const [me, loaded] = await Promise.all([session.me ?? loadMe(), getChangelog()]);
			const latest = loaded.find((release) => release.html)?.version ?? '';
			if (!changelog.latest) initChangelog(me.id, latest);
			seenBefore = changelog.seen;
			releases = loaded;
			markChangelogSeen(latest);
		} catch (err) {
			error = await errorMessage(err, "Could not load what's new.");
		}
	}
	load();

	function day(date: string): string {
		const [year, month, dayOfMonth] = date.split('-').map(Number);
		return new Date(year, month - 1, dayOfMonth).toLocaleDateString(undefined, { dateStyle: 'long' });
	}
</script>

<svelte:head>
	<title>What's new · Ragbag</title>
</svelte:head>

<div class="min-h-dvh bg-white text-gray-900 dark:bg-gray-850 dark:text-gray-100">
	<header class="sticky top-0 z-20 border-b border-gray-200 bg-white/90 backdrop-blur dark:border-gray-950/60 dark:bg-gray-850/90">
		<div class="mx-auto flex h-12 w-full max-w-3xl items-center gap-3 px-4 md:px-8">
			<a
				href={p('/')}
				class="flex items-center gap-2 rounded-md px-1 py-1 text-sm text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-100"
				title="Back to Ragbag"
			>
				<ArrowLeftOutline class="h-4 w-4" />
				<Logo size={24} />
			</a>
			<h1 class="font-semibold">What's new</h1>
		</div>
	</header>

	<main class="mx-auto flex w-full max-w-3xl flex-col px-4 py-6 md:px-8">
		{#if error}
			<p class="text-sm text-red-500 dark:text-red-400">{error}</p>
		{:else if releases && shown.length === 0}
			<p class="text-sm text-gray-500 dark:text-gray-400">Nothing new yet.</p>
		{/if}

		{#each shown as release (release.version)}
			<section class="border-b border-gray-200 py-6 first:pt-0 last:border-b-0 dark:border-gray-800">
				<div class="mb-3 flex flex-wrap items-baseline gap-x-2 gap-y-1">
					<h2 class="font-semibold">{day(release.date)}</h2>
					<span class="text-xs text-gray-500 dark:text-gray-400">{release.version}</span>
					{#if release.html && seenBefore !== null && newerVersion(release.version, seenBefore)}
						<span class="rounded-md bg-primary-500/15 px-1.5 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300">
							New
						</span>
					{/if}
				</div>
				{#if release.html}
					<!-- Rendered by the server from CHANGELOG.md, without raw HTML -->
					<div class="markdown">{@html release.html}</div>
				{/if}
				{#if admin && release.operatorsHtml}
					<div class="rounded-lg border border-gray-200 p-3 dark:border-gray-800 {release.html ? 'mt-4' : ''}">
						<p class="mb-2 text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">
							For self-hosters · only admins see this
						</p>
						<div class="markdown">{@html release.operatorsHtml}</div>
					</div>
				{/if}
			</section>
		{/each}
	</main>
</div>
