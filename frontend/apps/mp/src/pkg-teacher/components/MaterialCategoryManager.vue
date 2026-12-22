<script setup lang="ts">
import { ref } from "vue";
import { ApiError, request } from "@/utils/request";
import type { Category } from "../composables/material-categories";

const props = defineProps<{ categories: Category[]; loading: boolean; failed: boolean; adding: boolean }>();
const emit = defineEmits<{ close: []; retry: []; changed: [id: string] }>();
const groups = [
  { code: "class_active", label: "班课在读" },
  { code: "one_on_one", label: "一对一在读" },
  { code: "intent", label: "待转化意向" },
  { code: "visitor", label: "咨询访客" },
];
const editing = ref(props.adding);
const target = ref<Category>();
const name = ref("");
const visibility = ref<Record<string, boolean>>({});
const busy = ref(false);
const error = ref("");
const path = "/api/v1/material-categories";

function edit(item?: Category) {
  target.value = item;
  name.value = item?.name || "";
  visibility.value = { ...item?.visibility };
  error.value = "";
  editing.value = true;
}

function close() {
  if (busy.value) return;
  if (!editing.value || props.adding) emit("close");
  editing.value = false;
  error.value = "";
}

async function save() {
  if (busy.value) return;
  const title = name.value.trim();
  if (!title) {
    error.value = "请输入分类名称";
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    const item = target.value;
    const result = await request<{ category: Category }>(item ? path + "/" + item.id : path, item ? "PATCH" : "POST", {
      name: title, sort: item?.sort ?? 0, visibility: visibility.value,
    });
    emit("changed", result.category.id);
    uni.showToast({ title: "已保存", icon: "success" });
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "保存失败，请重试";
  } finally {
    busy.value = false;
  }
}

function remove(item: Category) {
  if (busy.value || item.code === "uncategorized") return;
  uni.showModal({
    title: "删除资料分类",
    content: item.materials
      ? `删除「${item.name}」后，${item.materials} 份资料将移到「未分类」，附件和原可见范围保留。确认删除？`
      : `确认删除「${item.name}」？`,
    confirmText: "删除",
    success: async res => {
      if (!res.confirm || busy.value) return;
      busy.value = true;
      error.value = "";
      try {
        await request(path + "/" + item.id, "DELETE");
        emit("changed", "");
        uni.showToast({ title: "已删除", icon: "success" });
      } catch (err) {
        error.value = err instanceof ApiError ? err.message : "删除失败，请重试";
        emit("retry");
      } finally {
        busy.value = false;
      }
    },
  });
}
</script>

<template>
  <view class="mask" @tap="close">
    <view class="panel" @tap.stop>
      <view class="row">
        <text class="title">{{ editing ? (target ? "编辑分类" : "添加分类") : "管理分类" }}</text>
        <text class="action" @tap="close">{{ editing ? "取消" : "完成" }}</text>
      </view>
      <view v-if="editing">
        <input v-model="name" class="name" placeholder="分类名称（最多 64 字）" maxlength="64" />
        <text>默认可见分组</text>
        <view class="note">仅对未单独设置可见范围的资料生效。不选分组时，家长默认不可见。</view>
        <view v-for="group in groups" :key="group.code" class="row" @tap="visibility[group.code] = !visibility[group.code]">
          <text>{{ group.label }}</text>
          <wd-icon v-if="visibility[group.code]" name="check-circle-filled" class="action" size="20px" />
          <wd-icon v-else name="circle" class="note" size="20px" />
        </view>
      </view>
      <view v-else-if="loading" class="note">加载中…</view>
      <view v-else-if="failed" class="action" @tap="emit('retry')">分类加载失败，点此重试</view>
      <view v-else>
        <view v-if="!categories.length" class="note">暂无资料分类</view>
        <view v-for="item in categories" :key="item.id" class="row entry">
          <view class="info">
            <view>{{ item.name }}</view>
            <text class="note">{{ item.materials }} 份资料</text>
          </view>
          <text v-if="item.code === 'uncategorized'" class="note">系统分类</text>
          <template v-else>
            <text class="action" @tap="edit(item)">编辑</text>
            <text class="danger" @tap="remove(item)">删除</text>
          </template>
        </view>
      </view>
      <view v-if="error" class="danger">{{ error }}</view>
      <button v-if="editing" class="primary" :disabled="busy" :loading="busy" @tap="save">保存</button>
      <button v-else-if="!loading && !failed" class="primary" :disabled="busy" @tap="edit()">添加分类</button>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";
.mask { position: fixed; inset: 0; z-index: 50; display: flex; align-items: flex-end; background: rgba($hm-ink, .45); }
.panel { width: 100%; max-height: 86vh; overflow-y: auto; box-sizing: border-box; padding: $hm-space $hm-inset calc($hm-inset + env(safe-area-inset-bottom)); background: $hm-surface; color: $hm-ink; font-size: $hm-body; border-radius: $hm-radius $hm-radius 0 0; }
.row { display: flex; justify-content: space-between; align-items: center; min-height: $hm-row; gap: $hm-inset; }
.entry { border-bottom: 1rpx solid $hm-rule; padding: calc($hm-space / 2) 0; }
.title { font-size: $hm-heading; font-weight: 600; }
.info { flex: 1; min-width: 0; word-break: break-all; }
.note { color: $hm-subtle; font-size: $hm-caption; line-height: 1.6; }
.action { color: $hm-primary; }
.danger { color: $hm-danger; }
.name { height: $hm-row; background: $hm-bg; padding: 0 $hm-space; border-radius: $hm-radius; margin: $hm-space 0; }
.primary { margin-top: $hm-space; background: $hm-primary; color: $hm-surface; font-size: $hm-body; }
</style>
