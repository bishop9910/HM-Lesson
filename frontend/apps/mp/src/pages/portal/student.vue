<script setup lang="ts">
import { ref } from "vue";
import { onLoad } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";

interface Student {
  id: string;
  name: string;
  grade: string;
  school: string;
  group_code: string;
  status: string;
}
interface Task {
  task_status: string;
  id: string;
  title: string;
  status: string;
  due_at?: string;
}
interface Lesson {
  id: string;
  kind: string;
  delta_hours: number;
  balance_after: number;
  note: string;
  created_at: string;
}
interface Detail {
  pending_tasks: number;
  student: Student;
  tasks: Task[];
  balance_hours: number;
  expires_at?: string;
  lessons: Lesson[];
}
interface Observation {
  id: string;
  category: string;
  content: string;
  observed_at: string;
}

const id = ref("");
const detail = ref<Detail | null>(null);
interface ServicePeriod {
  id: string;
  name: string;
  start_at: string;
  end_at: string;
  status: string;
  remaining_days: number;
}

const periods = ref<ServicePeriod[]>([]);
const focusId = ref("");
const observations = ref<Observation[]>([]);
const loading = ref(false);
const errorText = ref("");
const gradeLabels: Record<string, string> = {
  c1: "初一", c2: "初二", c3: "初三",
  g1: "高一", g2: "高二", g3: "高三", other: "其他",
};

const statusLabels: Record<string, string> = {
  pending: "待提交",
  submitted: "已提交",
  reviewed: "已批阅",
  returned: "已打回",
};
const kindLabels: Record<string, string> = {
  purchase: "购买",
  consume: "消课",
  adjust: "调整",
  refund: "退课",
};
const obsLabels: Record<string, string> = {
  classroom: "课堂表现",
  homework: "作业分析",
  study: "学习状态",
  communication: "沟通记录",
  other: "其他",
};
function openRecording(): void {
  uni.navigateTo({ url: `/pages/portal/recording?student_id=${encodeURIComponent(id.value)}` });
}

async function load(): Promise<void> {
  if (!id.value) return;
  loading.value = true;
  errorText.value = "";
  try {
    const [d, o, services] = await Promise.all([
      request<Detail>(`/api/v1/portal/students/${id.value}`, "GET", undefined, "guardian"),
      request<{ items: Observation[] }>(`/api/v1/portal/students/${id.value}/observations`, "GET", undefined, "guardian"),
      request<{ items: ServicePeriod[] }>(`/api/v1/portal/recording-services?student_id=${encodeURIComponent(id.value)}`, "GET", undefined, "guardian"),
    ]);
    periods.value = services.items;
    detail.value = d;
    observations.value = (o.items || []).sort((a, b) => Number(b.id === focusId.value) - Number(a.id === focusId.value));
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      uni.removeStorageSync("hm_guardian_token");
      uni.reLaunch({ url: "/pages/guardian-login/index" });
      return;
    }
    errorText.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

onLoad((options) => {
  focusId.value = options?.observation ?? "";
  id.value = options?.id ?? "";
  void load();
});

function goBack(): void {
  uni.navigateBack();
}
</script>

<template>
  <view class="page">
    <view v-if="errorText" class="error">{{ errorText }}</view>
    <view v-else-if="loading && !detail" class="hint">正在加载…</view>

    <template v-if="detail">
      <view class="hero">
        <text class="name">{{ detail.student.name }}</text>
        <text class="meta">{{ gradeLabels[detail.student.grade] || detail.student.grade }} · {{ detail.student.school || "未填学校" }}</text>
        <view class="balance">
          <text class="balance-value">{{ detail.balance_hours }}</text>
          <text class="balance-label">剩余课时</text>
        </view>
        <text v-if="detail.expires_at" class="meta">有效期至 {{ detail.expires_at }}</text>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">录播服务</text>
          <text class="section-sub" @tap="openRecording">录播练习与反馈 ›</text>
        </view>
        <view v-if="!periods.length" class="hint">暂无录播服务。</view>
        <view v-for="period in periods" :key="period.id" class="row">
          <view class="row-main">
            <text class="row-title">{{ period.name }}</text>
            <text class="row-sub">{{ period.start_at.slice(0, 10) }} 至 {{ period.end_at.slice(0, 10) }}</text>
          </view>
          <text class="tag" :class="{ expiring: period.status === 'active' && period.remaining_days <= 7 }">
            {{ period.status === "ended" ? "已结束" : period.status === "upcoming" ? "未开始" : `剩余 ${period.remaining_days} 天` }}
          </text>
        </view>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">作业</text>
          <text class="section-sub">待完成 {{ detail.pending_tasks }}</text>
        </view>
        <view v-if="!detail.tasks.length" class="hint">暂时没有作业。</view>
        <view v-for="task in detail.tasks" :key="task.id" class="row">
          <view class="row-main">
            <text class="row-title">{{ task.title }}</text>
            <text class="row-sub">{{ task.due_at ? `截止 ${task.due_at.slice(0, 10)}` : "未设截止" }}</text>
          </view>
          <text class="tag">{{ task.task_status === "closed" ? "已关闭" : statusLabels[task.status] || task.status }}</text>
        </view>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">学情反馈</text>
          <text class="section-sub">{{ observations.length }} 条</text>
        </view>
        <view v-if="!observations.length" class="hint">老师还没有填写学情。</view>
        <view v-for="item in observations" :key="item.id" class="obs">
          <text v-if="item.id === focusId" class="tag">本条反馈</text>
          <view class="row">
            <text class="obs-tag">{{ obsLabels[item.category] || item.category }}</text>
            <text class="row-sub">{{ item.observed_at?.slice(0, 10) }}</text>
          </view>
          <text class="obs-content">{{ item.content }}</text>
        </view>
      </view>

      <view class="section">
        <text class="section-title">课时记录</text>
        <view v-if="!detail.lessons.length" class="hint">还没有课时流水。</view>
        <view v-for="lesson in detail.lessons" :key="lesson.id" class="row">
          <view class="row-main">
            <text class="row-title">{{ kindLabels[lesson.kind] || lesson.kind }}{{ lesson.note ? ` · ${lesson.note}` : "" }}</text>
            <text class="row-sub">{{ lesson.created_at.slice(0, 10) }} · 余额 {{ lesson.balance_after }}</text>
          </view>
          <text class="delta" :class="{ plus: lesson.delta_hours > 0 }">
            {{ lesson.delta_hours > 0 ? "+" : "" }}{{ lesson.delta_hours }}
          </text>
        </view>
      </view>

      <button class="ghost" @click="goBack">返回</button>
    </template>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 32rpx $hm-space calc(48rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  background: $hm-bg;
}

.hero {
  padding: 30rpx;
  border-radius: 28rpx;
  background: linear-gradient(135deg, #0f766e, #134e4a);
  color: #f0fdfa;
}

.name {
  display: block;
  font-size: 42rpx;
  font-weight: 700;
}

.meta {
  display: block;
  margin-top: 8rpx;
  font-size: 24rpx;
  opacity: 0.85;
}

.balance {
  display: flex;
  align-items: baseline;
  gap: 12rpx;
  margin-top: 20rpx;
}

.balance-value {
  font-size: 56rpx;
  font-weight: 700;
}

.balance-label {
  font-size: 24rpx;
  opacity: 0.8;
}

.section {
  margin-top: 24rpx;
  padding: 24rpx;
  border-radius: $hm-radius;
  background: $hm-surface;
  border: 1rpx solid $hm-border;
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}

.section-title {
  font-size: 30rpx;
  font-weight: 600;
}

.section-sub {
  font-size: 24rpx;
  color: $hm-muted;
}

.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin-top: 18rpx;
  padding-top: 16rpx;
  border-top: 1rpx dashed $hm-border;
}

.row-main {
  flex: 1;
  min-width: 0;
}

.row-title {
  display: block;
  font-size: 28rpx;
  line-height: 1.4;
}

.row-sub {
  display: block;
  margin-top: 4rpx;
  font-size: 22rpx;
  color: $hm-muted;
}

.tag {
  flex: none;
  padding: 4rpx 14rpx;
  border-radius: 18rpx;
  font-size: 22rpx;
  color: $hm-primary-strong;
  background: #ccfbf1;
}

.obs {
  padding: 18rpx 0;
  border-bottom: 1rpx solid $hm-rule;
}

.obs:last-child {
  border-bottom: none;
}

.obs-tag {
  padding: 3rpx 12rpx;
  border-radius: 14rpx;
  font-size: 21rpx;
  color: $hm-primary-strong;
  background: #ccfbf1;
}

.obs-content {
  display: block;
  margin-top: 10rpx;
  font-size: 26rpx;
  line-height: 1.6;
  color: $hm-ink;
}

.delta {
  flex: none;
  font-size: 30rpx;
  font-weight: 600;
  color: #b45309;
}

.delta.plus {
  color: $hm-primary;
}

.hint,
.error {
  margin-top: 18rpx;
  font-size: 24rpx;
  color: $hm-muted;
}

.error {
  color: #b91c1c;
}

.ghost {
  height: 88rpx;
  margin-top: 28rpx;
  line-height: 88rpx;
  border-radius: 44rpx;
  font-size: 28rpx;
  background: $hm-surface;
  border: 1rpx solid $hm-border;
}
.tag.expiring { color: $hm-danger; }
</style>
