<script lang="ts">
	import { CloseOutline } from 'flowbite-svelte-icons';
	import { p } from '../router';

	/**
	 * Instance admins without two-factor authentication while the instance asks for it (UserDto.twoFactorDueAt).
	 * Until that day the notice can be closed and returns with the next login (client.ts forgets it when signing
	 * out) or when the app is loaded 12 hours later, whichever is first; afterwards the admin page is closed and
	 * the notice stays.
	 */
	let { at }: { at: Date } = $props();

	const storageKey = 'ragbag:admin-2fa-notice-dismissed';
	/** Closing hides the notice this long */
	const pause = 12 * 60 * 60 * 1000;
	let dismissed = $state(read());
	const overdue = $derived(at.getTime() <= Date.now());

	/** Whether it was closed within the last 12 hours */
	function read(): boolean {
		try {
			const at = Number(localStorage.getItem(storageKey));
			return at > 0 && Date.now() - at < pause;
		} catch {
			return false;
		}
	}

	function dismiss() {
		dismissed = true;
		try {
			localStorage.setItem(storageKey, String(Date.now()));
		} catch {
			// Unavailable storage: hidden until the next load
		}
	}
</script>

{#if overdue || !dismissed}
	<div
		class="flex items-center gap-3 border-b border-amber-500/30 bg-amber-500/10 px-4 py-2 text-sm text-amber-800 dark:text-amber-200"
	>
		<p class="min-w-0 flex-1">
			{#if overdue}
				Instance admins need two-factor authentication: the admin page is closed until you turn it on.
			{:else}
				Instance admins need two-factor authentication: turn it on by
				{at.toLocaleDateString(undefined, { dateStyle: 'long' })}, afterwards the admin page is closed until you do.
			{/if}
			<a href={p('/settings/:tab', { params: { tab: 'security' } })} class="font-medium underline">Set it up</a>
		</p>
		{#if !overdue}
			<button
				type="button"
				class="rounded-md p-1 text-amber-600 hover:bg-amber-500/15 dark:text-amber-300"
				aria-label="Hide the notice for now"
				onclick={dismiss}
			>
				<CloseOutline class="h-4 w-4" />
			</button>
		{/if}
	</div>
{/if}
