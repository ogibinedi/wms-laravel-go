<script>
    import { Link, page, router, useForm } from '@inertiajs/svelte';
    import BarcodePrintModal from '../../components/BarcodePrintModal.svelte';
    import BarcodeSvg from '../../components/BarcodeSvg.svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import DeleteButton from '../../components/DeleteButton.svelte';
    import Layout from '../../components/Layout.svelte';
    import StockBadge from '../../components/StockBadge.svelte';
    import { dateTime, rupiah } from '../../lib/format.js';

    let { product } = $props();

    const barcodes = $derived(product.barcodes ?? []);
    const can = $derived(page.props.auth?.can ?? {});

    let printBarcode = $state(null);
    let deleteTarget = $state(null);
    let deletingBarcode = $state(false);
    let settingPrimaryId = $state(null);
    let deletingImage = $state(false);
    let imageInput = $state(null);

    const imageForm = useForm(() => ({
        image: null,
    }));

    function submitImage(event) {
        event.preventDefault();
        imageForm.post(`/products/${product.id}/image`, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                imageForm.reset();
                if (imageInput) imageInput.value = '';
            },
        });
    }

    function removeImage() {
        deletingImage = true;
        router.delete(`/products/${product.id}/image`, {
            preserveScroll: true,
            onFinish: () => (deletingImage = false),
        });
    }

    const barcodeForm = useForm(() => ({
        code: '',
        label: 'Satuan',
        pack_qty: 1,
        is_primary: false,
    }));

    function submitBarcode(event) {
        event.preventDefault();
        barcodeForm.post(`/products/${product.id}/barcodes`, {
            preserveScroll: true,
            onSuccess: () => barcodeForm.reset(),
        });
    }

    function fillFromSku() {
        barcodeForm.code = product.sku;
        barcodeForm.clearErrors('code');
    }

    function generateEan() {
        const prefix = '899';
        const prodPart = String(product.id).padStart(4, '0').slice(-4);
        const randPart = String(Math.floor(100000 + Math.random() * 900000));
        barcodeForm.code = `${prefix}${prodPart}${randPart}`;
        barcodeForm.clearErrors('code');
    }

    function setPrimary(barcode) {
        settingPrimaryId = barcode.id;
        router.patch(
            `/products/${product.id}/barcodes/${barcode.id}/primary`,
            {},
            {
                preserveScroll: true,
                onFinish: () => (settingPrimaryId = null),
            },
        );
    }

    function confirmDeleteBarcode() {
        if (!deleteTarget) return;
        deletingBarcode = true;
        router.delete(`/products/${product.id}/barcodes/${deleteTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                deletingBarcode = false;
                deleteTarget = null;
            },
        });
    }
</script>

<Layout title={product.name}>
    <nav aria-label="breadcrumb">
        <ol class="breadcrumb">
            <li class="breadcrumb-item"><Link href="/products">Produk</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{product.name}</li>
        </ol>
    </nav>

    <div class="card shadow-sm mb-4">
        <div class="card-body p-4">
            <div class="d-flex flex-wrap align-items-start justify-content-between gap-3 mb-4">
                <div>
                    <h1 class="h3 mb-1">{product.name}</h1>
                    <code>{product.sku}</code>
                </div>
                <div class="d-flex gap-2">
                    <Link href="/products/{product.id}/edit" class="btn btn-outline-secondary">
                        <i class="fa-solid fa-pen me-1" aria-hidden="true"></i>Ubah
                    </Link>
                    <DeleteButton {product} label="Hapus" />
                </div>
            </div>

            <div class="row g-4 align-items-start">
                <div class="col-12 col-md-4 col-lg-3">
                    <div class="border rounded-3 p-2 bg-light-subtle text-center">
                        {#if product.image_path}
                            <a href={`/products/${product.id}/image?v=${encodeURIComponent(product.updated_at || '')}`} target="_blank" rel="noopener">
                                <img
                                    src={`/products/${product.id}/image?v=${encodeURIComponent(product.updated_at || '')}`}
                                    alt={product.name}
                                    class="img-fluid rounded-2 w-100"
                                    style="max-height: 220px; object-fit: cover;"
                                />
                            </a>
                        {:else}
                            <div class="py-5 text-body-secondary">
                                <i class="fa-regular fa-image fa-2x mb-2" aria-hidden="true"></i>
                                <div class="small">Belum ada foto</div>
                            </div>
                        {/if}
                    </div>

                    {#if can.manage_catalog}
                        <form onsubmit={submitImage} class="mt-2 d-flex flex-column gap-2">
                            <input
                                bind:this={imageInput}
                                type="file"
                                accept="image/png,image/jpeg,image/webp,image/gif"
                                class="form-control form-control-sm"
                                class:is-invalid={imageForm.errors.image}
                                onchange={(e) => {
                                    imageForm.image = e.currentTarget.files?.[0] ?? null;
                                    imageForm.clearErrors('image');
                                }}
                                aria-label="Pilih foto produk"
                            />
                            {#if imageForm.errors.image}
                                <div class="invalid-feedback d-block">{imageForm.errors.image}</div>
                            {/if}
                            <div class="d-flex gap-2">
                                <button type="submit" class="btn btn-sm btn-primary flex-grow-1" disabled={imageForm.processing || !imageForm.image}>
                                    <i class="fa-solid fa-upload me-1" aria-hidden="true"></i>
                                    {imageForm.processing ? 'Mengunggah...' : product.image_path ? 'Ganti Foto' : 'Unggah Foto'}
                                </button>
                                {#if product.image_path}
                                    <button type="button" class="btn btn-sm btn-outline-danger" disabled={deletingImage} onclick={removeImage} title="Hapus Foto">
                                        <i class="fa-solid fa-trash-can" aria-hidden="true"></i>
                                    </button>
                                {/if}
                            </div>
                            <small class="text-body-secondary" style="font-size: 0.72rem;">JPG/PNG/WebP/GIF, maks 3 MB</small>
                        </form>
                    {/if}
                </div>

                <div class="col-12 col-md-8 col-lg-9">
                    <dl class="row mb-0">
                        <dt class="col-sm-3">Harga</dt>
                        <dd class="col-sm-9">{rupiah(product.price)}</dd>

                        <dt class="col-sm-3">Stok</dt>
                        <dd class="col-sm-9"><StockBadge stock={product.stock} /></dd>

                        <dt class="col-sm-3">Deskripsi</dt>
                        <dd class="col-sm-9" style="white-space: pre-line">{product.description || '-'}</dd>

                        <dt class="col-sm-3">Dibuat</dt>
                        <dd class="col-sm-9">{dateTime(product.created_at)}</dd>

                        <dt class="col-sm-3">Diperbarui</dt>
                        <dd class="col-sm-9 mb-0">{dateTime(product.updated_at)}</dd>
                    </dl>
                </div>
            </div>
        </div>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body d-flex flex-wrap align-items-center justify-content-between gap-2 py-3">
            <h2 class="h5 mb-0">
                <i class="fa-solid fa-barcode text-primary me-2" aria-hidden="true"></i>Barcode Produk
                <span class="badge text-bg-secondary ms-1">{barcodes.length}</span>
            </h2>
            <span class="small text-body-secondary">1 produk bisa punya beberapa barcode (satuan, dus, supplier)</span>
        </div>

        <div class="card-body p-4">
            {#if barcodes.length === 0}
                <div class="text-center py-4 text-body-secondary border rounded-3 mb-4">
                    <i class="fa-solid fa-barcode fa-2x mb-2" aria-hidden="true"></i>
                    <p class="mb-0 small">Belum ada barcode untuk produk ini. Tambahkan di bawah.</p>
                </div>
            {:else}
                <div class="row g-3 mb-4">
                    {#each barcodes as barcode (barcode.id)}
                        <div class="col-md-6">
                            <div class="border rounded-3 p-3 h-100 d-flex flex-column justify-content-between bg-light-subtle">
                                <div class="d-flex align-items-center justify-content-between gap-2 mb-2">
                                    <div class="d-flex flex-wrap align-items-center gap-1">
                                        <span class="fw-semibold small">{barcode.label}</span>
                                        <span class="badge text-bg-light border text-dark">{barcode.pack_qty} pcs</span>
                                        {#if barcode.is_primary}
                                            <span class="badge text-bg-primary">Utama</span>
                                        {/if}
                                    </div>
                                    <code class="small">{barcode.code}</code>
                                </div>

                                <div class="bg-white border rounded-2 p-2 text-center mb-3">
                                    <BarcodeSvg code={barcode.code} height={44} fontSize={12} />
                                </div>

                                <div class="d-flex flex-wrap justify-content-end gap-2">
                                    {#if !barcode.is_primary}
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-primary"
                                            disabled={settingPrimaryId === barcode.id}
                                            onclick={() => setPrimary(barcode)}
                                        >
                                            <i class="fa-solid {settingPrimaryId === barcode.id ? 'fa-spinner fa-spin' : 'fa-star'} me-1" aria-hidden="true"></i>Jadikan Utama
                                        </button>
                                    {/if}
                                    <button
                                        type="button"
                                        class="btn btn-sm btn-outline-secondary"
                                        onclick={() => (printBarcode = barcode)}
                                    >
                                        <i class="fa-solid fa-print me-1" aria-hidden="true"></i>Cetak
                                    </button>
                                    <button
                                        type="button"
                                        class="btn btn-sm btn-outline-danger btn-icon"
                                        aria-label="Hapus barcode {barcode.code}"
                                        onclick={() => (deleteTarget = barcode)}
                                    >
                                        <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                    </button>
                                </div>
                            </div>
                        </div>
                    {/each}
                </div>
            {/if}

            <div class="border-top pt-4">
                <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
                    <h3 class="h6 mb-0">Tambah Barcode</h3>
                    <div class="d-flex gap-2">
                        <button type="button" class="btn btn-sm btn-outline-secondary" onclick={fillFromSku}>
                            <i class="fa-solid fa-copy me-1" aria-hidden="true"></i>Isi dari SKU
                        </button>
                        <button type="button" class="btn btn-sm btn-outline-secondary" onclick={generateEan}>
                            <i class="fa-solid fa-wand-magic-sparkles me-1" aria-hidden="true"></i>Generate EAN
                        </button>
                    </div>
                </div>

                <form onsubmit={submitBarcode} novalidate>
                    <div class="row g-3">
                        <div class="col-md-5">
                            <label for="barcode-code" class="form-label">Kode Barcode</label>
                            <input
                                id="barcode-code"
                                type="text"
                                class="form-control"
                                class:is-invalid={barcodeForm.errors.code}
                                placeholder="mis. 8991001000011 atau CTN-KAOS-001"
                                bind:value={barcodeForm.code}
                                aria-describedby={barcodeForm.errors.code ? 'barcode-code-error' : undefined}
                                required
                            />
                            {#if barcodeForm.errors.code}
                                <div id="barcode-code-error" class="invalid-feedback">{barcodeForm.errors.code}</div>
                            {/if}
                        </div>
                        <div class="col-md-4">
                            <label for="barcode-label" class="form-label">Label Kemasan</label>
                            <input
                                id="barcode-label"
                                type="text"
                                class="form-control"
                                class:is-invalid={barcodeForm.errors.label}
                                placeholder="Satuan / Dus (12 pcs)"
                                bind:value={barcodeForm.label}
                                aria-describedby={barcodeForm.errors.label ? 'barcode-label-error' : undefined}
                            />
                            {#if barcodeForm.errors.label}
                                <div id="barcode-label-error" class="invalid-feedback">{barcodeForm.errors.label}</div>
                            {/if}
                        </div>
                        <div class="col-md-3">
                            <label for="barcode-pack-qty" class="form-label">Isi per Scan (pcs)</label>
                            <input
                                id="barcode-pack-qty"
                                type="number"
                                min="1"
                                step="1"
                                class="form-control"
                                class:is-invalid={barcodeForm.errors.pack_qty}
                                bind:value={barcodeForm.pack_qty}
                                aria-describedby={barcodeForm.errors.pack_qty ? 'barcode-pack-error' : undefined}
                            />
                            {#if barcodeForm.errors.pack_qty}
                                <div id="barcode-pack-error" class="invalid-feedback">{barcodeForm.errors.pack_qty}</div>
                            {/if}
                        </div>
                        <div class="col-12 d-flex flex-wrap align-items-center justify-content-between gap-2">
                            <div class="form-check">
                                <input id="barcode-primary" type="checkbox" class="form-check-input" bind:checked={barcodeForm.is_primary} />
                                <label for="barcode-primary" class="form-check-label">Jadikan barcode utama</label>
                            </div>
                            <button type="submit" class="btn btn-primary" disabled={barcodeForm.processing}>
                                <i class="fa-solid {barcodeForm.processing ? 'fa-spinner fa-spin' : 'fa-plus'} me-1" aria-hidden="true"></i>
                                Tambah Barcode
                            </button>
                        </div>
                    </div>
                </form>
            </div>
        </div>
    </div>
</Layout>

<BarcodePrintModal open={!!printBarcode} {product} barcode={printBarcode} onclose={() => (printBarcode = null)} />

<ConfirmModal
    open={!!deleteTarget}
    loading={deletingBarcode}
    title="Hapus barcode?"
    confirmLabel="Ya, hapus"
    loadingLabel="Menghapus..."
    oncancel={() => (deleteTarget = null)}
    onconfirm={confirmDeleteBarcode}
>
    {#if deleteTarget}
        Barcode <code>{deleteTarget.code}</code> ({deleteTarget.label}) akan dihapus dari produk ini.
    {/if}
</ConfirmModal>
