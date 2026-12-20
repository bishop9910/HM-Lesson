<script setup lang="ts">
import { computed, ref } from "vue";
import { onLoad, onShow } from "@dcloudio/uni-app";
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
}

interface Slot {
  id: string;
  staff_name: string;
  start_at: string;
  end_at: string;
  status: string;
  note: string;
  student_name: string;
}

interface Booking {
  id: string;
  slot_id: string;
  student_id: string;
  student_name: string;
  status: string;
  request_note: string;
  review_note: string;
  start_at: string;
  end_at: string;
  submitted_at: string;
}

interface Schedule {
  id: string;
  student_id: string;
  student_name: string;
  grade: string;
  course: string;
  teacher_name: string;
  date: string;
  start_time: string;
  end_time: string;
  room: string;
  attendance: string;
  rating?: string;
  note?: string;
}

interface WeekDay {
  date: string;
  label: string;
  short: string;
  isToday: boolean;
}

const students = ref<Student[]>([]);
const slots = ref<Slot[]>([]);
const bookings = ref<Booking[]>([]);
const schedules = ref<Schedule[]>([]);
const activeStudent = ref("");
const tab = ref<"slots" | "schedule">("slots");
const loading = ref(true);
const error = ref("");
const submitting = ref("");
const weekOffset = ref(0);
const focusId = ref("");
let requestId = 0;

const statusLabel: Record<string, string> = {
  pending: "待审核",
  approved: "已通过",
  rejected: "已驳回",
  completed: "已完成",
  cancelled: "已撤回",
  no_show: "未到课",
};
const attendanceLabel: Record<string, string> = {
  pending: "待上课",
  present: "已到课",
  leave: "请假",
  absent: "缺席",
};
const ratingLabel: Record<string, string> = {
  excellent: "优秀",
  good: "良好",
  improve: "待提升",
};

const currentStudent = computed(() => students.value.find((item) => item.id === activeStudent.value));
const openCount = computed(() => slots.value.filter((s) => !s.student_name).length);

function pad(n: number): string {
  return `${n}`.padStart(2, "0");
}

function fmt(iso: string): string {
  const d = new Date(iso);
  const week = ["日", "一", "二", "三", "四", "五", "六"][d.getDay()];
  return `${d.getMonth() + 1}月${d.getDate()}日 周${week} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function timeRange(slot: Slot): string {
  const end = new Date(slot.end_at);
  return `${fmt(slot.start_at)} – ${pad(end.getHours())}:${pad(end.getMinutes())}`;
}

function fmtDate(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function mondayOf(offset: number): Date {
  const now = new Date();
  const day = (now.getDay() + 6) % 7;
  return new Date(now.getFullYear(), now.getMonth(), now.getDate() - day + offset * 7);
}

const weekDays = computed<WeekDay[]>(() => {
  const start = mondayOf(weekOffset.value);
  const labels = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
  const today = fmtDate(new Date());
  return labels.map((label, i) => {
    const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i);
    return {
      date: fmtDate(d),
      label,
      short: `${d.getMonth() + 1}/${d.getDate()}`,
      isToday: fmtDate(d) === today,
    };
  });
});

const rangeLabel = computed(() => {
  const days = weekDays.value;
  if (days.length === 0) return "";
  return `${days[0].short} – ${days[6].short}`;
});

function dayLessons(date: string): Schedule[] {
  return schedules.value
    .filter((item) => item.date === date)
    .sort((a, b) => a.start_time.localeCompare(b.start_time));
}

function shiftWeek(delta: number): void {
  weekOffset.value += delta;
  void loadStudent();
}

async function loadStudent(): Promise<void> {
  const version = ++requestId;
  const id = activeStudent.value;
  bookings.value = [];
  schedules.value = [];
  if (!id) return;
  const days = weekDays.value;
  const query = `student_id=${encodeURIComponent(id)}`;
  loading.value = true;
  error.value = "";
  try {
    const [records, lessons] = await Promise.all([
      request<{ items: Booking[] }>(`/api/v1/portal/bookings?${query}`, "GET", undefined, "guardian"),
      request<{ items: Schedule[] }>(
        `/api/v1/portal/schedules?${query}&from=${days[0].date}&to=${days[6].date}`, "GET", undefined, "guardian",
      ),
    ]);
    if (version !== requestId) return;
    bookings.value = records.items.filter((row) => row.student_id === id)
      .sort((a, b) => Number(b.id === focusId.value) - Number(a.id === focusId.value));
    schedules.value = lessons.items;
  } catch (e) {
    if (version === requestId) error.value = e instanceof ApiError ? e.message : "读取预约与课表失败";
  } finally {
    if (version === requestId) loading.value = false;
  }
}

async function load(): Promise<void> {
  const version = ++requestId;
  loading.value = true;
  error.value = "";
  try {
    const [home, slotRes] = await Promise.all([
      request<{ students: Student[] }>("/api/v1/portal/home", "GET", undefined, "guardian"),
      request<{ items: Slot[] }>("/api/v1/portal/slots", "GET", undefined, "guardian"),
    ]);
    if (version !== requestId) return;
    students.value = home.students;
    slots.value = slotRes.items;
    activeStudent.value = resolveStudentId(students.value, activeStudent.value);
    writeSelectedStudentId(activeStudent.value);
    if (activeStudent.value) await loadStudent();
  } catch (e) {
    if (version !== requestId) return;
    if (e instanceof ApiError && e.status === 401) {
      uni.removeStorageSync("hm_guardian_token");
      uni.reLaunch({ url: "/pages/guardian-login/index" });
      return;
    }
    error.value = e instanceof ApiError ? e.message : "加载失败";
  } finally {
    if (version === requestId) loading.value = false;
  }
}

function pickStudent(id: string): void {
  if (submitting.value || id === activeStudent.value) return;
  activeStudent.value = id;
  writeSelectedStudentId(id);
  focusId.value = "";
  void loadStudent();
}

function switchTab(next: "slots" | "schedule"): void {
  tab.value = next;
}

async function book(slot: Slot): Promise<void> {
  if (submitting.value) return;
  if (!activeStudent.value) {
    uni.showToast({ title: "请先选择学员", icon: "none" });
    return;
  }
  const res = await uni.showModal({
    title: "预约确认",
    editable: true,
    placeholderText: "想重点讲什么？（可选）",
    confirmText: "提交预约",
  });
  if (!res.confirm) return;
  submitting.value = slot.id;
  try {
    await request(
      "/api/v1/portal/bookings",
      "POST",
      {
        student_id: activeStudent.value,
        slot_id: slot.id,
        note: (res.content ?? "").trim(),
      },
      "guardian",
    );
    uni.showToast({ title: "已提交，等老师确认", icon: "success" });
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "预约失败", icon: "none" });
  } finally {
    submitting.value = "";
  }
}

async function cancel(booking: Booking): Promise<void> {
  if (submitting.value) return;
  const res = await uni.showModal({
    title: "撤回预约",
    content: `撤回 ${fmt(booking.start_at)} 的预约？`,
    confirmText: "撤回",
  });
  if (!res.confirm) return;
  submitting.value = booking.id;
  try {
    await request(`/api/v1/portal/bookings/${booking.id}/cancel`, "POST", {}, "guardian");
    uni.showToast({ title: "已撤回", icon: "success" });
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "撤回失败", icon: "none" });
  } finally {
    submitting.value = "";
  }
}

onLoad((query) => {
  const fromQuery = typeof query?.student_id === "string" ? query.student_id : "";
  activeStudent.value = fromQuery || readSelectedStudentId();
  focusId.value = query?.focus ?? "";
  if (query?.date) {
    const date = new Date(query.date + "T12:00:00");
    if (!Number.isNaN(date.getTime())) {
      weekOffset.value = Math.floor((date.getTime() - mondayOf(0).getTime()) / 604800000);
      tab.value = "schedule";
    }
  }
});

onShow(load);
</script>

<template>
  <view class="page">
    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="error" class="hint error" @tap="load">{{ error }}，点此重试</view>
    <template v-else>
      <view v-if="students.length === 0" class="hint">还没有绑定学员，请回家长门户点「添加学员」。</view>
      <template v-else>
        <view v-if="students.length > 1" class="students">
          <text
            v-for="student in students"
            :key="student.id"
            class="student-chip"
            :class="{ active: student.id === activeStudent }"
            @tap="pickStudent(student.id)"
          >
            {{ student.name }}<text v-if="student.grade"> · {{ gradeLabel(student.grade) }}</text>
          </text>
        </view>

        <view class="head">
          <view>
            <text class="title">预约与课表</text>
            <text class="sub">{{ currentStudent?.name }} · {{ tab === 'slots' ? '预约需老师审核' : '老师排课 · 仅供查看' }}</text>
          </view>
        </view>

        <view class="tabs">
          <view class="tab" :class="{ on: tab === 'slots' }" @tap="switchTab('slots')">
            可预约时段<text v-if="openCount" class="tab-badge">{{ openCount }}</text>
          </view>
          <view class="tab" :class="{ on: tab === 'schedule' }" @tap="switchTab('schedule')">只读周课表</view>
        </view>

        <template v-if="tab === 'slots'">
          <view v-if="slots.length === 0" class="empty">
            <text class="empty-title">老师暂时没有开放时段</text>
            <text class="empty-sub">开放后这里会出现可预约的时间。</text>
          </view>
          <view v-for="slot in slots" :key="slot.id" class="card">
            <view class="row">
              <text class="when">{{ timeRange(slot) }}</text>
              <text v-if="slot.student_name" class="taken">已被预约</text>
              <text v-else class="free">可预约</text>
            </view>
            <text class="teacher">{{ slot.staff_name }}<text v-if="slot.note"> · {{ slot.note }}</text></text>
            <button
              v-if="!slot.student_name"
              class="btn"
              :loading="submitting === slot.id"
              @tap="book(slot)"
            >
              预约这个时段
            </button>
          </view>

          <view class="head second">
            <view>
              <text class="title small-title">我的预约</text>
              <text class="sub">共 {{ bookings.length }} 条</text>
            </view>
          </view>
          <view v-if="bookings.length === 0" class="empty small">
            <text class="empty-title">还没有预约记录</text>
            <text class="empty-sub">选一个可预约时段提交，老师确认后会通知你。</text>
          </view>
          <view v-for="item in bookings" :key="item.id" class="card" :class="{ focused: item.id === focusId }">
            <view class="row">
              <text class="when">{{ fmt(item.start_at) }}</text>
              <text class="badge" :class="item.status">{{ statusLabel[item.status] ?? item.status }}</text>
            </view>
            <text class="teacher">{{ item.student_name }}</text>
            <text v-if="item.request_note" class="note">诉求：{{ item.request_note }}</text>
            <text v-if="item.review_note" class="note">老师意见：{{ item.review_note }}</text>
            <text v-if="item.status === 'pending'" class="link" @tap="cancel(item)">撤回预约</text>
          </view>
        </template>

        <template v-else>
          <view class="week-nav">
            <text class="nav" @tap="shiftWeek(-1)">‹ 上周</text>
            <text class="range">{{ rangeLabel }}</text>
            <text class="nav" @tap="shiftWeek(1)">下周 ›</text>
          </view>

          <view class="week-strip">
            <view
              v-for="day in weekDays"
              :key="day.date"
              class="day"
              :class="{ today: day.isToday, has: dayLessons(day.date).length > 0 }"
            >
              <text class="day-label">{{ day.label }}</text>
              <text class="day-date">{{ day.short }}</text>
              <text v-if="dayLessons(day.date).length" class="day-count">{{ dayLessons(day.date).length }}</text>
            </view>
          </view>

          <view v-if="schedules.length === 0" class="empty">
            <text class="empty-title">本周还没有排课</text>
            <text class="empty-sub">老师排好课后会显示在这里。</text>
          </view>

          <view v-for="day in weekDays" :key="`list-${day.date}`" class="day-block">
            <view v-if="dayLessons(day.date).length" class="day-head">
              <text class="day-title">{{ day.label }} · {{ day.short }}</text>
              <text v-if="day.isToday" class="today-tag">今天</text>
            </view>
            <view v-for="item in dayLessons(day.date)" :key="item.id" class="card" :class="{ focused: item.id === focusId }">
              <view class="row">
                <text class="when">{{ item.start_time }} – {{ item.end_time }}</text>
                <text class="badge" :class="item.attendance">{{ attendanceLabel[item.attendance] ?? "待上课" }}</text>
              </view>
              <text class="course">{{ item.course }}</text>
              <text class="teacher">{{ item.teacher_name }}<text v-if="item.room"> · {{ item.room }}</text></text>
              <text v-if="item.rating" class="note">课堂表现：{{ ratingLabel[item.rating] || item.rating }}</text>
              <text v-if="item.note" class="note">{{ item.note }}</text>
            </view>
          </view>
        </template>
      </template>
    </template>
  </view>
</template>

<style lang="scss">
@import "@/styles/tokens.scss";
.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx 60rpx; }
.students { display: flex; flex-wrap: wrap; margin-bottom: 20rpx; }
.student-chip { font-size: 24rpx; padding: 10rpx 22rpx; border-radius: 999rpx; border: 1rpx solid $hm-rule; margin: 0 12rpx 12rpx 0; color: $hm-muted; }
.student-chip.active { background: $hm-primary; border-color: $hm-primary; color: #fff; }
.head { display: flex; justify-content: space-between; align-items: baseline; margin: 10rpx 0 16rpx; }
.head.second { margin-top: 34rpx; }
.title { display: block; font-family: $hm-serif; font-size: 40rpx; font-weight: 600; color: $hm-ink; }
.small-title { font-size: 31rpx; }
.sub { display: block; margin-top: 6rpx; color: $hm-muted; font-size: 23rpx; }
.tabs { display: flex; border-bottom: 1rpx solid $hm-rule; margin-bottom: 20rpx; }
.tab { flex: 1; text-align: center; padding: 18rpx 0; font-size: 27rpx; color: $hm-muted; border-bottom: 4rpx solid transparent; }
.tab.on { color: $hm-primary-strong; border-color: $hm-primary; font-weight: 600; }
.tab-badge { margin-left: 8rpx; font-size: 20rpx; background: $hm-primary; color: #fff; border-radius: 999rpx; padding: 2rpx 10rpx; }
.card { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: $hm-radius; padding: 24rpx; margin-bottom: 16rpx; }
.row { display: flex; justify-content: space-between; align-items: center; gap: 12rpx; }
.when { font-size: 27rpx; font-weight: 600; color: $hm-ink; }
.taken { color: $hm-muted; font-size: 22rpx; }
.free { color: $hm-primary-strong; font-size: 22rpx; }
.badge { font-size: 22rpx; color: $hm-muted; }
.badge.pending { color: $hm-accent; }
.badge.approved, .badge.completed { color: $hm-primary-strong; }
.badge.rejected, .badge.no_show { color: $hm-danger; }
.course { display: block; margin-top: 8rpx; font-size: 27rpx; font-weight: 600; color: $hm-ink; }
.note { display: block; color: $hm-ink; font-size: 24rpx; margin-top: 10rpx; line-height: 1.6; }
.teacher { display: block; color: $hm-muted; font-size: 23rpx; margin-top: 6rpx; }
.btn { margin-top: 18rpx; background: $hm-primary; color: #fff; font-size: 26rpx; border-radius: 12rpx; }
.link { display: block; color: $hm-danger; font-size: 24rpx; margin-top: 14rpx; }
.empty { text-align: center; padding: 46rpx 0; }
.empty.small { padding: 30rpx 0; }
.empty-title { display: block; font-size: 27rpx; color: $hm-ink; }
.empty-sub { display: block; margin-top: 8rpx; color: $hm-muted; font-size: 23rpx; }
.week-nav { display: flex; justify-content: space-between; align-items: center; padding: 8rpx 4rpx 18rpx; }
.nav { color: $hm-primary-strong; font-size: 25rpx; padding: 8rpx; }
.range { color: $hm-muted; font-size: 24rpx; }
.week-strip { display: flex; justify-content: space-between; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: $hm-radius; padding: 16rpx 12rpx; margin-bottom: 24rpx; }
.day { width: 13%; padding: 10rpx 0; border-radius: 12rpx; text-align: center; position: relative; }
.day.today { background: rgba($hm-primary, 0.1); }
.day.has .day-count { display: block; }
.day-label { display: block; color: $hm-muted; font-size: 21rpx; }
.day-date { display: block; margin-top: 4rpx; color: $hm-ink; font-size: 24rpx; font-weight: 600; }
.day-count { display: none; margin: 4rpx auto 0; width: 30rpx; height: 30rpx; line-height: 30rpx; border-radius: 999rpx; background: $hm-primary; color: #fff; font-size: 19rpx; }
.day-block { margin-bottom: 10rpx; }
.day-head { display: flex; align-items: center; gap: 12rpx; margin: 18rpx 0 12rpx; }
.day-title { font-size: 26rpx; font-weight: 600; color: $hm-ink; }
.today-tag { font-size: 20rpx; color: $hm-primary-strong; background: rgba($hm-primary, 0.1); border-radius: 8rpx; padding: 2rpx 10rpx; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; font-size: 25rpx; }
.hint.error { color: $hm-danger; }
.card.focused { border-color: $hm-primary; }
</style>
