import { beforeEach, expect, it, vi } from "vitest";
import { request } from "../src/utils/request";
import { getUnreadCount } from "../src/pkg-teacher/staff-notifications";
import { useTaskPages } from "../src/pkg-teacher/composables/task-pages";

vi.mock("../src/utils/request", () => ({ request: vi.fn(), ApiError: class extends Error {} }));
const get = vi.mocked(request);
const items = Array.from({ length: 41 }, (_, i) => ({ id: i + 1 }));

beforeEach(() => {
  get.mockReset();
  get.mockImplementation(async path => {
    const page = Number(new URL(path, "https://example.test").searchParams.get("page"));
    return { items: items.slice((page - 1) * 20, page * 20), total: items.length };
  });
});

it.each([0, 7])("读取服务端 unread=%i", async unread => {
  get.mockResolvedValueOnce({ unread });
  expect(await getUnreadCount()).toBe(unread);
  expect(get).toHaveBeenCalledWith("/api/v1/staff/notifications/unread-count", "GET");
});

it("翻页沿用筛选，刷新留在当前页，重新搜索回到首页", async () => {
  const list = useTaskPages<{ id: number }>();
  await list.search("status=published&q=a%26b");
  expect(list.pages.value).toBe(3);
  expect(await list.change(0)).toBe(false);
  await list.change(2);
  expect(get).toHaveBeenLastCalledWith("/api/v1/tasks?page=2&status=published&q=a%26b", "GET");
  expect(list.items.value[0].id).toBe(21);
  await list.refresh();
  expect(list.page.value).toBe(2);
  await list.change(3);
  expect(list.items.value).toEqual([{ id: 41 }]);
  expect(await list.change(4)).toBe(false);
  await list.change(2);
  await list.search("grade=g1");
  expect(list.page.value).toBe(1);
  expect(get).toHaveBeenLastCalledWith("/api/v1/tasks?page=1&grade=g1", "GET");
});

it("末页删空回退，全部清空恢复第 1 页", async () => {
  const list = useTaskPages();
  await list.refresh();
  await list.change(3);
  get.mockResolvedValueOnce({ items: [], total: 40 }).mockResolvedValueOnce({ items: items.slice(20, 40), total: 40 });
  await list.refresh();
  expect(list.page.value).toBe(2);
  expect(list.items.value).toHaveLength(20);
  get.mockResolvedValueOnce({ items: [], total: 0 });
  await list.refresh();
  expect(list.page.value).toBe(1);
  expect(list.items.value).toHaveLength(0);
});

it("重复翻页只请求一次，失败重试原目标页", async () => {
  const list = useTaskPages();
  await list.refresh();
  get.mockRejectedValueOnce(new Error("offline"));
  const next = list.change(2);
  expect(await list.change(2)).toBe(false);
  expect(await next).toBe(false);
  expect(get).toHaveBeenCalledTimes(2);
  expect(list.error.value).toBeTruthy();
  await list.retry();
  expect(list.error.value).toBe("");
  expect(list.page.value).toBe(2);
});

it("旧响应不覆盖新筛选结果", async () => {
  let finish!: (result: unknown) => void;
  const list = useTaskPages();
  get.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
  const old = list.search("status=draft");
  await list.search("status=published");
  finish({ items: [], total: 0 });
  expect(await old).toBe(false);
  expect(list.total.value).toBe(41);
});
