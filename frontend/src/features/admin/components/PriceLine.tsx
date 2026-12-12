import { Fragment } from "react";
import { useTranslation } from "react-i18next";
import type { Price } from "@/api/types";
import { PRICE_FIELDS } from "../hooks/useEngineModelsPage";
import classes from "./EngineModels.module.css";

/**
 * A price as one line: every rate the model has, in dollars. With changed,
 * each rate that differs from the code's is highlighted.
 */
export function PriceLine({ price, changed = () => false }: { price: Price; changed?: (field: keyof Price) => boolean }) {
  const { t } = useTranslation("common");
  const fields = PRICE_FIELDS.filter((f) => price[f] || changed(f));
  if (fields.length === 0) return <>{t("serverSettings.models.price.none")}</>;
  return (
    <>
      {fields.map((f, i) => (
        <Fragment key={f}>
          {i > 0 && " · "}
          <span className={changed(f) ? classes.changed : undefined}>
            {t(`serverSettings.models.price.${f}`, { value: `$${price[f] ?? 0}` })}
          </span>
        </Fragment>
      ))}
    </>
  );
}
