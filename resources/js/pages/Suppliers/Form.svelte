<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { supplier } = $props();

    const editing = $derived(!!supplier);

    const form = useForm(() => ({
        code: supplier?.code ?? '',
        name: supplier?.name ?? '',
        phone: supplier?.phone ?? '',
        email: supplier?.email ?? '',
        address: supplier?.address ?? '',
    }));

    function submit(event) {
        event.preventDefault();
        if (editing) form.put(`/suppliers/${supplier.id}`);
        else form.post('/suppliers');
    }
</script>

<Layout title={editing ? `Ubah ${supplier.name}` : 'Tambah Supplier'}>
    <nav aria-label="breadcrumb">
        <ol class="breadcrumb">
            <li class="breadcrumb-item"><Link href="/suppliers">Supplier</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{editing ? 'Ubah' : 'Tambah'}</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-8">
            <div class="card shadow-sm">
                <div class="card-body p-4">
                    <h1 class="h4 mb-4">{editing ? 'Ubah supplier' : 'Tambah supplier'}</h1>

                    <form onsubmit={submit} novalidate>
                        <div class="row g-3">
                            <div class="col-md-4">
                                <label for="code" class="form-label">Kode</label>
                                <input id="code" type="text" class="form-control" class:is-invalid={form.errors.code} placeholder="mis. SUP-004" bind:value={form.code} required />
                                {#if form.errors.code}<div class="invalid-feedback">{form.errors.code}</div>{/if}
                            </div>
                            <div class="col-md-8">
                                <label for="name" class="form-label">Nama Supplier</label>
                                <input id="name" type="text" class="form-control" class:is-invalid={form.errors.name} bind:value={form.name} required />
                                {#if form.errors.name}<div class="invalid-feedback">{form.errors.name}</div>{/if}
                            </div>
                            <div class="col-md-6">
                                <label for="phone" class="form-label">Telepon <span class="text-body-secondary">(opsional)</span></label>
                                <input id="phone" type="text" class="form-control" class:is-invalid={form.errors.phone} bind:value={form.phone} />
                                {#if form.errors.phone}<div class="invalid-feedback">{form.errors.phone}</div>{/if}
                            </div>
                            <div class="col-md-6">
                                <label for="email" class="form-label">Email <span class="text-body-secondary">(opsional)</span></label>
                                <input id="email" type="email" class="form-control" class:is-invalid={form.errors.email} bind:value={form.email} />
                                {#if form.errors.email}<div class="invalid-feedback">{form.errors.email}</div>{/if}
                            </div>
                            <div class="col-12">
                                <label for="address" class="form-label">Alamat <span class="text-body-secondary">(opsional)</span></label>
                                <textarea id="address" rows="3" class="form-control" class:is-invalid={form.errors.address} bind:value={form.address} maxlength="255"></textarea>
                                {#if form.errors.address}<div class="invalid-feedback">{form.errors.address}</div>{/if}
                            </div>
                        </div>

                        <div class="d-flex justify-content-end gap-2 mt-4">
                            <Link href="/suppliers" class="btn btn-outline-secondary">Batal</Link>
                            <button type="submit" class="btn btn-primary" disabled={form.processing}>
                                <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-floppy-disk'} me-1" aria-hidden="true"></i>
                                {editing ? 'Simpan perubahan' : 'Simpan supplier'}
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>
</Layout>
