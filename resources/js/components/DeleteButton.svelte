<script>
    import { router } from '@inertiajs/svelte';
    import ConfirmModal from './ConfirmModal.svelte';

    let { product, class: className = 'btn btn-outline-danger', label = '' } = $props();

    let open = $state(false);
    let deleting = $state(false);

    function destroy() {
        router.delete(`/products/${product.id}`, {
            onStart: () => (deleting = true),
            onFinish: () => {
                deleting = false;
                open = false;
            },
        });
    }
</script>

<button
    type="button"
    class={className}
    onclick={() => (open = true)}
    disabled={deleting}
    aria-label="Hapus {product.name}"
>
    <i class="fa-solid {deleting ? 'fa-spinner fa-spin' : 'fa-trash'}" aria-hidden="true"></i>
    {#if label}<span class="ms-1">{label}</span>{/if}
</button>

<ConfirmModal
    {open}
    loading={deleting}
    title="Pindahkan ke sampah?"
    confirmLabel="Ya, pindahkan"
    loadingLabel="Memindahkan..."
    oncancel={() => (open = false)}
    onconfirm={destroy}
>
    Produk <strong>{product.name}</strong> (<code>{product.sku}</code>) akan dipindahkan ke sampah. Data &amp; barcode tetap tersimpan dan bisa dipulihkan kapan saja.
</ConfirmModal>
