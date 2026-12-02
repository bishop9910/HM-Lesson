export interface StudentLike {
  id: string;
  name: string;
  grade?: string;
  group_code?: string;
}

export const STUDENT_GROUP_FILTERS = [
  { value: "", label: "全部分组" },
  { value: "class_active", label: "班课" },
  { value: "one_on_one", label: "一对一" },
  { value: "intent", label: "待转化" },
  { value: "visitor", label: "访客" },
];

export const STUDENT_GRADE_FILTERS = [
  { value: "", label: "全部年级" },
  { value: "c1", label: "初一" },
  { value: "c2", label: "初二" },
  { value: "c3", label: "初三" },
  { value: "g1", label: "高一" },
  { value: "g2", label: "高二" },
  { value: "g3", label: "高三" },
  { value: "other", label: "其他" },
];

export const STUDENT_GRADE_LABELS: Record<string, string> = STUDENT_GRADE_FILTERS.reduce(
  (acc, item) => {
    if (item.value) acc[item.value] = item.label;
    return acc;
  },
  {} as Record<string, string>,
);

export const STUDENT_GROUP_LABELS: Record<string, string> = STUDENT_GROUP_FILTERS.reduce(
  (acc, item) => {
    if (item.value) acc[item.value] = item.label;
    return acc;
  },
  {} as Record<string, string>,
);

export function filterStudents<T extends StudentLike>(
  list: T[],
  group: string,
  grade: string,
): T[] {
  return list.filter((item) => {
    if (group && item.group_code !== group) return false;
    if (grade && item.grade !== grade) return false;
    return true;
  });
}
