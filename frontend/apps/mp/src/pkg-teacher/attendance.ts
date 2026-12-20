import type { AttendanceStatus, ScheduleLesson } from "./composables/schedule";

export function classKey(lesson: Pick<ScheduleLesson, "id" | "date" | "teacherId" | "start" | "end" | "course" | "courseMode">) {
  if (lesson.courseMode !== "class" || !lesson.teacherId) return lesson.id;
  return JSON.stringify([lesson.date, lesson.teacherId, lesson.start, lesson.end, lesson.course]);
}

type Result = Pick<ScheduleLesson, "consumed" | "consumeNote" | "attendance">;

export async function markRoster(ids: string[], status: AttendanceStatus,
  save: (id: string, patch: { attendance: AttendanceStatus }) => Promise<Result>,
  report: (id: string, message: string, failed: boolean) => void) {
  for (const id of new Set(ids)) {
    try {
      const row = await save(id, { attendance: status });
      if (row.attendance !== status) throw new Error("点名状态已变化，请刷新");
      report(id, row.consumed ? "已扣课时" : row.consumeNote || "未扣课时", false);
    } catch (err) {
      report(id, err instanceof Error ? err.message : "保存失败，请重试", true);
    }
  }
}
