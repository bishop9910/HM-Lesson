import { STUDENT_GRADE_LABELS } from "../utils/student-filter";

export type HoursAction = "purchase" | "adjust";

export function gradeName(grade: string) {
  return STUDENT_GRADE_LABELS[grade] || grade || "未填年级";
}

export function formatHours(value: number) {
  return String(Number(value.toFixed(2)));
}

export function hoursChange(action: HoursAction, amount: string, deduct: boolean, note: string) {
  const hours = Number(amount);
  const reason = note.trim();
  if (!Number.isFinite(hours) || hours <= 0) return { error: "请输入大于 0 的课时数" } as const;
  if (action === "purchase") return { body: { hours, reason } } as const;
  if (!reason) return { error: "请填写调整原因" } as const;
  return { body: { delta_hours: deduct ? -hours : hours, reason } } as const;
}
