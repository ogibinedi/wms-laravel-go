<script>
    import { Link, router, useForm } from '@inertiajs/svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import Layout from '../../components/Layout.svelte';
    import { dateTime } from '../../lib/format.js';
    import { csrfToken } from '../../lib/http.js';

    let { receipt, scans = [], products = [] } = $props();

    const isDraft = $derived(receipt.status === 'DRAFT');
    const items = $derived(receipt.items ?? []);
    const totalExpected = $derived(items.reduce((s, x) => s + (x.expected_qty ?? 0), 0));
    const totalReceived = $derived(items.reduce((s, x) => s + (x.received_qty ?? 0), 0));

    let scanCode = $state('');
    let scanMultiplier = $state(1);
    let scanning = $state(false);
    let soundEnabled = $state(true);
    let scanFeedback = $state(null);
    let scanInputEl = $state(null);
    let lastScanAt = 0;
    let lastScanRaw = '';

    let completeOpen = $state(false);
    let completing = $state(false);
    let cancelOpen = $state(false);
    let cancelling = $state(false);
    let deleteItemTarget = $state(null);
    let deletingItem = $state(false);

    const statusBadge = {
        DRAFT: 'warning',
        COMPLETED: 'success',
        CANCELLED: 'secondary',
    };

    const itemForm = useForm(() => ({
        product_id: products[0] ? String(products[0].id) : '',
        expected_qty: 0,
        received_qty: 1,
    }));

    function newScanId() {
        return typeof crypto !== 'undefined' && crypto.randomUUID
            ? crypto.randomUUID()
            : `${Date.now()}-${Math.random().toString(36).slice(2)}`;
    }

    function beep(ok) {
        if (!soundEnabled) return;
        try {
            if (navigator.vibrate) {
                navigator.vibrate(ok ? 35 : [80, 40, 80]);
            }
            const AudioCtx = window.AudioContext || window.webkitAudioContext;
            if (!AudioCtx) return;
            const ctx = new AudioCtx();
            const osc = ctx.createOscillator();
            const gain = ctx.createGain();
            osc.type = ok ? 'sine' : 'sawtooth';
            osc.frequency.value = ok ? 960 : 220;
            gain.gain.value = 0.08;
            osc.connect(gain);
            gain.connect(ctx.destination);
            osc.start();
            osc.stop(ctx.currentTime + (ok ? 0.09 : 0.22));
        } catch {
            // Audio feedback is best-effort.
        }
    }

    async function handleScan(event) {
        event.preventDefault();
        const code = scanCode.trim().toUpperCase();
        if (!code || scanning) return;

        const now = Date.now();
        if (code === lastScanRaw && now - lastScanAt < 300) {
            return;
        }
        lastScanRaw = code;
        lastScanAt = now;

        scanning = true;
        try {
            const res = await fetch(`/api/inbound/${receipt.id}/scan`, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-CSRF-TOKEN': csrfToken(),
                },
                body: JSON.stringify({
                    code,
                    multiplier: Math.max(1, Number(scanMultiplier) || 1),
                    scan_id: newScanId(),
                }),
            });
            const data = await res.json();
            if (!res.ok) {
                beep(false);
                scanFeedback = {
                    ok: false,
                    text: data?.message ?? data?.errors?.code?.[0] ?? 'Barcode tidak dikenali.',
                };
            } else {
                beep(true);
                scanCode = '';
                scanMultiplier = 1;
                scanFeedback = {
                    ok: true,
                    text: `+${data.scan.qty_added} pcs · ${data.match.product_name} (${data.match.code})`,
                };
                router.reload({ only: ['receipt', 'scans'], preserveScroll: true });
            }
        } catch {
            beep(false);
            scanFeedback = { ok: false, text: 'Gagal menghubungi server.' };
        } finally {
            scanning = false;
            scanInputEl?.focus();
        }
    }

    function submitItem(event) {
        event.preventDefault();
        itemForm
            .transform((data) => ({
                ...data,
                product_id: Number(data.product_id),
                expected_qty: Number(data.expected_qty),
                received_qty: Number(data.received_qty),
            }))
            .post(`/inbound/${receipt.id}/items`, {
                preserveScroll: true,
                onSuccess: () => {
                    itemForm.expected_qty = 0;
                    itemForm.received_qty = 1;
                },
            });
    }

    function confirmDeleteItem() {
        if (!deleteItemTarget) return;
        deletingItem = true;
        router.delete(`/inbound/${receipt.id}/items/${deleteItemTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                deletingItem = false;
                deleteItemTarget = null;
            },
        });
    }

    function confirmComplete() {
        completing = true;
        router.post(
            `/inbound/${receipt.id}/complete`,
            { version: receipt.version },
            {
                preserveScroll: true,
                onFinish: () => {
                    completing = false;
                    completeOpen = false;
                },
            },
        );
    }

    function confirmCancel() {
        cancelling = true;
        router.post(
            `/inbound/${receipt.id}/cancel`,
            { version: receipt.version },
            {
                preserveScroll: true,
                onFinish: () => {
                    cancelling = false;
                    cancelOpen = false;
                },
            },
        );
    }

    $effect(() => {
        if (isDraft) {
            scanInputEl?.focus();
        }
    });
</script>

<Layout title={receipt.receipt_number} subtitle="Detail penerimaan barang &amp; rapid barcode scanner">
    <nav aria-label="breadcrumb">
        <ol class="breadcrumb">
            <li class="breadcrumb-item"><Link href="/inbound">Inbound</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{receipt.receipt_number}</li>
        </ol>
    </nav>

    <div class="card shadow-sm mb-4">
        <div class="card-body p-4">
            <div class="d-flex flex-wrap align-items-start justify-content-between gap-3">
                <div>
                    <div class="d-flex flex-wrap align-items-center gap-2 mb-1">
                        <h1 class="h3 mb-0"><code>{receipt.receipt_number}</code></h1>
                        <span class="badge text-bg-{statusBadge[receipt.status] ?? 'secondary'}">{receipt.status}</span>
                    </div>
                    <div class="text-body-secondary small">
                        Supplier: <strong>{receipt.supplier?.name ?? '-'}</strong> ·
                        Lokasi Tujuan: <code>{receipt.location?.code ?? '-'}</code> ({receipt.location?.name ?? '-'})
                    </div>
                    {#if receipt.note}
                        <div class="text-body-secondary small mt-1">Catatan: {receipt.note}</div>
                    {/if}
                    {#if receipt.received_at}
                        <div class="text-body-secondary small mt-1">Selesai pada: {dateTime(receipt.received_at)}</div>
                    {/if}
                </div>

                {#if isDraft}
                    <div class="d-flex flex-wrap gap-2">
                        <button type="button" class="btn btn-outline-danger" onclick={() => (cancelOpen = true)}>
                            <i class="fa-solid fa-ban me-1" aria-hidden="true"></i>Batalkan
                        </button>
                        <button type="button" class="btn btn-success" disabled={totalReceived <= 0} onclick={() => (completeOpen = true)}>
                            <i class="fa-solid fa-check-double me-1" aria-hidden="true"></i>Selesaikan &amp; Masuk Stok
                        </button>
                    </div>
                {/if}
            </div>
        </div>
    </div>

    {#if isDraft}
        <div class="card shadow-sm border-primary mb-4">
            <div class="card-header bg-primary-subtle d-flex flex-wrap align-items-center justify-content-between gap-2">
                <h2 class="h6 mb-0 fw-semibold">
                    <i class="fa-solid fa-barcode text-primary me-2" aria-hidden="true"></i>Rapid Barcode Scan
                </h2>
                <div class="form-check form-switch mb-0">
                    <input id="sound-toggle" type="checkbox" class="form-check-input" bind:checked={soundEnabled} />
                    <label for="sound-toggle" class="form-check-label small">Bunyi &amp; Getar</label>
                </div>
            </div>
            <div class="card-body">
                <form class="row g-2 align-items-end" onsubmit={handleScan}>
                    <div class="col-12 col-md">
                        <label for="rapid-code" class="form-label small text-body-secondary mb-1">
                            Scan barcode satuan / dus (auto-kali isi kemasan) lalu tekan Enter
                        </label>
                        <div class="input-group">
                            <span class="input-group-text"><i class="fa-solid fa-qrcode" aria-hidden="true"></i></span>
                            <input
                                bind:this={scanInputEl}
                                id="rapid-code"
                                type="text"
                                class="form-control form-control-lg"
                                placeholder="mis. 8991001000001 atau CTN-KAOS-001"
                                bind:value={scanCode}
                                autocomplete="off"
                            />
                        </div>
                    </div>
                    <div class="col-5 col-md-2">
                        <label for="rapid-mult" class="form-label small text-body-secondary mb-1">Pengali</label>
                        <input id="rapid-mult" type="number" min="1" step="1" class="form-control form-control-lg" bind:value={scanMultiplier} />
                    </div>
                    <div class="col-7 col-md-auto">
                        <button type="submit" class="btn btn-primary btn-lg w-100" disabled={scanning}>
                            <i class="fa-solid {scanning ? 'fa-spinner fa-spin' : 'fa-plus'} me-1" aria-hidden="true"></i>Scan
                        </button>
                    </div>
                </form>

                {#if scanFeedback}
                    <div class="alert {scanFeedback.ok ? 'alert-success' : 'alert-danger'} d-flex align-items-center py-2 mt-3 mb-0" role="status">
                        <i class="fa-solid {scanFeedback.ok ? 'fa-circle-check' : 'fa-triangle-exclamation'} me-2" aria-hidden="true"></i>
                        <span>{scanFeedback.text}</span>
                    </div>
                {/if}
            </div>
        </div>
    {/if}

    <div class="row g-4">
        <div class="col-lg-8">
            <div class="card shadow-sm">
                <div class="card-header bg-body d-flex justify-content-between align-items-center">
                    <h2 class="h6 mb-0">Daftar Item ({items.length} SKU)</h2>
                    <small class="text-body-secondary">Total Diterima: <strong>{totalReceived}</strong> pcs (Target: {totalExpected})</small>
                </div>

                {#if items.length === 0}
                    <div class="card-body text-center py-4 text-body-secondary small">
                        Belum ada item. Scan barcode di atas atau tambah item secara manual di bawah.
                    </div>
                {:else}
                    <div class="table-responsive">
                        <table class="table table-hover mb-0">
                            <thead class="table-light">
                                <tr>
                                    <th scope="col">Produk</th>
                                    <th scope="col" class="text-end">Target</th>
                                    <th scope="col" class="text-end">Diterima</th>
                                    <th scope="col">Barcode Terakhir</th>
                                    {#if isDraft}<th scope="col" class="text-end">Aksi</th>{/if}
                                </tr>
                            </thead>
                            <tbody>
                                {#each items as item (item.id)}
                                    <tr>
                                        <td>
                                            {#if item.product}
                                                <Link href="/products/{item.product.id}" class="fw-medium text-decoration-none">{item.product.name}</Link>
                                                <div><code class="small">{item.product.sku}</code></div>
                                            {:else}
                                                <span>Produk #{item.product_id}</span>
                                            {/if}
                                        </td>
                                        <td class="text-end text-body-secondary">{item.expected_qty}</td>
                                        <td class="text-end fw-semibold">{item.received_qty}</td>
                                        <td><code class="small">{item.last_scanned_code || '-'}</code></td>
                                        {#if isDraft}
                                            <td class="text-end">
                                                <button
                                                    type="button"
                                                    class="btn btn-sm btn-outline-danger btn-icon"
                                                    aria-label="Hapus item"
                                                    onclick={() => (deleteItemTarget = item)}
                                                >
                                                    <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                                </button>
                                            </td>
                                        {/if}
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                {/if}

                {#if isDraft}
                    <div class="card-footer bg-body">
                        <form class="row g-2 align-items-end" onsubmit={submitItem}>
                            <div class="col-12 col-md-5">
                                <label for="manual-prod" class="form-label small mb-1">Tambah / Set Item Manual</label>
                                <select id="manual-prod" class="form-select form-select-sm" bind:value={itemForm.product_id}>
                                    {#each products as p (p.id)}
                                        <option value={String(p.id)}>{p.name} ({p.sku})</option>
                                    {/each}
                                </select>
                            </div>
                            <div class="col-4 col-md-2">
                                <label for="manual-exp" class="form-label small mb-1">Target</label>
                                <input id="manual-exp" type="number" min="0" class="form-control form-control-sm" bind:value={itemForm.expected_qty} />
                            </div>
                            <div class="col-4 col-md-2">
                                <label for="manual-rcv" class="form-label small mb-1">Diterima</label>
                                <input id="manual-rcv" type="number" min="0" class="form-control form-control-sm" bind:value={itemForm.received_qty} />
                            </div>
                            <div class="col-4 col-md-3">
                                <button type="submit" class="btn btn-sm btn-outline-primary w-100" disabled={itemForm.processing}>
                                    Simpan Item
                                </button>
                            </div>
                        </form>
                    </div>
                {/if}
            </div>
        </div>

        <div class="col-lg-4">
            <div class="card shadow-sm">
                <div class="card-header bg-body">
                    <h2 class="h6 mb-0">
                        <i class="fa-solid fa-clock-rotate-left text-primary me-1" aria-hidden="true"></i>Log Scan Terbaru
                    </h2>
                </div>
                {#if scans.length === 0}
                    <div class="card-body text-center py-4 text-body-secondary small">Belum ada aktivitas scan.</div>
                {:else}
                    <ul class="list-group list-group-flush">
                        {#each scans as sc (sc.id)}
                            <li class="list-group-item d-flex justify-content-between align-items-start gap-2">
                                <div>
                                    <div class="small fw-medium">{sc.product?.name ?? `Produk #${sc.product_id}`}</div>
                                    <code class="small">{sc.barcode_code}</code>
                                    <div class="text-body-secondary" style="font-size: 0.72rem;">{dateTime(sc.created_at)}</div>
                                </div>
                                <span class="badge text-bg-success">+{sc.qty_added}</span>
                            </li>
                        {/each}
                    </ul>
                {/if}
            </div>
        </div>
    </div>
</Layout>

<ConfirmModal
    open={completeOpen}
    loading={completing}
    title="Selesaikan penerimaan?"
    confirmLabel="Ya, masuk stok"
    loadingLabel="Memproses..."
    oncancel={() => (completeOpen = false)}
    onconfirm={confirmComplete}
>
    Total <strong>{totalReceived} pcs</strong> dari <strong>{items.length} SKU</strong> akan ditambahkan ke saldo rak <code>{receipt.location?.code}</code>.
</ConfirmModal>

<ConfirmModal
    open={cancelOpen}
    loading={cancelling}
    title="Batalkan dokumen?"
    confirmLabel="Ya, batalkan"
    loadingLabel="Membatalkan..."
    oncancel={() => (cancelOpen = false)}
    onconfirm={confirmCancel}
>
    Dokumen <code>{receipt.receipt_number}</code> akan dibatalkan dan tidak menambah stok gudang.
</ConfirmModal>

<ConfirmModal
    open={!!deleteItemTarget}
    loading={deletingItem}
    title="Hapus item dari dokumen?"
    confirmLabel="Ya, hapus"
    loadingLabel="Menghapus..."
    oncancel={() => (deleteItemTarget = null)}
    onconfirm={confirmDeleteItem}
>
    Item <strong>{deleteItemTarget?.product?.name ?? ''}</strong> akan dihapus dari daftar penerimaan ini.
</ConfirmModal>
