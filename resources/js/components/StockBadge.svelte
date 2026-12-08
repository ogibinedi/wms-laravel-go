<script>
    let { stock } = $props();

    const tone = $derived(stock === 0 ? 'danger' : stock < 10 ? 'warning' : 'success');
    const label = $derived(stock === 0 ? 'Habis' : `${stock} unit`);
</script>

<span class="v-pill v-pill-{tone} tabular-nums">{label}</span>
