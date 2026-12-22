<script setup lang="ts">
import { computed, ref } from "vue";
import { onLoad } from "@dcloudio/uni-app";

import TaskPager from "../../components/TaskPager.vue";
import { useTaskPages } from "../../composables/task-pages";
import { ApiError, request } from "@/utils/request";
import { diffLines, type DiffRow } from "@/utils/text-diff";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
} from "@/utils/student-filter";

interface Submission {
  id: string;
  version: number;
  text: string;
  file_ids: string[];
  submitted_at: string;
  is_late: boolean;
}
interface Assignment {
  id: string;
  task_id: string;
  task_title: string;
  task_type: string;
  course_type: string;
  student_id: string;
  student_name: string;
  status: string;
  due_at?: string;
  submitted_at?: string;
  score?: number;
  history?: Submission[];
  submission?: Submission;
}
interface TaskItem {
  id: string;
  title: string;
  course_type: string;
  status: string;
  due_at?: string;
}
interface StudentItem {
  id: string;
  name: string;
  grade: string;
  group_code: string;
}

const statusLabels: Record<string, string> = {
  pending: "待提交",
  submitted: "已提交",
  reviewed: "已批阅",
  returned: "已打回",
};
const courseLabels: Record<string, string> = {
  class: "班课",
  one_on_one: "一对一",
  recording: "录播练习",
};

const mode = ref<"task" | "student">("task");
const loading = ref(false);
const error = ref("");

const taskPages = useTaskPages<TaskItem>();
const { items: tasks, page, pages, total, loading: paging, error: pageError } = taskPages;
const selectedTaskId = ref("");
const taskTitle = ref("");
const rows = ref<Assignment[]>([]);
const scoreSort = ref<"none" | "desc" | "asc">("none");
const timeSort = ref<"none" | "desc" | "asc">("none");

const students = ref<StudentItem[]>([]);
const studentGroup = ref("");
const studentGrade = ref("");
const filteredStudents = computed(() => filterStudents(students.value, studentGroup.value, studentGrade.value));
const selectedStudentId = ref("");
const studentName = ref("");
const archive = ref<Assignment[]>([]);
const picked = ref<string[]>([]);

const detail = ref<Assignment | null>(null);
const detailVersion = ref(0);
const detailSubmission = computed<Submission | null>(() => {
  const item = detail.value;
  if (!item) return null;
  const history = item.history ?? [];
  return history[detailVersion.value] ?? item.submission ?? null;
});

function openDetail(a: Assignment) {
  detail.value = a;
  const history = a.history ?? [];
  detailVersion.value = Math.max(0, history.length - 1);
}

function closeDetail() {
  detail.value = null;
}

const sortedRows = computed(() => {
  const list = [...rows.value];
  if (scoreSort.value !== "none") {
    list.sort((a, b) => {
      const av = a.score;
      const bv = b.score;
      if (av === undefined && bv === undefined) return 0;
      if (av === undefined) return 1;
      if (bv === undefined) return -1;
      return scoreSort.value === "desc" ? bv - av : av - bv;
    });
  } else if (timeSort.value !== "none") {
    list.sort((a, b) => {
      const av = a.submitted_at ?? "";
      const bv = b.submitted_at ?? "";
      return timeSort.value === "desc" ? bv.localeCompare(av) : av.localeCompare(bv);
    });
  }
  return list;
});

const pickedAssignments = computed(() => archive.value.filter((a) => picked.value.includes(a.id)));
const compareRows = computed<DiffRow[]>(() => {
  if (pickedAssignments.value.length !== 2) return [];
  const [a, b] = pickedAssignments.value;
  return diffLines(a.submission?.text ?? "", b.submission?.text ?? "");
});
const scoreDelta = computed<number | null>(() => {
  if (pickedAssignments.value.length !== 2) return null;
  const [a, b] = pickedAssignments.value;
  if (a.score === undefined || b.score === undefined) return null;
  return b.score - a.score;
});

function fmt(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${d.getMonth() + 1}月${d.getDate()}日 ${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
}

function statusLabel(s: string): string {
  return statusLabels[s] ?? s;
}

function isLate(a: Assignment): boolean {
  return !a.submitted_at && !!a.due_at && new Date(a.due_at).getTime() < Date.now();
}

function clearTask() {
  selectedTaskId.value = "";
  taskTitle.value = "";
  rows.value = [];
}

async function changeTaskPage(next: number) {
  if (await taskPages.change(next)) clearTask();
}

async function retryTaskPage() {
  if (await taskPages.retry()) clearTask();
}

async function loadStudents(): Promise<void> {
  const res = await request<{ items: StudentItem[] }>("/api/v1/students?page=1&page_size=200&status=active", "GET");
  students.value = res.items;
}

async function init(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    if (mode.value === "task") await taskPages.refresh();
    else await loadStudents();
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

async function switchMode(next: "task" | "student"): Promise<void> {
  if (mode.value === next || loading.value || paging.value) return;
  mode.value = next;
  clearTask();
  error.value = "";
  studentName.value = "";
  archive.value = [];
  picked.value = [];
  const list = next === "task" ? tasks.value : students.value;
  if (list.length === 0) await init();
}

async function openTask(id: string): Promise<void> {
  if (loading.value || !id) return;
  loading.value = true;
  try {
    const res = await request<{ task: TaskItem; assignments: Assignment[] }>(`/api/v1/tasks/${encodeURIComponent(id)}`, "GET");
    selectedTaskId.value = res.task.id;
    taskTitle.value = res.task.title;
    rows.value = res.assignments;
    scoreSort.value = "none";
    timeSort.value = "none";
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "读取任务失败", icon: "none" });
  } finally {
    loading.value = false;
  }
}

async function openStudent(index: number): Promise<void> {
  const item = filteredStudents.value[index];
  await openStudentArchive(item.id, item.name);
}

async function openStudentArchive(studentID: string, name: string): Promise<void> {
  mode.value = "student";
  selectedStudentId.value = studentID;
  studentName.value = name;
  picked.value = [];
  loading.value = true;
  try {
    const res = await request<{ items: Assignment[] }>(`/api/v1/students/${studentID}/homework-archive`, "GET");
    archive.value = res.items;
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "读取档案失败", icon: "none" });
  } finally {
    loading.value = false;
  }
}

function toggleScoreSort(): void {
  scoreSort.value = scoreSort.value === "none" ? "desc" : scoreSort.value === "desc" ? "asc" : "none";
  if (scoreSort.value !== "none") timeSort.value = "none";
}

function toggleTimeSort(): void {
  timeSort.value = timeSort.value === "none" ? "desc" : timeSort.value === "desc" ? "asc" : "none";
  if (timeSort.value !== "none") scoreSort.value = "none";
}

function togglePick(id: string): void {
  const i = picked.value.indexOf(id);
  if (i >= 0) picked.value.splice(i, 1);
  else if (picked.value.length < 2) picked.value.push(id);
  else uni.showToast({ title: "最多选 2 次作业对比", icon: "none" });
}

function preview(fileID: string): void {
  uni.previewImage({ urls: [fileID], current: fileID });
}

onLoad((options) => {
  const taskID = typeof options?.task_id === "string" ? options.task_id : "";
  void init().then(async () => {
    if (taskID) await openTask(taskID);
  });
});
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="title">作业档案</text>
      <text class="sub">按任务看全班，或按学员看全部作业</text>
    </view>

    <view class="tabs">
      <view class="tab" :class="{ on: mode === 'task' }" @tap="switchMode('task')">按任务</view>
      <view class="tab" :class="{ on: mode === 'student' }" @tap="switchMode('student')">按学员</view>
    </view>

    <view v-if="loading || paging" class="hint">加载中…</view>
    <view v-else-if="mode === 'task' && pageError" class="hint" @tap="retryTaskPage">{{ pageError }}，点我重试</view>
    <view v-else-if="error" class="hint" @tap="init">{{ error }}，点我重试</view>

    <template v-else-if="mode === 'task'">
      <TaskPager :page="page" :pages="pages" :total="total" @change="changeTaskPage" />
      <view class="bar">
        <picker :range="tasks" range-key="title" :disabled="tasks.length === 0" @change="openTask(tasks[Number($event.detail.value)].id)">
          <view class="picker">{{ taskTitle || "选择任务" }}</view>
        </picker>
        <view class="sort" :class="{ on: scoreSort !== 'none' }" @tap="toggleScoreSort">
          分数{{ scoreSort === "desc" ? "↓" : scoreSort === "asc" ? "↑" : "" }}
        </view>
        <view class="sort" :class="{ on: timeSort !== 'none' }" @tap="toggleTimeSort">
          提交{{ timeSort === "desc" ? "↓" : timeSort === "asc" ? "↑" : "" }}
        </view>
      </view>

      <view v-if="!selectedTaskId" class="hint">{{ tasks.length ? "先选一个任务。" : "暂无任务" }}</view>
      <view v-else-if="rows.length === 0" class="hint">这个任务还没有下发记录。</view>
      <view v-for="a in sortedRows" :key="a.id" class="row" @tap="openDetail(a)">
        <view class="row-top">
          <text class="name">{{ a.student_name || "学员" }}</text>
          <text class="score" :class="{ empty: a.score === undefined }">{{ a.score === undefined ? "未评分" : `${a.score} 分` }}</text>
        </view>
        <view class="row-meta">
          <text class="badge" :class="a.status">{{ statusLabel(a.status) }}</text>
          <text>截止 {{ fmt(a.due_at) }}</text>
          <text v-if="a.submitted_at">提交 {{ fmt(a.submitted_at) }}</text>
          <text v-if="isLate(a)" class="late">逾期</text>
          <text class="open">查看 ›</text>
        </view>
      </view>
    </template>

    <template v-else>
      <view class="filter-chips">
        <text
          v-for="g in STUDENT_GROUP_FILTERS"
          :key="`g-${g.value}`"
          class="fchip"
          :class="{ on: studentGroup === g.value }"
          @tap="studentGroup = g.value"
        >{{ g.label }}</text>
        <text
          v-for="g in STUDENT_GRADE_FILTERS"
          :key="`grade-${g.value}`"
          class="fchip"
          :class="{ on: studentGrade === g.value }"
          @tap="studentGrade = g.value"
        >{{ g.label }}</text>
      </view>
      <view class="bar">
        <picker :range="filteredStudents" range-key="name" @change="openStudent(Number($event.detail.value))">
          <view class="picker">{{ studentName || "选择学员" }}</view>
        </picker>
      </view>

      <view v-if="!selectedStudentId" class="hint">先选一个学员。</view>
      <view v-else-if="archive.length === 0" class="hint">这个学员还没有作业记录。</view>
      <view class="hint small pick-hint">点条目直接看提交详情；点右侧圆圈勾选两次可对比。</view>
      <view v-for="a in archive" :key="a.id" class="row" :class="{ picked: picked.includes(a.id) }" @tap="openDetail(a)">
        <view class="row-top">
          <text class="name">{{ a.task_title }}</text>
          <text class="score" :class="{ empty: a.score === undefined }">{{ a.score === undefined ? "未评分" : `${a.score} 分` }}</text>
        </view>
        <view class="row-meta">
          <text class="badge" :class="a.status">{{ statusLabel(a.status) }}</text>
          <text>{{ courseLabels[a.course_type] ?? a.course_type }}</text>
          <text>截止 {{ fmt(a.due_at) }}</text>
          <text v-if="a.submitted_at">提交 {{ fmt(a.submitted_at) }}</text>
          <text v-if="isLate(a)" class="late">逾期</text>
          <text class="check" :class="{ on: picked.includes(a.id) }" @tap.stop="togglePick(a.id)">✓</text>
          <text class="open">查看 ›</text>
        </view>
      </view>

      <view v-if="pickedAssignments.length === 2" class="compare">
        <view class="compare-head">
          <text class="compare-title">两次作业对比</text>
          <text class="score-delta" :class="{ up: (scoreDelta ?? 0) > 0, down: (scoreDelta ?? 0) < 0 }">
            {{ scoreDelta === null ? "分数缺失" : `${scoreDelta > 0 ? "+" : ""}${scoreDelta} 分` }}
          </text>
        </view>
        <view class="compare-sub">{{ pickedAssignments[0].task_title }} → {{ pickedAssignments[1].task_title }}</view>
        <view v-if="compareRows.length === 0" class="hint small">两次都没有文字内容。</view>
        <view v-for="(row, i) in compareRows" :key="i" class="diff-line" :class="row.type">
          <text class="diff-sign">{{ row.type === "add" ? "+" : row.type === "del" ? "−" : " " }}</text>
          <text class="diff-text">{{ row.text }}</text>
        </view>
        <view class="images">
          <view v-for="a in pickedAssignments" :key="a.id" class="image-col">
            <text class="image-label">{{ a.task_title }}</text>
            <view class="image-grid">
              <image
                v-for="fileID in a.submission?.file_ids ?? []"
                :key="fileID"
                :src="fileID"
                mode="aspectFill"
                class="thumb"
                @tap.stop="preview(fileID)"
              />
            </view>
            <text v-if="(a.submission?.file_ids ?? []).length === 0" class="hint small">无图片</text>
          </view>
        </view>
      </view>
    </template>

    <view v-if="detail" class="mask" @tap="closeDetail">
      <view class="sheet" @tap.stop>
        <view class="sheet-head">
          <text class="sheet-title">{{ detail.task_title }}</text>
          <text class="sheet-close" @tap="closeDetail">关闭</text>
        </view>
        <view class="sheet-meta">
          <text>{{ detail.student_name }}</text>
          <text class="badge" :class="detail.status">{{ statusLabel(detail.status) }}</text>
          <text>{{ detail.score === undefined ? "未评分" : `${detail.score} 分` }}</text>
        </view>
        <view v-if="(detail.history?.length ?? 0) > 1" class="versions">
          <text class="versions-label">提交版本</text>
          <view
            v-for="(item, index) in detail.history"
            :key="item.id"
            class="version"
            :class="{ on: detailVersion === index }"
            @tap="detailVersion = index"
          >
            v{{ item.version }}
          </view>
        </view>
        <view v-if="!detailSubmission" class="hint">还没有提交内容。</view>
        <template v-else>
          <text class="sheet-time">提交于 {{ fmt(detailSubmission.submitted_at) }}{{ detailSubmission.is_late ? " · 逾期" : "" }}</text>
          <text v-if="detailSubmission.text" class="sheet-text">{{ detailSubmission.text }}</text>
          <text v-else class="hint small">没有文字内容。</text>
          <view v-if="detailSubmission.file_ids.length" class="image-grid">
            <image
              v-for="fileID in detailSubmission.file_ids"
              :key="fileID"
              :src="fileID"
              mode="aspectFill"
              class="thumb"
              @tap.stop="preview(fileID)"
            />
          </view>
          <text v-else class="hint small">没有图片。</text>
        </template>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 24rpx 24rpx 80rpx;
  background: $hm-bg;
}
.head {
  padding: 8rpx 4rpx 16rpx;
}
.title {
  display: block;
  font-size: 44rpx;
  font-weight: 600;
  color: $hm-ink;
}
.sub {
  display: block;
  margin-top: 6rpx;
  font-size: 24rpx;
  color: $hm-muted;
}
.tabs {
  display: flex;
  gap: 10rpx;
  margin-bottom: 16rpx;
}
.tab {
  flex: 1;
  padding: 16rpx 0;
  border: 1rpx solid $hm-border;
  border-radius: 14rpx;
  background: $hm-surface;
  color: $hm-muted;
  font-size: 26rpx;
  text-align: center;
}
.tab.on {
  background: $hm-primary;
  border-color: $hm-primary;
  color: #fff;
}
.filter-chips {
  display: flex;
  flex-wrap: wrap;
  margin: 4rpx 0 8rpx;
}
.fchip {
  margin: 0 10rpx 10rpx 0;
  padding: 8rpx 18rpx;
  border-radius: 999rpx;
  border: 1rpx solid $hm-border;
  background: $hm-surface;
  font-size: 22rpx;
  color: $hm-muted;
}
.fchip.on {
  background: $hm-primary-strong;
  border-color: $hm-primary-strong;
  color: #fff;
}
.bar {
  display: flex;
  gap: 10rpx;
  align-items: center;
  margin-bottom: 14rpx;
}
.picker {
  padding: 16rpx 20rpx;
  border: 1rpx solid $hm-border;
  border-radius: 12rpx;
  background: $hm-surface;
  font-size: 25rpx;
  color: $hm-ink;
}
.bar picker {
  flex: 1;
}
.sort {
  padding: 16rpx 14rpx;
  border: 1rpx solid $hm-border;
  border-radius: 12rpx;
  background: $hm-surface;
  font-size: 22rpx;
  color: $hm-muted;
}
.sort.on {
  border-color: $hm-primary;
  color: $hm-primary-strong;
}
.row {
  margin-top: 12rpx;
  padding: 20rpx 22rpx;
  border: 1rpx solid $hm-border;
  border-radius: 16rpx;
  background: $hm-surface;
}
.row.picked {
  border-color: $hm-primary;
  box-shadow: 0 0 0 2rpx rgba(15, 118, 110, 0.12);
}
.row-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.name {
  font-size: 28rpx;
  font-weight: 600;
  color: $hm-ink;
}
.score {
  font-size: 26rpx;
  font-weight: 600;
  color: $hm-primary-strong;
}
.score.empty {
  color: $hm-muted;
  font-weight: 400;
}
.row-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  align-items: center;
  margin-top: 10rpx;
  font-size: 22rpx;
  color: $hm-muted;
}
.badge {
  padding: 4rpx 12rpx;
  border-radius: 10rpx;
  background: rgba(15, 118, 110, 0.08);
  color: $hm-primary-strong;
}
.badge.pending {
  background: rgba(180, 83, 9, 0.1);
  color: #b45309;
}
.badge.returned {
  background: rgba(185, 28, 28, 0.08);
  color: #b91c1c;
}
.late {
  color: #b91c1c;
}
.pick-hint {
  margin-bottom: 12rpx;
}
.check {
  margin-left: auto;
  width: 52rpx;
  height: 52rpx;
  line-height: 50rpx;
  border: 1rpx solid $hm-border;
  border-radius: 50%;
  text-align: center;
  color: transparent;
}
.check.on {
  background: $hm-primary;
  border-color: $hm-primary;
  color: #fff;
}
.compare {
  margin-top: 22rpx;
  padding: 22rpx;
  border: 1rpx solid $hm-border;
  border-radius: 18rpx;
  background: $hm-surface;
}
.compare-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.compare-title {
  font-size: 28rpx;
  font-weight: 600;
}
.score-delta {
  font-size: 26rpx;
  color: $hm-muted;
}
.score-delta.up {
  color: $hm-primary-strong;
}
.score-delta.down {
  color: #b91c1c;
}
.compare-sub {
  margin-top: 6rpx;
  font-size: 22rpx;
  color: $hm-muted;
}
.diff-line {
  display: flex;
  margin-top: 4rpx;
  font-size: 24rpx;
  line-height: 1.5;
}
.diff-line.add {
  background: rgba(15, 118, 110, 0.08);
  color: #115e59;
}
.diff-line.del {
  background: rgba(185, 28, 28, 0.06);
  color: #9f1239;
}
.diff-sign {
  width: 30rpx;
  flex: none;
  text-align: center;
}
.diff-text {
  flex: 1;
  word-break: break-all;
}
.images {
  display: flex;
  gap: 16rpx;
  margin-top: 16rpx;
}
.image-col {
  flex: 1;
}
.image-label {
  display: block;
  font-size: 22rpx;
  color: $hm-muted;
}
.image-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 8rpx;
  margin-top: 8rpx;
}
.thumb {
  width: 120rpx;
  height: 120rpx;
  border-radius: 10rpx;
}
.hint {
  padding: 24rpx 4rpx;
  color: $hm-muted;
  font-size: 24rpx;
}
.hint.small {
  padding: 10rpx 0;
  font-size: 22rpx;
}
.open {
  margin-left: auto;
  color: $hm-primary-strong;
  font-size: 22rpx;
}
.mask {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: flex;
  align-items: flex-end;
  background: rgba(20, 30, 28, 0.45);
}
.sheet {
  width: 100%;
  max-height: 78vh;
  overflow-y: auto;
  padding: 28rpx 28rpx calc(28rpx + env(safe-area-inset-bottom));
  border-radius: 24rpx 24rpx 0 0;
  background: $hm-surface;
}
.sheet-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}
.sheet-title {
  font-family: $hm-serif;
  font-size: 34rpx;
  color: $hm-ink;
}
.sheet-close {
  font-size: 24rpx;
  color: $hm-muted;
}
.sheet-meta {
  display: flex;
  gap: 16rpx;
  margin-top: 12rpx;
  font-size: 24rpx;
  color: $hm-muted;
}
.versions {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-top: 20rpx;
}
.versions-label {
  font-size: 22rpx;
  color: $hm-muted;
}
.version {
  padding: 6rpx 18rpx;
  border-radius: 999rpx;
  background: $hm-rule;
  font-size: 22rpx;
  color: $hm-ink;
}
.version.on {
  background: $hm-primary-strong;
  color: #fff;
}
.sheet-time {
  display: block;
  margin-top: 20rpx;
  font-size: 22rpx;
  color: $hm-muted;
}
.sheet-text {
  display: block;
  margin-top: 12rpx;
  font-size: 26rpx;
  line-height: 1.7;
  color: $hm-ink;
  white-space: pre-wrap;
}
</style>
