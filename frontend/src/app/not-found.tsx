import { Link } from "react-router";

import { t } from "../shared/lib/i18n";

export function NotFound() {
  return (
    <main>
      <h1>{t("app.not_found")}</h1>
      <Link to="/">{t("app.back_home")}</Link>
    </main>
  );
}
