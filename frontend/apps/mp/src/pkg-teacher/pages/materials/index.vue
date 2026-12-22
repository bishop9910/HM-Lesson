<template>
  <view class="page">
    <view class="head">
      <text class="title">资料库</text>
      <text class="hint">{{ materials.length }} 份 · {{ publishedCount }} 已发布</text>
    </view>

    <view class="filters">
    <scroll-view class="chips" scroll-x>
      <view
        v-for="chip in categoryChips"
        :key="chip.id"
        class="chip"
        :class="{ active: chip.id === categoryID }"
        @tap="selectCategory(chip.id)"
      >
        {{ chip.name }}
      </view>
    </scroll-view>
    <text v-if="session.isOwner" class="manage" @tap="manage = true">管理分类</text>
    </view>

    <view class="toolbar">
      <view class="btn" hover-class="press" @tap="refresh">{{ loading || categoriesLoading ? '刷新中…' : '刷新' }}</view>
      <view class="btn primary" hover-class="press" @tap="openCreate">新建资料</view>
    </view>

    <view v-if="loading && !materials.length" class="state">加载中…</view>
    <view v-else-if="error" class="state" @tap="load">{{ error }}（点击重试）</view>
    <view v-else-if="!materials.length" class="state">还没有资料，点「新建资料」开始</view>

    <view v-for="item in materials" :key="item.id" class="card">
      <view class="card-head">
        <text class="card-title">{{ item.title }}</text>
        <text class="badge" :class="item.status">{{ statusLabel[item.status] }}</text>
      </view>
      <text class="meta">{{ item.category_name }} · {{ gradeLabel(item.grade) }} · {{ item.files.length }} 个附件</text>
      <text v-if="item.description" class="desc">{{ item.description }}</text>
      <view class="actions">
        <button v-if="session.isOwner" class="mini" @tap="openAudience(item)">可见范围</button>
        <button v-if="item.status === 'draft'" class="mini" @tap="openEdit(item)">{{ item.files.length ? "编辑草稿" : "补充附件" }}</button>
        <button v-if="item.status !== 'published' && item.files.length" class="mini" @tap="publish(item)">发布</button>
        <button v-if="item.status === 'published'" class="mini" @tap="archive(item)">归档</button>
        <button class="mini danger" @tap="remove(item)">删除</button>
      </view>
    </view>

    <MaterialDraft
      v-if="sheet"
      :draft="editingDraft"
      :owner="session.isOwner"
      :category-names="categoryNames"
      :category-index="categoryIndex"
      :selected-category="selectedCategory"
      :loading="categoriesLoading"
      :failed="categoriesFailed"
      @retry="loadCategories"
      @pick="pickCategory"
      @add="manage = true"
      @close="sheet = false"
      @saved="draftSaved"
    />
    <MaterialCategoryManager
      v-if="manage && session.isOwner"
      :categories="categories"
      :loading="categoriesLoading"
      :failed="categoriesFailed"
      :adding="sheet"
      @retry="loadCategories"
      @close="manage = false"
      @changed="categoryChanged"
    />

    <view v-if="audienceSheet" class="mask" @tap="audienceSheet = false">
      <view class="sheet" @tap.stop>
        <text class="sheet-title">可见范围 · {{ audienceMaterial?.title }}</text>
        <text class="audience-hint">不选任何项 = 按分类的默认分组矩阵；选了则按「同类型任一命中、不同类型必须同时满足」判定（例如同时选高三 + 一对一，只发给高三的一对一学员）。</text>
        <view class="audience-grid">
          <view
            v-for="opt in audienceOptions"
            :key="`${opt.type}:${opt.value}`"
            class="audience-chip"
            :class="{ on: selectedAudience.includes(`${opt.type}:${opt.value}`) }"
            @tap="toggleAudience(`${opt.type}:${opt.value}`)"
          >{{ opt.label }}</view>
        </view>
        <view class="btn primary" hover-class="press" @tap="saveAudience">{{ audienceSaving ? '保存中…' : '保存可见范围' }}</view>
        <view class="btn" hover-class="press" @tap="audienceSheet = false">取消</view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";

import { ApiError, request } from "@/utils/request";
import { useSessionStore } from "@/stores/session";
import MaterialDraft from "../../components/MaterialDraft.vue";
import MaterialCategoryManager from "../../components/MaterialCategoryManager.vue";
import { gradeNames, gradeValues } from "../../material-grades";
import { useMaterialCategories } from "../../composables/material-categories";

interface MaterialFile {
  name: string;
  file_id: string;
  size?: number;
}

interface Material {
  id: string;
  category_id: string;
  category_name: string;
  title: string;
  description: string;
  grade: string;
  status: "draft" | "published" | "archived";
  files: MaterialFile[];
  published_at: string;
}

const session = useSessionStore();
const manage = ref(false);

const statusLabel: Record<string, string> = { draft: "草稿", published: "已发布", archived: "已归档" };

const materials = ref<Material[]>([]);
const {
  categories, categoryChips, categoryNames, categoryIndex, selectedCategory, categoriesFailed,
  categoriesLoading, loadCategories, onCategoryChange, resetCategory, selectByID,
} = useMaterialCategories();
const categoryID = ref("");
const loading = ref(false);
const error = ref("");
const sheet = ref(false);
const editingDraft = ref<Material | null>(null);


const publishedCount = computed(() => materials.value.filter((item) => item.status === "published").length);

interface AudienceOption {
  type: "group" | "course" | "grade";
  value: string;
  label: string;
}
const audienceOptions: AudienceOption[] = [
  { type: "group", value: "class_active", label: "班课在读" },
  { type: "group", value: "one_on_one", label: "一对一在读" },
  { type: "group", value: "intent", label: "待转化意向" },
  { type: "group", value: "visitor", label: "咨询访客" },
  { type: "course", value: "class", label: "班课学员" },
  { type: "course", value: "one_on_one", label: "一对一学员" },
  { type: "course", value: "recording", label: "录播课学员" },
  { type: "grade", value: "c1", label: "初一" },
  { type: "grade", value: "c2", label: "初二" },
  { type: "grade", value: "c3", label: "初三" },
  { type: "grade", value: "g1", label: "高一" },
  { type: "grade", value: "g2", label: "高二" },
  { type: "grade", value: "g3", label: "高三" },
  { type: "grade", value: "other", label: "其他年级" },
];
const audienceSheet = ref(false);
const audienceSaving = ref(false);
const audienceMaterial = ref<Material | null>(null);
const selectedAudience = ref<string[]>([]);

function openAudience(item: Material) {
  audienceMaterial.value = item;
  selectedAudience.value = [];
  audienceSheet.value = true;
  void request<{ audiences: { audience_type: string; audience_value: string }[] }>(
    `/api/v1/materials/${item.id}/audiences`,
    "GET",
  )
    .then((res) => {
      selectedAudience.value = (res.audiences || []).map((a) => `${a.audience_type}:${a.audience_value}`);
    })
    .catch(() => undefined);
}

function toggleAudience(key: string) {
  const index = selectedAudience.value.indexOf(key);
  if (index >= 0) selectedAudience.value.splice(index, 1);
  else selectedAudience.value.push(key);
}

async function saveAudience() {
  const target = audienceMaterial.value;
  if (!target) return;
  audienceSaving.value = true;
  try {
    const audiences = selectedAudience.value.map((key) => {
      const [type, value] = key.split(":");
      return { audience_type: type, audience_value: value };
    });
    await request(`/api/v1/materials/${target.id}/audiences`, "PUT", { audiences });
    uni.showToast({ title: "已保存", icon: "success" });
    audienceSheet.value = false;
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "保存失败", icon: "none" });
  } finally {
    audienceSaving.value = false;
  }
}

function gradeLabel(value: string): string {
  const index = gradeValues.indexOf(value);
  return index >= 0 ? gradeNames[index] : "";
}

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const query = categoryID.value ? `?category_id=${categoryID.value}` : "";
    const res = await request<{ items: Material[] }>(`/api/v1/materials${query}`, "GET");
    materials.value = res.items || [];
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

async function refresh() {
  await loadCategories();
  if (!categoriesFailed.value && !categories.value.some(item => item.id === categoryID.value)) {
    categoryID.value = "";
  }
  await load();
}

function selectCategory(id: string) {
  categoryID.value = id;
  void load();
}

function openCreate() {
  editingDraft.value = null;
  resetCategory();
  sheet.value = true;
}

function openEdit(item: Material) {
  editingDraft.value = item;
  selectByID(item.category_id);
  sheet.value = true;
}

function pickCategory(index: number) {
  onCategoryChange({ detail: { value: index } });
}

function draftSaved() {
  sheet.value = false;
  if (categoryID.value && selectedCategory.value) categoryID.value = selectedCategory.value.id;
  void load();
}

async function categoryChanged(id: string) {
  manage.value = false;
  if (sheet.value && id) selectByID(id);
  await refresh();
}

async function publish(item: Material) {
  try {
    await request(`/api/v1/materials/${item.id}/publish`, "POST", {});
    uni.showToast({ title: "已发布", icon: "success" });
    await load();
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "发布失败", icon: "none" });
  }
}

async function archive(item: Material) {
  try {
    await request(`/api/v1/materials/${item.id}/archive`, "POST", {});
    uni.showToast({ title: "已归档", icon: "success" });
    await load();
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "归档失败", icon: "none" });
  }
}

function remove(item: Material) {
  uni.showModal({
    title: "删除资料",
    content: `确定删除「${item.title}」？下载记录也会一起清掉。`,
    confirmColor: "#b91c1c",
    success: async (res) => {
      if (!res.confirm) return;
      try {
        await request(`/api/v1/materials/${item.id}`, "DELETE");
        uni.showToast({ title: "已删除", icon: "success" });
        await load();
      } catch (err) {
        uni.showToast({ title: err instanceof ApiError ? err.message : "删除失败", icon: "none" });
      }
    },
  });
}

onShow(refresh);
</script>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 24rpx;
  box-sizing: border-box;
  background: $hm-bg;
}

.head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 16rpx;
}

.title {
  font-size: 40rpx;
  font-weight: 600;
  color: $hm-ink;
}

.hint {
  font-size: 24rpx;
  color: $hm-muted;
}

.filters { display: flex; align-items: center; margin-bottom: $hm-space; }
.chips { flex: 1; min-width: 0; white-space: nowrap; }
.manage { padding: calc($hm-space / 2) 0 calc($hm-space / 2) $hm-space; font-size: $hm-caption; color: $hm-primary; }

.chip {
  display: inline-block;
  padding: 10rpx 24rpx;
  margin-right: 12rpx;
  border-radius: 999rpx;
  border: 1rpx solid $hm-rule;
  font-size: 26rpx;
  color: $hm-ink;
  background: $hm-surface;

  &.active {
    background: $hm-primary;
    border-color: $hm-primary;
    color: #fff;
  }
}

.toolbar {
  display: flex;
  margin-bottom: 16rpx;
}

/* 工具栏用 view 磁贴，不用原生 button：原生 button 在 flex 里会被压成一条，
   文字竖排/裁字（v1.3.6 前的老问题）。两个一组、等宽铺满。 */
.btn {
  flex: 1;
  height: 80rpx;
  line-height: 80rpx;
  margin-right: 16rpx;
  border-radius: 16rpx;
  background: $hm-surface;
  border: 1rpx solid $hm-border;
  color: $hm-ink;
  font-size: 28rpx;
  text-align: center;
  white-space: nowrap;
}

.btn:last-child {
  margin-right: 0;
}

.btn.primary {
  background: $hm-primary;
  border-color: $hm-primary;
  color: #fff;
}

.press {
  opacity: 0.72;
}

.card {
  padding: 24rpx;
  margin-bottom: 16rpx;
  border-radius: $hm-radius;
  border: 1rpx solid $hm-rule;
  background: $hm-surface;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-title {
  font-size: 32rpx;
  font-weight: 600;
  color: $hm-ink;
}

.badge {
  font-size: 22rpx;
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(15, 118, 110, 0.12);
  color: $hm-primary;

  &.draft {
    background: rgba(217, 119, 6, 0.14);
    color: $hm-accent;
  }

  &.archived {
    background: rgba(27, 42, 38, 0.1);
    color: $hm-muted;
  }
}

.meta {
  display: block;
  margin-top: 8rpx;
  font-size: 24rpx;
  color: $hm-muted;
}

.desc {
  display: block;
  margin-top: 8rpx;
  font-size: 26rpx;
  color: $hm-ink;
  line-height: 1.5;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: calc($hm-space / 2);
  margin-top: 16rpx;
}

.state {
  padding: 60rpx 0;
  text-align: center;
  font-size: 28rpx;
  color: $hm-muted;
}

.mask {
  position: fixed;
  left: 0;
  right: 0;
  top: 0;
  bottom: 0;
  background: rgba(18, 24, 22, 0.45);
  display: flex;
  align-items: flex-end;
}

.sheet {
  width: 100%;
  max-height: 88vh;
  overflow-y: auto;
  padding: 28rpx 24rpx 40rpx;
  box-sizing: border-box;
  border-radius: $hm-radius $hm-radius 0 0;
  background: $hm-surface;
}

.sheet-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: $hm-ink;
  margin-bottom: 16rpx;
}

.sheet .btn {
  margin-right: 0;
  margin-top: 16rpx;
  flex: none;
  width: 100%;
}

.mini {
  flex: 1 0 132rpx;
  height: 64rpx;
  line-height: 64rpx;
  padding: 0;
  margin-right: 0;
  font-size: 24rpx;
  background: transparent;
  color: $hm-primary;
  border: 1rpx solid $hm-primary;
  border-radius: 12rpx;
}

.mini.danger {
  color: $hm-danger;
  border-color: rgba(185, 28, 28, 0.5);
}

.audience-hint { display: block; font-size: 22rpx; line-height: 1.6; color: $hm-muted; margin: 8rpx 0 16rpx; }
.audience-grid { display: flex; flex-wrap: wrap; gap: 12rpx; margin-bottom: 12rpx; }
.audience-chip { padding: 12rpx 22rpx; border-radius: 999rpx; font-size: 24rpx; border: 1rpx solid $hm-rule; color: $hm-ink; }
.audience-chip.on { background: $hm-primary-strong; border-color: $hm-primary-strong; color: #f0fdfa; }
</style>
