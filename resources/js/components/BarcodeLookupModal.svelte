<script>
    import { Link } from '@inertiajs/svelte';
    import StockBadge from './StockBadge.svelte';
    import { rupiah } from '../lib/format.js';

    const uid = $props.id();

    let { open = false, onclose } = $props();

    let code = $state('');
    let loading = $state(false);
    let result = $state(null);
    let errorMsg = $state('');
    let inputEl = $state(null);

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

    async function lookup(event) {
        event.preventDefault();
        const trimmed = code.trim();
        if (!trimmed) {
            errorMsg = 'Masukkan atau scan kode barcode dulu.';
            result = null;
            return;
        }

        loading = true;
        errorMsg = '';
        try {
            const res = await fetch(`/api/barcodes/lookup?code=${encodeURIComponent(trimmed)}`, {
                headers: { Accept: 'application/json' },
            });
            const data = await res.json();
            if (!res.ok) {
                result = null;
                errorMsg = data?.message ?? 'Barcode tidak ditemukan.';
            } else {
                result = data;
                code = '';
            }
        } catch {
            result = null;
            errorMsg = 'Gagal menghubungi server. Coba lagi.';
        } finally {
            loading = false;
            inputEl?.focus();
        }
    }

    $effect(() => {
        if (!open) return;
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        setTimeout(() => inputEl?.focus(), 20);
        return () => {
            document.body.style.overflow = previousOverflow;
        };
    });
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
    <div
        use:portal
        class="confirm-overlay"
        role="dialog"
        aria-modal="true"
        aria-labelledby="{uid}-title"
    >
        <button
            type="button"
            class="confirm-backdrop"
            aria-label="Tutup dialog scan"
            tabindex="-1"
            onclick={() => onclose?.()}
        ></button>

        <div class="confirm-dialog print-dialog card rounded-4 border-0 shadow-lg bg-body p-4 text-wrap position-relative">
            <div class="d-flex align-items-center justify-content-between mb-3">
                <h2 id="{uid}-title" class="h5 fw-semibold mb-0">
                    <i class="fa-solid fa-barcode text-primary me-2" aria-hidden="true"></i>Cek / Scan Barcode
                </h2>
                <button type="button" class="btn-close" aria-label="Tutup" onclick={() => onclose?.()}></button>
            </div>

            <form onsubmit={lookup} class="mb-3">
                <label for="{uid}-input" class="form-label small text-body-secondary">
                    Scan dengan scanner USB/Bluetooth atau ketik kode lalu tekan Enter
                </label>
                <div class="input-group">
                    <span class="input-group-text"><i class="fa-solid fa-qrcode" aria-hidden="true"></i></span>
                    <input
                        bind:this={inputEl}
                        id="{uid}-input"
                        type="text"
                        class="form-control"
                        placeholder="mis. 8991001000011 atau CTN-KAOS-001"
                        bind:value={code}
                        autocomplete="off"
                    />
                    <button type="submit" class="btn btn-primary" disabled={loading}>
                        {#if loading}
                            <i class="fa-solid fa-spinner fa-spin" aria-hidden="true"></i>
                        {:else}
                            Cek
                        {/if}
                    </button>
                </div>
            </form>

            {#if errorMsg}
                <div class="alert alert-warning d-flex align-items-center py-2 mb-0" role="alert">
                    <i class="fa-solid fa-circle-exclamation me-2" aria-hidden="true"></i>
                    <span>{errorMsg}</span>
                </div>
            {/if}

            {#if result?.product && result?.barcode}
                <div class="border rounded-3 p-3 bg-light-subtle">
                    <div class="d-flex justify-content-between align-items-start gap-2 mb-2">
                        <div>
                            <div class="fw-semibold">{result.product.name}</div>
                            <code class="small">{result.product.sku}</code>
                        </div>
                        <StockBadge stock={result.product.stock} />
                    </div>
                    <div class="small text-body-secondary mb-2">
                        Barcode: <code>{result.barcode.code}</code> ·
                        <span class="badge text-bg-light border text-dark">
                            {result.barcode.label} · {result.barcode.pack_qty} pcs
                        </span>
                    </div>
                    <div class="d-flex align-items-center justify-content-between">
                        <span class="fw-semibold text-primary">{rupiah(result.product.price)}</span>
                        <Link
                            href="/products/{result.product.id}"
                            class="btn btn-sm btn-outline-primary"
                            onclick={() => onclose?.()}
                        >
                            Lihat Detail <i class="fa-solid fa-arrow-right ms-1" aria-hidden="true"></i>
                        </Link>
                    </div>
                </div>
            {/if}
        </div>
    </div>
{/if}
