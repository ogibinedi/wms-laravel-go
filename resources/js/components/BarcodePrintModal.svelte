<script>
    import BarcodeSvg from './BarcodeSvg.svelte';

    const uid = $props.id();

    let { open = false, product = null, barcode = null, onclose } = $props();

    let copies = $state(2);
    let closeBtn = $state(null);

    const items = $derived(Array.from({ length: copies }, (_, i) => i));

    function portal(node) {
        document.body.appendChild(node);
        return {
            destroy() {
                node.remove();
            },
        };
    }

    function handleKeydown(event) {
        if (event.key === 'Escape' && open) {
            onclose?.();
        }
    }

    $effect(() => {
        if (!open) return;
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        closeBtn?.focus();
        return () => {
            document.body.style.overflow = previousOverflow;
        };
    });
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open && product && barcode}
    <div
        use:portal
        class="confirm-overlay print-portal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="{uid}-title"
    >
        <button
            type="button"
            class="confirm-backdrop"
            aria-label="Tutup dialog cetak"
            tabindex="-1"
            onclick={() => onclose?.()}
        ></button>

        <div class="confirm-dialog print-dialog card rounded-4 border-0 shadow-lg bg-body p-4 text-wrap position-relative">
            <div class="d-flex align-items-center justify-content-between mb-3 no-print">
                <h2 id="{uid}-title" class="h5 fw-semibold mb-0">
                    <i class="fa-solid fa-print text-primary me-2" aria-hidden="true"></i>Cetak Label Barcode
                </h2>
                <button
                    bind:this={closeBtn}
                    type="button"
                    class="btn-close"
                    aria-label="Tutup"
                    onclick={() => onclose?.()}
                ></button>
            </div>

            <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3 no-print">
                <span class="small text-body-secondary">Jumlah salinan label:</span>
                <div class="btn-group btn-group-sm" role="group" aria-label="Jumlah salinan">
                    {#each [1, 2, 4, 8] as count (count)}
                        <button
                            type="button"
                            class="btn {copies === count ? 'btn-primary' : 'btn-outline-secondary'}"
                            onclick={() => (copies = count)}
                        >
                            {count}x
                        </button>
                    {/each}
                </div>
            </div>

            <div class="print-sheet border rounded-3 p-3 bg-light-subtle mb-3">
                {#each items as idx (idx)}
                    <div class="print-label border rounded-2 bg-white p-2 text-center">
                        <div class="fw-semibold text-truncate small">{product.name}</div>
                        <div class="text-body-secondary" style="font-size: 0.72rem;">
                            SKU: {product.sku} · {barcode.label} ({barcode.pack_qty} pcs)
                        </div>
                        <div class="mt-1">
                            <BarcodeSvg code={barcode.code} height={42} fontSize={12} />
                        </div>
                    </div>
                {/each}
            </div>

            <div class="d-flex justify-content-end gap-2 no-print">
                <button type="button" class="btn btn-light border" onclick={() => onclose?.()}>Tutup</button>
                <button type="button" class="btn btn-primary" onclick={() => window.print()}>
                    <i class="fa-solid fa-print me-1" aria-hidden="true"></i>Cetak Label
                </button>
            </div>
        </div>
    </div>
{/if}
