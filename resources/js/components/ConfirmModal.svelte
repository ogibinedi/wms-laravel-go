<script>
    const uid = $props.id();

    let {
        open = false,
        title = 'Konfirmasi',
        confirmLabel = 'Hapus',
        cancelLabel = 'Batal',
        loadingLabel = 'Menghapus...',
        loading = false,
        onconfirm,
        oncancel,
        children,
    } = $props();

    let cancelBtn = $state(null);

    function portal(node) {
        document.body.appendChild(node);
        return {
            destroy() {
                node.remove();
            },
        };
    }

    function handleCancel() {
        if (!loading) oncancel?.();
    }

    function handleKeydown(event) {
        if (event.key === 'Escape' && open && !loading) {
            handleCancel();
        }
    }

    $effect(() => {
        if (!open) return;
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        cancelBtn?.focus();
        return () => {
            document.body.style.overflow = previousOverflow;
        };
    });
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
    <div
        use:portal
        class="confirm-overlay"
        role="dialog"
        aria-modal="true"
        aria-labelledby="{uid}-title"
        aria-describedby="{uid}-body"
    >
        <button
            type="button"
            class="confirm-backdrop"
            aria-label="Tutup dialog"
            tabindex="-1"
            onclick={handleCancel}
        ></button>

        <div class="confirm-dialog card rounded-4 border-0 shadow-lg bg-body p-4 text-center text-wrap position-relative">
            <button
                type="button"
                class="btn-close position-absolute top-0 end-0 m-3"
                aria-label="Tutup"
                disabled={loading}
                onclick={handleCancel}
            ></button>

            <div class="confirm-icon bg-danger-subtle text-danger rounded-circle d-inline-flex align-items-center justify-content-center mx-auto mb-3">
                <i class="fa-solid fa-trash-can fa-lg" aria-hidden="true"></i>
            </div>

            <h2 id="{uid}-title" class="h5 fw-semibold mb-2">{title}</h2>

            <div id="{uid}-body" class="text-body-secondary small mb-4">
                {@render children?.()}
            </div>

            <div class="d-flex gap-2">
                <button
                    bind:this={cancelBtn}
                    type="button"
                    class="btn btn-light border flex-fill"
                    disabled={loading}
                    onclick={handleCancel}
                >
                    {cancelLabel}
                </button>
                <button
                    type="button"
                    class="btn btn-danger flex-fill"
                    disabled={loading}
                    onclick={() => onconfirm?.()}
                >
                    {#if loading}
                        <i class="fa-solid fa-spinner fa-spin me-1" aria-hidden="true"></i>{loadingLabel}
                    {:else}
                        <i class="fa-solid fa-trash-can me-1" aria-hidden="true"></i>{confirmLabel}
                    {/if}
                </button>
            </div>
        </div>
    </div>
{/if}
