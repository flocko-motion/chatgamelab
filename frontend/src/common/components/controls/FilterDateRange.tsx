import { useState } from "react";
import { Group, TextInput } from "@mantine/core";
import { FieldSize } from "@components/FieldSize";
import { dayOf, type DateRange } from "@/common/lib/listQuery";

export interface FilterDateRangeProps extends DateRange {
  /** Called with the end that changed; undefined opens it. */
  onChange: (range: DateRange) => void;
  fromLabel: string;
  toLabel: string;
}

/** A filter of a first and a last day, each optional: a list keeps what lies between them. */
export function FilterDateRange({ from, to, onChange, fromLabel, toLabel }: FilterDateRangeProps) {
  return (
    <Group gap="sm" wrap="nowrap" w={{ base: "100%", sm: "auto" }}>
      <DayInput label={fromLabel} value={from} max={to} onChange={(day) => onChange({ from: day })} />
      <DayInput label={toLabel} value={to} min={from} onChange={(day) => onChange({ to: day })} />
    </Group>
  );
}

/** The last day a field takes; it also keeps the year to four digits. */
const LAST_DAY = "2999-12-31";

/**
 * One day. While it is typed the field holds it; the filter hears of whole
 * days, and of none. Left with something else (the year 0026), the field shows
 * again what the list is filtered by.
 */
function DayInput({
  label,
  value = "",
  min,
  max,
  onChange,
}: {
  label: string;
  value?: string;
  min?: string;
  max?: string;
  onChange: (day: string | undefined) => void;
}) {
  const [input, setInput] = useState(value);
  // A change from elsewhere (back, a link) refills the field.
  const [shown, setShown] = useState(value);
  if (value !== shown) {
    setShown(value);
    setInput(value);
  }
  return (
    <FieldSize compact>
      <TextInput
        type="date"
        w={{ base: "100%", sm: 150 }}
        label={label}
        value={input}
        min={min}
        max={max ?? LAST_DAY}
        onBlur={() => setInput(value)}
        onChange={(e) => {
          const next = e.currentTarget.value;
          setInput(next);
          const day = dayOf(next);
          if ((day || !next) && day !== (value || undefined)) onChange(day);
        }}
      />
    </FieldSize>
  );
}
