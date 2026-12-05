import { ButtonLink } from "../../../shared/ui/button";

export function CreateBar({ to, label }: { to: string; label: string }) {
  return (
    <div className="flex justify-end">
      <ButtonLink to={to} variant="primary" icon="plus" className="w-full sm:w-auto">
        {label}
      </ButtonLink>
    </div>
  );
}
