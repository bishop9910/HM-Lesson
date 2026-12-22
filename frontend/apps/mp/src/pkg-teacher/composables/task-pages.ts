import { computed, ref, shallowRef } from "vue";
import { ApiError, request } from "../../utils/request";

// ListTasks 固定每页 20 条，响应只提供总数。
const PAGE_SIZE = 20;

export function useTaskPages<T>() {
  const items = shallowRef<T[]>([]);
  const total = ref(0);
  const page = ref(1);
  const pages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)));
  const loading = ref(false);
  const error = ref("");
  let filters = "";
  let revision = 0;
  let target = 1;

  async function load(next: number, query = filters): Promise<boolean> {
    if (loading.value && target === next && filters === query) return false;
    const id = ++revision;
    target = next;
    filters = query;
    loading.value = true;
    error.value = "";
    try {
      const fetchPage = (n: number) => request<{ items: T[]; total: number }>(
        `/api/v1/tasks?page=${n}${query ? "&" + query : ""}`, "GET",
      );
      let result = await fetchPage(next);
      if (id !== revision) return false;
      // 从详情返回或批量删除后，原末页可能已不存在。
      const last = Math.max(1, Math.ceil(result.total / PAGE_SIZE));
      if (next > last && result.total > 0) {
        next = last;
        result = await fetchPage(next);
        if (id !== revision) return false;
      }
      page.value = result.total ? next : 1;
      total.value = result.total;
      items.value = result.items;
      return true;
    } catch (err) {
      if (id === revision) error.value = err instanceof ApiError ? err.message : "任务加载失败";
      return false;
    } finally {
      if (id === revision) loading.value = false;
    }
  }

  return {
    items, total, page, pages, loading, error,
    search: (query: string) => load(1, query),
    refresh: () => load(page.value),
    retry: () => load(target),
    change: (next: number) => {
      if (loading.value || next < 1 || next > pages.value || next === page.value) return Promise.resolve(false);
      return load(next);
    },
  };
}
