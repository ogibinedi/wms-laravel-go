<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { product } = $props();

    const editing = $derived(!!product);

    const form = useForm(() => ({
        name: product?.name ?? '',
        sku: product?.sku ?? '',
        price: product?.price ?? 0,
        stock: product?.stock ?? 0,
        description: product?.description ?? '',
    }));

    function submit(event) {
        event.preventDefault();
        if (editing) form.put(`/products/${product.id}`);
        else form.post('/products');
    }
</script>

{#snippet field(name, label, type = 'text', attrs = {})}
    <label for={name} class="form-label">{label}</label>
    <input id={name} {type} class="form-control" class:is-invalid={form.errors[name]} bind:value={form[name]} aria-describedby={form.errors[name] ? `${name}-error` : undefined} {...attrs} />
    {#if form.errors[name]}
        <div id="{name}-error" class="invalid-feedback">{form.errors[name]}</div>
    {/if}
{/snippet}

<Layout title={editing ? `Ubah ${product.name}` : 'Tambah produk'}>
    <nav aria-label="breadcrumb">
        <ol class="breadcrumb">
            <li class="breadcrumb-item"><Link href="/products">Produk</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{editing ? 'Ubah' : 'Tambah'}</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-8">
            <div class="card shadow-sm">
                <div class="card-body p-4">
                    <h1 class="h4 mb-4">{editing ? 'Ubah produk' : 'Tambah produk'}</h1>

                    <form onsubmit={submit} novalidate>
                        <div class="row g-3">
                            <div class="col-md-8">
                                {@render field('name', 'Nama produk', 'text', { required: true, maxlength: 255 })}
                            </div>
                            <div class="col-md-4">
                                {@render field('sku', 'SKU', 'text', { required: true, maxlength: 64, placeholder: 'mis. KAOS-001' })}
                            </div>
                            <div class="col-md-6">
                                {@render field('price', 'Harga (Rp)', 'number', { min: 0, step: 1 })}
                            </div>
                            <div class="col-md-6">
                                {@render field('stock', 'Stok', 'number', { min: 0, step: 1 })}
                            </div>
                            <div class="col-12">
                                <label for="description" class="form-label">Deskripsi <span class="text-body-secondary">(opsional)</span></label>
                                <textarea id="description" rows="4" class="form-control" class:is-invalid={form.errors.description} bind:value={form.description} maxlength="2000"></textarea>
                                {#if form.errors.description}
                                    <div class="invalid-feedback">{form.errors.description}</div>
                                {/if}
                            </div>
                        </div>

                        <div class="d-flex justify-content-end gap-2 mt-4">
                            <Link href="/products" class="btn btn-outline-secondary">Batal</Link>
                            <button type="submit" class="btn btn-primary" disabled={form.processing}>
                                <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-floppy-disk'} me-1" aria-hidden="true"></i>
                                {editing ? 'Simpan perubahan' : 'Simpan produk'}
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>
</Layout>
