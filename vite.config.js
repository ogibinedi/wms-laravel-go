import { svelte } from '@sveltejs/vite-plugin-svelte';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [
        laravel({
            input: ['resources/js/app.js'],
            refresh: false,
            detectTls: false,
        }),
        svelte(),
    ],
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
