import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useSetApiKeyBudget, type OwnApiKey } from "@/api/hooks";
import type { BudgetState } from "@/api/types";
import { useConfirmLeave, useUnsavedChanges } from "@/common/hooks/useUnsavedChanges";
import { formatBudgetEuros, formatDay, formatEuros } from "@/common/lib/formatters";

/** A key's budget as its card shows it, every value already in words. */
export interface KeyBudgetSummary {
  state: BudgetState;
  /** Whether the key has a budget at all. */
  hasBudget: boolean;
  spent: string;
  /** The two amounts; one not set is a dash. */
  economy: string;
  stop: string;
  renews: string;
  /** What a turn has cost on average lately; null before any turn. */
  turnCost: string | null;
  /** The month's spending against the two amounts; null without a budget. */
  bar: BudgetBar | null;
}

/**
 * The month's spending as a bar: the part spent within budget, the part
 * spent economically and the part beyond the stop, each a share of the bar
 * in percent, and where the economy amount lies on it.
 */
export interface BudgetBar {
  sections: { state: BudgetState; value: number }[];
  /** The economy amount's place on the bar in percent; null where it ends the bar. */
  economyAt: number | null;
}

/**
 * The bar for what a key spent against its amounts, in euros. It runs to the
 * stop amount, or to the economy amount where there is no stop, and further
 * where the spending went beyond.
 */
export function budgetBar(spent: number, economy?: number, stop?: number): BudgetBar | null {
  const end = stop ?? economy;
  if (end === undefined) return null;
  const scale = Math.max(end, spent);
  const share = (amount: number) => (Math.max(0, amount) / scale) * 100;
  const openUntil = economy ?? end;
  const sections: BudgetBar["sections"] = [
    { state: "open", value: share(Math.min(spent, openUntil)) },
    { state: "economical", value: economy === undefined ? 0 : share(Math.min(spent, stop ?? spent) - economy) },
    { state: "spent", value: stop === undefined ? 0 : share(spent - stop) },
  ];
  return {
    sections: sections.filter((section) => section.value > 0),
    economyAt: economy !== undefined && stop !== undefined ? share(economy) : null,
  };
}

/** An amount in whole euros as typed; empty is none. */
function parseEuros(text: string): { euros: number | undefined; valid: boolean } {
  const trimmed = text.trim();
  if (trimmed === "") return { euros: undefined, valid: true };
  if (!/^\d+$/.test(trimmed)) return { euros: undefined, valid: false };
  const euros = Number(trimmed);
  return { euros, valid: euros > 0 };
}

/** An amount as its field shows it; none is empty. */
function toField(euros: number | undefined): string {
  return euros === undefined ? "" : String(euros);
}

/**
 * A key's monthly budget on its owner's key page: what the card shows of it,
 * and the dialog that sets its two amounts. From the first amount the key
 * pays only for economy, text only; from the second it pays nothing more
 * that month.
 */
export function useKeyBudget() {
  const { i18n } = useTranslation();
  const locale = i18n.language;
  const setBudget = useSetApiKeyBudget();
  const [editing, setEditing] = useState<OwnApiKey | null>(null);
  const [economy, setEconomy] = useState("");
  const [stop, setStop] = useState("");

  const summary = (item: OwnApiKey): KeyBudgetSummary => {
    const b = item.budget;
    return {
      state: b.state,
      hasBudget: b.economyEur !== undefined || b.stopEur !== undefined,
      spent: formatBudgetEuros(b.spentEur, locale),
      economy: formatBudgetEuros(b.economyEur, locale),
      stop: formatBudgetEuros(b.stopEur, locale),
      renews: formatDay(b.renews, locale),
      turnCost: b.turnCostEur === undefined ? null : formatEuros(b.turnCostEur, locale),
      bar: budgetBar(b.spentEur, b.economyEur, b.stopEur),
    };
  };

  const open = (item: OwnApiKey) => {
    setEconomy(toField(item.budget.economyEur));
    setStop(toField(item.budget.stopEur));
    setEditing(item);
  };

  const economyParsed = parseEuros(economy);
  const stopParsed = parseEuros(stop);
  /** The stop must lie above the economy amount where both are set. */
  const stopTooLow =
    economyParsed.euros !== undefined && stopParsed.euros !== undefined && stopParsed.euros <= economyParsed.euros;
  const valid = economyParsed.valid && stopParsed.valid && !stopTooLow;

  const economyChanged = !!editing && economy.trim() !== toField(editing.budget.economyEur);
  const stopChanged = !!editing && stop.trim() !== toField(editing.budget.stopEur);
  useUnsavedChanges((economyChanged || stopChanged) && !setBudget.isPending);
  const confirmLeave = useConfirmLeave();

  const save = async () => {
    if (!editing?.selfShare || !valid) return;
    try {
      await setBudget.mutateAsync({
        id: editing.selfShare.id,
        request: { economyEur: economyParsed.euros, stopEur: stopParsed.euros },
      });
      setEditing(null);
    } catch {
      // shown by the mutation's error handler
    }
  };

  return {
    summary,
    /** The dialog that sets a key's budget. */
    modal: {
      item: editing,
      opened: editing !== null,
      open,
      /** Asks first while an amount is unsaved. */
      close: async () => {
        if (await confirmLeave()) setEditing(null);
      },
      cancel: () => setEditing(null),
      economy: { value: economy, set: setEconomy, invalid: !economyParsed.valid, changed: economyChanged },
      stop: { value: stop, set: setStop, invalid: !stopParsed.valid, changed: stopChanged, belowEconomy: stopTooLow },
      summary: editing ? summary(editing) : null,
      /** The bar for the amounts as typed, so the owner sees where they fall. */
      bar: editing
        ? budgetBar(editing.budget.spentEur, economyParsed.euros, stopParsed.euros)
        : null,
      save,
      saving: setBudget.isPending,
      valid,
    },
  };
}
