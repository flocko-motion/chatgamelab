import type { ReactNode } from "react";
import type { Setting } from "@/common/hooks/useSettings";
import { SettingMark } from "./SettingMark";
import { SettingSaveRow } from "./SettingSaveRow";
import classes from "./SettingField.module.css";

/** What the text input inside a SettingField takes over, beside its onChange. */
export interface SettingInputProps<T> {
  value: T;
  error: ReactNode;
  readOnly: boolean;
  onBlur: () => void;
  inputContainer: (input: ReactNode) => ReactNode;
}

interface SettingFieldProps<T> {
  setting: Setting<T>;
  /** One field of a form with a single Save: the field shows no Save of its own. */
  inForm?: boolean;
  /** What Save does, where it asks something first. */
  onSave?: () => void;
  /** The frame's width, for a short value. */
  width?: number;
  children: (input: SettingInputProps<T>) => ReactNode;
}

/**
 * A text setting with its state at its frame: unsaved, being saved, saved,
 * failed with the reason (docs/rules/settings-save.md). The text input comes
 * as a child and takes the props it is given.
 */
export function SettingField<T>({ setting, inForm = false, onSave, width, children }: SettingFieldProps<T>) {
  const { state, saving, savesOn } = setting;
  const showsSave = savesOn === "button" && !inForm && setting.unsaved;

  return children({
    value: setting.value,
    error: setting.error && <span role="alert">{setting.error}</span>,
    // Not disabled: the keyboard stays where it is.
    readOnly: saving,
    onBlur: setting.leave,
    inputContainer: (input) => (
      <div className={classes.frame} data-state={state} style={{ maxWidth: width }}>
        <div className={classes.input}>
          {input}
          <SettingMark state={state} />
        </div>
        {showsSave && (
          <SettingSaveRow saving={saving} onSave={onSave ?? (() => void setting.save())} onDiscard={setting.discard} />
        )}
      </div>
    ),
  });
}
