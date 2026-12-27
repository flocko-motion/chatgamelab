/** Font sizes come from the theme (docs/rules/semantic-components.md). */
export default {
  // A disable comment says why, after `--`.
  reportDescriptionlessDisables: true,
  reportNeedlessDisables: true,
  rules: {
    'declaration-property-value-allowed-list': [
      {
        'font-size': [/^var\(--mantine-(font-size-(xs|sm|md|lg|xl)|h[1-4]-font-size)\)$/, 'inherit'],
        // The shorthand would set a size unseen.
        font: ['inherit'],
      },
      {
        message: (property, value) =>
          `"${property}: ${value}" is not a theme size; use var(--mantine-font-size-xs … xl) or var(--mantine-h1-font-size … h4)`,
      },
    ],
  },
}
