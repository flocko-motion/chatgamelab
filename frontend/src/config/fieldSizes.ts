import type { MantineThemeComponents } from "@mantine/core";

/**
 * The fields that take one size together. InputWrapper is what draws the
 * label, description and error of a radio or checkbox group, InputLabel a
 * label that stands alone.
 */
const FIELDS = [
  "InputWrapper",
  "InputLabel",
  "TextInput",
  "PasswordInput",
  "Textarea",
  "Select",
  "MultiSelect",
  "NumberInput",
  "Autocomplete",
] as const;

/** Theme defaults that give every field one size. */
export function fieldSizes(size: "xs" | "sm" | "md"): MantineThemeComponents {
  return Object.fromEntries(FIELDS.map((field) => [field, { defaultProps: { size } }]));
}
