import { Loader } from "@mantine/core";
import { useTranslation } from "react-i18next";
import type { SettingState } from "@/common/hooks/useSettings";
import classes from "./SettingField.module.css";

/** The corner of a setting's frame: a spinner while saving, then "Saved" for a moment, read out too. */
export function SettingMark({ state }: { state: SettingState }) {
  const { t } = useTranslation("common");
  return (
    <div className={classes.mark}>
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
