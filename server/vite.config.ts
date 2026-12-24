import { cpSync, globSync, readFileSync, writeFileSync } from 'node:fs';
import { brotliCompressSync, gzipSync } from 'node:zlib';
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
        // Compressed copies beside the files, which assets/assets.go sends instead of them.
        {
            name: 'compressed-copies',
            enforce: 'post',
            closeBundle: {
                order: 'post',
                sequential: true,
                handler: () => {
                    for (const file of globSync('public/build/**/*.{js,mjs,css,svg,wasm}')) {
                        const body = readFileSync(file);
                        writeFileSync(`${file}.br`, brotliCompressSync(body));
                        writeFileSync(`${file}.gz`, gzipSync(body, { level: 9 }));
                    }
                },
            },
        },
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
