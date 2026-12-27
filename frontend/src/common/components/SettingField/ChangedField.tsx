import type { ReactNode } from "react";
import classes from "./SettingField.module.css";

interface ChangedFieldProps {
  /** Whether the field differs from what is stored. */
  changed: boolean;
  /** Something picked (switch, chips, radio): the frame goes around it all. */
  choice?: boolean;
  /** Takes the row's free width. */
  grow?: boolean;
  children: ReactNode;
}

/** A field of a form or dialog with one Save for all of it: the frame shows that it was changed. */
export function ChangedField({ changed, choice = false, grow = false, children }: ChangedFieldProps) {
  return (
    <div className={choice ? classes.choice : classes.frame} data-state={changed ? "unsaved" : "stored"} style={grow ? { flex: 1 } : undefined}>
      {children}
    </div>
  );
}
