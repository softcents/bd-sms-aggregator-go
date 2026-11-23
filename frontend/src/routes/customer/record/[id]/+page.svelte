<script lang="ts">
	import { page } from '$app/state';
	import RecordDetail from '$lib/components/RecordDetail.svelte';

	let recordId = $derived(page.params.id ?? '');
</script>

<RecordDetail panel="customer" {recordId} />
