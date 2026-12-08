<script>
    import { Link } from '@inertiajs/svelte';
    import Layout from '../components/Layout.svelte';

    let { status = 500 } = $props();

    const messages = {
        403: 'Kamu tidak punya akses ke halaman ini.',
        404: 'Halaman atau data yang kamu cari tidak ditemukan.',
        419: 'Sesi kamu sudah kedaluwarsa. Muat ulang halaman lalu coba lagi.',
        500: 'Terjadi kesalahan di server. Coba lagi beberapa saat lagi.',
        503: 'Layanan sedang dalam perawatan.',
    };
</script>

<Layout title="Error {status}">
    <div class="text-center py-5">
        <i class="fa-solid fa-triangle-exclamation fa-3x text-warning mb-3" aria-hidden="true"></i>
        <h1 class="display-6">{status}</h1>
        <p class="text-body-secondary">{messages[status] ?? messages[500]}</p>
        <Link href="/dashboard" class="btn btn-obsidian"><i class="fa-solid fa-arrow-left me-1" aria-hidden="true"></i>Kembali ke Dashboard</Link>
    </div>
</Layout>
