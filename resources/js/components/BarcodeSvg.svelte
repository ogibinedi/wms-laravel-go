<script>
    import JsBarcode from 'jsbarcode';

    let { code = '', height = 46, fontSize = 13, class: className = 'barcode-svg' } = $props();

    let svgEl = $state(null);

    $effect(() => {
        if (!svgEl || !code) return;
        try {
            JsBarcode(svgEl, code, {
                format: 'CODE128',
                displayValue: true,
                height,
                width: 1.6,
                margin: 4,
                fontSize,
                lineColor: '#111827',
                background: '#ffffff',
            });
        } catch {
            // Invalid characters fall back gracefully to blank SVG.
        }
    });
</script>

<svg bind:this={svgEl} class={className} role="img" aria-label="Barcode {code}"></svg>
