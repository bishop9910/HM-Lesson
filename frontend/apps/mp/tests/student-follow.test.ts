import { beforeEach, expect, it, vi } from "vitest";
import { useStudentFollow } from "../src/pkg-teacher/composables/student-follow";
import { request } from "../src/utils/request";

vi.mock("../src/utils/request", () => ({ ApiError: class extends Error {}, request: vi.fn() }));
const post = vi.mocked(request);
beforeEach(() => { post.mockReset().mockResolvedValue({}); });

it("进入详情不弹窗，取消后重新打开时默认微信且清空内容", () => {
  const form = useStudentFollow("a", vi.fn());
  expect(form.draft.value).toBeNull();
  form.open();
  form.draft.value!.method = "phone";
  form.draft.value!.content = "草稿";
  form.close();
  expect(form.draft.value).toBeNull();
  form.open();
  expect(form.draft.value).toEqual({ method: "wechat", content: "", concern: "", next_action: "" });
  expect(post).not.toHaveBeenCalled();
});

it.each(["wechat", "phone", "offline", "other"] as const)("提交 %s 并防止重复保存", async method => {
  const saved = vi.fn();
  const form = useStudentFollow("a", saved);
  form.open();
  form.draft.value!.method = method;
  form.draft.value!.content = " 复习进度 ";
  const pending = form.submit();
  form.close();
  expect(form.draft.value).not.toBeNull();
  await form.submit();
  await pending;
  expect(post).toHaveBeenCalledTimes(1);
  expect(post).toHaveBeenCalledWith("/api/v1/students/a/follow-ups", "POST", {
    method, content: "复习进度", concern: "", next_action: "",
  });
  expect(saved).toHaveBeenCalledTimes(1);
  expect(form.draft.value).toBeNull();
});

it("空内容不提交，保存出错保留内容，重试成功清除错误", async () => {
  const form = useStudentFollow("a", vi.fn());
  form.open();
  await form.submit();
  expect(form.error.value).toContain("沟通内容");
  expect(post).not.toHaveBeenCalled();
  form.draft.value!.content = "复习进度";
  post.mockRejectedValueOnce(new Error());
  await form.submit();
  expect(form.draft.value?.content).toBe("复习进度");
  expect(form.error.value).toContain("保存失败");
  expect(form.saving.value).toBe(false);
  await form.submit();
  expect(form.error.value).toBe("");
  expect(form.draft.value).toBeNull();
});
