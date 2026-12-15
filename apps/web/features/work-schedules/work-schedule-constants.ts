"use client";

/**
 * ISO weekday numbering (1 = Monday … 7 = Sunday) is used everywhere a
 * work schedule's working days are stored or exchanged. The API validates
 * the same range, so the portal and the server cannot disagree about which
 * days a schedule covers.
 */
export const ISO_WEEKDAYS = [
  { value: 1, short: "Mon", long: "Monday" },
  { value: 2, short: "Tue", long: "Tuesday" },
  { value: 3, short: "Wed", long: "Wednesday" },
  { value: 4, short: "Thu", long: "Thursday" },
  { value: 5, short: "Fri", long: "Friday" },
  { value: 6, short: "Sat", long: "Saturday" },
  { value: 7, short: "Sun", long: "Sunday" },
] as const;

/**
 * The approved annual divisors. The divisor converts a monthly rate into a
 * daily rate, so it has to match the number of days the employee actually
 * works in a year:
 *
 * - 261 — five-day week (52 weeks × 5 days, plus statutory adjustments).
 * - 313 — six-day week.
 * - 365 — continuous operations, every day of the year.
 */
export const WORK_DAY_DIVISORS = [
  {
    value: 261,
    label: "261 days — five-day week",
    description: "Monday to Friday. The standard Philippine office week.",
  },
  {
    value: 313,
    label: "313 days — six-day week",
    description: "One rest day per week, six days worked.",
  },
  {
    value: 365,
    label: "365 days — continuous operations",
    description: "Every day of the year, including rest days.",
  },
] as const;

export type WorkDayDivisor = (typeof WORK_DAY_DIVISORS)[number]["value"];

export function formatWorkingWeekdays(workingWeekdays: readonly number[]) {
  const days = [...workingWeekdays].sort((a, b) => a - b);
  if (days.length === 0) return "No working days";
  if (days.length === 7) return "Every day";
  const selected = days.map(
    (day) => ISO_WEEKDAYS.find((entry) => entry.value === day)?.short ?? "?",
  );
  if (selected.length === 5 && days.join(",") === "1,2,3,4,5") {
    return "Monday to Friday";
  }
  if (selected.length === 6 && days.join(",") === "1,2,3,4,5,6") {
    return "Monday to Saturday";
  }
  return selected.join(", ");
}

export function formatShiftDuration(
  dailyMinutes: number,
  breakMinutes: number,
) {
  const netMinutes = dailyMinutes - breakMinutes;
  const hours = Math.floor(netMinutes / 60);
  const minutes = netMinutes % 60;
  const shift = hours > 0 ? `${hours}h` : "";
  const remainder = minutes > 0 ? `${minutes}m` : "";
  return `${shift}${remainder}`.trim() || "0m";
}
