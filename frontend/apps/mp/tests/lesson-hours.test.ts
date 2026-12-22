import { expect, it } from "vitest";
import { formatHours, gradeName, hoursChange } from "../src/pkg-teacher/lesson-hours";

it("课时台账展示中文年级，保留小数并省略无意义的尾零", () => {
  expect(gradeName("g1")).toBe("高一");
  expect(gradeName("")).toBe("未填年级");
  expect([0, 10, 1.5, -0.25].map(formatHours)).toEqual(["0", "10", "1.5", "-0.25"]);
});

it("充值只提交正课时，备注可选", () => {
  expect(hoursChange("purchase", "2.5", false, "")).toEqual({ body: { hours: 2.5, reason: "" } });
});

it.each([true, false])("调整按扣减开关 %s 设置课时正负，原因必填", deduct => {
  expect(hoursChange("adjust", "1.5", deduct, "  ")).toHaveProperty("error");
  expect(hoursChange("adjust", "1.5", deduct, " 补录 ")).toEqual({
    body: { delta_hours: deduct ? -1.5 : 1.5, reason: "补录" },
  });
});

it.each(["", "0", "-1", "NaN", "Infinity"])("拦截非法数量 %s，避免重复取负", amount => {
  expect(hoursChange("purchase", amount, false, "")).toHaveProperty("error");
  expect(hoursChange("adjust", amount, true, "补录")).toHaveProperty("error");
});
