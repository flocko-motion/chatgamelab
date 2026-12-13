/**
 * A field's props by whether the caller may change it: where not, read-only
 * and marked locked, which the game editor shows greyed out. A bare
 * read-only attribute does not say this: Mantine's Select sets it on every
 * Select that is not searchable.
 */
export function lockedUnless(mayEdit: boolean): { readOnly: boolean; "data-locked"?: true } {
  return mayEdit ? { readOnly: false } : { readOnly: true, "data-locked": true };
}
