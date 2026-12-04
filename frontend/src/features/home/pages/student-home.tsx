import { t } from "../../../shared/lib/i18n";

export default function StudentHome() {
  return (
    <section aria-labelledby="parent-summary">
      <h2 id="parent-summary">{t("home.parent_summary_title")}</h2>
    </section>
  );
}
