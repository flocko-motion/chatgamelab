import js from '@eslint/js'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import tseslint from 'typescript-eslint'
import { defineConfig, globalIgnores } from 'eslint/config'

export default defineConfig([
  globalIgnores(['dist', 'engine/.test']),
  {
    files: ['**/*.{ts,tsx}'],
    ignores: ['engine/**'],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
    ],
    languageOptions: {
      ecmaVersion: 2020,
      globals: globals.browser,
    },
  },
  {
    // The playback-engine: plain TypeScript, no React, run in the browser and
    // in node (its headless harness and tests).
    files: ['engine/**/*.ts'],
    extends: [js.configs.recommended, tseslint.configs.recommended],
    languageOptions: {
      ecmaVersion: 2022,
      globals: { ...globals.browser, ...globals.node },
    },
  },
  {
    // The generated client is the API layer's business: features use the
    // hooks and the types `src/api/` re-exports (`@/api/types`).
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['src/api/**'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              regex: '(^|/)api/generated(/|$)',
              message:
                'Only src/api/ imports the generated client; use the hooks in @/api/hooks and the types in @/api/types.',
            },
          ],
        },
      ],
    },
  },
])
