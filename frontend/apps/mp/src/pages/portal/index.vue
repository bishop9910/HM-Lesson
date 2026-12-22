<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { wechatActionError } from "@/utils/wechat-privacy";
import {
  gradeLabel,
  readSelectedStudentId,
  resolveStudentId,
  writeSelectedStudentId,
} from "@/utils/portal-student";

import HmTabs from "@/components/HmTabs.vue";
import HmRow from "@/components/HmRow.vue";
import { dayKey, localTime, upcoming, type Booking, type Lesson } from "@/utils/agenda";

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
  pending_receipts: number;
}
interface StudentSummary {
  tasks: { id: string; task_status: string; title: string; status: string; due_at?: string }[];
  balance_hours: number;
  pending_tasks: number;
  upcoming_bookings: number;
  lessons: LessonLite[];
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
const reminderError = ref("");
const selectedStudentId = ref(readSelectedStudentId());
const selectedStudent = computed(
  () => home.value?.students.find((item) => item.id === selectedStudentId.value) ?? null,
);
const summary = ref<StudentSummary | null>(null);
const recentLessons = computed(() => summary.value?.lessons.filter((l) => l.kind === "consume").slice(0, 3) ?? []);
let selection = 0;
let lastPrompt = "";
const tab = ref("首页");
const tabs = ["首页", "学习", "课表", "我的"];
const studentIndex = computed(() => home.value?.students.findIndex(s => s.id === selectedStudentId.value) ?? 0);
const agenda = ref<ReturnType<typeof upcoming>>([]);
const pendingBookings = ref(0);
interface Observation { id: string; observed_at: string; content: string }
const latestFeedback = ref<Observation>();
const detailLoading = ref(false);
const tasks = computed(() => (summary.value?.tasks ?? [])
  .filter(t => t.task_status === "published" && ["pending", "returned"].includes(t.status))
  .slice(0, 3).map(t => ({
    ...t, note: [t.status === "returned" ? "待重交" : "待提交",
      t.due_at ? localTime(new Date(t.due_at)) + " 截止" : "不限时"].join(" · "),
  })));

function switchChild(event: { detail: { value: string | number } }) {
  const child = home.value?.students[Number(event.detail.value)];
  if (child) void selectStudent(child.id);
}

function openTask(id: string) {
  uni.navigateTo({ url: "/pages/portal/tasks/detail?id=" + encodeURIComponent(id) });
}

async function load(): Promise<void> {
  const token = uni.getStorageSync("hm_guardian_token") as string;
  if (!token) {
    uni.reLaunch({ url: "/pages/guardian-login/index" });
    return;
  }
  if (loading.value) return;
  loading.value = true;
  selection++;
  errorText.value = "";
  try {
    home.value = await request<Home>("/api/v1/portal/home", "GET", undefined, "guardian");
    void selectStudent(resolveStudentId(home.value.students, readSelectedStudentId()));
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
    const res = await request<{ items: NotificationItem[]; total: number }>("/api/v1/portal/notifications", "GET", undefined, "guardian");
    unreadNotices.value = res.total;
    const latest = res.items[0];
    if (!latest || latest.id === lastPrompt) return;
    lastPrompt = latest.id;
    uni.showModal({
      title: `你有 ${res.total} 条未读消息`,
      content: res.items.slice(0, 3).map((n) => n.title).join("\n"),
      confirmText: "查看消息",
      cancelText: "稍后",
      success: (result) => {
        if (result.confirm) goNotices();
      },
    });
  } catch {
    unreadNotices.value = 0;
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
  reminderError.value = "";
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
  const fail = (error: unknown) => {
    subscribing.value = false;
    reminderError.value = wechatActionError(error, "reminder");
  };
  try {
    wxApi.requestSubscribeMessage({
      tmplIds: configured.map((item) => item.template_id),
      success: (res) => { void submitGrants(configured, res); },
      fail,
    });
  } catch (error) {
    fail(error);
  }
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

async function selectStudent(id: string): Promise<void> {
  const version = ++selection;
  selectedStudentId.value = id;
  writeSelectedStudentId(id);
  summary.value = null;
  agenda.value = [];
  pendingBookings.value = 0;
  latestFeedback.value = undefined;
  errorText.value = "";
  detailLoading.value = Boolean(id);
  if (!id) return;
  const encoded = encodeURIComponent(id);
  const now = new Date();
  const get = <T,>(path: string) => request<T>("/api/v1/portal/" + path, "GET", undefined, "guardian");
  try {
    const [detail, lessons, bookings, observations] = await Promise.all([
      get<StudentSummary>("students/" + encoded),
      get<{ items: Lesson[] }>(`schedules?student_id=${encoded}&from=${dayKey(now)}&to=${dayKey(now, 13)}`),
      get<{ items: Booking[] }>("bookings?student_id=" + encoded),
      get<{ items: Observation[] }>("students/" + encoded + "/observations"),
    ]);
    if (version !== selection) return;
    summary.value = detail;
    agenda.value = upcoming(lessons.items, bookings.items, now);
    pendingBookings.value = bookings.items.filter(b => b.status === "pending").length;
    latestFeedback.value = observations.items[0];
  } catch (err) {
    if (version === selection) errorText.value = err instanceof ApiError ? err.message : "孩子信息加载失败";
  } finally {
    if (version === selection) detailLoading.value = false;
  }
}

function goRecording(): void {
  uni.navigateTo({ url: withStudent("/pages/portal/recording") });
}

function goReceipts(): void {
  uni.navigateTo({ url: "/pages/portal/notices?tab=receipts" });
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

function goBooking(date = "", focus = ""): void {
  let url = withStudent("/pages/portal/booking");
  if (date) url += "&date=" + encodeURIComponent(date);
  if (focus) url += "&focus=" + encodeURIComponent(focus);
  uni.navigateTo({ url });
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
  <view class="hm-root">
    <view v-if="loading && !home" class="hm-state">正在加载…</view>
    <view v-else-if="errorText" class="hm-state hm-retry" @tap="load">{{ errorText }} · 重试</view>
    <template v-else-if="home">
      <view class="hm-head">
        <picker v-if="selectedStudent && tab !== '我的'" class="hm-title" :range="home.students" range-key="name"
          :value="studentIndex" :disabled="home.students.length < 2" @change="switchChild">
          {{ selectedStudent.name }} <wd-icon v-if="home.students.length > 1" name="arrow-down" size="16px" />
          <text class="hm-meta">{{ gradeLabel(selectedStudent.grade) }} {{ selectedStudent.school }}</text>
        </picker>
        <view v-else class="hm-title">{{ home.guardian.name || "家长" }}</view>
        <view class="hm-link" @tap="goNotices"><wd-icon name="notification" /> 消息 {{ unreadNotices || "" }}</view>
      </view>

      <template v-if="tab === '我的'">
        <view class="hm-section">家庭</view>
        <HmRow v-for="child in home.students" :key="child.id" :title="child.name" note="学情与课时流水" @open="openStudent(child.id)" />
        <HmRow title="添加孩子" icon="user-add" @open="goAddStudent" />
        <view class="hm-section">账号与提醒</view>
        <HmRow title="通知回执" :value="home.pending_receipts" @open="goReceipts" />
        <HmRow v-if="reminderAvailable" title="微信作业提醒" :note="subscribing ? '正在开启…' : '剩余 ' + reminderRemaining + ' 次'" @open="enableReminders" />
        <view v-if="reminderAvailable && reminderError" class="hm-action-error reminder-error">{{ reminderError }}</view>
        <HmRow title="修改密码" @open="goPassword" />
        <button class="hm-exit" @tap="logout">退出登录</button>
      </template>
      <template v-else-if="!selectedStudent">
        <view class="hm-state">还没有绑定孩子</view>
        <HmRow title="添加孩子" note="使用老师提供的 6 位绑定码" @open="goAddStudent" />
      </template>
      <template v-else-if="tab === '学习'">
        <view class="hm-section">作业与练习</view>
        <HmRow title="任务与重交" icon="edit" :value="summary?.pending_tasks" @open="goTasks" />
        <HmRow title="作业档案与对比" icon="folder" @open="goArchive" />
        <HmRow title="录播练习" icon="read" note="提交练习、查看反馈" @open="goRecording" />
        <view class="hm-section">学习记录</view>
        <HmRow title="学情反馈与课时流水" @open="openStudent(selectedStudentId)" />
        <HmRow title="学习资料" note="家庭共享" @open="goMaterials" />
      </template>
      <template v-else>
        <template v-if="tab === '课表'">
          <view class="hm-section">课程安排</view>
          <HmRow title="老师排课" icon="calendar" note="只读周课表与课堂表现" @open="goBooking(dayKey(new Date()))" />
          <HmRow title="自主预约" icon="time" :note="pendingBookings + ' 条待审核'" @open="goBooking()" />
        </template>
        <view v-if="detailLoading" class="hm-state">正在同步学习记录…</view>
        <template v-else-if="summary">
          <template v-if="tab === '首页'">
            <view class="hm-section">今日待办</view>
            <HmRow title="待交作业" icon="edit" :value="summary.pending_tasks" @open="goTasks" />
            <HmRow v-for="task in tasks" :key="task.id" :title="task.title" :note="task.note" @open="openTask(task.id)" />
            <HmRow title="待确认回执" icon="list" :value="home.pending_receipts" @open="goReceipts" />
          </template>
          <view class="hm-section">{{ tab === '首页' ? '下一节课' : '未来 14 天' }}</view>
          <HmRow v-for="item in agenda.slice(0, tab === '首页' ? 1 : agenda.length)" :key="item.id"
            :title="item.time + '  ' + item.title" :note="item.source" @open="goBooking(item.date, item.id)" />
          <view v-if="!agenda.length" class="hm-state">未来 14 天暂无已确认课程</view>
          <HmRow title="待上预约" :value="summary.upcoming_bookings" @open="goBooking()" />
          <template v-if="tab === '首页'">
            <view class="hm-section">最近反馈</view>
            <HmRow :title="latestFeedback?.content.slice(0, 80) || '暂无学情反馈'" :note="latestFeedback?.observed_at.slice(0, 10)"
              @open="openStudent(selectedStudentId)" />
            <view class="hm-section">课时记录</view>
            <HmRow title="剩余课时" :value="summary.balance_hours" @open="openStudent(selectedStudentId)" />
            <HmRow v-for="item in recentLessons" :key="item.id" :title="item.note || '消课'" :note="item.created_at.slice(0, 10)"
              :value="item.delta_hours" @open="openStudent(selectedStudentId)" />
          </template>
        </template>
      </template>
    </template>
    <HmTabs :items="tabs" :active="tab" @change="tab = $event" />
  </view>
</template>
