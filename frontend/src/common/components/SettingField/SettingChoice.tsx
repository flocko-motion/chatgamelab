import { Switch } from "@mantine/core";
import type { ReactNode } from "react";
import { ErrorText } from "@components/typography";
import { useSetting } from "@/common/hooks/useSettings";
import { SettingMark } from "./SettingMark";
import classes from "./SettingField.module.css";

interface SettingChoiceProps<T> {
  stored: T;
  onSave: (value: T) => Promise<unknown>;
  /** The width of the control, for one that does not fill the row. */
  width?: number;
  children: (value: T, pick: (value: T) => void) => ReactNode;
}

/** A setting picked rather than typed (switch, select, chips): saved at once, with "Saved" or why it failed. */
export function SettingChoice<T>({ stored, onSave, width, children }: SettingChoiceProps<T>) {
  const setting = useSetting({ stored, onSave, savesOn: "pick" });
  return (
    <div className={classes.choice} data-state={setting.state === "unsaved" ? "stored" : setting.state} style={{ maxWidth: width }}>
      {children(setting.value, (value) => void setting.pick(value))}
      <SettingMark state={setting.state} />
      {setting.error && (
        <div role="alert">
          <ErrorText>{setting.error}</ErrorText>
        </div>
      )}
    </div>
  );
}

interface SettingSwitchProps {
  label: string;
  description?: string;
  color?: string;
  stored: boolean;
  onSave: (on: boolean) => Promise<unknown>;
}

/** A setting that is on or off. */
export function SettingSwitch({ label, description, color, stored, onSave }: SettingSwitchProps) {
  return (
    <SettingChoice stored={stored} onSave={onSave}>
      {(on, pick) => (
        <Switch
          size="sm"
          label={label}
          description={description}
          color={color}
          checked={on}
          onChange={(event) => pick(event.currentTarget.checked)}
        />
      )}
    </SettingChoice>
  );
}
