<script lang="ts" module>
	export interface SwitcherItem {
		id: string;
		label: string;
		/** Secondary text, e.g. the parent path or "Space". */
		hint: string;
		kind: 'space' | 'collection';
		/** Spaces show their icon (or initials). */
		avatar?: { name: string; iconId?: string | null };
		go: () => void;
	}
</script>

<script lang="ts">
	import type { BookmarkDto } from 'ragbag-frontend-sdk';
	import { tick } from 'svelte';
	import { LinkOutline, SearchOutline } from 'flowbite-svelte-icons';
	import { searchBookmarks } from '../api/client';
	import { getDomain, safeUrl } from '../utils/format';
	import Avatar from './Avatar.svelte';

	/**
	 * One box for finding things: spaces and collections to jump to (filtered here) and the links of the shown
	 * space (searched by the server while typing). The last row opens the search page with every result.
	 */
	let {
		open = $bindable(false),
		items,
		spaceId = '',
		spaceName = '',
		initialQuery = '',
		collectionName,
		onsearch,
	}: {
		open?: boolean;
		items: SwitcherItem[];
		/** The space whose links are searched; none outside a space */
		spaceId?: string;
		spaceName?: string;
		/** What the box starts with (the search page's query), selected so typing replaces it */
		initialQuery?: string;
		collectionName?: (collectionId: string) => string | undefined;
		/** Opens the search page */
		onsearch?: (query: string) => void;
	} = $props();

	const MAX_PLACES = 5;
	const MAX_LINKS = 6;
	const SEARCH_DELAY = 200;

	type Row =
		| { key: string; type: 'place'; item: SwitcherItem }
		| { key: string; type: 'link'; link: BookmarkDto; href: string }
		| { key: string; type: 'all' };

	let query = $state('');
	let selected = $state(0);
	let input = $state<HTMLInputElement | null>(null);

	let links = $state<BookmarkDto[]>([]);
	/** The query `links` belong to, so results of an older one are never shown for a newer one */
	let linksFor = $state('');
	let searching = $state(false);
	let searchFailed = $state(false);

	const term = $derived(query.trim());

	const places = $derived.by(() => {
		const q = term.toLowerCase();
		const matches = q ? items.filter((item) => item.label.toLowerCase().includes(q)) : items;
		// Prefix matches first, like Discord's switcher
		return [...matches]
			.sort((a, b) => Number(b.label.toLowerCase().startsWith(q)) - Number(a.label.toLowerCase().startsWith(q)))
			.slice(0, q ? MAX_PLACES : 12);
	});

	const shownLinks = $derived(term && linksFor === term ? links.slice(0, MAX_LINKS) : []);

	const rows = $derived<Row[]>([
		...places.map((item) => ({ key: item.kind + item.id, type: 'place' as const, item })),
		...shownLinks.flatMap((link) => {
			const href = safeUrl(link.url);
			return href ? [{ key: 'link' + link.id, type: 'link' as const, link, href }] : [];
		}),
		...(term && spaceId ? [{ key: 'all', type: 'all' as const }] : []),
	]);

	$effect(() => {
		if (open) {
			query = initialQuery;
			selected = 0;
			links = [];
			linksFor = '';
			tick().then(() => {
				input?.focus();
				input?.select();
			});
		}
	});

	// Search the links of the space a moment after the last key
	$effect(() => {
		const q = term;
		const space = spaceId;
		searchFailed = false;
		if (!open || !q || !space) {
			searching = false;
			return;
		}
		searching = true;
		const timer = setTimeout(async () => {
			try {
				const result = await searchBookmarks(space, q);
				if (q !== query.trim() || space !== spaceId) return;
				links = result;
				linksFor = q;
			} catch {
				if (q !== query.trim()) return;
				links = [];
				linksFor = q;
				searchFailed = true;
			} finally {
				if (q === query.trim()) searching = false;
			}
		}, SEARCH_DELAY);
		return () => clearTimeout(timer);
	});

	$effect(() => {
		// Keep the selection in range while typing
		if (selected >= rows.length) selected = Math.max(0, rows.length - 1);
	});

	function choose(row: Row | undefined) {
		if (!row) return;
		open = false;
		if (row.type === 'place') {
			row.item.go();
		} else if (row.type === 'link') {
			window.open(row.href, '_blank', 'noopener,noreferrer');
		} else {
			onsearch?.(term);
		}
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			selected = (selected + 1) % Math.max(rows.length, 1);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			selected = (selected - 1 + rows.length) % Math.max(rows.length, 1);
		} else if (e.key === 'Enter') {
			e.preventDefault();
			choose(rows[selected]);
		} else if (e.key === 'Escape') {
			open = false;
		}
	}

	function rowClass(index: number): string {
		return `flex w-full items-center justify-between gap-3 rounded-md px-3 py-2 text-left text-sm ${
			index === selected ? 'bg-primary-500 text-white' : 'text-gray-700 dark:text-gray-200'
		}`;
	}

	/** The index of the first row of a kind, where its heading goes */
	function firstOf(type: Row['type']): number {
		return rows.findIndex((row) => row.type === type);
	}
</script>

{#if open}
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<div
		class="fixed inset-0 z-[60] flex items-start justify-center bg-gray-900/60 px-3 pt-3 sm:px-4 sm:pt-[15vh]"
		onclick={() => (open = false)}
	>
		<div
			class="flex max-h-[calc(100dvh-1.5rem)] w-full max-w-xl flex-col overflow-hidden rounded-lg bg-white shadow-2xl sm:max-h-[70vh] dark:bg-gray-800"
			role="dialog"
			tabindex="-1"
			aria-modal="true"
			aria-label="Search and jump"
			onclick={(e) => e.stopPropagation()}
		>
			<div class="relative shrink-0 border-b border-gray-200 p-3 dark:border-gray-700">
				<SearchOutline class="pointer-events-none absolute left-6 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-500" />
				<input
					bind:this={input}
					bind:value={query}
					{onkeydown}
					type="text"
					enterkeyhint="search"
					autocomplete="off"
					spellcheck="false"
					aria-label="Search links or jump to a collection or space"
					placeholder={spaceId ? `Search ${spaceName || 'links'} or jump to…` : 'Jump to a space…'}
					class="w-full rounded-md border-0 bg-gray-100 py-2.5 pl-9 pr-3 text-base text-gray-900 focus:ring-2 focus:ring-primary-500 sm:text-sm dark:bg-gray-900 dark:text-white"
				/>
			</div>
			<ul class="min-h-0 flex-1 overflow-y-auto p-2" role="listbox">
				{#each rows as row, i (row.key)}
					{#if term && i === firstOf(row.type) && row.type !== 'all'}
						<li role="presentation" class="px-3 pb-1 pt-2 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-gray-400">
							{row.type === 'place' ? 'Jump to' : 'Links'}
						</li>
					{/if}
					<li role="option" aria-selected={i === selected}>
						<button type="button" class={rowClass(i)} onmouseenter={() => (selected = i)} onclick={() => choose(row)}>
							{#if row.type === 'place'}
								<span class="flex min-w-0 items-center gap-2">
									{#if row.item.avatar}
										<Avatar name={row.item.avatar.name} imageId={row.item.avatar.iconId} class="h-5 w-5 rounded-md text-[9px]" />
									{:else}
										<span class="w-5 shrink-0 text-center opacity-60">#</span>
									{/if}
									<span class="truncate">{row.item.label}</span>
								</span>
								<span class="shrink-0 truncate text-xs opacity-70">{row.item.hint}</span>
							{:else if row.type === 'link'}
								{@const collection = row.link.collectionId ? collectionName?.(row.link.collectionId) : undefined}
								<span class="flex min-w-0 items-center gap-2">
									<LinkOutline class="h-4 w-5 shrink-0 opacity-60" />
									<span class="min-w-0">
										<span class="block truncate">{row.link.title || getDomain(row.link.url)}</span>
										<span class="block truncate text-xs opacity-70">{getDomain(row.link.url)}</span>
									</span>
								</span>
								{#if collection}
									<span class="max-w-[35%] shrink-0 truncate text-xs opacity-70">{collection}</span>
								{/if}
							{:else}
								<span class="flex min-w-0 items-center gap-2">
									<SearchOutline class="h-4 w-5 shrink-0 opacity-60" />
									<span class="truncate">
										{#if searching}
											Searching for “{term}”…
										{:else if linksFor === term && links.length > shownLinks.length}
											Show all {links.length} links for “{term}”
										{:else}
											Show the results for “{term}” as a page
										{/if}
									</span>
								</span>
							{/if}
						</button>
					</li>
				{:else}
					<li class="px-3 py-6 text-center text-sm text-gray-500 dark:text-gray-400">No matches</li>
				{/each}
				{#if term && spaceId && !searching && linksFor === term && links.length === 0}
					<li role="presentation" class="px-3 py-3 text-center text-sm text-gray-500 dark:text-gray-400">
						{searchFailed ? 'The links could not be searched. Please try again.' : `No links match “${term}”.`}
					</li>
				{/if}
			</ul>
			<p class="hidden shrink-0 border-t border-gray-200 px-4 py-2 text-xs text-gray-500 sm:block dark:border-gray-700 dark:text-gray-400">
				<kbd class="font-semibold">↑↓</kbd> to navigate · <kbd class="font-semibold">Enter</kbd> to open ·
				<kbd class="font-semibold">Esc</kbd> to close
			</p>
		</div>
	</div>
{/if}
