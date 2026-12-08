<script>
    import { router, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { blocks = [], events, eventTypes = [], filters } = $props();

    let eventTypeFilter = $derived(filters?.event_type ?? '');
    let ipFilter = $derived(filters?.ip ?? '');
    let unblockingId = $state(null);

    const form = useForm(() => ({
        ip_address: '',
        reason: '',
        duration_minutes: 60,
    }));

    const eventBadgeMap = {
        WAF_SQLI: { cls: 'v-pill-danger', label: 'WAF SQLi' },
        WAF_XSS: { cls: 'v-pill-danger', label: 'WAF XSS' },
        WAF_TRAVERSAL: { cls: 'v-pill-danger', label: 'WAF Traversal' },
        WAF_PROBE: { cls: 'v-pill-warning', label: 'WAF Probe' },
        AUTO_BAN: { cls: 'v-pill-danger', label: 'Auto-Ban' },
        IP_BLOCKED: { cls: 'v-pill-neutral', label: 'IP Blocked' },
        LOGIN_FAILED: { cls: 'v-pill-warning', label: 'Login Failed' },
        LOGIN_THROTTLED: { cls: 'v-pill-danger', label: 'Login Throttled' },
        RBAC_DENIED: { cls: 'v-pill-info', label: 'RBAC Denied' },
        BODY_TOO_LARGE: { cls: 'v-pill-warning', label: 'Body Limit' },
    };

    function submitBlock(event) {
        event.preventDefault();
        form
            .transform((data) => ({
                ...data,
                duration_minutes: Number(data.duration_minutes) || 0,
            }))
            .post('/security/block-ip', {
                preserveScroll: true,
                onSuccess: () => form.reset(),
            });
    }

    function unblock(id) {
        unblockingId = id;
        router.delete(`/security/block-ip/${id}`, {
            preserveScroll: true,
            onFinish: () => (unblockingId = null),
        });
    }

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (eventTypeFilter) params.event_type = eventTypeFilter;
        if (ipFilter) params.ip = ipFilter;
        router.get('/security', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        eventTypeFilter = '';
        ipFilter = '';
        router.get('/security', {}, { preserveState: true, replace: true });
    }
</script>

<Layout title="Pusat Keamanan &amp; IP Block" subtitle="WAF anti SQLi/XSS/Traversal, auto-ban brute-force, rate limit &amp; log insiden">
    <!-- Hardening Status Cards -->
    <div class="row g-3 mb-3">
        <div class="col-12 col-md-4">
            <div class="v-kpi-card h-100">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <span class="small fw-semibold text-secondary">IP Diblokir Saat Ini</span>
                    <span class="v-kpi-icon" style="background: var(--v-red-soft); color: var(--v-red-ink);">
                        <i class="fa-solid fa-ban" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="fs-3 fw-bold text-dark tabular-nums">{blocks.length}</div>
                <div class="small text-secondary">Manual admin &amp; auto-ban pelanggar</div>
            </div>
        </div>

        <div class="col-12 col-md-4">
            <div class="v-kpi-card h-100">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <span class="small fw-semibold text-secondary">Total Insiden Tercatat</span>
                    <span class="v-kpi-icon" style="background: var(--v-amber-soft); color: var(--v-amber-ink);">
                        <i class="fa-solid fa-triangle-exclamation" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="fs-3 fw-bold text-dark tabular-nums">{events?.total ?? 0}</div>
                <div class="small text-secondary">Serangan WAF, login gagal &amp; throttling</div>
            </div>
        </div>

        <div class="col-12 col-md-4">
            <div class="v-kpi-card h-100">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <span class="small fw-semibold text-secondary">Lapisan Proteksi Aktif</span>
                    <span class="v-kpi-icon" style="background: var(--v-lime-soft); color: #4d6b00;">
                        <i class="fa-solid fa-shield-halved" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="d-flex flex-wrap gap-1 mt-1">
                    <span class="v-pill v-pill-lime">WAF SQLi/XSS</span>
                    <span class="v-pill v-pill-success">CSP Strict</span>
                    <span class="v-pill v-pill-info">CSRF + Rate Limit</span>
                    <span class="v-pill v-pill-neutral">1 MB Body Cap</span>
                </div>
            </div>
        </div>
    </div>

    <div class="row g-3">
        <!-- Manual Block IP & Active Bans -->
        <div class="col-12 col-xl-5">
            <div class="v-card p-3 mb-3">
                <h2 class="h6 fw-bold mb-3">Blokir IP Manual</h2>
                <form onsubmit={submitBlock} class="row g-2" novalidate>
                    <div class="col-md-7">
                        <label for="blk-ip" class="form-label small fw-semibold mb-1">Alamat IP (IPv4 / IPv6)</label>
                        <input
                            id="blk-ip"
                            type="text"
                            class="form-control form-control-sm font-monospace"
                            class:is-invalid={form.errors.ip_address}
                            placeholder="mis. 203.0.113.45"
                            bind:value={form.ip_address}
                            required
                        />
                        {#if form.errors.ip_address}<div class="invalid-feedback">{form.errors.ip_address}</div>{/if}
                    </div>
                    <div class="col-md-5">
                        <label for="blk-dur" class="form-label small fw-semibold mb-1">Durasi (menit, 0=permanen)</label>
                        <input
                            id="blk-dur"
                            type="number"
                            min="0"
                            class="form-control form-control-sm tabular-nums"
                            class:is-invalid={form.errors.duration_minutes}
                            bind:value={form.duration_minutes}
                        />
                    </div>
                    <div class="col-12">
                        <label for="blk-reason" class="form-label small fw-semibold mb-1">Alasan Blokir</label>
                        <input
                            id="blk-reason"
                            type="text"
                            class="form-control form-control-sm"
                            class:is-invalid={form.errors.reason}
                            placeholder="mis. Flood request / scanner berbahaya"
                            bind:value={form.reason}
                            required
                        />
                        {#if form.errors.reason}<div class="invalid-feedback">{form.errors.reason}</div>{/if}
                    </div>
                    <div class="col-12 d-flex justify-content-end pt-1">
                        <button type="submit" class="btn btn-obsidian btn-sm px-3" disabled={form.processing}>
                            <i class="fa-solid fa-ban me-1" aria-hidden="true"></i>Blokir IP
                        </button>
                    </div>
                </form>
            </div>

            <div class="v-card overflow-hidden">
                <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
                    <h2 class="h6 fw-bold mb-0">Daftar IP Diblokir ({blocks.length})</h2>
                </div>
                {#if blocks.length === 0}
                    <div class="p-4 text-center text-secondary small">Belum ada IP yang diblokir.</div>
                {:else}
                    <div class="table-responsive">
                        <table class="table table-hover mb-0">
                            <thead>
                                <tr>
                                    <th class="ps-3">IP &amp; Sumber</th>
                                    <th>Alasan / Expire</th>
                                    <th class="text-end pe-3">Aksi</th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each blocks as blk (blk.id)}
                                    <tr>
                                        <td class="ps-3">
                                            <div class="font-monospace fw-semibold small text-dark">{blk.ip_address}</div>
                                            <span class="v-pill {blk.source === 'auto' ? 'v-pill-danger' : 'v-pill-neutral'}" style="font-size: 0.65rem;">
                                                {blk.source} · {blk.hit_count}x
                                            </span>
                                        </td>
                                        <td class="small">
                                            <div class="text-dark">{blk.reason}</div>
                                            <div class="text-secondary" style="font-size: 0.72rem;">
                                                {blk.expires_at ? `Sampai ${dateTime(blk.expires_at)}` : 'Permanen'}
                                            </div>
                                        </td>
                                        <td class="text-end pe-3">
                                            <button
                                                type="button"
                                                class="btn btn-sm btn-outline-success"
                                                disabled={unblockingId === blk.id}
                                                onclick={() => unblock(blk.id)}
                                            >
                                                Cabut
                                            </button>
                                        </td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                {/if}
            </div>
        </div>

        <!-- Security Events Table -->
        <div class="col-12 col-xl-7">
            <div class="v-card overflow-hidden">
                <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
                    <form class="row g-2 align-items-center" onsubmit={applyFilters}>
                        <div class="col-12 col-md">
                            <input
                                type="search"
                                class="form-control form-control-sm"
                                placeholder="Filter alamat IP..."
                                bind:value={ipFilter}
                                aria-label="Filter alamat IP"
                            />
                        </div>
                        <div class="col-auto">
                            <select class="form-select form-select-sm" bind:value={eventTypeFilter} onchange={applyFilters} aria-label="Filter jenis event">
                                <option value="">Semua jenis insiden</option>
                                {#each eventTypes as t (t)}
                                    <option value={t}>{eventBadgeMap[t]?.label ?? t}</option>
                                {/each}
                            </select>
                        </div>
                        <div class="col-auto d-flex gap-1">
                            <button type="submit" class="btn btn-ghost btn-sm">Filter</button>
                            {#if filters?.event_type || filters?.ip}
                                <button type="button" class="btn btn-ghost btn-sm" onclick={resetFilters}>Reset</button>
                            {/if}
                        </div>
                    </form>
                </div>

                {#if !events || events.data.length === 0}
                    <div class="p-5 text-center text-secondary small">Belum ada log insiden keamanan tercatat.</div>
                {:else}
                    <div class="table-responsive">
                        <table class="table table-hover mb-0">
                            <thead>
                                <tr>
                                    <th class="ps-3">Waktu</th>
                                    <th>Jenis</th>
                                    <th>IP &amp; Path</th>
                                    <th class="pe-3">Detail</th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each events.data as ev (ev.id)}
                                    {@const badge = eventBadgeMap[ev.event_type] ?? { cls: 'v-pill-neutral', label: ev.event_type }}
                                    <tr>
                                        <td class="ps-3 small text-secondary text-nowrap">{dateTime(ev.created_at)}</td>
                                        <td><span class="v-pill {badge.cls}">{badge.label}</span></td>
                                        <td class="small">
                                            <div class="font-monospace fw-semibold text-dark">{ev.ip_address}</div>
                                            <div class="font-monospace text-secondary" style="font-size: 0.72rem;">
                                                {ev.method} {ev.path}
                                            </div>
                                        </td>
                                        <td class="pe-3 small text-secondary">{ev.detail || '-'}</td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>

                    {#if events.links?.length > 3}
                        <div class="p-3 border-top d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                            <small class="text-secondary">Menampilkan {events.from ?? 0}–{events.to ?? 0} dari {events.total} event</small>
                            <Pagination links={events.links} />
                        </div>
                    {/if}
                {/if}
            </div>
        </div>
    </div>
</Layout>
