<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { ApiError, request } from "@/utils/request";
import { uploadMaterial } from "@/utils/cloud";
import type { Category } from "../composables/material-categories";
import { gradeNames, gradeValues } from "../material-grades";

const props = defineProps<{
  draft: { id: string; title: string; description: string; grade: string; files: MaterialFile[] } | null;
  owner: boolean;
  categoryNames: string[];
  categoryIndex: number;
  selectedCategory?: Category;
  loading: boolean;
  failed: boolean;
}>();
const emit = defineEmits<{
  retry: [];
  add: [];
  pick: [index: number];
  close: [];
  saved: [];
}>();
const unavailable = computed(() => props.loading || props.failed || !props.categoryNames.length);

function emptyAction() {
  if (props.owner) emit("add");
  else emit("retry");
}

function onCategoryChange(event: { detail: { value: number | string } }) {
  emit("pick", Number(event.detail.value));
}

interface MaterialFile {
  name: string;
  file_id: string;
  size?: number;
}

interface ChooseFileResult {
  tempFiles: { name: string; path: string; size: number }[];
}

interface ChooseFileApi {
  chooseMessageFile(options: {
    count: number;
    type: string;
    extension: string[];
    success: (res: ChooseFileResult) => void;
    fail: () => void;
  }): void;
}

const saving = ref(false);
const uploading = ref(false);
const form = reactive<{ title: string; description: string; grade: string; files: MaterialFile[] }>({
  title: props.draft?.title ?? "",
  description: props.draft?.description ?? "",
  grade: props.draft?.grade ?? "",
  files: [...(props.draft?.files ?? [])],
});
const gradeIndex = computed(() => gradeValues.indexOf(form.grade));

function closeSheet() {
  if (!saving.value && !uploading.value) emit("close");
}

function onGradeChange(event: { detail: { value: number } }) {
  form.grade = gradeValues[event.detail.value] || "";
}

function chooseFiles() {
  if (uploading.value || saving.value || form.files.length >= 9) return;
  const wxApi = (globalThis as { wx?: ChooseFileApi }).wx;
  if (!wxApi?.chooseMessageFile) {
    uni.showToast({ title: "当前环境不支持选择文件", icon: "none" });
    return;
  }
  uploading.value = true;
  wxApi.chooseMessageFile({
    count: 1,
    type: "file",
    extension: ["pdf", "doc", "docx", "ppt", "pptx", "xls", "xlsx", "jpg", "jpeg", "png", "zip"],
    success: async (res) => {
      const file = res.tempFiles?.[0];
      if (!file) {
        uploading.value = false;
        return;
      }
      uni.showLoading({ title: "上传中" });
      try {
        const fileID = await uploadMaterial(file.path, file.name);
        form.files.push({ name: file.name, file_id: fileID, size: file.size });
      } catch (err) {
        uni.showToast({ title: err instanceof Error ? err.message : "上传失败", icon: "none" });
      } finally {
        uploading.value = false;
        uni.hideLoading();
      }
    },
    fail: () => { uploading.value = false; },
  });
}

function removeFile(index: number) {
  if (saving.value) return;
  form.files.splice(index, 1);
}

async function submit() {
  if (saving.value || uploading.value || unavailable.value) return;
  if (!form.title.trim()) {
    uni.showToast({ title: "请填写标题", icon: "none" });
    return;
  }
  if (!props.selectedCategory) {
    uni.showToast({ title: "请选择资料分类", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    const id = props.draft?.id;
    await request(id ? "/api/v1/materials/" + id : "/api/v1/materials", id ? "PATCH" : "POST", {
      category_id: props.selectedCategory.id,
      title: form.title,
      description: form.description,
      grade: form.grade,
      files: form.files,
    });
    uni.showToast({ title: id ? "草稿已更新" : "已保存为草稿", icon: "success" });
    emit("saved");
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "保存失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <view class="mask" @tap="closeSheet">
    <view class="sheet" @tap.stop>
      <text class="sheet-title">{{ draft ? "编辑草稿" : "新建资料" }}</text>
      <input v-model="form.title" class="field" placeholder="标题（必填，≤200 字）" maxlength="200" />
      <input
        v-model="form.description"
        class="field"
        placeholder="说明（可选）"
        maxlength="1000"
      />
      <view v-if="loading" class="field picker-row">资料分类（必填）<text class="hint">加载中…</text></view>
      <view v-else-if="failed" class="field picker-row" @tap="emit('retry')">
        <text>分类加载失败</text><text class="retry">重新加载</text>
      </view>
      <view v-else-if="!categoryNames.length" class="field picker-row" @tap="emptyAction">
        <text>资料分类（必填）</text>
        <text v-if="owner" class="retry">添加分类</text>
        <text v-else class="hint">请联系负责人添加</text>
      </view>
      <picker v-else :range="categoryNames" :value="categoryIndex" @change="onCategoryChange">
        <view class="field picker-row" hover-class="press">
          <text>资料分类（必填）</text>
          <text class="picker-value" :class="{ placeholder: !selectedCategory }">{{ selectedCategory?.name || "请选择" }}</text>
          <wd-icon name="arrow-right" size="14px" />
        </view>
      </picker>
      <picker :range="gradeNames" :value="gradeIndex" @change="onGradeChange">
        <view class="field picker-row" hover-class="press">
          <text>适用年级（可选）</text>
          <text class="picker-value">{{ gradeNames[gradeIndex] }}</text>
          <wd-icon name="arrow-right" size="14px" />
        </view>
      </picker>
      <view class="files">
        <view v-for="(file, index) in form.files" :key="file.file_id" class="file">
          <text class="file-name">{{ file.name }}</text>
          <text class="file-del" @tap="removeFile(index)">移除</text>
        </view>
        <view v-if="form.files.length < 9" class="btn" hover-class="press" @tap="chooseFiles">添加文件（最多 9 个）</view>
      </view>
      <button class="btn primary" :disabled="saving || uploading || unavailable" @tap="submit">
        <text v-if="saving">保存中…</text>
        <text v-else-if="draft">保存修改</text>
        <text v-else>保存为草稿</text>
      </button>
      <view class="btn" hover-class="press" @tap="closeSheet">取消</view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.hint {
  font-size: 24rpx;
  color: $hm-muted;
}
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
  color: $hm-surface;
}

.press {
  opacity: 0.72;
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

.field {
  width: 100%;
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 22rpx;
  margin-bottom: 14rpx;
  box-sizing: border-box;
  border-radius: 14rpx;
  border: 1rpx solid $hm-rule;
  background: $hm-surface;
  font-size: 28rpx;
  color: $hm-ink;
}

.picker-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.picker-value {
  flex: 1;
  min-width: 0;
  margin: 0 calc($hm-space / 2);
  text-align: right;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.placeholder {
  color: $hm-subtle;
}

.retry {
  color: $hm-primary;
}
.btn.primary[disabled] {
  opacity: 0.5;
}

.files {
  margin: 8rpx 0 16rpx;
}

.file {
  display: flex;
  justify-content: space-between;
  padding: 12rpx 0;
  font-size: 26rpx;
  border-bottom: 1rpx dashed $hm-rule;
}

.file-name {
  flex: 1;
  color: $hm-ink;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.file-del {
  margin-left: 16rpx;
  color: $hm-danger;
}

.sheet .btn {
  margin-right: 0;
  margin-top: 16rpx;
  flex: none;
  width: 100%;
}
</style>
