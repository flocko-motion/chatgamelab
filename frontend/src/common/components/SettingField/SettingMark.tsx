import { Loader } from "@mantine/core";
import { useTranslation } from "react-i18next";
import type { SettingState } from "@/common/hooks/useSettings";
import classes from "./SettingField.module.css";

/** The top left corner of a control, within its setting. */
export interface ControlCorner {
  left: number;
  top: number;
}

interface SettingMarkProps {
  state: SettingState;
  /** The control it comes out of; without one, the frame's top right corner. */
  from?: ControlCorner | null;
}

/** A spinner while a setting is saved, then "Saved" for a moment, read out too. */
export function SettingMark({ state, from }: SettingMarkProps) {
  const { t } = useTranslation("common");
  return (
    <div className={from ? classes.markAtControl : classes.mark} style={from ?? undefined}>
      {state === "saving" && (
        <span className={classes.spinner} aria-hidden>
          <Loader size={14} />
        </span>
      )}
      {/* Always there, so a screen reader notices what appears in it. */}
      <span role="status">{state === "saved" && <span className={classes.saved}>{t("settingField.saved")}</span>}</span>
    </div>
  );
}
