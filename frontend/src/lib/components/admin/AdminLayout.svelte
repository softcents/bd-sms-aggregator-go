<script lang="ts">
	import { adminAuth } from '$lib/stores/adminAuth.svelte.js';
	import { afterNavigate, goto } from '$app/navigation';
	import AdminSidebar from '$lib/components/admin/AdminSidebar.svelte';
	import AdminNavbar from '$lib/components/admin/AdminNavbar.svelte';
	import { supermanApi } from '$lib/superman-api.js';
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

	async function refreshTopbarStats() {
		try {
			const response = await supermanApi.get<{ data: typeof adminAuth.stats }>('/api/v1/superman/topbar-stats');
			adminAuth.setStats(response.data);
		} catch {
			// The page remains usable if a non-critical counter refresh fails.
		}
	}

	onMount(() => {
		let pollTimer: ReturnType<typeof setInterval> | undefined;

		void (async () => {
			await adminAuth.init();
			if (!adminAuth.isLoggedIn) {
				goto('/superman/login');
				return;
			}

			await refreshTopbarStats();
			pollTimer = setInterval(() => void refreshTopbarStats(), 60000);
		})();

		return () => {
			if (pollTimer) clearInterval(pollTimer);
		};
	});
</script>

{#if adminAuth.initialized && adminAuth.isLoggedIn}
	<div class="fixed inset-0 flex flex-col overflow-hidden bg-gray-50 text-gray-900 transition-colors dark:bg-gray-950 dark:text-gray-100">
		<!-- Full-width Top Header Nav + Colorful Live Stats Bar directly below it -->
		<AdminNavbar
							sidebarCollapsed={sidebarCollapsed}
				onToggleSidebar={toggleSidebar}
		/>

		<!-- Sidebar + Main Content below the top header & stats bar -->
		<div class="flex min-h-0 flex-1 overflow-hidden">
			<div class="hidden h-full shrink-0 lg:flex">
				<AdminSidebar bind:collapsed={sidebarCollapsed} />
			</div>

			{#if mobileNavOpen}
				<div
					class="r-drawer-backdrop"
					onclick={() => (mobileNavOpen = false)}
					role="presentation"
				></div>
				<div class="r-drawer" role="dialog" aria-modal="true" aria-label="Superman navigation">
					<AdminSidebar collapsed={false} />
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

			<main class="min-w-0 flex-1 overflow-y-auto p-4 lg:p-6">
				<div class="animate-fade-in">
					{@render children()}
				</div>
			</main>
		</div>
	</div>
{:else if !adminAuth.initialized}
	<div class="flex h-screen items-center justify-center bg-gray-50 text-gray-900 dark:bg-gray-950 dark:text-gray-100">
		<div class="flex flex-col items-center gap-4">
			<img src="/logo.png" alt="SMS Whiteinfo" class="h-10 w-auto object-contain animate-pulse" />
			<div class="h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-emerald-600 dark:border-gray-700 dark:border-t-emerald-500"></div>
			<p class="text-sm text-gray-500">Loading Superman Administrator Panel…</p>
		</div>
	</div>
{/if}
