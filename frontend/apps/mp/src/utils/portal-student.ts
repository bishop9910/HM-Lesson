export interface PortalStudentLike {
  id: string;
  name: string;
  grade?: string;
  school?: string;
  group_code?: string;
}

const STORAGE_KEY = "hm_portal_student_id";

export const gradeLabels: Record<string, string> = {
  c1: "初一",
  c2: "初二",
  c3: "初三",
  g1: "高一",
  g2: "高二",
  g3: "高三",
  other: "其他",
};

export const groupLabels: Record<string, string> = {
  class_active: "班课在读",
  one_on_one: "一对一在读",
  intent: "待转化意向",
  visitor: "咨询访客",
};

export function readSelectedStudentId(): string {
  return (uni.getStorageSync(STORAGE_KEY) as string) || "";
}

export function writeSelectedStudentId(id: string): void {
  if (id) {
    uni.setStorageSync(STORAGE_KEY, id);
    return;
  }
  uni.removeStorageSync(STORAGE_KEY);
}

/**
 * 优先用页面参数，其次用门户里记住的孩子；都失效时退回第一个。
 * 只看 id 是否仍属于当前家长，避免孩子被解绑后继续显示旧数据。
 */
export function resolveStudentId(
  students: readonly PortalStudentLike[],
  preferred?: string,
): string {
  if (students.length === 0) return "";
  const wanted = preferred || readSelectedStudentId();
  if (wanted && students.some((student) => student.id === wanted)) return wanted;
  return students[0].id;
}

export function gradeLabel(code?: string): string {
  if (!code) return "";
  return gradeLabels[code] || code;
}

export function groupLabel(code?: string): string {
  if (!code) return "";
  return groupLabels[code] || code;
}
