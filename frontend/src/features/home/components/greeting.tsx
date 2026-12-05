import { formatDate } from "../../../shared/lib/format";
import { serverNow } from "../../../shared/lib/server-clock";
import { t } from "../../../shared/lib/i18n";
import { PageHeader } from "../../../shared/ui/layout";
import { useMe } from "../../auth/api/auth";

export function Greeting() {
  const me = useMe();
  const name = me.data?.user.full_name.split(/\s+/)[0] ?? "";
  return <PageHeader eyebrow={formatDate(new Date(serverNow()))} title={t("home.greeting", { name })} />;
}
