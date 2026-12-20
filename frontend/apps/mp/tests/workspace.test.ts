import { createPinia, setActivePinia } from "pinia";
import { describe, expect, it, vi } from "vitest";
import { dayKey, upcoming, type Lesson } from "../src/utils/agenda";
import { teacherMenu } from "../src/pkg-teacher/menu";
import { useReviewQueue } from "../src/pkg-teacher/review-queue";
import { installPageLoading } from "../src/utils/page-loading";

describe("家长课表", () => {
  const now = new Date(2026, 11, 31, 12);
  const lesson: Lesson = {
    id: "lesson", course: "数学", date: "2027-01-01", attendance: "pending",
    start_time: "13:00", end_time: "14:00",
  };
  it("只显示未来两周，跨年按本地日期排序", () => {
    expect(dayKey(now, 1)).toBe("2027-01-01");
    expect(upcoming([
      lesson, { ...lesson, date: dayKey(now, 14) },
      { ...lesson, date: dayKey(now), start_time: "11:59" }, { ...lesson, attendance: "leave" },
    ], [], now)).toHaveLength(1);
  });
  it("预约按审核状态过滤并标明来源，同时间保留两条独立记录", () => {
    const booking = { id: "booking", start_at: new Date(2027, 0, 1, 13).toISOString(), status: "approved" };
    const result = upcoming([lesson], [booking, { ...booking, status: "pending" }, { ...booking, status: "rejected" }], now);
    expect(result.map(item => item.source)).toEqual(["老师排课", "预约已通过"]);
    expect(result[1].time).toBe("2027-01-01 13:00");
  });
});

describe("教师工作台", () => {
  function keys(isOwner: boolean, isSystem: boolean) {
    return ["教学", "课表", "学员", "我的"].flatMap(tab => teacherMenu(tab, { isOwner, isSystem })).map(e => e.key);
  }
  it("角色分组不丢入口", () => {
    expect(new Set(keys(true, true)).size).toBe(19);
    expect(keys(true, false)).not.toContain("system");
    expect(keys(true, false)).toEqual(expect.arrayContaining(["staff", "import", "guardians"]));
  });
  it("助教只显示允许的菜单", () => {
    const menu = keys(false, false);
    expect(menu).toContain("reviews");
    for (const restricted of ["system", "staff", "import", "guardians"]) expect(menu).not.toContain(restricted);
  });
  it("按筛选顺序跨任务批阅，不持久化学员内容", () => {
    setActivePinia(createPinia());
    const queue = useReviewQueue();
    const items = ["a", "b", "c"].map(id => ({ id, task_id: "task-" + id, comment: "评语" }));
    queue.start(items, "b");
    expect(queue.targets[0]).toEqual({ id: "b", task_id: "task-b" });
    expect(queue.advance()?.id).toBe("c");
    expect(queue.advance()).toBeUndefined();
    queue.start(items, "removed");
    expect(queue.targets).toHaveLength(0);
  });
});

it("导航进行中忽略连点，完成后放行，返回栈不拦截", () => {
  const addInterceptor = vi.fn();
  vi.stubGlobal("uni", { addInterceptor });
  try {
    installPageLoading();
    expect(addInterceptor.mock.calls.map(call => call[0])).toEqual(["navigateTo"]);
    const hooks = addInterceptor.mock.calls[0][1];
    expect(hooks.invoke()).not.toBe(false);
    expect(hooks.invoke()).toBe(false);
    hooks.complete();
    expect(hooks.invoke()).not.toBe(false);
  } finally {
    vi.unstubAllGlobals();
  }
});
