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
const schedules = ref<Schedule[]>([]);
const activeStudent = ref("");
const loading = ref(true);
const error = ref("");
const weekOffset = ref(0);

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

function pad(n: number): string {
  return `${n}`.padStart(2, "0");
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

const currentStudent = computed(() => students.value.find((item) => item.id === activeStudent.value));

const weekCount = computed(() => schedules.value.length);

function dayLessons(date: string): Schedule[] {
  return schedules.value
    .filter((item) => item.date === date)
    .sort((a, b) => a.start_time.localeCompare(b.start_time));
}

function shiftWeek(delta: number): void {
  weekOffset.value += delta;
  void load();
}

async function load(): Promise<void> {
  if (!activeStudent.value) {
    loading.value = false;
    return;
  }
  loading.value = true;
  error.value = "";
  try {
    const days = weekDays.value;
    const res = await request<{ items: Schedule[] }>(
      `/api/v1/portal/schedules?student_id=${activeStudent.value}&from=${days[0].date}&to=${days[6].date}`,
      "GET",
      undefined,
      "guardian",
    );
    schedules.value = res.items;
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) {
      uni.removeStorageSync("hm_guardian_token");
      uni.reLaunch({ url: "/pages/guardian-login/index" });
      return;
    }
    error.value = e instanceof ApiError ? e.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

async function loadStudents(): Promise<void> {
  const home = await request<{ students: Student[] }>("/api/v1/portal/home", "GET", undefined, "guardian");
  students.value = home.students;
  activeStudent.value = resolveStudentId(students.value, activeStudent.value);
  writeSelectedStudentId(activeStudent.value);
}

function pickStudent(id: string): void {
  activeStudent.value = id;
  writeSelectedStudentId(id);
  void load();
}

onLoad((query) => {
  const fromQuery = typeof query?.student_id === "string" ? query.student_id : "";
  activeStudent.value = fromQuery || readSelectedStudentId();
});

onShow(async () => {
  loading.value = true;
  try {
    await loadStudents();
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "加载失败";
    loading.value = false;
  }
});
</script>

<template>
  <view class="page">
    <view v-if="loading && schedules.length === 0" class="hint">加载中…</view>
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
            <text class="title">我的课表</text>
            <text class="sub">{{ currentStudent?.name }} · 本周 {{ weekCount }} 节</text>
          </view>
        </view>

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
          <text class="empty-sub">老师排好课后会显示在这里，无需自己预约。</text>
        </view>

        <view v-for="day in weekDays" :key="`list-${day.date}`" class="day-block">
          <view v-if="dayLessons(day.date).length" class="day-head">
            <text class="day-title">{{ day.label }} · {{ day.short }}</text>
            <text v-if="day.isToday" class="today-tag">今天</text>
          </view>
          <view v-for="item in dayLessons(day.date)" :key="item.id" class="card">
            <view class="time-col">
              <text class="start">{{ item.start_time }}</text>
              <text class="end">{{ item.end_time }}</text>
            </view>
            <view class="body">
              <view class="row">
                <text class="course">{{ item.course }}</text>
                <text class="badge" :class="item.attendance">{{ attendanceLabel[item.attendance] ?? "待上课" }}</text>
              </view>
              <text class="meta">{{ item.teacher_name }}<text v-if="item.room"> · {{ item.room }}</text></text>
              <text v-if="item.rating" class="perf">课堂表现：{{ ratingLabel[item.rating] || item.rating }}</text>
              <text v-if="item.note" class="perf-note">{{ item.note }}</text>
            </view>
          </view>
        </view>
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
.head { margin: 8rpx 0 20rpx; }
.title { display: block; font-family: $hm-serif; font-size: 42rpx; font-weight: 600; color: $hm-ink; }
.sub { display: block; margin-top: 8rpx; color: $hm-muted; font-size: 24rpx; }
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
.empty { text-align: center; padding: 70rpx 0; }
.empty-title { display: block; font-size: 29rpx; color: $hm-ink; }
.empty-sub { display: block; margin-top: 10rpx; color: $hm-muted; font-size: 24rpx; }
.day-block { margin-bottom: 10rpx; }
.day-head { display: flex; align-items: center; gap: 12rpx; margin: 18rpx 0 12rpx; }
.day-title { font-size: 26rpx; font-weight: 600; color: $hm-ink; }
.today-tag { font-size: 20rpx; color: $hm-primary-strong; background: rgba($hm-primary, 0.1); border-radius: 8rpx; padding: 2rpx 10rpx; }
.card { display: flex; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: $hm-radius; padding: 22rpx 24rpx; margin-bottom: 14rpx; }
.time-col { width: 128rpx; flex-shrink: 0; }
.start { display: block; font-size: 28rpx; font-weight: 700; color: $hm-ink; }
.end { display: block; margin-top: 4rpx; font-size: 22rpx; color: $hm-muted; }
.body { flex: 1; min-width: 0; border-left: 1rpx solid $hm-rule; padding-left: 22rpx; }
.row { display: flex; justify-content: space-between; align-items: center; gap: 12rpx; }
.course { font-size: 28rpx; font-weight: 600; color: $hm-ink; }
.badge { font-size: 21rpx; color: $hm-muted; }
.badge.present { color: $hm-primary-strong; }
.badge.leave { color: $hm-accent; }
.badge.absent { color: $hm-danger; }
.meta { display: block; margin-top: 8rpx; color: $hm-muted; font-size: 23rpx; }
.perf { display: block; margin-top: 10rpx; font-size: 23rpx; color: $hm-primary-strong; }
.perf-note { display: block; margin-top: 4rpx; font-size: 23rpx; line-height: 1.5; color: $hm-ink; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; font-size: 25rpx; }
.hint.error { color: $hm-danger; }
</style>
