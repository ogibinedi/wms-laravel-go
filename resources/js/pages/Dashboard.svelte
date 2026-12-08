<script>
    import { Link } from '@inertiajs/svelte';
    import Layout from '../components/Layout.svelte';
    import StockBadge from '../components/StockBadge.svelte';
    import { rupiah, dateTime } from '../lib/format.js';

    let { overview } = $props();

    const kpis = $derived(overview?.kpis ?? {});
    const zoneStats = $derived(overview?.zoneStats ?? []);
    const dailyActivity = $derived(overview?.dailyActivity ?? []);
    const stockTiers = $derived(overview?.stockTiers ?? []);
    const upcomingGrns = $derived(overview?.upcomingGrns ?? []);
    const rackTraffic = $derived(overview?.rackTraffic ?? []);
    const recentMovements = $derived(overview?.recentMovements ?? []);
    const recentProducts = $derived(overview?.recentProducts ?? []);

    const zoneColors = ['#9CC914', '#111315', '#3B82F6', '#F59E0B', '#8B5CF6', '#10B981'];

    // Donut SVG geometry (radius 54, circumference ~339.29)
    const donutRadius = 52;
    const donutCirc = 2 * Math.PI * donutRadius;

    const totalZoneUnits = $derived(
        zoneStats.reduce((sum, z) => sum + (z.total_units || 0), 0),
    );

    const donutSegments = $derived.by(() => {
        if (totalZoneUnits <= 0) return [];
        let offset = 0;
        return zoneStats.map((z, idx) => {
            const share = (z.total_units || 0) / totalZoneUnits;
            const len = share * donutCirc;
            const seg = {
                ...z,
                color: zoneColors[idx % zoneColors.length],
                dasharray: `${len} ${donutCirc - len}`,
                dashoffset: -offset,
            };
            offset += len;
            return seg;
        });
    });

    // Area chart geometry (viewBox 0 0 360 155)
    const chartW = 360;
    const chartH = 148;
    const padX = 18;
    const padTop = 26;
    const padBottom = 16;

    const maxActivity = $derived(
        Math.max(10, ...dailyActivity.map((d) => d.total || 0)),
    );

    const chartPoints = $derived.by(() => {
        const count = dailyActivity.length;
        if (count === 0) return [];
        const usableW = chartW - padX * 2;
        const usableH = chartH - padTop - padBottom;
        return dailyActivity.map((d, i) => {
            const x = count === 1 ? chartW / 2 : padX + (i / (count - 1)) * usableW;
            const y = padTop + usableH - ((d.total || 0) / maxActivity) * usableH;
            return { ...d, x, y, index: i };
        });
    });

    const linePath = $derived.by(() => {
        if (chartPoints.length === 0) return '';
        if (chartPoints.length === 1) {
            return `M ${chartPoints[0].x} ${chartPoints[0].y}`;
        }
        return chartPoints.reduce((path, pt, i, arr) => {
            if (i === 0) return `M ${pt.x.toFixed(1)} ${pt.y.toFixed(1)}`;
            const prev = arr[i - 1];
            const cx = ((prev.x + pt.x) / 2).toFixed(1);
            return `${path} C ${cx} ${prev.y.toFixed(1)}, ${cx} ${pt.y.toFixed(1)}, ${pt.x.toFixed(1)} ${pt.y.toFixed(1)}`;
        }, '');
    });

    const areaPath = $derived.by(() => {
        if (!linePath || chartPoints.length === 0) return '';
        const base = chartH - padBottom;
        const first = chartPoints[0];
        const last = chartPoints[chartPoints.length - 1];
        return `${linePath} L ${last.x.toFixed(1)} ${base} L ${first.x.toFixed(1)} ${base} Z`;
    });

    let selectedDayIdx = $state(null);

    const defaultDayIdx = $derived.by(() => {
        if (chartPoints.length === 0) return 0;
        let peakIdx = chartPoints.length - 1;
        let peakVal = -1;
        for (let i = 0; i < chartPoints.length; i++) {
            if ((chartPoints[i].total || 0) >= peakVal) {
                peakVal = chartPoints[i].total || 0;
                peakIdx = i;
            }
        }
        return peakIdx;
    });

    const activeDayIdx = $derived(selectedDayIdx ?? defaultDayIdx);
    const activePoint = $derived(chartPoints[activeDayIdx] ?? null);

    const totalSkuCount = $derived(
        Math.max(1, stockTiers.reduce((sum, t) => sum + (t.count || 0), 0)),
    );

    const maxRackUnits = $derived(
        Math.max(1, ...rackTraffic.map((r) => r.total_units || 0)),
    );

    const grnPillMap = {
        draft: { cls: 'v-pill-neutral', label: 'Draft' },
        receiving: { cls: 'v-pill-warning', label: 'Receiving' },
        completed: { cls: 'v-pill-success', label: 'Selesai' },
        cancelled: { cls: 'v-pill-danger', label: 'Batal' },
    };

    const movementLabelMap = {
        receive: 'Penerimaan',
        adjust: 'Penyesuaian',
        transfer_in: 'Transfer Masuk',
        transfer_out: 'Transfer Keluar',
        reserve: 'Reservasi',
        release: 'Lepas Reservasi',
    };

    const tierColorMap = {
        high: '#9CC914',
        low: '#F59E0B',
        zero: '#EF4444',
    };
</script>

<Layout title="Dashboard Gudang" subtitle="Ringkasan operasional katalog, stok rak, dan penerimaan barang">
    <!-- Top action strip -->
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <div class="d-flex flex-wrap align-items-center gap-2">
            <span class="v-pill v-pill-lime">
                <i class="fa-solid fa-circle-dot" aria-hidden="true"></i>
                {kpis.active_locations ?? 0} Rak Aktif
            </span>
            <span class="v-pill v-pill-neutral">
                <i class="fa-solid fa-truck" aria-hidden="true"></i>
                {kpis.active_suppliers ?? 0} Supplier
            </span>
            <span class="v-pill v-pill-info">
                <i class="fa-solid fa-arrows-rotate" aria-hidden="true"></i>
                {(kpis.movements_7_days ?? 0).toLocaleString('id-ID')} unit bergerak (7h)
            </span>
        </div>
        <div class="d-flex align-items-center gap-2">
            <Link href="/inbound/create" class="btn btn-ghost btn-sm px-3">
                <i class="fa-solid fa-truck-ramp-box me-1" aria-hidden="true"></i>Buat GRN
            </Link>
            <Link href="/products/create" class="btn btn-obsidian btn-sm px-3">
                <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Tambah Produk
            </Link>
        </div>
    </div>

    <!-- 4 KPI Cards -->
    <div class="row g-3 mb-3">
        <div class="col-6 col-xl-3">
            <Link href="/products" class="text-decoration-none d-block h-100">
                <div class="v-kpi-card h-100">
                    <div class="d-flex align-items-start justify-content-between gap-2 mb-2">
                        <span class="text-secondary small fw-semibold">Total Produk SKU</span>
                        <span class="v-kpi-icon" style="background: var(--v-lime-soft); color: #4d6b00;">
                            <i class="fa-solid fa-boxes-stacked" aria-hidden="true"></i>
                        </span>
                    </div>
                    <div class="fs-3 fw-bold text-dark tabular-nums mb-1">
                        {(kpis.total_products ?? 0).toLocaleString('id-ID')}
                    </div>
                    <div class="small text-secondary">Produk aktif dalam katalog</div>
                </div>
            </Link>
        </div>

        <div class="col-6 col-xl-3">
            <Link href="/inventory" class="text-decoration-none d-block h-100">
                <div class="v-kpi-card h-100">
                    <div class="d-flex align-items-start justify-content-between gap-2 mb-2">
                        <span class="text-secondary small fw-semibold">Stok Tersedia</span>
                        <span class="v-kpi-icon" style="background: var(--v-emerald-soft); color: var(--v-emerald-ink);">
                            <i class="fa-solid fa-warehouse" aria-hidden="true"></i>
                        </span>
                    </div>
                    <div class="fs-3 fw-bold text-dark tabular-nums mb-1">
                        {(kpis.available_units ?? 0).toLocaleString('id-ID')}
                    </div>
                    <div class="small text-secondary tabular-nums">
                        On-hand {(kpis.total_on_hand ?? 0).toLocaleString('id-ID')} · Reserved {(kpis.total_reserved ?? 0).toLocaleString('id-ID')}
                    </div>
                </div>
            </Link>
        </div>

        <div class="col-6 col-xl-3">
            <Link href="/inventory?low_stock=1" class="text-decoration-none d-block h-100">
                <div class="v-kpi-card h-100">
                    <div class="d-flex align-items-start justify-content-between gap-2 mb-2">
                        <span class="text-secondary small fw-semibold">Stok Menipis</span>
                        <span class="v-kpi-icon" style="background: var(--v-amber-soft); color: var(--v-amber-ink);">
                            <i class="fa-solid fa-triangle-exclamation" aria-hidden="true"></i>
                        </span>
                    </div>
                    <div class="fs-3 fw-bold text-dark tabular-nums mb-1">
                        {(kpis.low_stock_products ?? 0).toLocaleString('id-ID')}
                    </div>
                    <div class="small text-secondary">Produk dengan stok 1–9 unit</div>
                </div>
            </Link>
        </div>

        <div class="col-6 col-xl-3">
            <Link href="/inbound" class="text-decoration-none d-block h-100">
                <div class="v-kpi-card h-100">
                    <div class="d-flex align-items-start justify-content-between gap-2 mb-2">
                        <span class="text-secondary small fw-semibold">Habis &amp; GRN Aktif</span>
                        <span class="v-kpi-icon" style="background: var(--v-red-soft); color: var(--v-red-ink);">
                            <i class="fa-solid fa-truck-fast" aria-hidden="true"></i>
                        </span>
                    </div>
                    <div class="fs-3 fw-bold text-dark tabular-nums mb-1">
                        {(kpis.out_of_stock_products ?? 0).toLocaleString('id-ID')}
                        <span class="fs-6 fw-semibold text-secondary">/ {kpis.pending_receipts ?? 0} GRN</span>
                    </div>
                    <div class="small text-secondary">Produk habis · dokumen inbound terbuka</div>
                </div>
            </Link>
        </div>
    </div>

    <!-- Main Dashboard Grid -->
    <div class="row g-3">
        <!-- Left Main Column -->
        <div class="col-12 col-xl-8">
            <!-- Charts Row -->
            <div class="row g-3 mb-3">
                <!-- Zone Donut Card -->
                <div class="col-12 col-md-5">
                    <div class="v-card p-3 h-100 d-flex flex-column">
                        <div class="d-flex align-items-center justify-content-between mb-2">
                            <div>
                                <h2 class="h6 fw-bold mb-0">Stok per Zona</h2>
                                <div class="text-secondary" style="font-size: 0.76rem;">Distribusi unit antar zona rak</div>
                            </div>
                            <Link href="/locations" class="btn btn-ghost btn-sm py-1 px-2" style="font-size: 0.74rem;">
                                Rak
                            </Link>
                        </div>

                        <div class="d-flex align-items-center justify-content-center my-2">
                            <div class="position-relative" style="width: 144px; height: 144px;">
                                <svg viewBox="0 0 140 140" width="144" height="144" aria-label="Grafik stok per zona">
                                    <circle
                                        cx="70"
                                        cy="70"
                                        r={donutRadius}
                                        fill="none"
                                        stroke="#ECEEF2"
                                        stroke-width="18"
                                    />
                                    {#each donutSegments as seg (seg.zone)}
                                        <circle
                                            cx="70"
                                            cy="70"
                                            r={donutRadius}
                                            fill="none"
                                            stroke={seg.color}
                                            stroke-width="18"
                                            stroke-dasharray={seg.dasharray}
                                            stroke-dashoffset={seg.dashoffset}
                                            transform="rotate(-90 70 70)"
                                        />
                                    {/each}
                                </svg>
                                <div
                                    class="position-absolute top-50 start-50 translate-middle text-center"
                                    style="pointer-events: none;"
                                >
                                    <div class="fw-bold fs-5 text-dark tabular-nums lh-1">
                                        {totalZoneUnits.toLocaleString('id-ID')}
                                    </div>
                                    <div class="text-secondary" style="font-size: 0.68rem;">Total Unit</div>
                                </div>
                            </div>
                        </div>

                        {#if zoneStats.length === 0}
                            <div class="text-center text-secondary small py-2 mt-auto">
                                Belum ada zona rak terdaftar.
                            </div>
                        {:else}
                            <div class="mt-auto pt-2 d-flex flex-column gap-1">
                                {#each zoneStats.slice(0, 4) as z, idx (z.zone)}
                                    <div class="d-flex align-items-center justify-content-between small">
                                        <div class="d-flex align-items-center gap-2 text-truncate">
                                            <span
                                                class="rounded-circle flex-shrink-0"
                                                style="width: 9px; height: 9px; background-color: {zoneColors[idx % zoneColors.length]};"
                                            ></span>
                                            <span class="fw-medium text-dark text-truncate">Zona {z.zone}</span>
                                        </div>
                                        <span class="text-secondary tabular-nums">
                                            {z.total_units.toLocaleString('id-ID')} ({z.percentage}%)
                                        </span>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    </div>
                </div>

                <!-- 7-Day Activity Area Chart Card -->
                <div class="col-12 col-md-7">
                    <div class="v-card p-3 h-100 d-flex flex-column">
                        <div class="d-flex flex-wrap align-items-start justify-content-between gap-2 mb-2">
                            <div>
                                <h2 class="h6 fw-bold mb-0">Aktivitas Stok 7 Hari</h2>
                                <div class="text-secondary" style="font-size: 0.76rem;">
                                    Volume masuk &amp; penyesuaian harian
                                </div>
                            </div>
                            {#if activePoint}
                                <div class="px-2.5 py-1 rounded-pill text-white tabular-nums" style="background: #111315; font-size: 0.74rem;">
                                    <span style="color: #C8EE44; font-weight: 700;">{activePoint.label}</span>
                                    · +{activePoint.inbound} / -{activePoint.other}
                                </div>
                            {/if}
                        </div>

                        <div class="w-100 my-auto">
                            <svg viewBox="0 0 {chartW} {chartH}" class="w-100" style="height: 158px;" aria-label="Grafik aktivitas stok 7 hari">
                                <defs>
                                    <linearGradient id="ventorieAreaGrad" x1="0" y1="0" x2="0" y2="1">
                                        <stop offset="0%" stop-color="#C8EE44" stop-opacity="0.45" />
                                        <stop offset="100%" stop-color="#C8EE44" stop-opacity="0.02" />
                                    </linearGradient>
                                </defs>

                                <!-- Subtle horizontal grid lines -->
                                {#each [0.25, 0.55, 0.85] as ratio (ratio)}
                                    {@const gy = padTop + (chartH - padTop - padBottom) * ratio}
                                    <line
                                        x1={padX}
                                        y1={gy}
                                        x2={chartW - padX}
                                        y2={gy}
                                        stroke="#ECEEF2"
                                        stroke-dasharray="3 3"
                                    />
                                {/each}

                                {#if areaPath}
                                    <path d={areaPath} fill="url(#ventorieAreaGrad)" />
                                    <path
                                        d={linePath}
                                        fill="none"
                                        stroke="#84B800"
                                        stroke-width="2.5"
                                        stroke-linecap="round"
                                    />
                                {/if}

                                {#if activePoint}
                                    <line
                                        x1={activePoint.x}
                                        y1={padTop - 8}
                                        x2={activePoint.x}
                                        y2={chartH - padBottom}
                                        stroke="#111315"
                                        stroke-width="1"
                                        stroke-dasharray="2 3"
                                        opacity="0.35"
                                    />
                                {/if}

                                {#each chartPoints as pt (pt.date)}
                                    <circle
                                        cx={pt.x}
                                        cy={pt.y}
                                        r={pt.index === activeDayIdx ? 5.5 : 3.2}
                                        fill={pt.index === activeDayIdx ? '#111315' : '#9CC914'}
                                        stroke="#ffffff"
                                        stroke-width="2"
                                    />
                                {/each}
                            </svg>
                        </div>

                        <div class="d-flex justify-content-between gap-1 pt-2 border-top" style="border-color: var(--v-border) !important;">
                            {#each chartPoints as pt (pt.date)}
                                <button
                                    type="button"
                                    class="btn btn-sm py-1 px-2 border-0 flex-fill tabular-nums"
                                    style="font-size: 0.72rem; border-radius: 8px; {pt.index === activeDayIdx ? 'background: #111315; color: #C8EE44; font-weight: 700;' : 'background: transparent; color: #6b7280;'}"
                                    onclick={() => (selectedDayIdx = pt.index)}
                                >
                                    {pt.label}
                                </button>
                            {/each}
                        </div>
                    </div>
                </div>
            </div>

            <!-- Middle Row: Stock Levels & Upcoming GRN -->
            <div class="row g-3 mb-3">
                <div class="col-12 col-md-6">
                    <div class="v-card p-3 h-100">
                        <div class="d-flex align-items-center justify-content-between mb-3">
                            <div>
                                <h2 class="h6 fw-bold mb-0">Level Kesehatan Stok</h2>
                                <div class="text-secondary" style="font-size: 0.76rem;">Segmentasi kondisi SKU aktif</div>
                            </div>
                            <Link href="/inventory" class="btn btn-ghost btn-sm py-1 px-2" style="font-size: 0.74rem;">
                                Detail
                            </Link>
                        </div>

                        <div class="d-flex flex-column gap-3">
                            {#each stockTiers as tier (tier.key)}
                                {@const pct = Math.round(((tier.count || 0) / totalSkuCount) * 100)}
                                <div>
                                    <div class="d-flex justify-content-between align-items-center small mb-1">
                                        <span class="fw-semibold text-dark">{tier.label}</span>
                                        <span class="text-secondary tabular-nums">
                                            {tier.count} SKU ({pct}%)
                                        </span>
                                    </div>
                                    <div class="progress" style="height: 8px; background-color: #ECEEF2; border-radius: 999px;">
                                        <div
                                            class="progress-bar"
                                            style="width: {pct}%; background-color: {tierColorMap[tier.key] || '#111315'}; border-radius: 999px;"
                                        ></div>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    </div>
                </div>

                <div class="col-12 col-md-6">
                    <div class="v-card p-3 h-100 d-flex flex-column">
                        <div class="d-flex align-items-center justify-content-between mb-3">
                            <div>
                                <h2 class="h6 fw-bold mb-0">Penerimaan (GRN) Terbaru</h2>
                                <div class="text-secondary" style="font-size: 0.76rem;">Status dokumen inbound gudang</div>
                            </div>
                            <Link href="/inbound" class="btn btn-ghost btn-sm py-1 px-2" style="font-size: 0.74rem;">
                                Semua
                            </Link>
                        </div>

                        {#if upcomingGrns.length === 0}
                            <div class="v-card-muted p-3 text-center text-secondary small my-auto">
                                Belum ada dokumen penerimaan barang.
                            </div>
                        {:else}
                            <div class="d-flex flex-column gap-2">
                                {#each upcomingGrns as grn (grn.id)}
                                    {@const badge = grnPillMap[grn.status] || { cls: 'v-pill-neutral', label: grn.status }}
                                    <Link
                                        href="/inbound/{grn.id}"
                                        class="v-card-muted p-2 px-3 text-decoration-none d-flex align-items-center justify-content-between gap-2"
                                    >
                                        <div class="overflow-hidden">
                                            <div class="fw-semibold text-dark small text-truncate">{grn.receipt_number}</div>
                                            <div class="text-secondary text-truncate" style="font-size: 0.74rem;">
                                                {grn.supplier_name} · Rak {grn.location_code}
                                            </div>
                                        </div>
                                        <div class="text-end flex-shrink-0">
                                            <span class="v-pill {badge.cls}">{badge.label}</span>
                                            <div class="text-secondary tabular-nums mt-1" style="font-size: 0.7rem;">
                                                {grn.received_total}/{grn.expected_total} unit
                                            </div>
                                        </div>
                                    </Link>
                                {/each}
                            </div>
                        {/if}
                    </div>
                </div>
            </div>

            <!-- Recent Products Table Card -->
            <div class="v-card overflow-hidden">
                <div class="p-3 d-flex align-items-center justify-content-between border-bottom" style="border-color: var(--v-border) !important;">
                    <div>
                        <h2 class="h6 fw-bold mb-0">Produk Terbaru</h2>
                        <div class="text-secondary" style="font-size: 0.76rem;">Ringkasan katalog &amp; barcode primer</div>
                    </div>
                    <Link href="/products" class="btn btn-ghost btn-sm px-3">
                        Kelola Produk
                    </Link>
                </div>

                {#if recentProducts.length === 0}
                    <div class="p-4 text-center text-secondary small">
                        Belum ada produk di katalog.
                    </div>
                {:else}
                    <div class="table-responsive">
                        <table class="table table-hover mb-0">
                            <thead>
                                <tr>
                                    <th class="ps-3">Produk</th>
                                    <th>SKU / Barcode</th>
                                    <th class="text-end">Harga</th>
                                    <th class="text-end pe-3">Stok</th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each recentProducts as item (item.id)}
                                    <tr>
                                        <td class="ps-3">
                                            <Link href="/products/{item.id}" class="fw-semibold text-dark text-decoration-none">
                                                {item.name}
                                            </Link>
                                        </td>
                                        <td>
                                            <div class="font-monospace small text-dark">{item.sku}</div>
                                            {#if item.primary_barcode}
                                                <div class="font-monospace text-secondary" style="font-size: 0.72rem;">
                                                    <i class="fa-solid fa-barcode me-1" aria-hidden="true"></i>{item.primary_barcode}
                                                </div>
                                            {/if}
                                        </td>
                                        <td class="text-end tabular-nums small">{rupiah(item.price)}</td>
                                        <td class="text-end pe-3">
                                            <StockBadge stock={item.stock} />
                                        </td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                {/if}
            </div>
        </div>

        <!-- Right Rail -->
        <div class="col-12 col-xl-4">
            <!-- Rack Distribution -->
            <div class="v-card p-3 mb-3">
                <div class="d-flex align-items-center justify-content-between mb-3">
                    <div>
                        <h2 class="h6 fw-bold mb-0">Distribusi Rak</h2>
                        <div class="text-secondary" style="font-size: 0.76rem;">Kepadatan stok per lokasi aktif</div>
                    </div>
                    <Link href="/locations" class="btn btn-ghost btn-sm py-1 px-2" style="font-size: 0.74rem;">
                        Lokasi
                    </Link>
                </div>

                {#if rackTraffic.length === 0}
                    <div class="v-card-muted p-3 text-center text-secondary small">
                        Belum ada lokasi rak aktif.
                    </div>
                {:else}
                    <div class="d-flex flex-column gap-3">
                        {#each rackTraffic as rack, idx (rack.location_id)}
                            {@const widthPct = Math.max(8, Math.round(((rack.total_units || 0) / maxRackUnits) * 100))}
                            <div>
                                <div class="d-flex align-items-center justify-content-between gap-2 mb-1">
                                    <div class="d-flex align-items-center gap-2 overflow-hidden">
                                        <span
                                            class="badge font-monospace"
                                            style={idx === 0 ? 'background: #111315; color: #C8EE44;' : 'background: #EFF1F5; color: #111315;'}
                                        >
                                            {rack.code}
                                        </span>
                                        <div class="overflow-hidden">
                                            <div class="small fw-semibold text-dark text-truncate">{rack.name}</div>
                                            <div class="text-secondary" style="font-size: 0.7rem;">
                                                Zona {rack.zone} · {rack.sku_count} SKU
                                            </div>
                                        </div>
                                    </div>
                                    <span class="fw-bold small text-dark tabular-nums flex-shrink-0">
                                        {rack.total_units.toLocaleString('id-ID')}
                                    </span>
                                </div>
                                <div class="progress" style="height: 6px; background: #ECEEF2; border-radius: 999px;">
                                    <div
                                        class="progress-bar"
                                        style="width: {widthPct}%; background: {idx === 0 ? '#9CC914' : '#111315'}; border-radius: 999px;"
                                    ></div>
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>

            <!-- Recent Movements Timeline -->
            <div class="v-card p-3">
                <div class="d-flex align-items-center justify-content-between mb-3">
                    <div>
                        <h2 class="h6 fw-bold mb-0">Aktivitas Terbaru</h2>
                        <div class="text-secondary" style="font-size: 0.76rem;">Jurnal mutasi stok terakhir</div>
                    </div>
                    <Link href="/inventory/movements" class="btn btn-ghost btn-sm py-1 px-2" style="font-size: 0.74rem;">
                        Jurnal
                    </Link>
                </div>

                {#if recentMovements.length === 0}
                    <div class="v-card-muted p-3 text-center text-secondary small">
                        Belum ada riwayat mutasi stok.
                    </div>
                {:else}
                    <div class="d-flex flex-column gap-3">
                        {#each recentMovements as mv (mv.id)}
                            {@const positive = mv.qty_delta >= 0}
                            <div class="v-timeline-item">
                                <span
                                    class="v-timeline-dot"
                                    style="background-color: {positive ? '#9CC914' : '#EF4444'};"
                                ></span>
                                <div class="d-flex align-items-start justify-content-between gap-2">
                                    <div class="overflow-hidden">
                                        <div class="small fw-semibold text-dark text-truncate">{mv.product_name}</div>
                                        <div class="text-secondary" style="font-size: 0.74rem;">
                                            {movementLabelMap[mv.movement_type] || mv.movement_type} · Rak {mv.location_code}
                                        </div>
                                        <div class="text-secondary" style="font-size: 0.7rem;">
                                            {mv.performed_by_name || 'Sistem'} · {dateTime(mv.created_at)}
                                        </div>
                                    </div>
                                    <span class="v-pill {positive ? 'v-pill-lime' : 'v-pill-danger'} tabular-nums">
                                        {positive ? `+${mv.qty_delta}` : mv.qty_delta}
                                    </span>
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>
        </div>
    </div>
</Layout>
