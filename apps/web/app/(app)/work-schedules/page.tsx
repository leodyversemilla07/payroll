"use client";

import { SectionGate, SectionHeader } from "@/components/workspace-section";
import { WorkSchedulesSection } from "@/features/work-schedules/work-schedules-section";

export default function WorkSchedulesPage() {
  return (
    <>
      <SectionHeader sectionId="work-schedules" />
      <SectionGate sectionId="work-schedules">
        <WorkSchedulesSection />
      </SectionGate>
    </>
  );
}
