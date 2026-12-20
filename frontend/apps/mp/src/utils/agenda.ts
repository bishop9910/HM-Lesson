export interface Lesson {
  id: string;
  date: string;
  start_time: string;
  end_time: string;
  course: string;
  attendance: string;
}
export interface Booking {
  id: string;
  start_at: string;
  status: string;
}

const pad = (n: number) => String(n).padStart(2, "0");

export function dayKey(day: Date, offset = 0): string {
  const d = new Date(day.getFullYear(), day.getMonth(), day.getDate() + offset);
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function localTime(d: Date): string {
  return `${dayKey(d)} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function upcoming(lessons: Lesson[], bookings: Booking[], now: Date) {
  const scheduled = lessons.filter(l => l.attendance === "pending").map(l => ({
    id: l.id, time: l.date + " " + l.start_time.slice(0, 5), date: l.date,
    title: l.course, source: "老师排课",
  }));
  const approved = bookings.filter(b => b.status === "approved").map(b => ({
    id: b.id, time: localTime(new Date(b.start_at)), date: "",
    title: "预约课程", source: "预约已通过",
  }));
  const start = localTime(now);
  const end = dayKey(now, 14);
  return [...scheduled, ...approved].filter(l => l.time >= start && l.time < end)
    .sort((a, b) => a.time.localeCompare(b.time));
}
