import { t } from "../shared/lib/i18n";
import { ButtonLink } from "../shared/ui/button";
import { EmptyState } from "../shared/ui/feedback";

export function NotFound() {
  return (
    <EmptyState
      icon="search"
      title={t("app.not_found")}
      action={
        <ButtonLink to="/" variant="primary" icon="home">
          {t("app.back_home")}
        </ButtonLink>
      }
    />
  );
}
