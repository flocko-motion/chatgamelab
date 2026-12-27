import js from '@eslint/js'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import tseslint from 'typescript-eslint'
import { defineConfig, globalIgnores } from 'eslint/config'

const generatedClient = {
  regex: '(^|/)api/generated(/|$)',
  message:
    'Only src/api/ imports the generated client; use the hooks in @/api/hooks and the types in @/api/types.',
}

const rawText = {
  name: '@mantine/core',
  importNames: ['Text', 'Title'],
  message: 'Use the component for the intent from @components/typography, or add one there.',
}

const fieldSize =
  'A field takes its size from the theme; wrap a compact area in <FieldSize compact> or <FieldSize inline>.'

const localFontSizes = [
  {
    selector: "JSXAttribute[name.name='fz']",
    message: 'Use the component from @components/typography that has this size.',
  },
  {
    selector: "Property:matches([key.name='fontSize'], [key.value='fontSize'])",
    message:
      'Use a component from @components/typography, or a theme variable in a CSS module.',
  },
  {
    selector:
      'JSXOpeningElement[name.name=/^(TextInput|PasswordInput|Textarea|Select|MultiSelect|NumberInput|Autocomplete|NativeSelect|Checkbox|Radio|Switch|SegmentedControl|Input|InputWrapper|InputLabel)$/] > JSXAttribute[name.name="size"]',
    message: fieldSize,
  },
  {
    selector:
      'JSXOpeningElement[name.object.name=/^(Checkbox|Radio|Switch|Input)$/][name.property.name=/^(Group|Wrapper|Label|Description|Error)$/] > JSXAttribute[name.name="size"]',
    message: fieldSize,
  },
  {
    selector: "JSXAttribute[name.name='labelProps'] Property[key.name='size']",
    message: fieldSize,
  },
  {
    selector: "JSXOpeningElement[name.name='Anchor'] > JSXAttribute[name.name='size']",
    message:
      'Put the link inside a component from @components/typography; it takes that size with `inherit`.',
  },
  {
    selector: "JSXOpeningElement[name.name='List'] > JSXAttribute[name.name='size']",
    message: 'A list takes its size from the theme.',
  },
]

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
    rules: { 'no-restricted-imports': ['error', { patterns: [generatedClient] }] },
  },
  {
    // Font sizes are decided in the theme and the typography components
    // (docs/rules/semantic-components.md). An exception carries a disable
    // comment with its reason. This block replaces the import options above
    // for its files, so it repeats them.
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['src/api/**', 'src/config/**', 'src/common/components/typography/**'],
    rules: {
      'no-restricted-imports': ['error', { patterns: [generatedClient], paths: [rawText] }],
      'no-restricted-syntax': ['error', ...localFontSizes],
    },
  },
])
