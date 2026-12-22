import { computed, shallowRef } from "vue";
import { request } from "../../utils/request";

export interface Category {
  id: string;
  code: string;
  name: string;
  sort: number;
  materials: number;
  visibility: Record<string, boolean>;
}

export function useMaterialCategories() {
  const categories = shallowRef<Category[]>([]);
  const loading = shallowRef(false);
  const failed = shallowRef(false);
  const selectedID = shallowRef("");
  const categoryChips = computed(() => [{ id: "", name: "全部" }, ...categories.value]);
  const categoryNames = computed(() => categories.value.map(item => item.name));
  const index = computed(() => categories.value.findIndex(item => item.id === selectedID.value));
  const categoryIndex = computed(() => Math.max(0, index.value));
  const selectedCategory = computed(() => categories.value[index.value]);
  const categoryHint = computed(() => {
    if (loading.value) return "正在加载分类…";
    if (failed.value) return "分类加载失败";
    return categories.value.length ? "" : "暂无分类";
  });

  async function loadCategories() {
    if (loading.value) return;
    loading.value = true;
    failed.value = false;
    try {
      const res = await request<{ items: Category[] }>("/api/v1/material-categories", "GET");
      categories.value = res.items || [];
      if (!selectedCategory.value) selectedID.value = "";
    } catch {
      failed.value = true;
    } finally {
      loading.value = false;
    }
  }

  function onCategoryChange(event: { detail: { value: number | string } }) {
    selectedID.value = categories.value[Number(event.detail.value)]?.id || "";
  }

  return {
    categories, categoryChips, categoryNames, categoryIndex, selectedCategory, categoryHint,
    categoriesFailed: failed,
    selectByID: (id: string) => { selectedID.value = id; },
    categoriesLoading: loading, loadCategories, onCategoryChange,
    resetCategory: () => { selectedID.value = ""; },
  };
}
