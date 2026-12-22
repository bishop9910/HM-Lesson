<script setup lang="ts">
import { computed, ref } from "vue";
import { onLoad, onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { uploadImage } from "@/utils/cloud";
import { useImagePicker } from "@/utils/wechat-privacy";
import {
  readSelectedStudentId,
  resolveStudentId,
  writeSelectedStudentId,
} from "@/utils/portal-student";

interface Student {
  id: string;
  name: string;
  grade: string;
}

interface Submission {
  id: string;
  student_id: string;
  student_name: string;
  title: string;
  note: string;
  file_ids: string[];
  status: string;
  feedback: string;
  score?: number;
  created_at: string;
}

const students = ref<Student[]>([]);
const studentId = ref("");
const submissions = ref<Submission[]>([]);
const loading = ref(false);
const errorText = ref("");
const sheet = ref(false);
const saving = ref(false);
const uploading = ref(false);
const form = ref({ title: "录播课练习提交", note: "", fileIDs: [] as string[] });

const studentName = computed(() => students.value.find((s) => s.id === studentId.value)?.name ?? "");
const statusLabels: Record<string, string> = {
  pending: "待反馈",
  reviewed: "已反馈",
  returned: "已打回",
};

let requestId = 0;
async function loadHome(): Promise<void> {
  try {
    const home = await request<{ students: Student[] }>("/api/v1/portal/home", "GET", undefined, "guardian");
    students.value = home.students || [];
    studentId.value = resolveStudentId(students.value, studentId.value);
    writeSelectedStudentId(studentId.value);
  } catch {
    students.value = [];
    studentId.value = "";
    errorText.value = "读取学员失败";
  }
}

async function load(): Promise<void> {
  const version = ++requestId;
  submissions.value = [];
  if (!studentId.value) return;
  loading.value = true;
  errorText.value = "";
  try {
    const res = await request<{ items: Submission[] }>(
      `/api/v1/portal/recording-submissions?student_id=${encodeURIComponent(studentId.value)}&page=1&page_size=50`,
      "GET",
      undefined,
      "guardian",
    );
    if (version !== requestId) return;
    submissions.value = res.items || [];
  } catch (err) {
    if (version !== requestId) return;
    errorText.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    if (version === requestId) loading.value = false;
  }
}

function onStudentChange(e: { detail: { value: number } }): void {
  studentId.value = students.value[e.detail.value]?.id ?? studentId.value;
  writeSelectedStudentId(studentId.value);
  submissions.value = [];
  void load();
}

const { imageError, pickImages } = useImagePicker();

function openSheet(): void {
  imageError.value = "";
  form.value = { title: "录播课练习提交", note: "", fileIDs: [] };
  sheet.value = true;
}

function chooseImages(): void {
  pickImages({
    count: 9 - form.value.fileIDs.length,
    success: async (res) => {
      uploading.value = true;
      try {
        for (const path of res.tempFilePaths) {
          const fileID = await uploadImage(path, true);
          form.value.fileIDs.push(fileID);
        }
      } catch (e) {
        uni.showToast({ title: e instanceof Error ? e.message : "上传失败", icon: "none" });
      } finally {
        uploading.value = false;
      }
    },
  });
}

function removeImage(index: number): void {
  form.value.fileIDs.splice(index, 1);
}

async function submit(): Promise<void> {
  if (!studentId.value) {
    uni.showToast({ title: "请先选择学员", icon: "none" });
    return;
  }
  if (!form.value.title.trim()) {
    uni.showToast({ title: "请填写标题", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(
      "/api/v1/portal/recording-submissions",
      "POST",
      {
        student_id: studentId.value,
        title: form.value.title.trim(),
        note: form.value.note.trim(),
        file_ids: form.value.fileIDs,
      },
      "guardian",
    );
    uni.showToast({ title: "已提交", icon: "success" });
    sheet.value = false;
    await load();
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "提交失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function removeSubmission(item: Submission): Promise<void> {
  const res = await uni.showModal({
    title: "删除提交",
    content: `删除「${item.title}」？删除后老师将看不到这份练习。`,
    confirmText: "删除",
    confirmColor: "#b3261e",
  });
  if (!res.confirm) return;
  try {
    await request(`/api/v1/portal/recording-submissions/${item.id}`, "DELETE", undefined, "guardian");
    uni.showToast({ title: "已删除", icon: "success" });
    await load();
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "删除失败", icon: "none" });
  }
}

onLoad((query) => {
  const fromQuery = typeof query?.student_id === "string" ? query.student_id : "";
  studentId.value = fromQuery || readSelectedStudentId();
});

onShow(async () => {
  await loadHome();
  await load();
});
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="title">录播课提交</text>
      <text class="hint">自主上传练习与课堂笔记，老师会逐份反馈。</text>
    </view>

    <picker v-if="students.length > 1" :range="students" range-key="name" @change="onStudentChange">
      <view class="picker">学员：{{ studentName || "请选择" }}</view>
    </picker>
    <text v-else-if="students.length === 1" class="student">{{ studentName }}</text>

    <view class="toolbar">
      <view class="btn primary" @tap="openSheet">＋ 提交练习 / 笔记</view>
    </view>

    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="errorText" class="hint error" @tap="load">{{ errorText }}（点击重试）</view>
    <view v-else-if="!submissions.length" class="empty">
      <text class="empty-title">还没有提交记录</text>
      <text class="empty-sub">听课后把练习或笔记拍照上传，老师会给出反馈。</text>
    </view>

    <view v-for="item in submissions" :key="item.id" class="card">
      <view class="row">
        <text class="card-title">{{ item.title }}</text>
        <text class="badge" :class="item.status">{{ statusLabels[item.status] || item.status }}</text>
      </view>
      <text class="meta">{{ item.created_at.slice(0, 10) }} · {{ item.file_ids.length }} 个附件</text>
      <text v-if="item.note" class="note">{{ item.note }}</text>
      <view v-if="item.file_ids.length" class="thumbs">
        <image v-for="f in item.file_ids.slice(0, 6)" :key="f" :src="f" class="thumb" mode="aspectFill" />
      </view>
      <view v-if="item.status === 'pending'" class="card-actions">
        <text class="link danger" @tap="removeSubmission(item)">删除</text>
      </view>
      <view v-if="item.status !== 'pending'" class="feedback">
        <text class="fb-label">老师反馈</text>
        <text class="fb-text">{{ item.feedback || "（无文字反馈）" }}</text>
        <text v-if="item.score !== undefined" class="fb-score">{{ item.score }} 分</text>
      </view>
    </view>

    <view v-if="sheet" class="mask" @tap.self="sheet = false">
      <view class="sheet" @tap.stop>
        <text class="sheet-title">提交练习 / 笔记</text>
        <input v-model="form.title" class="field" placeholder="标题，如：第 3 讲练习" maxlength="64" />
        <textarea v-model="form.note" class="field textarea" placeholder="补充说明（可选）" maxlength="1000" />
        <view class="thumbs">
          <view v-for="(f, i) in form.fileIDs" :key="f" class="thumb-wrap">
            <image :src="f" class="thumb" mode="aspectFill" />
            <text class="thumb-del" @tap="removeImage(i)">×</text>
          </view>
          <view v-if="form.fileIDs.length < 9" class="add" @tap="chooseImages">{{ uploading ? "…" : "+" }}</view>
        </view>
        <view v-if="imageError" class="hm-action-error">{{ imageError }}</view>
        <button class="btn primary" :loading="saving" @tap="submit">提交</button>
        <button class="btn" @tap="sheet = false">取消</button>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx 60rpx; }
.head { margin-bottom: 18rpx; }
.title { display: block; font-size: 34rpx; font-weight: 600; color: $hm-text; }
.hint { color: $hm-muted; font-size: 23rpx; }
.student { display: block; font-size: 26rpx; color: $hm-text; margin-bottom: 12rpx; }
.picker { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 20rpx; font-size: 26rpx; margin-bottom: 12rpx; }
.toolbar { margin: 12rpx 0 20rpx; }
.btn { height: 80rpx; line-height: 80rpx; border-radius: 12rpx; font-size: 27rpx; background: $hm-surface; color: $hm-text; margin-top: 12rpx; }
.btn.primary { background: $hm-primary; color: #fff; }
.card { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 14rpx; padding: 22rpx; margin-bottom: 16rpx; }
.row { display: flex; justify-content: space-between; gap: 12rpx; }
.card-title { font-size: 28rpx; font-weight: 600; color: $hm-text; flex: 1; }
.badge { font-size: 21rpx; padding: 4rpx 12rpx; border-radius: 999rpx; background: #fef3c7; color: #92400e; height: 34rpx; }
.badge.reviewed { background: #ccfbf1; color: #115e59; }
.badge.returned { background: #fee2e2; color: #991b1b; }
.meta { display: block; color: $hm-muted; font-size: 22rpx; margin-top: 8rpx; }
.card-actions { display: flex; justify-content: flex-end; margin-top: 10rpx; }
.link { font-size: 24rpx; color: $hm-primary; }
.link.danger { color: #b3261e; }
.note { display: block; color: $hm-text; font-size: 24rpx; margin-top: 8rpx; }
.thumbs { display: flex; flex-wrap: wrap; gap: 10rpx; margin-top: 12rpx; }
.thumb { width: 120rpx; height: 120rpx; border-radius: 10rpx; background: #e2e8f0; }
.thumb-wrap { position: relative; }
.thumb-del { position: absolute; top: -8rpx; right: -8rpx; width: 34rpx; height: 34rpx; line-height: 30rpx; text-align: center; border-radius: 50%; background: rgba(0, 0, 0, 0.6); color: #fff; font-size: 24rpx; }
.add { width: 120rpx; height: 120rpx; line-height: 120rpx; text-align: center; border: 1rpx dashed $hm-rule; border-radius: 10rpx; color: $hm-muted; font-size: 40rpx; }
.feedback { margin-top: 14rpx; padding: 16rpx; border-radius: 10rpx; background: rgba(204, 251, 241, 0.5); }
.fb-label { display: block; font-size: 21rpx; color: $hm-muted; }
.fb-text { display: block; font-size: 24rpx; color: $hm-text; margin-top: 4rpx; }
.fb-score { font-size: 22rpx; color: $hm-primary; }
.empty { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 14rpx; padding: 60rpx 30rpx; text-align: center; }
.empty-title { display: block; font-size: 28rpx; font-weight: 600; }
.empty-sub { display: block; color: $hm-muted; font-size: 23rpx; margin-top: 8rpx; }
.mask { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45); display: flex; align-items: flex-end; z-index: 20; }
.sheet { width: 100%; background: $hm-bg; border-radius: 24rpx 24rpx 0 0; padding: 26rpx 26rpx calc(30rpx + env(safe-area-inset-bottom)); box-sizing: border-box; }
.sheet-title { display: block; font-size: 30rpx; font-weight: 600; margin-bottom: 12rpx; }
.field { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 0 20rpx; height: 84rpx; line-height: 84rpx; font-size: 26rpx; margin-top: 14rpx; }
.textarea { height: 160rpx; line-height: 1.6; padding: 18rpx 20rpx; }
</style>
