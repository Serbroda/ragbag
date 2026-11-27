<script lang="ts">
	import type { SpacePermissionEnum } from 'ragbag-frontend-sdk';
	import { getContext } from 'svelte';
	import { Button } from 'flowbite-svelte';
	import { CheckOutline, CloseOutline, PlusOutline, UploadOutline } from 'flowbite-svelte-icons';
	import { p } from '../router';
	import { flattenTargets, type TreeNode } from './tree';
	import ImportCollectionModal from './ImportCollectionModal.svelte';

	/**
	 * The first steps on the dashboard of a space without links: a collection, then links (pasted or imported).
	 * The welcome dialog explains Ragbag once; this stays until the first link is there or it is hidden.
	 */
	let {
		spaceId,
		onaddlink,
		onimported,
	}: {
		spaceId: string;
		onaddlink: () => void;
		onimported?: () => void;
	} = $props();

	const collectionTree = getContext<(() => TreeNode[]) | undefined>('collection-tree');
	const collectionsReady = getContext<(() => boolean) | undefined>('collections-ready');
	const newCollection = getContext<((parentId: string) => void) | undefined>('new-collection');
	const reloadSidebar = getContext<(() => void) | undefined>('reload-collections');
	const hasPermission = getContext<((permission: SpacePermissionEnum) => boolean) | undefined>('has-space-permission');

	const tree = $derived(collectionTree?.() ?? []);
	/** Where links can go: the first one takes an import */
	const targets = $derived(flattenTargets(tree));
	const linkCount = $derived(countLinks(tree));
	const canStart = $derived(
		(hasPermission?.('CREATE_COLLECTIONS') ?? false) && (hasPermission?.('CREATE_BOOKMARKS') ?? false),
	);
	const canImport = $derived(hasPermission?.('IMPORT_EXPORT') ?? false);

	function countLinks(nodes: TreeNode[]): number {
		return nodes.reduce((sum, node) => sum + (node.bookmarkCount ?? 0) + countLinks(node.children ?? []), 0);
	}

	// Hidden per space and device; a space with links never shows it anyway
	const storageKey = $derived(`ragbag:get-started-hidden:${spaceId}`);
	let hidden = $state(false);
	$effect(() => {
		try {
			hidden = localStorage.getItem(storageKey) === '1';
		} catch {
			hidden = false;
		}
	});

	function hide() {
		hidden = true;
		try {
			localStorage.setItem(storageKey, '1');
		} catch {
			// Unavailable storage: hidden until the page is loaded again
		}
	}

	let importOpen = $state(false);

	const visible = $derived(
		canStart && !hidden && (collectionsReady?.() ?? false) && linkCount === 0,
	);
	const hasCollection = $derived(targets.length > 0);
</script>

{#if visible}
	<section
		class="relative mb-10 rounded-xl border border-gray-200 bg-white p-5 sm:p-6 dark:border-gray-800 dark:bg-gray-900/60"
		aria-labelledby="get-started-title"
	>
		<button
			type="button"
			aria-label="Hide the first steps"
			title="Hide"
			class="absolute right-3 top-3 rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-gray-800 dark:hover:text-gray-200"
			onclick={hide}
		>
			<CloseOutline class="h-4 w-4" />
		</button>
		<h2 id="get-started-title" class="text-lg font-semibold text-gray-900 dark:text-white">Get started</h2>
		<p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Two steps to your first links.</p>

		<ol class="mt-5 space-y-5">
			<li class="flex gap-3">
				<span
					class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold {hasCollection
						? 'bg-green-500 text-white'
						: 'bg-primary-500 text-white'}"
				>
					{#if hasCollection}<CheckOutline class="h-3.5 w-3.5" />{:else}1{/if}
				</span>
				<div class="min-w-0 flex-1">
					<p class="font-medium text-gray-900 dark:text-white">Create a collection</p>
					<p class="mt-0.5 text-sm text-gray-500 dark:text-gray-400">
						{#if hasCollection}
							Done: “{targets[0].label}” is in the sidebar. Add more there whenever you like.
						{:else}
							Collections are the folders for your links. They live in the sidebar and can be nested.
						{/if}
					</p>
					{#if !hasCollection}
						<Button size="sm" class="mt-3" onclick={() => newCollection?.('')}>
							<PlusOutline class="me-1.5 h-3.5 w-3.5" /> New collection…
						</Button>
					{/if}
				</div>
			</li>
			<li class="flex gap-3 {hasCollection ? '' : 'opacity-50'}">
				<span
					class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold {hasCollection
						? 'bg-primary-500 text-white'
						: 'bg-gray-200 text-gray-600 dark:bg-gray-700 dark:text-gray-300'}"
				>
					2
				</span>
				<div class="min-w-0 flex-1">
					<p class="font-medium text-gray-900 dark:text-white">Add your first links</p>
					<p class="mt-0.5 text-sm text-gray-500 dark:text-gray-400">
						Paste an address{canImport ? ', or bring the bookmarks you already have: export them from your browser as a file and import it here' : ''}.
					</p>
					<div class="mt-3 flex flex-wrap gap-2">
						<Button size="sm" disabled={!hasCollection} onclick={onaddlink}>
							<PlusOutline class="me-1.5 h-3.5 w-3.5" /> Add link…
						</Button>
						{#if canImport}
							<Button size="sm" color="alternative" disabled={!hasCollection} onclick={() => (importOpen = true)}>
								<UploadOutline class="me-1.5 h-3.5 w-3.5" /> Import bookmarks…
							</Button>
						{/if}
					</div>
				</div>
			</li>
		</ol>

		<p class="mt-5 border-t border-gray-200 pt-4 text-sm text-gray-500 dark:border-gray-800 dark:text-gray-400">
			Later you can save from any page: the bookmarklet and the phone app are in
			<a class="font-medium text-primary-600 hover:underline dark:text-primary-400" href={p('/settings/:tab', { params: { tab: 'apps' } })}
				>Settings → Apps & API</a
			>.
		</p>
	</section>

	{#if canImport && hasCollection}
		<ImportCollectionModal
			bind:open={importOpen}
			collectionId={targets[0].id}
			collectionName={targets[0].label}
			ondone={() => {
				reloadSidebar?.();
				onimported?.();
			}}
		/>
	{/if}
{/if}
