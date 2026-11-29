import { reactive } from "vue";
import { ApiError, request } from "@/utils/request";

/** 排课表：按具体日期的一节课，数据来自 /api/v1/schedules。 */
export type AttendanceStatus = "pending" | "present" | "leave" | "absent";
export type HomeworkStatus = "pending" | "submitted" | "reviewed";
export type Rating = "" | "excellent" | "good" | "improve";

export interface HomeworkItem {
  id: string;
  title: string;
  status: HomeworkStatus;
}

export interface ExtraAttendance {
  id: string;
  name: string;
  status: AttendanceStatus;
  at: string;
}

export interface ScheduleLesson {
  id: string;
  studentId: string;
  studentName: string;
  grade: string;
  course: string;
  teacherId: string;
  teacher: string;
  date: string; // YYYY-MM-DD
  weekday: number; // 1=周一 … 7=周日
  start: string; // HH:mm
  end: string;
  room: string;
  color: string;
  attendance: AttendanceStatus;
  rating: Rating;
  note: string;
  photos: string[];
  homework: HomeworkItem[];
  remainingHours: number;
  extraAttendance: ExtraAttendance[];
  consumed: boolean;
  consumeNote: string;
  consumedAt: string;
}

export interface ScheduleTeacher {
  id: string;
  name: string;
}

interface ScheduleDTO {
  id: string;
  student_id: string;
  student_name: string;
  grade: string;
  course: string;
  teacher_id: string;
  teacher_name: string;
  date: string;
  start_time: string;
  end_time: string;
  room: string;
  color: string;
  attendance: AttendanceStatus;
  rating: Rating;
  note: string;
  photos: string[];
  homework: HomeworkItem[];
  extra_attendance: ExtraAttendance[];
  remaining_hours: number;
  consumed: boolean;
  consume_note?: string;
  consumed_at?: string;
}

export const COURSES = ["数学一对一", "物理班课", "英语一对一", "化学冲刺", "语文阅读"];
export const ROOMS = ["A301", "B202", "线上", "自习室"];
export const COLORS = ["teal", "amber", "indigo", "rose", "sage"];

export const gradeLabels: Record<string, string> = {
  c1: "初一",
  c2: "初二",
  c3: "初三",
  g1: "高一",
  g2: "高二",
  g3: "高三",
  other: "其他",
};

export const colorHex: Record<string, string> = {
  teal: "#0f766e",
  amber: "#b45309",
  indigo: "#4338ca",
  rose: "#9f1239",
  sage: "#4d7c5f",
};

export function weekdayOf(date: string): number {
  const [y, m, d] = date.split("-").map(Number);
  if (!y || !m || !d) return 1;
  return ((new Date(y, m - 1, d).getDay() + 6) % 7) + 1;
}

function mapLesson(dto: ScheduleDTO): ScheduleLesson {
  return {
    id: dto.id,
    studentId: dto.student_id,
    studentName: dto.student_name,
    grade: dto.grade,
    course: dto.course,
    teacherId: dto.teacher_id || "",
    teacher: dto.teacher_name || "",
    date: dto.date,
    weekday: weekdayOf(dto.date),
    start: dto.start_time.slice(0, 5),
    end: dto.end_time.slice(0, 5),
    room: dto.room,
    color: dto.color || "teal",
    attendance: dto.attendance || "pending",
    rating: dto.rating || "",
    note: dto.note || "",
    photos: dto.photos || [],
    homework: dto.homework || [],
    remainingHours: dto.remaining_hours || 0,
    extraAttendance: dto.extra_attendance || [],
    consumed: !!dto.consumed,
    consumeNote: dto.consume_note || "",
    consumedAt: dto.consumed_at || "",
  };
}

const state = reactive({
  lessons: [] as ScheduleLesson[],
  teachers: [] as ScheduleTeacher[],
  loading: false,
});

export interface CreateSchedulePayload {
  studentId: string;
  course: string;
  teacherId: string;
  date: string;
  start: string;
  end: string;
  room: string;
  color: string;
  repeatWeeks?: number;
}

export function useSchedule() {
  async function loadTeachers(): Promise<void> {
    try {
      const res = await request<{ items: ScheduleTeacher[] }>("/api/v1/schedules/teachers", "GET");
      state.teachers = res.items;
    } catch {
      state.teachers = [];
    }
  }

  async function fetchWeek(from: string, to: string): Promise<void> {
    state.loading = true;
    try {
      const res = await request<{ items: ScheduleDTO[] }>(
        `/api/v1/schedules?from=${from}&to=${to}`,
        "GET",
      );
      state.lessons = res.items.map(mapLesson);
    } finally {
      state.loading = false;
    }
  }

  async function fetchOne(id: string): Promise<ScheduleLesson | undefined> {
    try {
      const res = await request<{ schedule: ScheduleDTO }>(`/api/v1/schedules/${id}`, "GET");
      const lesson = mapLesson(res.schedule);
      const index = state.lessons.findIndex((item) => item.id === id);
      if (index >= 0) state.lessons[index] = lesson;
      else state.lessons.push(lesson);
      return lesson;
    } catch {
      return undefined;
    }
  }

  async function addLesson(input: CreateSchedulePayload): Promise<ScheduleLesson[]> {
    try {
      const res = await request<{ items: ScheduleDTO[]; created: number }>("/api/v1/schedules", "POST", {
        student_id: input.studentId,
        course: input.course,
        teacher_id: input.teacherId,
        date: input.date,
        start_time: input.start,
        end_time: input.end,
        room: input.room,
        color: input.color,
        repeat_weeks: input.repeatWeeks || 1,
      });
      const lessons = (res.items || []).map(mapLesson);
      state.lessons.push(...lessons);
      return lessons;
    } catch (e) {
      throw new Error(e instanceof ApiError ? e.message : "排课失败");
    }
  }

  async function updateLesson(id: string, patch: Record<string, unknown>): Promise<ScheduleLesson> {
    const res = await request<{ schedule: ScheduleDTO }>(`/api/v1/schedules/${id}`, "PATCH", patch);
    const lesson = mapLesson(res.schedule);
    const index = state.lessons.findIndex((item) => item.id === id);
    if (index >= 0) state.lessons[index] = lesson;
    return lesson;
  }

  async function removeLesson(id: string): Promise<void> {
    await request(`/api/v1/schedules/${id}`, "DELETE");
    const index = state.lessons.findIndex((item) => item.id === id);
    if (index >= 0) state.lessons.splice(index, 1);
  }

  function findLesson(id: string): ScheduleLesson | undefined {
    return state.lessons.find((item) => item.id === id);
  }

  return { state, loadTeachers, fetchWeek, fetchOne, addLesson, updateLesson, removeLesson, findLesson };
}

export function lessonMinutes(lesson: ScheduleLesson): number {
  const [sh, sm] = lesson.start.split(":").map(Number);
  const [eh, em] = lesson.end.split(":").map(Number);
  return Math.max(0, eh * 60 + em - (sh * 60 + sm));
}
