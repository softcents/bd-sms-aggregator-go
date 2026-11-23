<script lang="ts">
	import '../app.css';
	import Toast from '$lib/components/Toast.svelte';
	import ImpersonationBanner from '$lib/components/ImpersonationBanner.svelte';
	import TableRowLinks from '$lib/components/TableRowLinks.svelte';

	let { children } = $props();
</script>

<div class="flex min-h-screen min-w-0 flex-col">
	<ImpersonationBanner />
	<div class="flex min-h-0 min-w-0 flex-1 flex-col">
		{@render children()}
	</div>
</div>
<Toast />
<TableRowLinks />
