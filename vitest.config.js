import { defineConfig } from 'vitest/config';

export default defineConfig({
    test: {
        environment: 'jsdom',
        include: ['web/**/*.test.js'],
        coverage: {
            provider: 'v8',
            include: ['web/static/js/**/*.js'],
            exclude: ['**/*.test.js']
        },
    },
});