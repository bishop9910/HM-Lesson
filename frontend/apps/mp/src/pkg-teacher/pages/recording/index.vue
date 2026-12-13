<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
} from "@/utils/student-filter";

interface Submission {
  id: string;
  student_id: string;
  student_name: string;
  guardian_name: string;
  title: string;
  note: string;
  file_ids: string[];
  status: string;
  feedback: string;
  score?: number;
  created_at: string;
}

interface StudentLite {
  id: string;
  name: string;
  grade?: string;
  group_code?: string;
}

const tab = ref<"pending" | "reviewed" | "">("pending");
const items = ref<Submission[]>([]);
const students = ref<StudentLite[]>([]);
const groupFilter = ref("");
const gradeFilter = ref("");
const studentFilter = ref("");
const loading = ref(false);
const errorText = ref("");
const sheet = ref(false);
const saving = ref(false);
const current = ref<Submission | null>(null);
const form = ref({ status: "reviewed", feedback: "", score: "" });

const statusLabels: Record<string, string> = {
  pending: "待反馈",
  reviewed: "已反馈",
  returned: "已打回",
};

const studentOptions = computed(() => filterStudents(students.value, groupFilter.value, gradeFilter.value));

const visibleItems = computed(() => {
  let list = items.value;
  if (groupFilter.value || gradeFilter.value) {
    const matched = new Set(studentOptions.value.map((s) => s.id));
    list = list.filter((item) => matched.has(item.student_id));
  }
  if (studentFilter.value) list = list.filter((item) => item.student_id === studentFilter.value);
  return list;
});

async function loadStudents(): Promise<void> {
  try {
    const res = await request<{ items: StudentLite[] }>("/api/v1/students?page=1&page_size=200&status=active", "GET");
    students.value = res.items || [];
  } catch {
    students.value = [];
  }
}

async function load(): Promise<void> {
  loading.value = true;
  errorText.value = "";
  try {
    const query = [`page=1`, `page_size=50`];
    if (tab.value) query.push(`status=${tab.value}`);
    const res = await request<{ items: Submission[] }>(`/api/v1/recording-submissions?${query.join("&")}`, "GET");
    items.value = res.items || [];
  } catch (err) {
    console.error("[recording] load failed", err);
    errorText.value = err instanceof ApiError ? err.message : err instanceof Error ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

function switchTab(next: "pending" | "reviewed" | ""): void {
  tab.value = next;
  void load();
}

function open(item: Submission): void {
  current.value = item;
  form.value = {
    status: item.status === "pending" ? "reviewed" : item.status,
    feedback: item.feedback || "",
    score: item.score !== undefined ? `${item.score}` : "",
  };
  sheet.value = true;
}

async function submit(): Promise<void> {
  const item = current.value;
  if (!item) return;
  if (form.value.status === "returned" && !form.value.feedback.trim()) {
    uni.showToast({ title: "打回需要填写原因", icon: "none" });
    return;
  }
  const score = form.value.score.trim() ? Number(form.value.score) : undefined;
  if (score !== undefined && (!Number.isInteger(score) || score < 0 || score > 100)) {
    uni.showToast({ title: "评分需为 0-100 的整数", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/recording-submissions/${item.id}/review`, "PATCH", {
      status: form.value.status,
      feedback: form.value.feedback.trim(),
      score: score ?? null,
    });
    uni.showToast({ title: "已反馈", icon: "success" });
    sheet.value = false;
    await load();
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "提交失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function removeItem(item: Submission): Promise<void> {
  const res = await uni.showModal({
    title: "删除提交",
    content: `删除 ${item.student_name} 的「${item.title}」？反馈记录会一并删除。`,
    confirmText: "删除",
    confirmColor: "#b3261e",
  });
  if (!res.confirm) return;
  try {
    await request(`/api/v1/recording-submissions/${item.id}`, "DELETE");
    uni.showToast({ title: "已删除", icon: "success" });
    if (current.value?.id === item.id) {
      sheet.value = false;
      current.value = null;
    }
    await load();
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "删除失败", icon: "none" });
  }
}

function preview(file: string): void {
  const list = current.value?.file_ids ?? [];
  uni.previewImage({ urls: list, current: file });
}

onShow(() => {
  void load();
  void loadStudents();
});
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="title">录播反馈</text>
      <text class="hint">家长自主上传的练习与笔记，逐份给出反馈。</text>
    </view>

    <view class="tabs">
      <text class="tab" :class="{ on: tab === 'pending' }" @tap="switchTab('pending')">待反馈</text>
      <text class="tab" :class="{ on: tab === 'reviewed' }" @tap="switchTab('reviewed')">已反馈</text>
      <text class="tab" :class="{ on: tab === '' }" @tap="switchTab('')">全部</text>
    </view>

    <view class="filter-chips">
      <text
        v-for="g in STUDENT_GROUP_FILTERS"
        :key="`g-${g.value}`"
        class="fchip"
        :class="{ on: groupFilter === g.value }"
        @tap="groupFilter = g.value; studentFilter = ''"
      >{{ g.label }}</text>
      <text
        v-for="g in STUDENT_GRADE_FILTERS"
        :key="`grade-${g.value}`"
        class="fchip"
        :class="{ on: gradeFilter === g.value }"
        @tap="gradeFilter = g.value; studentFilter = ''"
      >{{ g.label }}</text>
    </view>

    <scroll-view v-if="studentOptions.length" scroll-x class="student-chips">
      <text class="fchip" :class="{ on: !studentFilter }" @tap="studentFilter = ''">全部学员</text>
      <text
        v-for="s in studentOptions"
        :key="`stu-${s.id}`"
        class="fchip"
        :class="{ on: studentFilter === s.id }"
        @tap="studentFilter = s.id"
      >{{ s.name }}</text>
    </scroll-view>

    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="errorText" class="hint error" @tap="load">{{ errorText }}（点击重试）</view>
    <view v-else-if="!visibleItems.length" class="hint">暂无记录。</view>

    <view v-for="item in visibleItems" :key="item.id" class="card" @tap="open(item)">
      <view class="row">
        <text class="card-title">{{ item.student_name }} · {{ item.title }}</text>
        <text class="badge" :class="item.status">{{ statusLabels[item.status] || item.status }}</text>
      </view>
      <text class="meta">{{ item.created_at.slice(0, 10) }} · {{ item.file_ids.length }} 个附件</text>
      <text v-if="item.note" class="note">{{ item.note }}</text>
      <view v-if="item.file_ids.length" class="thumbs">
        <image v-for="f in item.file_ids.slice(0, 5)" :key="f" :src="f" class="thumb" mode="aspectFill" @tap.stop="preview(f)" />
      </view>
      <text v-if="item.feedback" class="feedback">反馈：{{ item.feedback }}</text>
      <view class="card-actions">
        <text class="link danger" @tap.stop="removeItem(item)">删除</text>
      </view>
    </view>

    <view v-if="sheet && current" class="mask" @tap.self="sheet = false">
      <view class="sheet" @tap.stop>
        <text class="sheet-title">{{ current.student_name }} · {{ current.title }}</text>
        <textarea v-model="form.feedback" class="textarea" placeholder="反馈内容（打回时必填）" maxlength="1000" />
        <input v-model="form.score" class="field" type="number" placeholder="评分 0-100（可选）" />
        <view class="status-row">
          <text
            v-for="opt in [{ value: 'reviewed', label: '通过' }, { value: 'returned', label: '打回' }]"
            :key="opt.value"
            class="status-btn"
            :class="{ on: form.status === opt.value }"
            @tap="form.status = opt.value"
          >{{ opt.label }}</text>
        </view>
        <button class="primary" :loading="saving" @tap="submit">提交反馈</button>
        <button class="ghost" @tap="sheet = false">取消</button>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx 60rpx; }
.head { margin-bottom: 16rpx; }
.title { display: block; font-size: 34rpx; font-weight: 600; color: $hm-text; }
.hint { color: $hm-muted; font-size: 23rpx; }
.tabs { display: flex; gap: 10rpx; margin-bottom: 18rpx; }
.tab { padding: 12rpx 24rpx; border-radius: 999rpx; font-size: 24rpx; color: $hm-muted; border: 1rpx solid $hm-rule; }
.tab.on { background: $hm-primary; color: #fff; border-color: $hm-primary; }
.filter-chips { display: flex; flex-wrap: wrap; margin-bottom: 14rpx; }
.student-chips { display: flex; white-space: nowrap; margin-bottom: 16rpx; }
.student-chips .fchip { flex: none; }
.fchip { margin: 0 10rpx 10rpx 0; padding: 8rpx 18rpx; border-radius: 999rpx; border: 1rpx solid $hm-rule; background: $hm-paper; font-size: 22rpx; color: $hm-muted; }
.fchip.on { background: $hm-primary-strong; border-color: $hm-primary-strong; color: #fff; }
.card { background: rgba(255, 255, 255, 0.45); border: 1rpx solid $hm-rule; border-radius: 14rpx; padding: 22rpx; margin-bottom: 16rpx; }
.row { display: flex; justify-content: space-between; gap: 12rpx; }
.card-title { flex: 1; font-size: 27rpx; font-weight: 600; color: $hm-text; }
.badge { font-size: 21rpx; padding: 3rpx 12rpx; border-radius: 999rpx; background: #fef3c7; color: #92400e; height: 34rpx; }
.badge.reviewed { background: #ccfbf1; color: #115e59; }
.badge.returned { background: #fee2e2; color: #991b1b; }
.meta { display: block; color: $hm-muted; font-size: 22rpx; margin-top: 8rpx; }
.note { display: block; color: $hm-text; font-size: 24rpx; margin-top: 8rpx; }
.thumbs { display: flex; gap: 10rpx; margin-top: 12rpx; }
.thumb { width: 110rpx; height: 110rpx; border-radius: 10rpx; background: #e2e8f0; }
.feedback { display: block; margin-top: 10rpx; font-size: 23rpx; color: $hm-primary-strong; }
.card-actions { display: flex; justify-content: flex-end; margin-top: 8rpx; }
.link { font-size: 24rpx; color: $hm-primary; }
.link.danger { color: #b3261e; }
.mask { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45); display: flex; align-items: flex-end; z-index: 20; }
.sheet { width: 100%; background: $hm-bg; border-radius: 24rpx 24rpx 0 0; padding: 26rpx 26rpx calc(30rpx + env(safe-area-inset-bottom)); box-sizing: border-box; }
.sheet-title { display: block; font-size: 29rpx; font-weight: 600; margin-bottom: 8rpx; }
.textarea { width: 100%; height: 200rpx; padding: 18rpx 20rpx; box-sizing: border-box; line-height: 1.6; font-size: 26rpx; background: rgba(255, 255, 255, 0.55); border: 1rpx solid $hm-rule; border-radius: 10rpx; margin-top: 14rpx; }
.field { background: rgba(255, 255, 255, 0.55); border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 0 20rpx; height: 84rpx; line-height: 84rpx; font-size: 26rpx; margin-top: 14rpx; }
.status-row { display: flex; gap: 14rpx; margin-top: 16rpx; }
.status-btn { flex: 1; text-align: center; padding: 16rpx; border-radius: 10rpx; font-size: 25rpx; border: 1rpx solid $hm-rule; color: $hm-muted; }
.status-btn.on { background: $hm-primary; border-color: $hm-primary; color: #fff; }
.primary { height: 84rpx; line-height: 84rpx; border-radius: 10rpx; margin-top: 18rpx; background: $hm-primary-strong; color: #f7f3e8; font-size: 27rpx; }
.ghost { height: 80rpx; line-height: 80rpx; border-radius: 10rpx; margin-top: 12rpx; background: transparent; color: $hm-muted; font-size: 26rpx; }
</style>
