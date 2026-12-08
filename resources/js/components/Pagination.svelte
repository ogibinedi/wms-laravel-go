<script>
    import { Link } from '@inertiajs/svelte';

    let { links = [] } = $props();

    const htmlEntities = {
        '&laquo;': '«',
        '&raquo;': '»',
        '&lsaquo;': '‹',
        '&rsaquo;': '›',
        '&hellip;': '…',
        '&amp;': '&',
    };

    function formatLabel(raw) {
        return String(raw ?? '')
            .replace(/&(laquo|raquo|lsaquo|rsaquo|hellip|amp);/g, (m) => htmlEntities[m] ?? m)
            .replace(/<[^>]+>/g, '')
            .trim();
    }
</script>

{#if links.length > 3}
    <nav aria-label="Navigasi halaman">
        <ul class="pagination v-pagination pagination-sm mb-0 flex-wrap">
            {#each links as link, i (i)}
                {@const text = formatLabel(link.label)}
                <li class="page-item" class:active={link.active} class:disabled={!link.url}>
                    {#if link.url}
                        <Link href={link.url} class="page-link" preserveState aria-current={link.active ? 'page' : undefined}>
                            {text}
                        </Link>
                    {:else}
                        <span class="page-link">{text}</span>
                    {/if}
                </li>
            {/each}
        </ul>
    </nav>
{/if}
