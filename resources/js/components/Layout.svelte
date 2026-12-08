<script>
    import { Link, page, router } from '@inertiajs/svelte';
    import BarcodeLookupModal from './BarcodeLookupModal.svelte';

    let { title = 'Dashboard', subtitle = '', children } = $props();

    let toast = $state(null);
    let errorToast = $state(null);
    let mobileNavOpen = $state(false);
    let scanOpen = $state(false);
    let globalSearch = $state('');

    const currentUrl = $derived(page.url ?? '');
    const authUser = $derived(page.props.auth?.user ?? null);
    const can = $derived(page.props.auth?.can ?? {});

    const allNavGroups = [
        {
            label: 'Discover',
            items: [
                {
                    href: '/dashboard',
                    label: 'Dashboard',
                    icon: 'fa-grip',
                    match: (u) => u === '/' || u.startsWith('/dashboard'),
                },
            ],
        },
        {
            label: 'Inventory',
            items: [
                {
                    href: '/products',
                    label: 'Produk & Katalog',
                    icon: 'fa-box',
                    match: (u) => u.startsWith('/products'),
                },
                {
                    href: '/inventory',
                    label: 'Stok Inventori',
                    icon: 'fa-warehouse',
                    match: (u) => u === '/inventory' || u.startsWith('/inventory?'),
                },
                {
                    href: '/inventory/movements',
                    label: 'Mutasi Stok',
                    icon: 'fa-clock-rotate-left',
                    match: (u) => u.startsWith('/inventory/movements'),
                },
                {
                    href: '/locations',
                    label: 'Lokasi Rak',
                    icon: 'fa-location-dot',
                    match: (u) => u.startsWith('/locations'),
                },
            ],
        },
        {
            label: 'Operations',
            items: [
                {
                    href: '/inbound',
                    label: 'Penerimaan (GRN)',
                    icon: 'fa-truck-ramp-box',
                    perm: 'manage_inbound',
                    match: (u) => u.startsWith('/inbound'),
                },
                {
                    href: '/outbound',
                    label: 'Outbound (Order)',
                    icon: 'fa-dolly',
                    perm: 'manage_outbound',
                    match: (u) => u.startsWith('/outbound'),
                },
                {
                    href: '/shipping',
                    label: 'Shipping & Resi',
                    icon: 'fa-truck-fast',
                    perm: 'manage_shipping',
                    match: (u) => u.startsWith('/shipping'),
                },
                {
                    href: '/couriers',
                    label: 'Kurir',
                    icon: 'fa-shipping-fast',
                    perm: 'manage_shipping',
                    match: (u) => u.startsWith('/couriers'),
                },
                {
                    href: '/suppliers',
                    label: 'Supplier',
                    icon: 'fa-building',
                    perm: 'manage_inbound',
                    match: (u) => u.startsWith('/suppliers'),
                },
            ],
        },
        {
            label: 'Administration',
            items: [
                {
                    href: '/users',
                    label: 'Manajemen User',
                    icon: 'fa-users-gear',
                    perm: 'manage_users',
                    match: (u) => u.startsWith('/users'),
                },
                {
                    href: '/security',
                    label: 'Keamanan & IP Block',
                    icon: 'fa-shield-halved',
                    perm: 'manage_users',
                    match: (u) => u.startsWith('/security'),
                },
                {
                    href: '/monitoring/errors',
                    label: 'Error & Log',
                    icon: 'fa-bug',
                    perm: 'manage_users',
                    match: (u) => u.startsWith('/monitoring'),
                },
            ],
        },
    ];

    const navGroups = $derived(
        allNavGroups
            .map((g) => ({
                ...g,
                items: g.items.filter((item) => !item.perm || Boolean(can[item.perm])),
            }))
            .filter((g) => g.items.length > 0),
    );

    function logout() {
        mobileNavOpen = false;
        router.post('/logout');
    }

    $effect(() => {
        const message = page.flash?.success;
        if (typeof message !== 'string') return;
        toast = message;
        const timer = setTimeout(() => (toast = null), 4000);
        return () => clearTimeout(timer);
    });

    $effect(() => {
        const message = page.flash?.error;
        if (typeof message !== 'string') return;
        errorToast = message;
        const timer = setTimeout(() => (errorToast = null), 5000);
        return () => clearTimeout(timer);
    });

    function submitGlobalSearch(event) {
        event.preventDefault();
        const term = globalSearch.trim();
        router.get('/products', term ? { search: term } : {}, { preserveScroll: true });
    }
</script>

<svelte:head>
    <title>{title ? `${title} · ` : ''}{page.props.name || 'WMS Gudang'}</title>
</svelte:head>

<div class="app-shell">
    {#if mobileNavOpen}
        <button
            type="button"
            class="sidebar-backdrop d-lg-none"
            tabindex="-1"
            aria-label="Tutup menu navigasi"
            onclick={() => (mobileNavOpen = false)}
        ></button>
    {/if}

    <aside class="app-sidebar" class:open={mobileNavOpen} aria-label="Navigasi utama">
        <div class="app-sidebar-brand d-flex align-items-center justify-content-between">
            <Link href="/dashboard" class="d-flex align-items-center gap-2 text-decoration-none text-white" onclick={() => (mobileNavOpen = false)}>
                <span class="app-brand-badge">
                    <i class="fa-solid fa-boxes-stacked" aria-hidden="true"></i>
                </span>
                <div>
                    <div class="fw-bold lh-sm" style="font-size: 0.96rem; letter-spacing: -0.01em;">
                        {page.props.name || 'Ventorie WMS'}
                    </div>
                    <div style="font-size: 0.68rem; color: #7e8691;">Warehouse Control</div>
                </div>
            </Link>
            <button
                type="button"
                class="btn btn-sm text-secondary d-lg-none border-0 p-1"
                aria-label="Tutup sidebar"
                onclick={() => (mobileNavOpen = false)}
            >
                <i class="fa-solid fa-xmark" aria-hidden="true"></i>
            </button>
        </div>

        <div class="app-sidebar-scroll">
            {#each navGroups as group (group.label)}
                <div class="mb-3">
                    <div class="app-nav-label">{group.label}</div>
                    {#each group.items as item (item.href)}
                        {@const active = item.match(currentUrl)}
                        <Link
                            href={item.href}
                            class="app-nav-link {active ? 'active' : ''}"
                            aria-current={active ? 'page' : undefined}
                            onclick={() => (mobileNavOpen = false)}
                        >
                            <i class="fa-solid {item.icon} app-nav-icon" aria-hidden="true"></i>
                            <span>{item.label}</span>
                        </Link>
                    {/each}
                </div>
            {/each}
        </div>

        <div class="app-sidebar-footer">
            {#if authUser}
                <div class="app-sidebar-pill">
                    <div class="d-flex align-items-center justify-content-between gap-2 mb-2">
                        <div class="overflow-hidden">
                            <div class="small fw-semibold text-white text-truncate">{authUser.name}</div>
                            <div class="text-truncate" style="font-size: 0.7rem; color: #8e959e;">{authUser.email}</div>
                        </div>
                        <span class="badge rounded-pill text-uppercase" style="background: rgba(200,238,68,0.18); color: #C8EE44; font-size: 0.65rem;">
                            {authUser.role}
                        </span>
                    </div>
                    <button
                        type="button"
                        class="btn btn-sm w-100 d-flex align-items-center justify-content-center gap-1"
                        style="background: #23262a; color: #e5e7eb; border: 1px solid #2e3338; font-size: 0.76rem;"
                        onclick={logout}
                    >
                        <i class="fa-solid fa-right-from-bracket" aria-hidden="true"></i>
                        <span>Keluar</span>
                    </button>
                </div>
            {:else}
                <div class="app-sidebar-pill">
                    <div class="d-flex align-items-center justify-content-between mb-1">
                        <span class="small fw-semibold text-white">Fase 6 · Auth Ready</span>
                        <span class="badge rounded-pill" style="background: rgba(200,238,68,0.18); color: #C8EE44; font-size: 0.65rem;">LIVE</span>
                    </div>
                    <div style="font-size: 0.72rem; color: #8e959e;">
                        Role-based access &amp; audit mutasi aktif.
                    </div>
                </div>
            {/if}
        </div>
    </aside>

    <div class="app-main">
        <header class="app-topbar">
            <div class="d-flex flex-wrap align-items-center justify-content-between gap-3">
                <div class="d-flex align-items-center gap-2">
                    <button
                        type="button"
                        class="btn btn-ghost btn-sm d-lg-none px-2 py-1"
                        aria-label="Buka menu navigasi"
                        onclick={() => (mobileNavOpen = true)}
                    >
                        <i class="fa-solid fa-bars" aria-hidden="true"></i>
                    </button>
                    <div>
                        <div class="fw-bold text-dark lh-sm" style="font-size: 1.05rem;">{title}</div>
                        {#if subtitle}
                            <div class="text-secondary" style="font-size: 0.76rem;">{subtitle}</div>
                        {/if}
                    </div>
                </div>

                <div class="d-flex align-items-center gap-2 flex-grow-1 flex-md-grow-0 justify-content-end">
                    <form onsubmit={submitGlobalSearch} class="app-search-box d-none d-sm-block">
                        <i class="fa-solid fa-magnifying-glass app-search-icon" aria-hidden="true"></i>
                        <input
                            type="search"
                            class="form-control form-control-sm app-search-input"
                            placeholder="Cari SKU / nama produk..."
                            bind:value={globalSearch}
                            aria-label="Pencarian cepat produk"
                        />
                    </form>

                    <Link
                        href="/inventory?low_stock=1"
                        class="btn btn-ghost btn-sm d-none d-md-inline-flex align-items-center gap-1 px-2.5"
                        title="Lihat stok menipis"
                    >
                        <i class="fa-solid fa-triangle-exclamation text-warning" aria-hidden="true"></i>
                        <span>Menipis</span>
                    </Link>

                    <button
                        type="button"
                        class="btn btn-lime btn-sm d-inline-flex align-items-center gap-1 px-3"
                        onclick={() => (scanOpen = true)}
                    >
                        <i class="fa-solid fa-barcode" aria-hidden="true"></i>
                        <span>Scan</span>
                    </button>
                </div>
            </div>
        </header>

        <main class="app-content">
            {#if toast}
                <div class="alert alert-success alert-dismissible d-flex align-items-center border-0 shadow-sm mb-3" style="border-radius: 12px;" role="status">
                    <i class="fa-solid fa-circle-check me-2" aria-hidden="true"></i>
                    <span>{toast}</span>
                    <button type="button" class="btn-close" aria-label="Tutup" onclick={() => (toast = null)}></button>
                </div>
            {/if}

            {#if errorToast}
                <div class="alert alert-danger alert-dismissible d-flex align-items-center border-0 shadow-sm mb-3" style="border-radius: 12px;" role="alert">
                    <i class="fa-solid fa-circle-exclamation me-2" aria-hidden="true"></i>
                    <span>{errorToast}</span>
                    <button type="button" class="btn-close" aria-label="Tutup" onclick={() => (errorToast = null)}></button>
                </div>
            {/if}

            {@render children()}
        </main>
    </div>
</div>

<BarcodeLookupModal open={scanOpen} onclose={() => (scanOpen = false)} />
