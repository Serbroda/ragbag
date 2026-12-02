<script lang="ts">
	import { SpaceApi } from 'ragbag-frontend-sdk';
	import type { BrokenLinkDto, CollectionNewsDto } from 'ragbag-frontend-sdk';
	import { getContext, untrack } from 'svelte';
	import { BellOutline, ExclamationCircleOutline } from 'flowbite-svelte-icons';
	import { apiConfig } from '../api/client';
	import { p } from '../router';
	import { session } from '../stores/spaces.svelte';
	import { getDomain, timeAgo } from '../utils/format';
	import AvatarStack from './AvatarStack.svelte';

	/** Bell in the header: "3 new links in Japan 2027 · by lena", what others added since the user last looked,
	 * and — for members who may edit links — the links the checker found broken. */
	let { spaceId }: { spaceId: string } = $props();

	const collectionName = getContext<((id: string) => string | undefined) | undefined>('collection-name');
	const reloadSidebar = getContext<(() => void) | undefined>('reload-collections');
	const reloadSpaces = getContext<(() => Promise<void>) | undefined>('reload-spaces');

	let open = $state(false);
	let news = $state<CollectionNewsDto[]>([]);
	let brokenLinks = $state<BrokenLinkDto[]>([]);
	let marking = $state(false);

	// Only members who may fix links see the broken-links list (and the server enforces it too)
	const canEditLinks = $derived(
		session.spaces.find((space) => space.id === spaceId)?.permissions?.includes('EDIT_BOOKMARKS') ?? false,
	);

	// The space list is polled; reload when the space changes or its number of new links does
	const newCount = $derived(session.spaces.find((space) => space.id === spaceId)?.newCount ?? 0);
	$effect(() => {
		const id = spaceId;
		newCount;
		canEditLinks;
		untrack(() => load(id));
	});

	async function load(id: string) {
		try {
			const loaded = await new SpaceApi(apiConfig()).getSpaceNews({ spaceId: id });
			if (id === spaceId) news = loaded;
		} catch {
			news = [];
		}
		if (!canEditLinks) {
			brokenLinks = [];
			return;
		}
		try {
			const loaded = await new SpaceApi(apiConfig()).getSpaceBrokenLinks({ spaceId: id });
			if (id === spaceId) brokenLinks = loaded;
		} catch {
			brokenLinks = [];
		}
	}

	async function markAllSeen() {
		marking = true;
		try {
			await new SpaceApi(apiConfig()).markSpaceSeen({ spaceId });
			news = [];
			open = false;
			reloadSidebar?.();
			await reloadSpaces?.();
		} finally {
			marking = false;
		}
	}
</script>

<svelte:window onclick={() => (open = false)} onkeydown={(e) => e.key === 'Escape' && (open = false)} />

<div class="relative">
	<button
		type="button"
		class="relative rounded-md p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-800 dark:text-gray-400 dark:hover:bg-gray-800 dark:hover:text-gray-200"
		title="What's new"
		aria-label={newCount > 0
			? `What's new: ${newCount} new links`
			: brokenLinks.length > 0
				? `What's new: ${brokenLinks.length} broken links`
				: "What's new"}
		aria-haspopup="dialog"
		aria-expanded={open}
		onclick={(e) => {
			e.stopPropagation();
			open = !open;
		}}
	>
		<BellOutline class="h-5 w-5" />
		{#if newCount > 0}
			<span
				class="absolute -right-0.5 -top-0.5 min-w-4 rounded-full bg-primary-500 px-1 text-center text-[10px] font-bold leading-4 text-white"
			>
				{newCount > 99 ? '99+' : newCount}
			</span>
		{:else if brokenLinks.length > 0}
			<!-- No new links, but there are broken ones to fix: a quiet amber dot -->
			<span class="absolute -right-0.5 -top-0.5 h-2.5 w-2.5 rounded-full bg-amber-500 ring-2 ring-white dark:ring-gray-900"></span>
		{/if}
	</button>

	{#if open}
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<div
			class="fixed inset-x-3 top-14 z-50 rounded-lg sm:absolute sm:inset-x-auto sm:right-0 sm:top-[calc(100%+6px)] sm:w-[22rem] bg-gray-950 p-1.5 text-sm text-gray-200 shadow-2xl ring-1 ring-white/10"
			role="dialog"
			tabindex="-1"
			aria-label="What's new"
			onclick={(e) => e.stopPropagation()}
		>
			<div class="flex items-center justify-between gap-3 px-2 pb-1.5 pt-1">
				<p class="text-xs font-semibold uppercase tracking-wider text-gray-400">New since your last visit</p>
				{#if news.length > 0}
					<button
						type="button"
						class="shrink-0 text-xs font-medium text-primary-400 hover:underline disabled:opacity-50"
						disabled={marking}
						onclick={markAllSeen}
					>
						Mark all as read
					</button>
				{/if}
			</div>
			{#if news.length === 0}
				<p class="px-2 py-3 text-gray-400">You're all caught up.</p>
			{:else}
				<ul class="max-h-80 overflow-y-auto">
					{#each news as item (item.collectionId)}
						<li>
							<a
								href={p('/space/:spaceId/collections/:collectionId', {
									params: { spaceId, collectionId: item.collectionId },
								})}
								class="group flex items-center gap-2.5 rounded-md px-2 py-2 hover:bg-primary-500 hover:text-white"
								onclick={() => (open = false)}
							>
								<!-- Who added them: faces are quicker to recognize than names -->
								<span class="flex w-[3.25rem] shrink-0">
									<AvatarStack
										people={item.people}
										max={2}
										class="h-7 w-7 text-[10px]"
										ring="ring-gray-950 group-hover:ring-primary-500"
									/>
								</span>
								<span class="min-w-0 flex-1">
									<span class="block">
										<span class="font-semibold">{item.count} new link{item.count === 1 ? '' : 's'}</span>
										in <span class="font-semibold">{collectionName?.(item.collectionId) ?? 'a collection'}</span>
									</span>
									<span class="block truncate text-xs opacity-70">
										by {item.addedBy.join(', ')} · {timeAgo(item.latestAt)}
									</span>
								</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}

			{#if brokenLinks.length > 0}
				<div class="mt-1.5 border-t border-white/10 px-2 pb-1 pt-2">
					<p class="text-xs font-semibold uppercase tracking-wider text-amber-400">
						Broken links ({brokenLinks.length})
					</p>
				</div>
				<ul class="max-h-64 overflow-y-auto">
					{#each brokenLinks as link (link.id)}
						<li>
							<a
								href={p('/space/:spaceId/collections/:collectionId', {
									params: { spaceId, collectionId: link.collectionId },
								})}
								class="group flex items-center gap-2.5 rounded-md px-2 py-2 hover:bg-primary-500 hover:text-white"
								onclick={() => (open = false)}
							>
								<ExclamationCircleOutline class="h-5 w-5 shrink-0 text-amber-500 group-hover:text-white" />
								<span class="min-w-0 flex-1">
									<span class="block truncate font-medium">{link.title || link.url}</span>
									<span class="block truncate text-xs opacity-70">
										{getDomain(link.url)}
										{#if link.httpStatus && link.httpStatus > 0}· {link.httpStatus === 404 || link.httpStatus === 410
												? 'gone'
												: 'unreachable'} ({link.httpStatus}){/if}
										· {timeAgo(link.brokenSince)}
									</span>
								</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</div>
