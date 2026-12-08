<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { suppliers = [], locations = [] } = $props();

    const defaultLocation = $derived(locations.find((l) => l.zone === 'RECEIVING') ?? locations[0]);

    const form = useForm(() => ({
        receipt_number: '',
        supplier_id: suppliers[0] ? String(suppliers[0].id) : '',
        location_id: defaultLocation ? String(defaultLocation.id) : '',
        note: '',
    }));

    function submit(event) {
        event.preventDefault();
        form
            .transform((data) => ({
                ...data,
                supplier_id: Number(data.supplier_id),
                location_id: Number(data.location_id),
            }))
            .post('/inbound');
    }
</script>

<Layout title="Buat Penerimaan (GRN)">
    <nav aria-label="breadcrumb">
        <ol class="breadcrumb">
            <li class="breadcrumb-item"><Link href="/inbound">Inbound</Link></li>
            <li class="breadcrumb-item active" aria-current="page">Buat GRN</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-7">
            <div class="card shadow-sm">
                <div class="card-body p-4">
                    <h1 class="h4 mb-4">Buat Dokumen Penerimaan (GRN)</h1>

                    <form onsubmit={submit} novalidate>
                        <div class="row g-3">
                            <div class="col-12">
                                <label for="receipt_number" class="form-label">No. GRN <span class="text-body-secondary">(kosongkan untuk otomatis)</span></label>
                                <input id="receipt_number" type="text" class="form-control" class:is-invalid={form.errors.receipt_number} placeholder="otomatis GRN-YYYYMMDD-XXXXXX" bind:value={form.receipt_number} />
                                {#if form.errors.receipt_number}<div class="invalid-feedback">{form.errors.receipt_number}</div>{/if}
                            </div>

                            <div class="col-md-6">
                                <label for="supplier_id" class="form-label">Supplier</label>
                                <select id="supplier_id" class="form-select" class:is-invalid={form.errors.supplier_id} bind:value={form.supplier_id} required>
                                    {#each suppliers as s (s.id)}
                                        <option value={String(s.id)}>{s.code} — {s.name}</option>
                                    {/each}
                                </select>
                                {#if form.errors.supplier_id}<div class="invalid-feedback">{form.errors.supplier_id}</div>{/if}
                            </div>

                            <div class="col-md-6">
                                <label for="location_id" class="form-label">Lokasi Tujuan Gudang</label>
                                <select id="location_id" class="form-select" class:is-invalid={form.errors.location_id} bind:value={form.location_id} required>
                                    {#each locations as loc (loc.id)}
                                        <option value={String(loc.id)}>{loc.code} — {loc.name} ({loc.zone})</option>
                                    {/each}
                                </select>
                                {#if form.errors.location_id}<div class="invalid-feedback">{form.errors.location_id}</div>{/if}
                            </div>

                            <div class="col-12">
                                <label for="note" class="form-label">Catatan / No. SJ Supplier <span class="text-body-secondary">(opsional)</span></label>
                                <input id="note" type="text" class="form-control" class:is-invalid={form.errors.note} placeholder="mis. SJ-2026-1208" bind:value={form.note} maxlength="255" />
                                {#if form.errors.note}<div class="invalid-feedback">{form.errors.note}</div>{/if}
                            </div>
                        </div>

                        <div class="d-flex justify-content-end gap-2 mt-4">
                            <Link href="/inbound" class="btn btn-outline-secondary">Batal</Link>
                            <button type="submit" class="btn btn-primary" disabled={form.processing}>
                                <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-arrow-right'} me-1" aria-hidden="true"></i>
                                Buat &amp; Mulai Scan
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>
</Layout>
