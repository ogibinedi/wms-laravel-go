<script>
    import { page, useForm } from '@inertiajs/svelte';

    const form = useForm(() => ({
        email: '',
        password: '',
        remember: false,
    }));

    let showPassword = $state(false);

    const demoAccounts = [
        { role: 'admin', label: 'Admin', email: 'admin@wms.test' },
        { role: 'inbound', label: 'Inbound', email: 'inbound@wms.test' },
        { role: 'picker', label: 'Picker', email: 'picker@wms.test' },
        { role: 'packer', label: 'Packer', email: 'packer@wms.test' },
        { role: 'shipping', label: 'Shipping', email: 'shipping@wms.test' },
    ];

    function fillDemo(email) {
        form.email = email;
        form.password = 'password';
        form.clearErrors();
    }

    function submit(event) {
        event.preventDefault();
        form.post('/login', {
            onFinish: () => form.reset('password'),
        });
    }
</script>

<svelte:head>
    <title>Masuk · {page.props.name || 'WMS Gudang'}</title>
</svelte:head>

<div class="min-vh-100 d-flex align-items-stretch" style="background-color: var(--v-canvas);">
    <!-- Left Obsidian Brand Panel -->
    <div
        class="d-none d-lg-flex flex-column justify-content-between p-5 text-white"
        style="width: 44%; background-color: #0b0d0e; border-right: 1px solid #1d2024;"
    >
        <div class="d-flex align-items-center gap-2">
            <span class="app-brand-badge">
                <i class="fa-solid fa-boxes-stacked" aria-hidden="true"></i>
            </span>
            <div>
                <div class="fw-bold lh-sm">{page.props.name || 'Ventorie WMS'}</div>
                <div style="font-size: 0.72rem; color: #8e959e;">Warehouse &amp; Shipping Execution</div>
            </div>
        </div>

        <div class="my-auto">
            <span class="v-pill mb-3" style="background: rgba(200,238,68,0.14); color: #C8EE44;">
                <i class="fa-solid fa-shield-halved" aria-hidden="true"></i>
                Role-Based Access &amp; Concurrency Safe
            </span>
            <h1 class="display-6 fw-bold text-white mb-3" style="letter-spacing: -0.02em;">
                Kontrol Penuh Operasional Gudang Hingga Pengiriman.
            </h1>
            <p class="mb-4" style="color: #8e959e; max-width: 420px;">
                Dari penerimaan GRN, stok multi-rak, reservasi anti-deadlock, rapid barcode picking &amp; packing, hingga cetak resi dan audit pelaku mutasi.
            </p>
            <div class="d-flex flex-column gap-2 small" style="color: #cbd5e1;">
                <div><i class="fa-solid fa-circle-check me-2" style="color: #C8EE44;" aria-hidden="true"></i>InnoDB Row-Lock &amp; Anti-Deadlock Sorting</div>
                <div><i class="fa-solid fa-circle-check me-2" style="color: #C8EE44;" aria-hidden="true"></i>Rapid Scan Idempotency (Inbound &amp; Outbound)</div>
                <div><i class="fa-solid fa-circle-check me-2" style="color: #C8EE44;" aria-hidden="true"></i>Audit Trail Pelaku Mutasi per Akun Staf</div>
            </div>
        </div>

        <div class="small" style="color: #6b7280;">
            Laravel for Go v0.2 · Svelte 5 · MariaDB 13
        </div>
    </div>

    <!-- Right Login Form Panel -->
    <div class="flex-fill d-flex align-items-center justify-content-center p-4 p-sm-5">
        <div class="w-100" style="max-width: 420px;">
            <div class="d-flex align-items-center gap-2 mb-4 d-lg-none">
                <span class="app-brand-badge">
                    <i class="fa-solid fa-boxes-stacked" aria-hidden="true"></i>
                </span>
                <div class="fw-bold">{page.props.name || 'Ventorie WMS'}</div>
            </div>

            <div class="v-card p-4 p-sm-5">
                <h2 class="h4 fw-bold mb-1">Masuk ke Gudang</h2>
                <p class="text-secondary small mb-4">Gunakan akun staf gudang sesuai role operasional Anda.</p>

                <form onsubmit={submit} novalidate>
                    <div class="mb-3">
                        <label for="login-email" class="form-label small fw-semibold">Email</label>
                        <input
                            id="login-email"
                            type="email"
                            class="form-control"
                            class:is-invalid={form.errors.email}
                            placeholder="nama@wms.test"
                            bind:value={form.email}
                            required
                            autocomplete="email"
                        />
                        {#if form.errors.email}
                            <div class="invalid-feedback">{form.errors.email}</div>
                        {/if}
                    </div>

                    <div class="mb-3">
                        <label for="login-password" class="form-label small fw-semibold">Password</label>
                        <div class="input-group">
                            <input
                                id="login-password"
                                type={showPassword ? 'text' : 'password'}
                                class="form-control"
                                class:is-invalid={form.errors.password}
                                placeholder="Masukkan password"
                                bind:value={form.password}
                                required
                                autocomplete="current-password"
                            />
                            <button
                                type="button"
                                class="btn btn-ghost"
                                aria-label={showPassword ? 'Sembunyikan password' : 'Lihat password'}
                                onclick={() => (showPassword = !showPassword)}
                            >
                                <i class="fa-solid {showPassword ? 'fa-eye-slash' : 'fa-eye'}" aria-hidden="true"></i>
                            </button>
                            {#if form.errors.password}
                                <div class="invalid-feedback">{form.errors.password}</div>
                            {/if}
                        </div>
                    </div>

                    <div class="form-check mb-4">
                        <input id="login-remember" type="checkbox" class="form-check-input" bind:checked={form.remember} />
                        <label for="login-remember" class="form-check-label small text-secondary">Ingat sesi login saya</label>
                    </div>

                    <button type="submit" class="btn btn-obsidian w-100 py-2 fw-semibold" disabled={form.processing}>
                        <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-right-to-bracket'} me-2" aria-hidden="true"></i>
                        Masuk
                    </button>
                </form>

                <div class="pt-4 mt-4 border-top" style="border-color: var(--v-border) !important;">
                    <div class="small fw-semibold text-secondary mb-2">Akun Demo Cepat (password: <code>password</code>):</div>
                    <div class="d-flex flex-wrap gap-1">
                        {#each demoAccounts as acc (acc.email)}
                            <button
                                type="button"
                                class="btn btn-ghost btn-sm py-1 px-2"
                                style="font-size: 0.74rem;"
                                onclick={() => fillDemo(acc.email)}
                            >
                                {acc.label}
                            </button>
                        {/each}
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>
