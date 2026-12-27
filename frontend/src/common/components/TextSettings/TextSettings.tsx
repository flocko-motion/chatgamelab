import { Select } from "@mantine/core";
import { useTranslation } from "react-i18next";
import type { TextLength, TextStyle } from "@/api/types";

const LENGTHS = { short: "lengthShort", normal: "lengthNormal", long: "lengthLong" } as const satisfies Record<TextLength, string>;
const STYLES = { simple: "styleSimple", normal: "styleNormal", literary: "styleLiterary" } as const satisfies Record<TextStyle, string>;

interface TellingSelectProps<T extends string, Chosen extends T | ""> {
  value: Chosen;
  onChange: (value: Chosen) => void;
  /** What holds without a choice: offers "Automatic", which names it. */
  automatic?: T;
}

/** How long a game's texts are, in the words the game's own Settings use. */
export function TextLengthSelect<Chosen extends TextLength | "">(props: TellingSelectProps<TextLength, Chosen>) {
  return <TellingSelect setting="length" names={LENGTHS} {...props} />;
}

/** In which language style a game tells, in the words the game's own Settings use. */
export function TextStyleSelect<Chosen extends TextStyle | "">(props: TellingSelectProps<TextStyle, Chosen>) {
  return <TellingSelect setting="style" names={STYLES} {...props} />;
}

function TellingSelect<T extends string, Chosen extends T | "">({
  setting,
  names,
  value,
  onChange,
  automatic,
}: TellingSelectProps<T, Chosen> & { setting: "length" | "style"; names: Record<T, (typeof LENGTHS)[TextLength] | (typeof STYLES)[TextStyle]> }) {
  const { t } = useTranslation("playbackEngine");
  const options = (Object.keys(names) as T[]).map((name) => ({ value: name as string, label: t(`telling.${names[name]}`) }));
  if (automatic) {
    options.unshift({ value: "", label: t("telling.automatic", { value: t(`telling.${names[automatic]}`) }) });
  }
  return (
    <Select
      label={t(`telling.${setting}`)}
      data={options}
      value={value}
      allowDeselect={false}
      onChange={(picked) => picked !== null && onChange(picked as Chosen)}
    />
  );
}
