import { useState } from "react";

import { usePublicSettings } from "../../../shared/hooks/use-branding";
import { t } from "../../../shared/lib/i18n";
import { PageHeader, Segmented } from "../../../shared/ui/layout";
import { CatalogSection } from "../components/catalog-section";
import { ClassesSection } from "../components/classes-section";
import { YearsSection } from "../components/years-section";
import { hasMajors } from "../lib/levels";

type Section = "years" | "classes" | "subjects" | "majors";

export default function AcademicPage() {
  const settings = usePublicSettings();
  const [section, setSection] = useState<Section>("years");
  const sections: { id: Section; label: string }[] = [
    { id: "years", label: t("academic.section_years") },
    { id: "classes", label: t("academic.section_classes") },
    { id: "subjects", label: t("academic.section_subjects") },
    ...(hasMajors(settings.data?.["academic.level"])
      ? [{ id: "majors" as const, label: t("academic.section_majors") }]
      : []),
  ];
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("nav.academic")} description={t("academic.page_intro")} />
      <Segmented items={sections} value={section} onChange={setSection} label={t("nav.academic")} />
      <div role="tabpanel">
        {section === "years" && <YearsSection />}
        {section === "classes" && <ClassesSection />}
        {section === "subjects" && <CatalogSection kind="subjects" />}
        {section === "majors" && <CatalogSection kind="majors" />}
      </div>
    </div>
  );
}
