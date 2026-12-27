import { Checkbox, Radio, Stack, Textarea } from "@mantine/core";
import type { FeedbackQuestionView } from "@/api/types";
import { MAX_ANSWER } from "../lib/answers";

interface AnswerFieldProps {
  question: FeedbackQuestionView;
  /** The text written, or the options chosen. */
  values: string[];
  onChange: (values: string[]) => void;
}

/** Every question's label in the size of a text question's; set on the label alone, so the options keep theirs. */
const LABEL = { fz: "md" } as const;

/** One question of a feedback form as the player answers it. A single choice can be taken back. */
export function AnswerField({ question, values, onChange }: AnswerFieldProps) {
  switch (question.kind) {
    case "text":
      return (
        <Textarea
          label={question.text}
          value={values[0] ?? ""}
          onChange={(e) => onChange([e.currentTarget.value])}
          maxLength={MAX_ANSWER}
          autosize
          minRows={2}
          maxRows={8}
        />
      );
    case "single":
      return (
        <Radio.Group
          label={question.text}
          labelProps={LABEL}
          value={values[0] ?? null}
          onChange={(value) => onChange([value])}
        >
          <Stack gap="xs" mt="xs">
            {question.options.map((option) => (
              <Radio
                key={option}
                value={option}
                label={option}
                onClick={() => values[0] === option && onChange([])}
              />
            ))}
          </Stack>
        </Radio.Group>
      );
    case "multiple":
      return (
        <Checkbox.Group label={question.text} labelProps={LABEL} value={values} onChange={onChange}>
          <Stack gap="xs" mt="xs">
            {question.options.map((option) => (
              <Checkbox key={option} value={option} label={option} />
            ))}
          </Stack>
        </Checkbox.Group>
      );
  }
}
