import { expect, it } from "vitest";
import { messageTarget } from "../src/utils/portal-message";
import { resolveStudentId } from "../src/utils/portal-student";

const students = [{ id: "a", name: "甲" }, { id: "b", name: "乙" }];

it("切换孩子后只保留有效选择", () => {
  expect(resolveStudentId(students, "b")).toBe("b");
  expect(resolveStudentId(students.slice(0, 1), "b")).toBe("a");
  expect(resolveStudentId([], "a")).toBe("");
});

it.each([
  ["assignment", "/pages/portal/tasks/detail?id=source"],
  ["task", "/pages/portal/tasks/detail?id=assigned"],
  ["observation", "/pages/portal/student?id=b&observation=source"],
  ["booking", "/pages/portal/booking?student_id=b&focus=source"],
  ["schedule", "/pages/portal/booking?student_id=b&focus=source&date=2026-12-20"],
  ["unknown", ""],
])("按消息类型 %s 定位记录", (ref_type, target) => {
  expect(messageTarget({ ref_type, student_id: "b", ref_id: "source", assignment_id: "assigned",
    schedule_date: "2026-12-20" })).toBe(target);
});

it("缺少孩子或任务分配时不跳到其他孩子", () => {
  for (const ref_type of ["observation", "booking", "schedule", "task"]) {
    expect(messageTarget({ ref_type, ref_id: "source" })).toBe("");
  }
});
