import { Select } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { useFeedbackFormChoice, type FeedbackFormListFilter } from "@/api/hooks";

interface FeedbackFormSelectProps {
  label: string;
  description?: string;
  /** The form picked; null: none. */
  value: string | null;
  onChange: (id: string | null) => void;
  /** Which of the caller's forms to offer; default: all. */
  filter?: FeedbackFormListFilter;
  disabled?: boolean;
}

/** Picks one feedback form, or none. */
export function FeedbackFormSelect({
  label,
  description,
  value,
  onChange,
  filter,
  disabled,
}: FeedbackFormSelectProps) {
  const { t } = useTranslation("common");
  const { data: forms, isLoading, isError } = useFeedbackFormChoice(filter);

  return (
    <Select
      size="sm"
      label={label}
      description={description}
      data={(forms ?? []).map((form) => ({ value: form.id, label: form.name }))}
      value={value}
      onChange={onChange}
      placeholder={t("feedback.forms.none")}
      error={isError && t("feedback.forms.loadError")}
      clearable
      disabled={disabled || isLoading || isError}
    />
  );
}
