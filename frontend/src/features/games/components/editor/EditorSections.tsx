import { Select, Stack, Textarea, TextInput } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ChangedField } from "@components/SettingField";
import { Label } from "@components/typography";
import { lockedUnless } from "../../lib/locked";
import { genreWording, joinDuo, NAME_MAX, splitDuo, STATUS_FIELDS_MAX, type RequiredField } from "../../lib/editorPages";
import type { GameEditor } from "../../hooks/useGameEditor";
import { useThemeOptions } from "../../hooks/useEditorChoices";
import { StatusFieldsEditor } from "../StatusFieldsEditor";
import { useTalkingHead } from "../../hooks/useGenreFields";
import { GameCoverSection } from "../GameCoverSection";
import { GameHeadSection } from "../GameHeadSection";

interface SectionProps {
  editor: GameEditor;
  /** Whether the genre reads a game field. */
  shows: (field: "statusFields" | "imageStyle" | "voiceStyle") => boolean;
}

/** What a field says when it will not do yet. */
function useProblemText(editor: GameEditor) {
  const { t } = useTranslation("common");
  return (field: RequiredField) => {
    const key = editor.fieldError(field);
    return key && t(key);
  };
}

/** Card: what players see in the gallery, the title and a description. */
export function CardSection({ editor }: SectionProps) {
  const { t } = useTranslation("common");
  const { values, set, rights } = editor;
  const problem = useProblemText(editor);
  const wording = genreWording(values.genre);
  return (
    <Stack gap="lg">
      <ChangedField changed={editor.changed("name")}>
        <TextInput
          label={t("games.editor.card.title")}
          placeholder={t(`games.editor.card.${wording}.titlePlaceholder`)}
          description={
            rights.card ? t("games.editor.card.titleHint", { length: values.name.length, max: NAME_MAX }) : undefined
          }
          value={values.name}
          onChange={(e) => set("name", e.target.value)}
          error={problem("name")}
          maxLength={NAME_MAX}
          {...lockedUnless(rights.card)}
          required
          data-autofocus
        />
      </ChangedField>
      <ChangedField changed={editor.changed("description")}>
        <Textarea
          label={t("games.editor.card.description")}
          description={t("games.editor.card.descriptionHint")}
          placeholder={t(`games.editor.card.${wording}.descriptionPlaceholder`)}
          value={values.description}
          onChange={(e) => set("description", e.target.value)}
          minRows={2}
          autosize
          {...lockedUnless(rights.card)}
        />
      </ChangedField>
    </Stack>
  );
}

/**
 * Story: the deeper part. An Adventure says what it is about and how it
 * begins, then the values it tracks; an Encounter who the character is and
 * how they greet the player; a Duo who its two characters are, in two fields
 * kept in the game's one scenario, and the scene they are in.
 */
export function StorySection({ editor, shows }: SectionProps) {
  const { t } = useTranslation("common");
  const { values, set, rights } = editor;
  const problem = useProblemText(editor);
  const wording = genreWording(values.genre);
  const [first, second] = splitDuo(values.systemMessageScenario);
  const [storedFirst, storedSecond] = splitDuo(editor.stored?.systemMessageScenario ?? values.systemMessageScenario);
  return (
    <Stack gap="lg">
      {wording === "duo" ? (
        <>
          <ChangedField changed={first !== storedFirst}>
            <Textarea
              label={t("games.editor.story.duo.firstCharacter")}
              description={t("games.editor.story.duo.firstCharacterHint")}
              placeholder={t("games.editor.story.duo.firstCharacterPlaceholder")}
              value={first}
              error={problem("systemMessageScenario")}
              onChange={(e) => set("systemMessageScenario", joinDuo(e.target.value, second))}
              minRows={4}
              autosize
              {...lockedUnless(rights.content)}
              required
            />
          </ChangedField>
          <ChangedField changed={second !== storedSecond}>
            <Textarea
              label={t("games.editor.story.duo.secondCharacter")}
              description={t("games.editor.story.duo.secondCharacterHint")}
              placeholder={t("games.editor.story.duo.secondCharacterPlaceholder")}
              value={second}
              error={problem("secondCharacter")}
              onChange={(e) => set("systemMessageScenario", joinDuo(first, e.target.value))}
              minRows={4}
              autosize
              {...lockedUnless(rights.content)}
              required
            />
          </ChangedField>
        </>
      ) : (
        <ChangedField changed={editor.changed("systemMessageScenario")}>
          <Textarea
            label={t(`games.editor.story.${wording}.scenario`)}
            description={t(`games.editor.story.${wording}.scenarioHint`)}
            placeholder={t(`games.editor.story.${wording}.scenarioPlaceholder`)}
            value={values.systemMessageScenario}
            error={problem("systemMessageScenario")}
            onChange={(e) => set("systemMessageScenario", e.target.value)}
            minRows={5}
            autosize
            {...lockedUnless(rights.content)}
            required
          />
        </ChangedField>
      )}
      <ChangedField changed={editor.changed("systemMessageGameStart")}>
        <Textarea
          label={t(`games.editor.story.${wording}.gameStart`)}
          description={t(`games.editor.story.${wording}.gameStartHint`)}
          placeholder={t(`games.editor.story.${wording}.gameStartPlaceholder`)}
          value={values.systemMessageGameStart}
          error={problem("systemMessageGameStart")}
          onChange={(e) => set("systemMessageGameStart", e.target.value)}
          minRows={3}
          autosize
          {...lockedUnless(rights.content)}
          required
        />
      </ChangedField>
      {shows("statusFields") && (
        <ChangedField changed={editor.changed("statusFields")} choice>
          <StatusFieldsEditor
            value={values.statusFields}
            onChange={(next) => set("statusFields", next)}
            {...lockedUnless(rights.content)}
            max={STATUS_FIELDS_MAX}
            maxHint={t("games.statusFieldsEditor.maxHint")}
          />
        </ChangedField>
      )}
    </Stack>
  );
}

/** Look: the pictures' style, the cover, the character's head, and the page the game is played in. */
export function LookSection({ editor, shows }: SectionProps) {
  const { t } = useTranslation("common");
  const { values, set, rights } = editor;
  const problem = useProblemText(editor);
  const themeOptions = useThemeOptions(values.theme);
  const talkingHead = useTalkingHead(values.genre);
  return (
    <Stack gap="lg">
      {shows("imageStyle") && (
        <ChangedField changed={editor.changed("imageStyle")}>
          <TextInput
            label={t("games.editor.look.imageStyle")}
            description={t("games.editor.look.imageStyleHint")}
            placeholder={t("games.editor.look.imageStylePlaceholder")}
            value={values.imageStyle}
            error={problem("imageStyle")}
            onChange={(e) => set("imageStyle", e.target.value)}
            {...lockedUnless(rights.content)}
            required
          />
        </ChangedField>
      )}
      <Stack gap={4}>
        <Label>{t("games.cover.title")}</Label>
        <GameCoverSection game={editor.creating ? undefined : editor.game} mayEdit={rights.card} />
      </Stack>
      {talkingHead && !editor.creating && editor.game && (
        <Stack gap={4}>
          <Label>{t("games.head.title")}</Label>
          <GameHeadSection gameId={editor.game.id} mayEdit={rights.card} />
        </Stack>
      )}
      <ChangedField changed={editor.changed("theme")}>
        <Select
          label={t("games.editFields.theme")}
          description={t("games.editFields.themeHint")}
          placeholder={t("games.editFields.themeDefault")}
          data={themeOptions}
          value={values.theme || null}
          onChange={(next) => set("theme", next ?? "")}
          clearable
          searchable
          {...lockedUnless(rights.card)}
        />
      </ChangedField>
    </Stack>
  );
}
