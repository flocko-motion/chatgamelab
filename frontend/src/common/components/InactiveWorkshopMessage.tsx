import { useState } from "react";
import { Stack, Card, Center, Button, Divider } from "@mantine/core";
import { IconSchoolOff, IconQrcode } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { EmphasisText, ItemText, LeadText } from "@components/typography";

import { GuestCodeDisplay } from "./share";
import { rememberedGuestCode } from "@/providers/AuthProvider";
import { speakableCode } from "@/common/lib/wordToken";

interface InactiveWorkshopMessageProps {
  onLogout: () => void;
}

export function InactiveWorkshopMessage({
  onLogout,
}: InactiveWorkshopMessageProps) {
  const { t } = useTranslation("common");
  // Read once: logging out clears the token, and a later render must not lose the
  // code while it is still on screen.
  const [token] = useState(() => rememberedGuestCode());
  const [showCode, setShowCode] = useState(false);

  return (
    <Center py="xl">
      <Card shadow="md" p="xl" radius="md" withBorder maw={700} w="100%">
        <Stack align="center" gap="lg">
          <IconSchoolOff size={64} color="var(--mantine-color-orange-5)" />
          <EmphasisText c="inherit" fw={600} ta="center">
            {t("workshop.inactive.title")}
          </EmphasisText>
          <LeadText c="dimmed" ta="center">
            {t("workshop.inactive.description")}
          </LeadText>

          {/* The code cannot be fetched here - the backend answers 403 before any
              handler runs - but the browser still holds it, and logging out throws
              it away. Offer it before that button. */}
          <ItemText ta="center" fw={500}>
            {token
              ? t("workshop.inactive.photoFirst")
              : t("workshop.inactive.noCode")}
          </ItemText>

          {token && !showCode && (
            <Button
              leftSection={<IconQrcode size={18} />}
              onClick={() => setShowCode(true)}
            >
              {t("workshop.inactive.showCode")}
            </Button>
          )}

          {token && showCode && (
            <>
              <Divider w="100%" />
              <GuestCodeDisplay
                token={token}
                words={speakableCode(token)}
              />
              <Divider w="100%" />
            </>
          )}

          <Button variant="subtle" color="gray" onClick={onLogout}>
            {t("logout")}
          </Button>
        </Stack>
      </Card>
    </Center>
  );
}
