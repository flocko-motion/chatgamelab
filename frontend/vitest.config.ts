import { defineConfig } from 'vitest/config';
import path from 'path';

// The web app's tests. The playback-engine has its own (npm run engine:test).
export default defineConfig({
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      '@components': path.resolve(__dirname, './src/common/components'),
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['src/test/server.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
