<script lang="ts">
	import { spAuth } from '$lib/stores/spAuth.svelte.js';
	import { afterNavigate, goto } from '$app/navigation';
	import SpSidebar from '$lib/components/sp/SpSidebar.svelte';
	import SpNavbar from '$lib/components/sp/SpNavbar.svelte';
	import { onMount } from 'svelte';

	let { children } = $props();
	let sidebarCollapsed = $state(false);
	let mobileNavOpen = $state(false);

	// SPA navigation keeps this layout mounted, so close the drawer explicitly.
	afterNavigate(() => {
		mobileNavOpen = false;
	});

	// Below lg the sidebar is a drawer; from lg it is the permanent rail.
	function toggleSidebar() {
		if (typeof window !== 'undefined' && window.matchMedia('(max-width: 1023px)').matches) {
			mobileNavOpen = !mobileNavOpen;
			return;
		}
		sidebarCollapsed = !sidebarCollapsed;
	}

	onMount(async () => {
		await spAuth.init();
		if (!spAuth.isLoggedIn) {
			goto('/sp/login');
		}
	});
</script>

{#if spAuth.initialized && spAuth.isLoggedIn}
	<div class="flex h-screen overflow-hidden bg-gray-50 text-gray-900 transition-colors dark:bg-gray-950 dark:text-gray-100">
		<div class="hidden h-full shrink-0 lg:flex">
			<SpSidebar bind:collapsed={sidebarCollapsed} />
		</div>

		<div class="flex min-w-0 flex-1 flex-col overflow-hidden">
			<SpNavbar sidebarCollapsed={sidebarCollapsed} onToggleSidebar={toggleSidebar} />

			{#if mobileNavOpen}
				<div
					class="r-drawer-backdrop"
					onclick={() => (mobileNavOpen = false)}
					role="presentation"
				></div>
				<div class="r-drawer" role="dialog" aria-modal="true" aria-label="Reseller navigation">
					<SpSidebar collapsed={false} />
					<button
						type="button"
						class="r-drawer-close"
						onclick={() => (mobileNavOpen = false)}
						aria-label="Close navigation"
					>
						<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
						</svg>
					</button>
				</div>
			{/if}

			<main class="flex-1 overflow-y-auto p-4 lg:p-6">
				<div class="animate-fade-in">
					{@render children()}
				</div>
			</main>
		</div>
	</div>
{:else if !spAuth.initialized}
	<div class="flex h-screen items-center justify-center bg-gray-50 text-gray-900 dark:bg-gray-950 dark:text-gray-100">
		<div class="flex flex-col items-center gap-4">
			<img src="/logo.png" alt="SMS Whiteinfo" class="h-10 w-auto object-contain animate-pulse" />
			<div class="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-amber-500"></div>
			<p class="text-sm text-gray-500">Loading S P Reseller Portal…</p>
		</div>
	</div>
{/if}
