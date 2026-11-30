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
  grade?: string;
}

interface Assignment {
  id: string;
  task_title: string;
  student_id?: string;
  student_name?: string;
  course_type?: string;
  status: string;
  due_at?: string;
  submitted_at?: string;
  score?: number;
  return_reason?: string;
}

const students = ref<Student[]>([]);
const studentId = ref("");
const items = ref<Assignment[]>([]);
const loading = ref(false);
const errorText = ref("");

const currentStudent = computed(() => students.value.find((s) => s.id === studentId.value));
const statusLabels: Record<string, string> = {
  pending: "待提交",
  submitted: "待批阅",
  reviewed: "已批阅",
  returned: "已打回",
};

async function loadHome(): Promise<void> {
  try {
    const home = await request<{ students: Student[] }>("/api/v1/portal/home", "GET", undefined, "guardian");
    students.value = home.students || [];
    studentId.value = resolveStudentId(students.value, studentId.value);
    writeSelectedStudentId(studentId.value);
  } catch {
    students.value = [];
  }
}

async function load(): Promise<void> {
  if (!studentId.value) return;
  loading.value = true;
  errorText.value = "";
  try {
    const res = await request<{ items: Assignment[] }>("/api/v1/portal/tasks", "GET", undefined, "guardian");
    items.value = (res.items || []).filter(
      (a) => a.course_type === "recording" && (!a.student_id || a.student_id === studentId.value),
    );
  } catch (err) {
    errorText.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

async function boot(): Promise<void> {
  await loadHome();
  await load();
}

function pickStudent(id: string): void {
  if (id === studentId.value) return;
  studentId.value = id;
  writeSelectedStudentId(id);
  void load();
}

function open(a: Assignment): void {
  uni.navigateTo({ url: `/pages/portal/tasks/detail?id=${a.id}` });
}

function fmt(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  const p = (n: number) => `${n}`.padStart(2, "0");
  return `${d.getMonth() + 1}/${d.getDate()} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

function statusClass(a: Assignment): string {
  if (a.status === "reviewed") return "ok";
  if (a.status === "returned") return "warn";
  if (a.status === "submitted") return "wait";
  return "";
}

onLoad((query) => {
  const q = (query?.student_id as string) || readSelectedStudentId();
  if (q) studentId.value = q;
});

onShow(() => {
  void boot();
});
</script>

<template>
  <view class="page">
    <view class="head">
      <view>
        <text class="title">录播练习</text>
        <text class="sub">老师下发的练习，点开即可提交</text>
      </view>
      <text v-if="currentStudent" class="who">{{ currentStudent.name }} · {{ gradeLabel(currentStudent.grade) }}</text>
    </view>

    <scroll-view v-if="students.length > 1" class="children" scroll-x>
      <view
        v-for="s in students"
        :key="s.id"
        class="child"
        :class="{ on: s.id === studentId }"
        @tap="pickStudent(s.id)"
      >
        <text class="child-name">{{ s.name }}</text>
        <text class="child-grade">{{ gradeLabel(s.grade) }}</text>
      </view>
    </scroll-view>

    <view v-if="loading" class="state">加载中…</view>
    <view v-else-if="errorText" class="state error" @tap="load">{{ errorText }}（点击重试）</view>
    <view v-else-if="items.length === 0" class="state">
      还没有录播练习
      <text class="state-sub">老师发布后会显示在这里，并收到提醒</text>
    </view>

    <view v-else class="list">
      <view v-for="a in items" :key="a.id" class="card" @tap="open(a)">
        <view class="row">
          <text class="task-title">{{ a.task_title }}</text>
          <text class="status" :class="statusClass(a)">{{ statusLabels[a.status] || a.status }}</text>
        </view>
        <view class="meta">
          <text>截止 {{ fmt(a.due_at) }}</text>
          <text v-if="a.submitted_at">提交 {{ fmt(a.submitted_at) }}</text>
          <text v-if="a.status === 'reviewed' && a.score !== undefined" class="score">{{ a.score }} 分</text>
        </view>
        <text v-if="a.status === 'returned' && a.return_reason" class="reason">打回原因：{{ a.return_reason }}</text>
        <view class="foot">
          <text class="badge">录播练习</text>
          <text class="go">{{ a.status === "pending" || a.status === "returned" ? "去提交 ›" : "查看 ›" }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 24rpx 28rpx 60rpx;
  background: $hm-bg;
  color: $hm-ink;
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}
.title {
  display: block;
  font-family: $hm-serif;
  font-size: 44rpx;
  font-weight: 600;
}
.sub {
  display: block;
  margin-top: 6rpx;
  font-size: 23rpx;
  color: $hm-muted;
}
.who {
  margin-top: 8rpx;
  font-size: 22rpx;
  color: $hm-primary-strong;
}
.children {
  margin-top: 20rpx;
  white-space: nowrap;
}
.child {
  display: inline-flex;
  flex-direction: column;
  margin-right: 12rpx;
  padding: 12rpx 20rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 14rpx;
  background: $hm-paper;
}
.child.on {
  border-color: $hm-primary-strong;
  background: rgba(15, 118, 110, 0.08);
}
.child-name {
  font-size: 26rpx;
  font-weight: 600;
}
.child-grade {
  margin-top: 2rpx;
  font-size: 20rpx;
  color: $hm-muted;
}
.state {
  margin-top: 90rpx;
  text-align: center;
  font-size: 26rpx;
  color: $hm-muted;
}
.state-sub {
  display: block;
  margin-top: 10rpx;
  font-size: 22rpx;
}
.state.error {
  color: $hm-danger;
}
.list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
  margin-top: 22rpx;
}
.card {
  padding: 24rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 18rpx;
  background: $hm-paper;
}
.row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16rpx;
}
.task-title {
  flex: 1;
  font-size: 29rpx;
  font-weight: 600;
}
.status {
  flex: none;
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(120, 113, 108, 0.12);
  font-size: 21rpx;
  color: $hm-muted;
}
.status.ok {
  background: rgba(15, 118, 110, 0.1);
  color: $hm-primary-strong;
}
.status.warn {
  background: rgba(159, 18, 57, 0.08);
  color: $hm-danger;
}
.status.wait {
  background: rgba(180, 83, 9, 0.1);
  color: #b45309;
}
.meta {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
  margin-top: 12rpx;
  font-size: 22rpx;
  color: $hm-muted;
}
.score {
  color: $hm-primary-strong;
}
.reason {
  display: block;
  margin-top: 10rpx;
  font-size: 22rpx;
  color: $hm-danger;
}
.foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16rpx;
  padding-top: 14rpx;
  border-top: 1rpx solid $hm-rule;
}
.badge {
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(15, 118, 110, 0.08);
  color: $hm-primary-strong;
  font-size: 21rpx;
}
.go {
  font-size: 24rpx;
  color: $hm-primary-strong;
}
</style>
