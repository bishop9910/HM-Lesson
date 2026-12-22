import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useMaterialFiles, type MaterialFile } from "../src/pkg-teacher/composables/material-files";
import { uploadMaterial } from "../src/utils/cloud";

vi.mock("../src/utils/cloud", () => ({ uploadMaterial: vi.fn() }));
const upload = vi.mocked(uploadMaterial);
const pick = vi.fn<(options: UniNamespace.ChooseMessageFileOption) => void>();
function selection(...names: string[]) {
  return {
    errMsg: "chooseMessageFile:ok",
    tempFiles: names.map(name => ({ name, path: "tmp/" + name, size: 5, time: 0, type: "file" as const })),
  };
}

beforeEach(() => {
  vi.stubGlobal("uni", { chooseMessageFile: pick.mockReset() });
  upload.mockReset().mockResolvedValue("stored");
});
afterEach(() => { vi.unstubAllGlobals(); });

it("隐私声明缺失时提示管理员处理，用户取消则静默恢复", () => {
  const state = useMaterialFiles([]);
  state.chooseFiles();
  pick.mock.calls[0][0].fail?.({ errMsg: "chooseMessageFile:fail api scope is not declared in the privacy agreement" });
  expect(state.fileError.value).toContain("隐私保护指引");
  expect(state.choosing.value).toBe(false);
  state.chooseFiles();
  pick.mock.calls[1][0].fail?.({ errMsg: "chooseMessageFile:fail cancel" });
  expect(state.fileError.value).toBe("");
  expect(state.choosing.value).toBe(false);
  expect(upload).not.toHaveBeenCalled();
});

it("选择器抛错或返回空文件时允许重试", async () => {
  const state = useMaterialFiles([]);
  pick.mockImplementationOnce(() => { throw new Error("unsupported"); });
  state.chooseFiles();
  expect(state.fileError.value).toContain("无法打开");
  state.chooseFiles();
  await pick.mock.calls[1][0].success?.(selection());
  expect(state.fileError.value).toContain("重新选择");
  expect(state.choosing.value).toBe(false);
});

it("无回调时可取消，忽略旧结果且不打断新的选择", async () => {
  const state = useMaterialFiles([]);
  state.chooseFiles();
  state.chooseFiles();
  expect(pick).toHaveBeenCalledTimes(1);
  state.cancelChoice();
  state.chooseFiles();
  await pick.mock.calls[0][0].success?.(selection("old.pdf"));
  expect(state.choosing.value).toBe(true);
  expect(upload).not.toHaveBeenCalled();
});

it("按剩余名额选择和上传，上传期间及满九个时防重复", async () => {
  const files = Array.from({ length: 7 }, (_, i) => ({ name: "a.pdf", file_id: String(i) }));
  const state = useMaterialFiles(files);
  state.chooseFiles();
  const options = pick.mock.calls[0][0];
  expect(options.count).toBe(2);
  const pending = options.success?.(selection("1.pdf", "2.pdf", "3.pdf"));
  expect(state.uploading.value).toBe(true);
  state.chooseFiles();
  await pending;
  state.chooseFiles();
  expect(pick).toHaveBeenCalledTimes(1);
  expect(files).toHaveLength(9);
  expect(upload).toHaveBeenCalledTimes(2);
  expect(state.uploading.value).toBe(false);
});

it("多选中一次失败仍保留成功附件", async () => {
  const files: MaterialFile[] = [];
  const state = useMaterialFiles(files);
  upload.mockRejectedValueOnce(new Error("failed"));
  state.chooseFiles();
  await pick.mock.calls[0][0].success?.(selection("1.pdf", "2.pdf"));
  expect(files).toEqual([{ name: "2.pdf", file_id: "stored", size: 5 }]);
  expect(state.fileError.value).toContain("1 个文件上传失败");
  expect(state.uploading.value).toBe(false);
});
