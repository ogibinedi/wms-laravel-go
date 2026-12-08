<script>
    import BarcodeSvg from './BarcodeSvg.svelte';
    import { dateTime } from '../lib/format.js';

    const uid = $props.id();

    let { open = false, mode = 'label', shipment = null, onclose } = $props();

    let closeBtn = $state(null);

    const barcodeValue = $derived(
        shipment?.tracking_number || shipment?.shipment_number || '',
    );
    const items = $derived(shipment?.order?.items ?? []);
    const totalUnits = $derived(
        items.reduce((sum, it) => sum + (it.ordered_qty ?? 0), 0),
    );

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

{#if open && shipment}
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

        <div class="confirm-dialog waybill-dialog card rounded-4 border-0 shadow-lg bg-body p-4 text-wrap position-relative">
            <div class="d-flex align-items-center justify-content-between mb-3 no-print">
                <h2 id="{uid}-title" class="h5 fw-bold mb-0">
                    <i class="fa-solid {mode === 'label' ? 'fa-tag' : 'fa-file-invoice'} text-dark me-2" aria-hidden="true"></i>
                    {mode === 'label' ? 'Cetak Label Paket' : 'Cetak Surat Jalan'}
                </h2>
                <button
                    bind:this={closeBtn}
                    type="button"
                    class="btn-close"
                    aria-label="Tutup"
                    onclick={() => onclose?.()}
                ></button>
            </div>

            {#if mode === 'label'}
                <div class="border border-2 border-dark rounded-3 p-4 bg-white">
                    <div class="d-flex justify-content-between align-items-center border-bottom pb-2 mb-3">
                        <div>
                            <div class="fw-bold fs-5">{shipment.courier?.name ?? 'KURIR'}</div>
                            <div class="small text-secondary">{shipment.courier?.service_type ?? 'Standard Shipping'}</div>
                        </div>
                        <div class="text-end">
                            <span class="badge text-bg-dark fs-6 font-monospace">
                                {shipment.colli_count ?? 1} KOLI
                            </span>
                            <div class="small text-secondary tabular-nums mt-1">
                                {(shipment.weight_grams ?? 0).toLocaleString('id-ID')} gr
                            </div>
                        </div>
                    </div>

                    <div class="text-center border rounded-3 p-3 mb-3">
                        {#if barcodeValue}
                            <BarcodeSvg value={barcodeValue} height={54} fontSize={14} />
                        {/if}
                        <div class="small text-secondary font-monospace mt-1">
                            No. Shipment: {shipment.shipment_number}
                        </div>
                    </div>

                    <div class="row g-3 small">
                        <div class="col-6">
                            <div class="text-uppercase fw-bold text-secondary" style="font-size: 0.7rem;">Pengirim</div>
                            <div class="fw-bold">Gudang Utama (Ventorie WMS)</div>
                            <div class="text-secondary">Order: <span class="font-monospace">{shipment.order?.order_number ?? '-'}</span></div>
                        </div>
                        <div class="col-6">
                            <div class="text-uppercase fw-bold text-secondary" style="font-size: 0.7rem;">Penerima</div>
                            <div class="fw-bold">{shipment.order?.customer_name ?? '-'}</div>
                            {#if shipment.order?.customer_phone}
                                <div>{shipment.order.customer_phone}</div>
                            {/if}
                            <div class="text-secondary">{shipment.order?.shipping_address ?? '-'}</div>
                        </div>
                    </div>
                </div>
            {:else}
                <div class="bg-white border rounded-3 p-4">
                    <div class="d-flex flex-wrap justify-content-between align-items-start border-bottom pb-3 mb-3 gap-3">
                        <div>
                            <h3 class="h4 fw-bold mb-1">SURAT JALAN PENGIRIMAN</h3>
                            <div class="small text-secondary">
                                Dokumen: <span class="font-monospace fw-semibold text-dark">{shipment.shipment_number}</span>
                                · Order: <span class="font-monospace fw-semibold text-dark">{shipment.order?.order_number ?? '-'}</span>
                            </div>
                            <div class="small text-secondary">
                                Tanggal: {dateTime(shipment.dispatched_at || shipment.created_at)}
                            </div>
                        </div>
                        <div class="text-end">
                            <div class="fw-bold">{shipment.courier?.name ?? '-'} ({shipment.courier?.code ?? '-'})</div>
                            {#if barcodeValue}
                                <div class="mt-1">
                                    <BarcodeSvg value={barcodeValue} height={36} fontSize={11} />
                                </div>
                            {/if}
                        </div>
                    </div>

                    <div class="row g-3 small mb-3">
                        <div class="col-md-6">
                            <div class="p-2 bg-light rounded-2">
                                <div class="text-secondary fw-semibold mb-1">Kepada Yth:</div>
                                <div class="fw-bold">{shipment.order?.customer_name ?? '-'}</div>
                                <div>{shipment.order?.customer_phone ?? '-'}</div>
                                <div class="text-secondary">{shipment.order?.shipping_address ?? '-'}</div>
                            </div>
                        </div>
                        <div class="col-md-6">
                            <div class="p-2 bg-light rounded-2">
                                <div class="text-secondary fw-semibold mb-1">Detail Ekspedisi:</div>
                                <div>No. Resi: <strong class="font-monospace">{shipment.tracking_number ?? '-'}</strong></div>
                                <div>Berat / Koli: <strong>{(shipment.weight_grams ?? 0).toLocaleString('id-ID')} gr · {shipment.colli_count ?? 1} koli</strong></div>
                                <div>Kurir / Supir: <strong>{shipment.handed_over_to ?? '-'}</strong></div>
                            </div>
                        </div>
                    </div>

                    <table class="table table-sm table-bordered mb-4">
                        <thead class="table-light">
                            <tr>
                                <th>No</th>
                                <th>SKU</th>
                                <th>Nama Barang</th>
                                <th>Rak Asal</th>
                                <th class="text-end">Qty</th>
                            </tr>
                        </thead>
                        <tbody>
                            {#each items as item, i (item.id)}
                                <tr>
                                    <td>{i + 1}</td>
                                    <td class="font-monospace small">{item.product?.sku ?? '-'}</td>
                                    <td>{item.product?.name ?? `Produk #${item.product_id}`}</td>
                                    <td class="font-monospace small">{item.location?.code ?? '-'}</td>
                                    <td class="text-end fw-semibold tabular-nums">{item.ordered_qty}</td>
                                </tr>
                            {/each}
                        </tbody>
                        <tfoot>
                            <tr>
                                <th colspan="4" class="text-end">Total Unit</th>
                                <th class="text-end tabular-nums">{totalUnits}</th>
                            </tr>
                        </tfoot>
                    </table>

                    <div class="row text-center small pt-3">
                        <div class="col-4">
                            <div class="text-secondary mb-5">Disiapkan Oleh (Gudang)</div>
                            <div class="border-top pt-1">( ________________ )</div>
                        </div>
                        <div class="col-4">
                            <div class="text-secondary mb-5">Diserahkan Kepada (Kurir)</div>
                            <div class="border-top pt-1">{shipment.handed_over_to || '( ________________ )'}</div>
                        </div>
                        <div class="col-4">
                            <div class="text-secondary mb-5">Diterima Oleh (Pelanggan)</div>
                            <div class="border-top pt-1">( ________________ )</div>
                        </div>
                    </div>
                </div>
            {/if}

            <div class="d-flex justify-content-end gap-2 mt-3 no-print">
                <button type="button" class="btn btn-ghost" onclick={() => onclose?.()}>Tutup</button>
                <button type="button" class="btn btn-obsidian px-4" onclick={() => window.print()}>
                    <i class="fa-solid fa-print me-1" aria-hidden="true"></i>Cetak Sekarang
                </button>
            </div>
        </div>
    </div>
{/if}
