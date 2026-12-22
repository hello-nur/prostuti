import { cpSync } from 'node:fs';
import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'vendor/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'database/seeders/data/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
        // The decoders pdf.js loads when a scanned textbook needs them.
        {
            name: 'pdf-decoders',
            closeBundle: () => cpSync('node_modules/pdfjs-dist/wasm', 'public/build/pdf-wasm', { recursive: true }),
        },
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
