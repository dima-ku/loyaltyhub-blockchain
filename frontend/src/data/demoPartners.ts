import type { Partner } from "../api/types.ts";

/**
 * The fictional demo partners of the seed (scripts/seed.mjs), for the static landing that has no
 * API. Names and rates match the seed; the IDs are placeholders.
 */
export const DEMO_PARTNERS: Partner[] = [
  {
    id: "00000000-0000-4000-8000-000000000001",
    company_name: "Kettle & Fern",
    status: "active",
    bonus_percent: 10,
    created_at: "2026-12-04T09:00:00Z",
  },
  {
    id: "00000000-0000-4000-8000-000000000002",
    company_name: "Larkspur Books",
    status: "active",
    bonus_percent: 10,
    created_at: "2026-12-04T09:00:01Z",
  },
  {
    id: "00000000-0000-4000-8000-000000000003",
    company_name: "Ninefold Bakery",
    status: "active",
    bonus_percent: 10,
    created_at: "2026-12-04T09:00:02Z",
  },
];
