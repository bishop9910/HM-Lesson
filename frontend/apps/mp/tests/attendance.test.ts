import { expect, it } from "vitest";
import { classKey, markRoster } from "../src/pkg-teacher/attendance";

it("同一老师、日期、课程与完整时段才合班", () => {
  const base = { id: "1", teacherId: "t", date: "2026-12-20", start: "09:00", end: "10:00", course: "英语", courseMode: "class" as const };
  expect(classKey(base)).toBe(classKey({ ...base, id: "2" }));
  for (const change of [{ teacherId: "u" }, { end: "10:30" }, { date: "2026-12-21" }, { courseMode: "one_on_one" as const }]) {
    expect(classKey(base)).not.toBe(classKey({ ...base, ...change }));
  }
});

it("逐人点名去重，失败继续，未扣费保留原因", async () => {
  const results: string[] = [];
  await markRoster(["1", "1", "2", "3"], "present", async (id, patch) => {
    if (id === "2") throw new Error("冲突");
    return { ...patch, consumed: id === "1", consumeNote: "已过期" };
  }, (id, message, failed) => results.push([id, message, failed].join("/")));
  expect(results).toEqual(["1/已扣课时/false", "2/冲突/true", "3/已过期/false"]);
});
