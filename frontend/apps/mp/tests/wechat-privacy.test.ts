import { afterEach, expect, it, vi } from "vitest";
import { useImagePicker, wechatActionError } from "../src/utils/wechat-privacy";

afterEach(() => { vi.unstubAllGlobals(); });

it.each([
  ["image", "选中的照片或视频"],
  ["file", "选中的文件"],
  ["reminder", "作业提醒"],
] as const)("微信隐私声明缺失时提示对应操作 %s", (action, hint) => {
  const text = wechatActionError({ errno: 112 }, action);
  expect(text).toContain(hint);
  expect(text).toContain("隐私保护指引");
  expect(wechatActionError({ errMsg: "fail cancel" }, action)).toBe("");
});

it("选图拦截后重试立即清除提示，其他页面状态独立，成功仍交给原上传流程", () => {
  const pick = vi.fn<(options: UniNamespace.ChooseImageOptions) => void>();
  vi.stubGlobal("uni", { chooseImage: pick });
  const form = useImagePicker();
  const other = useImagePicker();
  const success = vi.fn();
  form.pickImages({ count: 3, success });
  pick.mock.calls[0][0].fail?.({ errMsg: "chooseImage:fail api scope is not declared in the privacy agreement" });
  expect(form.imageError.value).toContain("隐私保护指引");
  expect(other.imageError.value).toBe("");
  expect(success).not.toHaveBeenCalled();
  form.pickImages({ count: 3, success });
  expect(form.imageError.value).toBe("");
  const options = pick.mock.calls[1][0];
  expect(options).toMatchObject({ count: 3, sizeType: ["compressed"], sourceType: ["camera", "album"] });
  expect(options.success).toBe(success);
  options.fail?.({ errMsg: "chooseImage:fail cancel" });
  expect(form.imageError.value).toBe("");
});

it("同步抛错和设备权限不足时不误报为声明缺失", () => {
  vi.stubGlobal("uni", { chooseImage: () => { throw new Error("chooseImage:fail auth deny"); } });
  const form = useImagePicker();
  form.pickImages({ count: 1, success: vi.fn() });
  expect(form.imageError.value).toContain("相机或相册权限");
  expect(wechatActionError({ errMsg: "chooseImage:fail privacy permission is not authorized" }, "image")).toContain("隐私授权");
  expect(wechatActionError("unknown", "image")).toContain("重试");
});
