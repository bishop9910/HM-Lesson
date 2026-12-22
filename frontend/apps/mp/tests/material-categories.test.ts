import { beforeEach, expect, it, vi } from "vitest";
import { useMaterialCategories } from "../src/pkg-teacher/composables/material-categories";
import { request } from "../src/utils/request";

vi.mock("../src/utils/request", () => ({ request: vi.fn() }));
const get = vi.mocked(request);
const items = [{ id: "a", name: "讲义" }, { id: "b", name: "试卷" }];

it("在空分类弹窗中新建后按返回的 ID 选中，其他选项不影响结果", async () => {
  const form = useMaterialCategories();
  get.mockResolvedValueOnce({ items: [] });
  await form.loadCategories();
  form.selectByID("b");
  await form.loadCategories();
  expect(form.selectedCategory.value?.name).toBe("试卷");
  expect(form.categoryIndex.value).toBe(1);
});

beforeEach(() => {
  get.mockReset().mockResolvedValue({ items });
});

it("首次新建和再次打开均不默认选中，第一项可以手动选择", async () => {
  const form = useMaterialCategories();
  await form.loadCategories();
  expect(get).toHaveBeenCalledWith("/api/v1/material-categories", "GET");
  expect(form.categoryNames.value).toEqual(["讲义", "试卷"]);
  expect(form.selectedCategory.value).toBeUndefined();
  form.onCategoryChange({ detail: { value: "0" } });
  expect(form.selectedCategory.value?.id).toBe("a");
  form.resetCategory();
  expect(form.selectedCategory.value).toBeUndefined();
});

it("区分加载中、无分类和失败，重试成功后恢复选择器", async () => {
  const form = useMaterialCategories();
  get.mockResolvedValueOnce({ items: [] }).mockRejectedValueOnce(new Error("offline"));
  const pending = form.loadCategories();
  expect(form.categoriesLoading.value).toBe(true);
  await Promise.all([pending, form.loadCategories()]);
  expect(get).toHaveBeenCalledTimes(1);
  expect(form.categoryHint.value).toContain("暂无分类");
  await form.loadCategories();
  expect(form.categoryHint.value).toContain("加载失败");
  await form.loadCategories();
  expect(form.categoryHint.value).toBe("");
  expect(form.categoryChips.value.map(item => item.name)).toEqual(["全部", "讲义", "试卷"]);
});

it("重试和重新排序按 ID 保留选择，分类删除后清除旧值", async () => {
  const form = useMaterialCategories();
  await form.loadCategories();
  form.onCategoryChange({ detail: { value: 1 } });
  expect(form.categoryIndex.value).toBe(1);
  get.mockRejectedValueOnce(new Error("offline")).mockResolvedValueOnce({ items: [...items].reverse() });
  await form.loadCategories();
  await form.loadCategories();
  expect(form.categoryIndex.value).toBe(0);
  expect(form.selectedCategory.value?.id).toBe("b");
  get.mockResolvedValueOnce({ items: [items[0]] });
  await form.loadCategories();
  expect(form.selectedCategory.value).toBeUndefined();
});
