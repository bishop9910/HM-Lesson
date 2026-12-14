<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import {
  gradeLabel,
  readSelectedStudentId,
  resolveStudentId,
  writeSelectedStudentId,
} from "@/utils/portal-student";

interface Student {
  id: string;
  name: string;
  grade: string;
  school: string;
  group_code: string;
  status: string;
}
interface Home {
  guardian: { name: string; phone: string };
  students: Student[];
  pending_tasks: number;
  balance_hours: number;
  pending_receipts: number;
  upcoming_bookings: number;
  next_booking_at: string;
  materials_count: number;
  latest_material_name: string;
}
interface NotificationItem {
  id: string;
  kind: string;
  title: string;
  body: string;
  ref_type: string;
  ref_id: string;
}
interface LessonLite {
  id: string;
  kind: string;
  delta_hours: number;
  balance_after: number;
  note: string;
  created_at: string;
}

interface SubscriptionItem {
  template_key: string;
  template_id: string;
  remaining: number;
  configured: boolean;
}
interface WxSubscribeResult {
  errMsg?: string;
  [templateID: string]: unknown;
}
interface WxSubscribeApi {
  requestSubscribeMessage(options: {
    tmplIds: string[];
    success?: (res: WxSubscribeResult) => void;
    fail?: (err: { errMsg?: string }) => void;
  }): void;
}

const home = ref<Home | null>(null);
const loading = ref(false);
const errorText = ref("");
const unreadNotices = ref(0);
const subscriptions = ref<SubscriptionItem[]>([]);
const subscribing = ref(false);
const selectedStudentId = ref(readSelectedStudentId());
const selectedStudent = computed(
  () => home.value?.students.find((item) => item.id === selectedStudentId.value) ?? null,
);
const weekLessons = ref(0);
const recentLessons = ref<LessonLite[]>([]);
const lessonKindLabel: Record<string, string> = {
  purchase: "购买",
  consume: "消课",
  adjust: "调整",
  refund: "退课",
};

const phone = computed(() => home.value?.guardian.phone ?? "");
const guardianName = computed(() =>
  selectedStudent.value ? `${selectedStudent.value.name}家长` : "家长",
);
const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return "夜深了";
  if (hour < 11) return "早上好";
  if (hour < 14) return "中午好";
  if (hour < 18) return "下午好";
  return "晚上好";
});

async function load(): Promise<void> {
  const token = uni.getStorageSync("hm_guardian_token") as string;
  if (!token) {
    uni.reLaunch({ url: "/pages/guardian-login/index" });
    return;
  }
  loading.value = true;
  errorText.value = "";
  try {
    home.value = await request<Home>("/api/v1/portal/home", "GET", undefined, "guardian");
    selectedStudentId.value = resolveStudentId(home.value.students, selectedStudentId.value);
    writeSelectedStudentId(selectedStudentId.value);
    void loadWeekLessons();
    void loadRecentLessons();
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

async function loadNotifications(): Promise<void> {
  if (!uni.getStorageSync("hm_guardian_token")) return;
  try {
    const res = await request<{ items: NotificationItem[] }>("/api/v1/portal/notifications", "GET", undefined, "guardian");
    const items = res.items || [];
    unreadNotices.value = items.length;
    if (items.length === 0) return;
    const content = items.slice(0, 3).map((n) => n.title).join("\n");
    uni.showModal({
      title: `你有 ${items.length} 条新消息`,
      content,
      confirmText: "查看作业",
      cancelText: "稍后",
      success: async (r) => {
        try {
          await request("/api/v1/portal/notifications/read-all", "POST", {}, "guardian");
          unreadNotices.value = 0;
        } catch {
          // 标记失败不阻断查看
        }
        if (r.confirm) goTasks();
      },
    });
  } catch {
    // 通知属于增强能力，失败不打断门户
  }
}

onShow(() => {
  void load();
  void loadNotifications();
  void loadSubscriptions();
});

const reminderRemaining = computed(() =>
  subscriptions.value.reduce((sum, item) => sum + (item.configured ? item.remaining : 0), 0),
);
const reminderAvailable = computed(() => subscriptions.value.some((item) => item.configured && item.template_id));

async function loadSubscriptions(): Promise<void> {
  if (!uni.getStorageSync("hm_guardian_token")) return;
  try {
    const res = await request<{ items: SubscriptionItem[]; enabled: boolean }>(
      "/api/v1/portal/subscriptions",
      "GET",
      undefined,
      "guardian",
    );
    subscriptions.value = res.items || [];
  } catch {
    // 订阅能力属于增强项，失败不打断门户
  }
}

function normalizeState(value: unknown): string {
  return typeof value === "string" ? value : "unknown";
}

function enableReminders(): void {
  if (subscribing.value) return;
  const configured = subscriptions.value.filter((item) => item.configured && item.template_id);
  if (configured.length === 0) {
    uni.showToast({ title: "老师还没有配置提醒模板", icon: "none" });
    return;
  }
  const wxApi = (globalThis as unknown as { wx?: WxSubscribeApi }).wx;
  if (!wxApi || typeof wxApi.requestSubscribeMessage !== "function") {
    uni.showToast({ title: "请在小程序里开启提醒", icon: "none" });
    return;
  }
  subscribing.value = true;
  wxApi.requestSubscribeMessage({
    tmplIds: configured.map((item) => item.template_id),
    success: (res) => {
      void submitGrants(configured, res);
    },
    fail: (err) => {
      subscribing.value = false;
      const cancelled = (err?.errMsg || "").includes("cancel");
      uni.showToast({ title: cancelled ? "已取消" : "开启失败，请稍后再试", icon: "none" });
    },
  });
}

async function submitGrants(configured: SubscriptionItem[], res: WxSubscribeResult): Promise<void> {
  const grants = configured
    .map((item) => ({ template_key: item.template_key, state: normalizeState(res[item.template_id]) }))
    .filter((grant) => grant.state !== "unknown");
  if (grants.length === 0) {
    subscribing.value = false;
    uni.showToast({ title: "未开启提醒", icon: "none" });
    return;
  }
  try {
    const out = await request<{ items: SubscriptionItem[] }>(
      "/api/v1/portal/subscriptions",
      "POST",
      { grants },
      "guardian",
    );
    if (out.items && out.items.length > 0) subscriptions.value = out.items;
    const accepted = grants.filter((grant) => grant.state === "accept").length;
    uni.showToast({ title: accepted > 0 ? `已开启 ${accepted} 项提醒` : "未开启提醒", icon: "none" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "开启失败", icon: "none" });
  } finally {
    subscribing.value = false;
  }
}

function logout(): void {
  uni.removeStorageSync("hm_guardian_token");
  uni.removeStorageSync("hm_guardian_phone");
  uni.reLaunch({ url: "/pages/home/index" });
}

function openStudent(id: string): void {
  uni.navigateTo({ url: `/pages/portal/student?id=${encodeURIComponent(id)}` });
}

function weekRange(): { from: string; to: string } {
  const now = new Date();
  const offset = (now.getDay() + 6) % 7;
  const monday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - offset);
  const sunday = new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + 6);
  const fmt = (d: Date) =>
    `${d.getFullYear()}-${`${d.getMonth() + 1}`.padStart(2, "0")}-${`${d.getDate()}`.padStart(2, "0")}`;
  return { from: fmt(monday), to: fmt(sunday) };
}

async function loadWeekLessons(): Promise<void> {
  if (!selectedStudentId.value) {
    weekLessons.value = 0;
    return;
  }
  const { from, to } = weekRange();
  try {
    const res = await request<{ items: unknown[] }>(
      `/api/v1/portal/schedules?student_id=${encodeURIComponent(selectedStudentId.value)}&from=${from}&to=${to}`,
      "GET",
      undefined,
      "guardian",
    );
    weekLessons.value = res.items.length;
  } catch {
    weekLessons.value = 0;
  }
}

async function loadRecentLessons(): Promise<void> {
  if (!selectedStudentId.value) {
    recentLessons.value = [];
    return;
  }
  try {
    const res = await request<{ lessons: LessonLite[] }>(
      `/api/v1/portal/students/${encodeURIComponent(selectedStudentId.value)}`,
      "GET",
      undefined,
      "guardian",
    );
    recentLessons.value = (res.lessons || []).slice(0, 3);
  } catch {
    recentLessons.value = [];
  }
}

function selectStudent(id: string): void {
  selectedStudentId.value = id;
  writeSelectedStudentId(id);
  void loadWeekLessons();
  void loadRecentLessons();
}

function withStudent(path: string): string {
  const id = selectedStudentId.value;
  return id ? `${path}?student_id=${encodeURIComponent(id)}` : path;
}

function goTasks(): void {
  uni.navigateTo({ url: withStudent("/pages/portal/tasks/index") });
}

function goArchive(): void {
  uni.navigateTo({ url: withStudent("/pages/portal/archive") });
}

function goBooking(): void {
  uni.navigateTo({ url: withStudent("/pages/portal/booking") });
}

function goMaterials(): void {
  uni.navigateTo({ url: "/pages/portal/materials" });
}

function goAddStudent(): void {
  uni.navigateTo({ url: "/pages/portal/add-student" });
}

function goPassword(): void {
  uni.navigateTo({ url: "/pages/portal/password" });
}

function goNotices(): void {
  uni.navigateTo({ url: "/pages/portal/notices" });
}
</script>

<template>
  <view class="page">
    <view class="hero">
      <view class="hero-top">
        <text class="hero-brand">鹤鸣作业本</text>
        <text class="hero-exit" @click="logout">退出</text>
      </view>
      <text class="hero-greet">{{ greeting }}，{{ guardianName }}</text>
      <text v-if="selectedStudent" class="hero-sub">
        {{ selectedStudent.name }} · {{ gradeLabel(selectedStudent.grade) }}<text v-if="weekLessons"> · 本周 {{ weekLessons }} 节课</text>
      </text>
      <text v-else class="hero-sub">绑定孩子后，这里会显示他的作业与课时</text>
      <view v-if="home && home.students.length > 1" class="switch">
        <view
          v-for="student in home.students"
          :key="student.id"
          class="switch-chip"
          :class="{ on: student.id === selectedStudentId }"
          @tap="selectStudent(student.id)"
        >
          {{ student.name }}
        </view>
      </view>
    </view>

    <view v-if="errorText" class="error">{{ errorText }}</view>
    <view v-else-if="loading && !home" class="hint">正在加载…</view>

    <template v-if="home">
      <view v-if="!home.students.length" class="empty">
        <text class="empty-title">还没有绑定孩子</text>
        <text class="empty-hint">输入老师给的 6 位绑定码，就能看到作业、课时和课表。</text>
        <button class="empty-btn" @tap="goAddStudent">添加学员</button>
      </view>

      <template v-else>
        <view class="child" @tap="selectedStudentId && openStudent(selectedStudentId)">
          <view class="child-main">
            <text class="child-name">{{ selectedStudent?.name }}</text>
            <text class="child-meta">
              {{ selectedStudent ? gradeLabel(selectedStudent.grade) : "" }} ·
              {{ selectedStudent?.school || "未填学校" }}
            </text>
            <text class="child-link">查看学习档案 ›</text>
          </view>
          <view class="child-side">
            <text class="child-hours" :class="{ warn: home.balance_hours <= 2 }">{{ home.balance_hours }}</text>
            <text class="child-hours-label">剩余课时</text>
          </view>
        </view>

        <view class="section-head">
          <text class="section-title">今天要做</text>
          <text class="section-hint">点一下直接处理</text>
        </view>
        <view class="todo-grid">
          <view class="todo" @tap="goTasks">
            <text class="todo-num" :class="{ hot: home.pending_tasks > 0 }">{{ home.pending_tasks }}</text>
            <text class="todo-label">待交作业</text>
            <text class="todo-sub">提交后老师会批改</text>
          </view>
          <view class="todo" @tap="goNotices">
            <text class="todo-num" :class="{ hot: home.pending_receipts > 0 }">{{ home.pending_receipts }}</text>
            <text class="todo-label">待确认回执</text>
            <text class="todo-sub">老师通知需要确认</text>
          </view>
          <view class="todo" @tap="goBooking">
            <text class="todo-num" :class="{ hot: home.upcoming_bookings > 0 }">{{ home.upcoming_bookings }}</text>
            <text class="todo-label">待上预约</text>
            <text class="todo-sub">本周 {{ weekLessons }} 节课</text>
          </view>
          <view class="todo" @tap="goNotices">
            <text class="todo-num" :class="{ hot: unreadNotices > 0 }">{{ unreadNotices }}</text>
            <text class="todo-label">未读消息</text>
            <text class="todo-sub">作业反馈与老师通知</text>
          </view>
        </view>

        <view v-if="recentLessons.length" class="recent">
          <view class="recent-head">
            <text class="recent-title">最近消课</text>
            <text class="recent-more" @tap="selectedStudentId && openStudent(selectedStudentId)">全部记录 ›</text>
          </view>
          <view v-for="item in recentLessons.slice(0, 3)" :key="item.id" class="recent-row">
            <view class="recent-main">
              <text class="recent-name">{{ lessonKindLabel[item.kind] || item.kind }}{{ item.note ? ` · ${item.note}` : "" }}</text>
              <text class="recent-sub">{{ item.created_at.slice(0, 10) }} · 余额 {{ item.balance_after }}</text>
            </view>
            <text class="recent-delta">{{ item.delta_hours > 0 ? "+" : "" }}{{ item.delta_hours }}</text>
          </view>
        </view>

        <view class="section-head">
          <text class="section-title">常用功能</text>
          <text class="section-hint">家长端</text>
        </view>
        <view class="quick-grid">
          <button class="quick" @click="goTasks"><text class="quick-name">我的任务</text><text class="quick-sub">作业与录播练习</text></button>
          <button class="quick" @click="goBooking"><text class="quick-name">我的课表</text><text class="quick-sub">本周课程安排</text></button>
          <button class="quick" @click="goMaterials"><text class="quick-name">学习资料</text><text class="quick-sub">讲义与真题</text></button>
          <button class="quick" @click="goArchive"><text class="quick-name">作业档案</text><text class="quick-sub">成绩与老师评语</text></button>
          <view class="quick-cell">
            <button class="quick" @click="goNotices"><text class="quick-name">消息中心</text><text class="quick-sub">通知与回执</text></button>
            <text v-if="unreadNotices" class="quick-dot">{{ unreadNotices > 99 ? "99+" : unreadNotices }}</text>
          </view>
          <button class="quick" @click="goAddStudent"><text class="quick-name">添加学员</text><text class="quick-sub">双胞胎可绑定多个</text></button>
        </view>

        <view v-if="reminderAvailable" class="reminder">
          <view class="reminder-text">
            <text class="reminder-title">微信提醒</text>
            <text class="reminder-hint">{{
              reminderRemaining > 0
                ? `已开启 ${reminderRemaining} 次，作业批改会通知你`
                : "开启后作业发布、批改会收到服务通知"
            }}</text>
          </view>
          <button class="reminder-btn" :disabled="subscribing" :loading="subscribing" @click="enableReminders">
            {{ reminderRemaining > 0 ? "再开一次" : "开启" }}
          </button>
        </view>

        <view class="foot">
          <text class="foot-link" @tap="goPassword">账号与安全</text>
          <text class="foot-phone">{{ phone }}</text>
        </view>
      </template>
    </template>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  box-sizing: border-box;
  min-height: 100vh;
  padding: 24rpx 24rpx calc(48rpx + env(safe-area-inset-bottom));
  background: $hm-bg;
}

.hero {
  padding: 28rpx 28rpx 30rpx;
  border-radius: 24rpx;
  background: linear-gradient(135deg, #0b2f2b 0%, #145a51 100%);
  color: #ffffff;
}

.hero-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.hero-brand {
  font-size: 22rpx;
  letter-spacing: 3rpx;
  color: rgba(255, 255, 255, 0.62);
}

.hero-exit {
  font-size: 23rpx;
  color: rgba(255, 255, 255, 0.78);
}

.hero-greet {
  display: block;
  margin-top: 26rpx;
  font-size: 42rpx;
  line-height: 1.25;
  font-weight: 700;
  letter-spacing: 1rpx;
}

.hero-sub {
  display: block;
  margin-top: 10rpx;
  font-size: 23rpx;
  line-height: 1.5;
  color: rgba(255, 255, 255, 0.72);
}

.switch {
  display: flex;
  flex-wrap: wrap;
  gap: 10rpx;
  margin-top: 22rpx;
}

.switch-chip {
  padding: 8rpx 20rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.2);
  border-radius: 999rpx;
  font-size: 22rpx;
  color: rgba(255, 255, 255, 0.82);
  background: rgba(255, 255, 255, 0.08);
}

.switch-chip.on {
  background: #ffffff;
  border-color: #ffffff;
  color: $hm-primary-strong;
  font-weight: 600;
}

.child {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-top: 20rpx;
  padding: 26rpx;
  border: 1rpx solid $hm-line;
  border-radius: 20rpx;
  background: $hm-surface;
}

.child-main {
  flex: 1;
  min-width: 0;
}

.child-name {
  display: block;
  font-size: 34rpx;
  font-weight: 700;
  color: $hm-ink-2;
}

.child-meta {
  display: block;
  margin-top: 8rpx;
  font-size: 22rpx;
  color: $hm-muted-2;
}

.child-link {
  display: block;
  margin-top: 12rpx;
  font-size: 22rpx;
  color: $hm-primary;
}

.child-side {
  flex-shrink: 0;
  padding-left: 22rpx;
  border-left: 1rpx solid $hm-line;
  text-align: center;
}

.child-hours {
  display: block;
  font-family: $hm-serif;
  font-size: 46rpx;
  line-height: 1;
  font-weight: 700;
  color: $hm-primary;
}

.child-hours.warn {
  color: $hm-danger;
}

.child-hours-label {
  display: block;
  margin-top: 8rpx;
  font-size: 20rpx;
  color: $hm-muted-2;
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin: 30rpx 6rpx 14rpx;
}

.section-title {
  font-size: 28rpx;
  font-weight: 700;
  color: $hm-ink-2;
}

.section-hint {
  font-size: 21rpx;
  color: $hm-muted-2;
}

.todo-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16rpx;
}

.todo {
  padding: 22rpx;
  border: 1rpx solid $hm-line;
  border-radius: 20rpx;
  background: $hm-surface;
}

.todo-num {
  display: block;
  font-family: $hm-serif;
  font-size: 46rpx;
  line-height: 1;
  font-weight: 700;
  color: $hm-ink-2;
  font-variant-numeric: tabular-nums;
}

.todo-num.hot {
  color: #c2410c;
}

.todo-label {
  display: block;
  margin-top: 10rpx;
  font-size: 25rpx;
  font-weight: 600;
  color: $hm-ink-2;
}

.todo-sub {
  display: block;
  margin-top: 4rpx;
  font-size: 20rpx;
  line-height: 1.4;
  color: $hm-muted-2;
}

.recent {
  margin-top: 24rpx;
  padding: 0 24rpx;
  border: 1rpx solid $hm-line;
  border-radius: 20rpx;
  background: $hm-surface;
}

.recent-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22rpx 0;
  border-bottom: 1rpx solid $hm-line;
}

.recent-title {
  font-size: 26rpx;
  font-weight: 600;
  color: $hm-ink-2;
}

.recent-more {
  font-size: 21rpx;
  color: $hm-primary;
}

.recent-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
  padding: 18rpx 0;
  border-bottom: 1rpx solid $hm-line;
}

.recent-row:last-child {
  border-bottom: none;
}

.recent-main {
  flex: 1;
  min-width: 0;
}

.recent-name {
  display: block;
  font-size: 24rpx;
  color: $hm-ink-2;
}

.recent-sub {
  display: block;
  margin-top: 5rpx;
  font-size: 20rpx;
  color: $hm-muted-2;
}

.recent-delta {
  flex-shrink: 0;
  font-family: $hm-serif;
  font-size: 28rpx;
  font-weight: 700;
  color: $hm-primary;
}

.quick-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 14rpx;
}

.quick {
  box-sizing: border-box;
  width: 100%;
  margin: 0;
  padding: 20rpx 22rpx;
  border: 1rpx solid $hm-line;
  border-radius: 18rpx;
  background: $hm-surface;
  text-align: left;
  line-height: 1.3;
}

.quick::after {
  border: none;
}

.quick-name {
  display: block;
  font-size: 25rpx;
  font-weight: 600;
  color: $hm-ink-2;
}

.quick-sub {
  display: block;
  margin-top: 5rpx;
  font-size: 20rpx;
  color: $hm-muted-2;
}

.quick-cell {
  position: relative;
}

.quick-dot {
  position: absolute;
  top: 12rpx;
  right: 14rpx;
  min-width: 30rpx;
  height: 30rpx;
  padding: 0 8rpx;
  border-radius: 999rpx;
  background: $hm-danger;
  color: #ffffff;
  font-size: 18rpx;
  line-height: 30rpx;
  text-align: center;
}

.reminder {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-top: 24rpx;
  padding: 22rpx;
  border: 1rpx solid $hm-line;
  border-radius: 20rpx;
  background: $hm-surface;
}

.reminder-text {
  flex: 1;
  min-width: 0;
}

.reminder-title {
  display: block;
  font-size: 25rpx;
  font-weight: 600;
  color: $hm-ink-2;
}

.reminder-hint {
  display: block;
  margin-top: 4rpx;
  font-size: 20rpx;
  line-height: 1.45;
  color: $hm-muted-2;
}

.reminder-btn {
  flex-shrink: 0;
  width: 160rpx;
  height: 64rpx;
  margin: 0;
  padding: 0;
  border-radius: 999rpx;
  background: $hm-primary;
  color: #ffffff;
  font-size: 23rpx;
  line-height: 64rpx;
}

.reminder-btn::after {
  border: none;
}

.foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 28rpx;
  padding: 0 8rpx;
  font-size: 20rpx;
  color: $hm-muted-2;
}

.foot-link {
  color: $hm-muted-2;
}

.foot-phone {
  font-variant-numeric: tabular-nums;
}

.error {
  margin-top: 20rpx;
  padding: 20rpx 24rpx;
  border-radius: 16rpx;
  background: #fef2f2;
  color: #b91c1c;
  font-size: 23rpx;
  line-height: 1.5;
}

.hint {
  padding: 100rpx 0;
  text-align: center;
  font-size: 24rpx;
  color: $hm-muted-2;
}

.empty {
  margin-top: 20rpx;
  padding: 48rpx 32rpx;
  border: 1rpx solid $hm-line;
  border-radius: 20rpx;
  background: $hm-surface;
  text-align: center;
}

.empty-title {
  display: block;
  font-size: 30rpx;
  font-weight: 700;
  color: $hm-ink-2;
}

.empty-hint {
  display: block;
  margin-top: 12rpx;
  font-size: 22rpx;
  line-height: 1.6;
  color: $hm-muted-2;
}

.empty-btn {
  margin-top: 26rpx;
  height: 76rpx;
  border-radius: 999rpx;
  background: $hm-primary;
  color: #ffffff;
  font-size: 25rpx;
  line-height: 76rpx;
}

.empty-btn::after {
  border: none;
}
</style>