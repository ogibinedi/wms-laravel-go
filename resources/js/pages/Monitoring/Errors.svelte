<script>
    import { router } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { summary, errors, logFile = '', logLines = [], filters, runtime } = $props();

    let statusFilter = $derived(filters?.status ?? 'open');
    let levelFilter = $derived(filters?.level ?? '');
    let searchFilter = $derived(filters?.search ?? '');
    let busyId = $state(null);
    let clearing = $state(false);
    let flushing = $state(false);

    function applyFilters(event) {
        event?.preventDefault();
        const params = { status: statusFilter || 'open' };
        if (levelFilter) params.level = levelFilter;
        if (searchFilter) params.search = searchFilter;
        router.get('/monitoring/errors', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        statusFilter = 'open';
        levelFilter = '';
        searchFilter = '';
        router.get('/monitoring/errors', {}, { preserveState: true, replace: true });
    }

    function resolveError(id) {
        busyId = id;
        router.post(`/monitoring/errors/${id}/resolve`, {}, {
            preserveScroll: true,
            onFinish: () => (busyId = null),
        });
    }

    function clearResolved() {
        clearing = true;
        router.delete('/monitoring/errors/resolved', {
            preserveScroll: true,
            onFinish: () => (clearing = false),
        });
    }

    function flushCache() {
        flushing = true;
        router.post('/monitoring/cache/flush', {}, {
            preserveScroll: true,
            onFinish: () => (flushing = false),
        });
    }
</script>

<Layout title="Error Tracking &amp; Log Lokal" subtitle="Catatan error server 5xx, panic stack trace, file log harian, dan status cache">
    <!-- KPI & Runtime Cards -->
    <div class="row g-3 mb-3">
        <div class="col-12 col-md-4">
            <div class="v-kpi-card h-100">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <span class="small fw-semibold text-secondary">Error Aktif</span>
                    <span class="v-kpi-icon" style="background: var(--v-red-soft); color: var(--v-red-ink);">
                        <i class="fa-solid fa-bug" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="fs-3 fw-bold text-dark tabular-nums">{summary?.open_count ?? 0}</div>
                <div class="small text-secondary">
                    {summary?.last_24h_count ?? 0} terlihat dalam 24 jam terakhir
                </div>
            </div>
        </div>

        <div class="col-12 col-md-4">
            <div class="v-kpi-card h-100">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <span class="small fw-semibold text-secondary">Total Kejadian Aktif</span>
                    <span class="v-kpi-icon" style="background: var(--v-amber-soft); color: var(--v-amber-ink);">
                        <i class="fa-solid fa-repeat" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="fs-3 fw-bold text-dark tabular-nums">{summary?.total_occurrences ?? 0}</div>
                <div class="small text-secondary">Dikelompokkan berdasarkan fingerprint error</div>
            </div>
        </div>

        <div class="col-12 col-md-4">
            <div class="v-kpi-card h-100">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <span class="small fw-semibold text-secondary">Panic &amp; Runtime</span>
                    <span class="v-kpi-icon" style="background: var(--v-lime-soft); color: #4d6b00;">
                        <i class="fa-solid fa-microchip" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="d-flex align-items-center justify-content-between gap-2 mb-2">
                    <span class="fs-3 fw-bold text-dark tabular-nums">{summary?.panic_count ?? 0}</span>
                    <button
                        type="button"
                        class="btn btn-sm btn-ghost"
                        disabled={flushing}
                        onclick={flushCache}
                    >
                        <i class="fa-solid fa-broom me-1" aria-hidden="true"></i>Bersihkan Cache
                    </button>
                </div>
                <div class="d-flex flex-wrap gap-1">
                    <span class="v-pill v-pill-info">Cache: {runtime?.cache_store || 'memory'}</span>
                    <span class="v-pill v-pill-neutral">Log: {runtime?.log_channel || 'stderr'}</span>
                    <span class="v-pill v-pill-lime">Env: {runtime?.app_env || 'local'}</span>
                </div>
            </div>
        </div>
    </div>

    <!-- Error Logs Table -->
    <div class="v-card overflow-hidden mb-3">
        <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
            <form class="row g-2 align-items-center" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <input
                        type="search"
                        class="form-control form-control-sm"
                        placeholder="Cari pesan error, tipe Go, path, atau request ID..."
                        bind:value={searchFilter}
                        aria-label="Cari error"
                    />
                </div>
                <div class="col-auto">
                    <select class="form-select form-select-sm" bind:value={statusFilter} onchange={applyFilters} aria-label="Filter status">
                        <option value="open">Terbuka</option>
                        <option value="resolved">Selesai</option>
                        <option value="all">Semua</option>
                    </select>
                </div>
                <div class="col-auto">
                    <select class="form-select form-select-sm" bind:value={levelFilter} onchange={applyFilters} aria-label="Filter level">
                        <option value="">Semua Level</option>
                        <option value="error">Error</option>
                        <option value="panic">Panic</option>
                    </select>
                </div>
                <div class="col-auto d-flex gap-1">
                    <button type="submit" class="btn btn-ghost btn-sm">Filter</button>
                    {#if filters?.status !== 'open' || filters?.level || filters?.search}
                        <button type="button" class="btn btn-ghost btn-sm" onclick={resetFilters}>Reset</button>
                    {/if}
                    <button
                        type="button"
                        class="btn btn-outline-danger btn-sm"
                        disabled={clearing}
                        onclick={clearResolved}
                    >
                        Bersihkan yang Selesai
                    </button>
                </div>
            </form>
        </div>

        {#if !errors || errors.data.length === 0}
            <div class="p-5 text-center text-secondary small">
                Tidak ada error tercatat untuk filter ini.
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead>
                        <tr>
                            <th class="ps-3">Level</th>
                            <th>Error &amp; Stack</th>
                            <th>Endpoint / Sumber</th>
                            <th>Kejadian</th>
                            <th>Terakhir Terlihat</th>
                            <th class="text-end pe-3">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each errors.data as item (item.id)}
                            <tr>
                                <td class="ps-3 text-nowrap">
                                    {#if item.level === 'panic'}
                                        <span class="v-pill v-pill-danger">PANIC</span>
                                    {:else}
                                        <span class="v-pill v-pill-warning">ERROR</span>
                                    {/if}
                                    {#if item.resolved_at}
                                        <div class="mt-1">
                                            <span class="v-pill v-pill-success" style="font-size: 0.65rem;">Selesai</span>
                                        </div>
                                    {/if}
                                </td>
                                <td class="small" style="min-width: 280px;">
                                    <div class="font-monospace fw-semibold text-dark">{item.error_type}</div>
                                    <div class="text-secondary text-break">{item.message}</div>
                                    {#if item.stack_trace}
                                        <details class="mt-1">
                                            <summary class="small text-primary" style="cursor: pointer;">Lihat Stack Trace</summary>
                                            <pre class="mt-1 p-2 rounded bg-light border small text-dark mb-0" style="max-height: 220px; overflow: auto; font-size: 0.72rem;">{item.stack_trace}</pre>
                                        </details>
                                    {/if}
                                </td>
                                <td class="small">
                                    {#if item.path}
                                        <div class="font-monospace text-dark">{item.method || 'HTTP'} {item.path}</div>
                                    {:else}
                                        <div class="font-monospace text-dark">{item.source}</div>
                                    {/if}
                                    {#if item.request_id}
                                        <div class="font-monospace text-secondary" style="font-size: 0.72rem;">req: {item.request_id}</div>
                                    {/if}
                                    {#if item.ip_address}
                                        <div class="font-monospace text-secondary" style="font-size: 0.72rem;">ip: {item.ip_address}</div>
                                    {/if}
                                </td>
                                <td class="tabular-nums">
                                    <span class="v-pill v-pill-neutral">{item.occurrences}x</span>
                                </td>
                                <td class="small text-secondary text-nowrap">
                                    <div>{dateTime(item.last_seen_at)}</div>
                                    {#if item.resolved_at}
                                        <div style="font-size: 0.72rem;">Selesai: {dateTime(item.resolved_at)}</div>
                                    {/if}
                                </td>
                                <td class="text-end pe-3 text-nowrap">
                                    {#if !item.resolved_at}
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-success"
                                            disabled={busyId === item.id}
                                            onclick={() => resolveError(item.id)}
                                        >
                                            Tandai Selesai
                                        </button>
                                    {:else}
                                        <span class="small text-secondary">{item.resolver?.name || 'Resolved'}</span>
                                    {/if}
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>

            {#if errors.links?.length > 3}
                <div class="p-3 border-top d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                    <small class="text-secondary">Menampilkan {errors.from ?? 0}–{errors.to ?? 0} dari {errors.total} error</small>
                    <Pagination links={errors.links} />
                </div>
            {/if}
        {/if}
    </div>

    <!-- Daily Log File Tail -->
    <div class="v-card overflow-hidden">
        <div class="p-3 border-bottom d-flex flex-wrap justify-content-between align-items-center gap-2" style="border-color: var(--v-border) !important;">
            <div>
                <h2 class="h6 fw-bold mb-0">Log Harian Lokal</h2>
                <small class="text-secondary">
                    {logFile ? `File aktif terbaru: storage/logs/${logFile}` : 'Direktori storage/logs/'}
                </small>
            </div>
            <span class="v-pill v-pill-neutral">{logLines.length} baris terbaru</span>
        </div>
        {#if !logLines || logLines.length === 0}
            <div class="p-4 text-center text-secondary small">
                Belum ada file log harian (<code>laravel-YYYY-MM-DD.log</code>) di <code>storage/logs/</code>. Pastikan <code>LOG_CHANNEL=stderr,daily</code> aktif.
            </div>
        {:else}
            <pre class="p-3 mb-0 bg-dark text-light font-monospace" style="max-height: 320px; overflow: auto; font-size: 0.74rem; line-height: 1.45;">{logLines.join('\n')}</pre>
        {/if}
    </div>
</Layout>
