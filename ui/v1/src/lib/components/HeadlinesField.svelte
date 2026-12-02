<script lang="ts">
	import { BookmarkApi } from 'ragbag-frontend-sdk';
	import { Button, Input, Label, Spinner, Toggle } from 'flowbite-svelte';
	import { WandMagicSparklesOutline } from 'flowbite-svelte-icons';
	import { apiConfig, errorMessage } from '../api/client';
	import type { HeadlineSettings } from '../utils/links';

	/**
	 * Whether the card shows the latest headlines of a news feed, and which. The feed may be left empty: the server
	 * then looks for the feed of the link's page; it also takes a page instead of the feed itself. "Find feed"
	 * resolves the entered feed or page (or, when empty, the link's own URL) right away, like "Fetch details".
	 */
	let {
		idPrefix,
		collectionId,
		linkUrl = '',
		headlines = $bindable(null),
		found,
	}: {
		idPrefix: string;
		/** The collection the link lives in, for the feed lookup endpoint. */
		collectionId: string;
		/** The link's own URL, searched for a feed when the feed field is empty. */
		linkUrl?: string;
		/** null shows no headlines. */
		headlines?: HeadlineSettings | null;
		/** The feed the page links to, from "Fetch details". */
		found?: string;
	} = $props();

	function toggle(on: boolean) {
		headlines = on ? { feedUrl: found ?? '', filter: '' } : null;
	}

	// A feed found later fills an empty field
	$effect(() => {
		if (found && headlines && !headlines.feedUrl.trim()) headlines.feedUrl = found;
	});

	let finding = $state(false);
	let status = $state<{ kind: 'ok' | 'info' | 'error'; text: string } | null>(null);
	let latest = $state<string[]>([]);

	async function findFeed() {
		if (!headlines || finding) return;
		const url = headlines.feedUrl.trim() || linkUrl.trim();
		if (!url) {
			status = { kind: 'info', text: 'Enter a feed or page address, or load the link first.' };
			return;
		}
		finding = true;
		status = null;
		latest = [];
		try {
			const result = await new BookmarkApi(apiConfig()).findBookmarkFeed({
				collectionId,
				findFeedRequest: { url },
			});
			if (result.found && result.feedUrl) {
				headlines.feedUrl = result.feedUrl;
				status = { kind: 'ok', text: result.title ? `Feed found: ${result.title}` : 'Feed found.' };
				latest = result.latest ?? [];
			} else {
				status = { kind: 'info', text: 'No RSS or Atom feed found at this address.' };
			}
		} catch (err) {
			status = { kind: 'error', text: await errorMessage(err, 'Could not look for a feed.') };
		} finally {
			finding = false;
		}
	}
</script>

<div class="flex flex-col gap-3">
	<div>
		<Toggle checked={!!headlines} onchange={(e) => toggle((e.currentTarget as HTMLInputElement).checked)}>
			Show the latest headlines
		</Toggle>
		<p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
			{#if found && !headlines}
				This page has a news feed: the card can show what is new there.
			{:else}
				For news sites, patch notes or blogs with an RSS or Atom feed.
			{/if}
		</p>
	</div>
	{#if headlines}
		<div>
			<Label for="{idPrefix}-feed" class="mb-2">Feed</Label>
			<div class="flex gap-2">
				<Input
					id="{idPrefix}-feed"
					type="text"
					inputmode="url"
					placeholder="Found on the link's page if empty"
					bind:value={headlines.feedUrl}
				/>
				<Button
					color="light"
					class="shrink-0"
					disabled={finding}
					onclick={findFeed}
					title="Find the RSS or Atom feed of this address (or the link's page)"
				>
					{#if finding}
						<Spinner size="4" class="me-2" />
					{:else}
						<WandMagicSparklesOutline class="me-2 h-4 w-4" />
					{/if}
					Find feed
				</Button>
			</div>
			{#if status}
				<p
					class="mt-2 text-xs {status.kind === 'error'
						? 'text-red-500 dark:text-red-400'
						: status.kind === 'ok'
							? 'text-green-600 dark:text-green-400'
							: 'text-gray-500 dark:text-gray-400'}"
				>
					{status.text}
				</p>
			{/if}
			{#if latest.length > 0}
				<!-- A glimpse of what the feed carries right now -->
				<ul class="mt-2 space-y-1 border-l-2 border-primary-500/40 pl-3">
					{#each latest as headline (headline)}
						<li class="truncate text-xs text-gray-500 dark:text-gray-400">{headline}</li>
					{/each}
				</ul>
			{/if}
		</div>
		<div>
			<Label for="{idPrefix}-feed-filter" class="mb-2">Only headlines with</Label>
			<Input
				id="{idPrefix}-feed-filter"
				type="text"
				maxlength={100}
				placeholder="Optional, e.g. Forever, Raid"
				bind:value={headlines.filter}
			/>
		</div>
	{/if}
</div>
