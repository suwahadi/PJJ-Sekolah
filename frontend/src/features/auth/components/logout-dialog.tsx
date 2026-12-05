import { t } from "../../../shared/lib/i18n";
import { ConfirmDialog } from "../../../shared/ui/layout";
import { useLogout } from "../api/auth";

export function LogoutDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const logout = useLogout();
  return (
    <ConfirmDialog
      open={open}
      title={t("auth.logout_title")}
      message={t("auth.logout_body")}
      confirmLabel={t("auth.logout")}
      danger
      pending={logout.isPending}
      error={logout.error}
      onConfirm={() => logout.mutate()}
      onClose={onClose}
    />
  );
}
