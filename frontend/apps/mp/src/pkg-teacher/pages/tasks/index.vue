<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import TaskPager from "../../components/TaskPager.vue";
import { useTaskPages } from "../../composables/task-pages";
import { ApiError, request } from "@/utils/request";
import { uploadImage } from "@/utils/cloud";
import { useImagePicker } from "@/utils/wechat-privacy";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
} from "@/utils/student-filter";

interface Task {
  id: string;
  title: string;
  description: string;
  file_ids: string[];
  type: string;
  course_type: string;
  grades: string[];
  status: string;
  due_at?: string;
  assigned_count: number;
  submitted_count: number;
  pending_review: number;
  overdue_count: number;
  submit_rate: number;
}

interface Student {
  id: string;
  name: string;
  grade: string;
  group_code: string;
  course_tags?: string[];
}

interface TaskTemplate {
  id: string;
  title: string;
  description: string;
  type: string;
  due_offset_hours: number;
}

const typeLabels: Record<string, string> = {
  homework: "常规作业",
  correction: "试卷订正",
  trial: "试听任务",
  checkin: "打卡",
};
const statusLabels: Record<string, string> = {
  draft: "草稿",
  published: "进行中",
  closed: "已结束",
};
const courseLabels: Record<string, string> = {
  class: "班课",
  one_on_one: "一对一",
};
const gradeLabels: Record<string, string> = {
  c1: "初一",
  c2: "初二",
  c3: "初三",
  g1: "高一",
  g2: "高二",
  g3: "高三",
  other: "其他",
};
const filterGrades = [
  { value: "", label: "全部年级" },
  ...Object.entries(gradeLabels).map(([value, label]) => ({ value, label })),
];
const filters = [
  { value: "", label: "全部" },
  { value: "draft", label: "草稿" },
  { value: "published", label: "进行中" },
  { value: "closed", label: "已结束" },
];

const taskPages = useTaskPages<Task>();
const { items: tasks, total, page, pages, loading, error } = taskPages;
const status = ref("");
const q = ref("");
const courseType = ref("");
const grade = ref("");
const fromDate = ref("");
const toDate = ref("");
const showCreate = ref(false);
const showTemplates = ref(false);
const templates = ref<TaskTemplate[]>([]);
const students = ref<Student[]>([]);
const selected = ref<string[]>([]);
const saving = ref(false);
const selecting = ref(false);
const picked = ref<string[]>([]);
const batchBusy = ref(false);

const title = ref("");
const description = ref("");
const taskFiles = ref<string[]>([]);
const uploadingTask = ref(false);
const type = ref("homework");
const createCourse = ref("class");
const dueDate = ref(defaultDate());
const dueTime = ref("20:00");
const COURSE_KEYS = ["class", "one_on_one"] as const;
const pickGroup = ref("");
const pickGrade = ref("");
const pickableStudents = computed(() => filterStudents(students.value, pickGroup.value, pickGrade.value));

function onCourseChange(e: { detail: { value: number } }): void {
  createCourse.value = COURSE_KEYS[Number(e.detail.value)] ?? "class";
  selected.value = [];
}

function defaultDate(): string {
  const d = new Date();
  d.setDate(d.getDate() + 1);
  const m = `${d.getMonth() + 1}`.padStart(2, "0");
  const day = `${d.getDate()}`.padStart(2, "0");
  return `${d.getFullYear()}-${m}-${day}`;
}

function fmt(iso?: string): string {
  if (!iso) return "未设置";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${d.getMonth() + 1}月${d.getDate()}日 ${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
}

async function load(): Promise<void> {
  cancelSelect();
  const query: string[] = [];
  if (status.value) query.push(`status=${status.value}`);
  if (q.value.trim()) query.push(`q=${encodeURIComponent(q.value.trim())}`);
  if (courseType.value) query.push(`course_type=${courseType.value}`);
  if (grade.value) query.push(`grade=${grade.value}`);
  if (fromDate.value) query.push(`from=${encodeURIComponent(`${fromDate.value}T00:00:00+08:00`)}`);
  if (toDate.value) query.push(`to=${encodeURIComponent(`${toDate.value}T23:59:59+08:00`)}`);
  await taskPages.search(query.join("&"));
}

async function turnPage(next: number) {
  if (selecting.value || batchBusy.value) return;
  if (await taskPages.change(next)) uni.pageScrollTo({ scrollTop: 0, duration: 0 });
}

async function loadStudents(): Promise<void> {
  try {
    const res = await request<{ items: Student[] }>("/api/v1/students?page=1&status=active", "GET");
    students.value = res.items;
  } catch {
    students.value = [];
  }
}

const { imageError, pickImages } = useImagePicker();

function openCreate(): void {
  imageError.value = "";
  showCreate.value = true;
  if (students.value.length === 0) void loadStudents();
}

async function openTemplates(): Promise<void> {
  try {
    const res = await request<{ items: TaskTemplate[] }>("/api/v1/task-templates", "GET");
    templates.value = res.items;
    showTemplates.value = true;
  } catch {
    uni.showToast({ title: "模板加载失败", icon: "none" });
  }
}

function applyTemplate(t: TaskTemplate): void {
  title.value = t.title;
  description.value = t.description;
  type.value = t.type;
  const d = new Date();
  d.setHours(d.getHours() + t.due_offset_hours);
  dueDate.value = `${d.getFullYear()}-${`${d.getMonth() + 1}`.padStart(2, "0")}-${`${d.getDate()}`.padStart(2, "0")}`;
  dueTime.value = `${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
  showTemplates.value = false;
  openCreate();
}

async function saveTemplate(): Promise<void> {
  if (!title.value.trim()) {
    uni.showToast({ title: "先填写标题", icon: "none" });
    return;
  }
  const due = new Date(`${dueDate.value}T${dueTime.value}:00+08:00`).getTime();
  const offset = Math.max(1, Math.min(720, Math.round((due - Date.now()) / 3600000)));
  try {
    await request("/api/v1/task-templates", "POST", {
      title: title.value.trim(),
      description: description.value.trim(),
      type: type.value,
      due_offset_hours: offset,
    });
    uni.showToast({ title: "模板已保存", icon: "success" });
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "保存失败", icon: "none" });
  }
}

function toggleStudent(id: string): void {
  const i = selected.value.indexOf(id);
  if (i >= 0) selected.value.splice(i, 1);
  else selected.value.push(id);
}

function chooseTaskImages(): void {
  if (uploadingTask.value) return;
  const left = 9 - taskFiles.value.length;
  if (left <= 0) {
    uni.showToast({ title: "最多 9 张", icon: "none" });
    return;
  }
  pickImages({
    count: left,
    success: async (res) => {
      uploadingTask.value = true;
      try {
        for (const path of res.tempFilePaths) {
          taskFiles.value.push(await uploadImage(path));
        }
      } catch (e) {
        uni.showToast({ title: e instanceof Error ? e.message : "上传失败", icon: "none" });
      } finally {
        uploadingTask.value = false;
      }
    },
  });
}

function removeTaskImage(i: number): void {
  taskFiles.value.splice(i, 1);
}

function previewTask(urls: string[], current: string): void {
  uni.previewImage({ urls, current });
}

function selectAll(): void {
  selected.value = selected.value.length === pickableStudents.value.length ? [] : pickableStudents.value.map((s) => s.id);
}

const canSave = computed(() => title.value.trim().length > 0 && selected.value.length > 0);

async function save(publish: boolean): Promise<void> {
  if (!canSave.value) {
    uni.showToast({ title: "请填写标题并选择学员", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    const iso = new Date(`${dueDate.value}T${dueTime.value}:00+08:00`).toISOString();
    const created = await request<{ task: Task }>("/api/v1/tasks", "POST", {
      title: title.value.trim(),
      description: description.value.trim(),
      file_ids: taskFiles.value,
      type: type.value,
      course_type: createCourse.value,
      due_at: iso,
    });
    if (publish) {
      await request(`/api/v1/tasks/${created.task.id}/publish`, "POST", { student_ids: selected.value });
    }
    uni.showToast({ title: publish ? "已发布" : "已保存草稿", icon: "success" });
    showCreate.value = false;
    title.value = "";
    description.value = "";
    taskFiles.value = [];
    selected.value = [];
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "保存失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function openTask(id: string): void {
  uni.navigateTo({ url: `/pkg-teacher/pages/task/index?id=${id}` });
}

function enterSelect(id: string): void {
  selecting.value = true;
  togglePick(id);
}

function togglePick(id: string): void {
  const i = picked.value.indexOf(id);
  if (i >= 0) picked.value.splice(i, 1);
  else picked.value.push(id);
}

function cancelSelect(): void {
  selecting.value = false;
  picked.value = [];
}

const pickedTasks = computed(() => tasks.value.filter((t) => picked.value.includes(t.id)));
const pickedDeletable = computed(() => pickedTasks.value);
const pickedPublished = computed(() => pickedTasks.value.filter((t) => t.status === "published"));

async function batchDeleteTasks(): Promise<void> {
  if (!pickedDeletable.value.length) {
    uni.showToast({ title: "请先选择要删除的任务", icon: "none" });
    return;
  }
  const res = await uni.showModal({
    title: "删除任务",
    content: `删除选中的 ${pickedDeletable.value.length} 个任务？提交记录、评分、评语和相关通知会一起删除，无法恢复。`,
    confirmText: "删除",
    confirmColor: "#b91c1c",
  });
  if (!res.confirm) return;
  batchBusy.value = true;
  let ok = 0;
  try {
    for (const t of pickedDeletable.value) {
      try {
        await request(`/api/v1/tasks/${t.id}`, "DELETE");
        ok++;
      } catch {
        // 单个失败继续处理其余任务
      }
    }
    uni.showToast({ title: `已删除 ${ok} 个任务`, icon: "success" });
    cancelSelect();
    await taskPages.refresh();
  } finally {
    batchBusy.value = false;
  }
}

async function batchClosePublished(): Promise<void> {
  if (!pickedPublished.value.length) {
    uni.showToast({ title: "选中的任务里没有进行中的任务", icon: "none" });
    return;
  }
  const res = await uni.showModal({
    title: "批量结束",
    content: `结束选中的 ${pickedPublished.value.length} 个任务？已提交的作业和成绩会保留。`,
    confirmText: "结束",
  });
  if (!res.confirm) return;
  batchBusy.value = true;
  let ok = 0;
  try {
    for (const t of pickedPublished.value) {
      try {
        await request(`/api/v1/tasks/${t.id}/close`, "POST", {});
        ok++;
      } catch {
        // 单个失败继续
      }
    }
    uni.showToast({ title: `已结束 ${ok} 个`, icon: "success" });
    cancelSelect();
    await taskPages.refresh();
  } finally {
    batchBusy.value = false;
  }
}

onShow(() => {
  if (!showCreate.value && !selecting.value) void taskPages.refresh();
});
</script>

<template>
  <view class="page">
    <view class="toolbar">
      <input v-model="q" class="search" placeholder="搜索任务标题" confirm-type="search" @confirm="load" />
      <button class="ghost" size="mini" @tap="openTemplates">模板</button>
      <button class="primary" size="mini" @tap="openCreate">新建任务</button>
    </view>

    <scroll-view scroll-x class="filters">
      <view v-for="f in filters" :key="f.value" class="chip" :class="{ on: status === f.value }" @tap="status = f.value; load()">
        {{ f.label }}
      </view>
    </scroll-view>

    <view class="filter-bar">
      <view class="chip" :class="{ on: !courseType }" @tap="courseType = ''; load()">全部课程</view>
      <view class="chip" :class="{ on: courseType === 'class' }" @tap="courseType = 'class'; load()">班课</view>
      <view class="chip" :class="{ on: courseType === 'one_on_one' }" @tap="courseType = 'one_on_one'; load()">一对一</view>
    </view>

    <view class="filter-bar">
      <picker :range="filterGrades" range-key="label" @change="grade = filterGrades[Number($event.detail.value)].value; load()">
        <view class="picker small">{{ gradeLabels[grade] || "全部年级" }}</view>
      </picker>
      <picker mode="date" :value="fromDate" @change="fromDate = $event.detail.value; load()">
        <view class="picker small">{{ fromDate || "开始日期" }}</view>
      </picker>
      <picker mode="date" :value="toDate" @change="toDate = $event.detail.value; load()">
        <view class="picker small">{{ toDate || "结束日期" }}</view>
      </picker>
      <text v-if="grade || fromDate || toDate" class="link" @tap="grade = ''; fromDate = ''; toDate = ''; load()">重置</text>
    </view>

    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="error" class="hint error" @tap="taskPages.retry()">{{ error }}，点此重试</view>
    <view v-else-if="tasks.length === 0" class="empty">
      <text class="empty-title">还没有任务</text>
      <text class="empty-sub">新建后选择学员下发，一人一条提交记录。</text>
    </view>

    <template v-else>
    <TaskPager :page="page" :pages="pages" :total="total" :disabled="selecting || batchBusy" @change="turnPage" />
    <view
      v-for="t in tasks"
      :key="t.id"
      class="card"
      :class="{ selected: picked.includes(t.id) }"
      @longpress.stop="enterSelect(t.id)"
      @tap="selecting ? togglePick(t.id) : openTask(t.id)"
    >
      <view v-if="selecting" class="check" :class="{ on: picked.includes(t.id) }">
        {{ picked.includes(t.id) ? "✓" : "" }}
      </view>
      <view class="row">
        <text class="title">{{ t.title }}</text>
        <text class="badge" :class="t.status">{{ statusLabels[t.status] }}</text>
      </view>
      <view class="meta">
        <text>{{ courseLabels[t.course_type] || "未分类" }}</text>
        <text v-if="t.grades?.length">{{ t.grades.map((g) => gradeLabels[g] || g).join("/") }}</text>
        <text>{{ typeLabels[t.type] || t.type }}</text>
        <text>截止 {{ fmt(t.due_at) }}</text>
      </view>
      <view class="stats">
        <view class="stat"><text class="num">{{ t.assigned_count }}</text><text class="lbl">下发</text></view>
        <view class="stat"><text class="num">{{ t.submitted_count }}</text><text class="lbl">已交</text></view>
        <view class="stat"><text class="num">{{ t.pending_review }}</text><text class="lbl">待批</text></view>
        <view class="stat danger"><text class="num">{{ t.overdue_count }}</text><text class="lbl">逾期</text></view>
      </view>
      <view class="bar"><view class="bar-in" :style="{ width: `${Math.round(t.submit_rate * 100)}%` }" /></view>
    </view>

    <TaskPager :page="page" :pages="pages" :total="total" :disabled="selecting || batchBusy" @change="turnPage" />
    </template>

    <view v-if="selecting" class="batchbar">
      <view class="batch-count">
        <text class="batch-num">{{ picked.length }}</text>
        <text class="batch-label">已选</text>
      </view>
      <button class="batch-cancel" @tap="cancelSelect">取消</button>
      <button class="batch-close" :disabled="!pickedPublished.length || batchBusy" @tap="batchClosePublished">结束</button>
      <button class="batch-del" :disabled="!pickedDeletable.length || batchBusy" @tap="batchDeleteTasks">删除</button>
    </view>

    <view v-if="showCreate" class="mask" @tap.self="showCreate = false">
      <view class="sheet" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">新建任务</text>
          <text class="close" @tap="showCreate = false">关闭</text>
        </view>
        <input v-model="title" class="field" placeholder="任务标题" maxlength="128" />
        <textarea v-model="description" class="field area" placeholder="任务说明（选填）" maxlength="2000" />
        <view class="upload-box" @tap="chooseTaskImages">
          <view class="upload-head">
            <text class="upload-plus">＋</text>
            <view class="upload-copy">
              <text class="upload-title">{{ uploadingTask ? "上传中…" : "添加作业要求图片" }}</text>
              <text class="upload-sub">拍照或相册，最多 9 张</text>
            </view>
          </view>
          <view v-if="imageError" class="hm-action-error">{{ imageError }}</view>
          <view v-if="taskFiles.length" class="task-images">
            <view v-for="(f, i) in taskFiles" :key="f" class="thumb-wrap">
              <image :src="f" mode="aspectFill" class="thumb" @tap.stop="previewTask(taskFiles, f)" />
              <text class="thumb-remove" @tap.stop="removeTaskImage(i)">×</text>
            </view>
          </view>
        </view>
        <view class="field-row">
          <picker :range="['班课', '一对一']" @change="onCourseChange">
            <view class="picker">课程类型：{{ courseLabels[createCourse] }}</view>
          </picker>
        </view>
        <view class="field-row">
          <picker :range="Object.values(typeLabels)" @change="type = Object.keys(typeLabels)[Number($event.detail.value)]">
            <view class="picker">{{ typeLabels[type] }}</view>
          </picker>
          <picker mode="date" :value="dueDate" @change="dueDate = $event.detail.value">
            <view class="picker">{{ dueDate }}</view>
          </picker>
          <picker mode="time" :value="dueTime" @change="dueTime = $event.detail.value">
            <view class="picker">{{ dueTime }}</view>
          </picker>
        </view>

        <view class="filter-chips">
          <text
            v-for="g in STUDENT_GROUP_FILTERS"
            :key="`g-${g.value}`"
            class="fchip"
            :class="{ on: pickGroup === g.value }"
            @tap="pickGroup = g.value"
          >{{ g.label }}</text>
          <text
            v-for="g in STUDENT_GRADE_FILTERS"
            :key="`grade-${g.value}`"
            class="fchip"
            :class="{ on: pickGrade === g.value }"
            @tap="pickGrade = g.value"
          >{{ g.label }}</text>
        </view>
        <view class="select-head">
          <text>下发学员（{{ selected.length }}）</text>
          <text class="link" @tap="selectAll">全选/取消</text>
        </view>
        <scroll-view scroll-y class="student-list">
          <view v-for="s in pickableStudents" :key="s.id" class="student" :class="{ on: selected.includes(s.id) }" @tap="toggleStudent(s.id)">
            <text>{{ s.name }}</text>
            <text class="grade">{{ gradeLabels[s.grade] || s.grade }} · {{ s.group_code }}</text>
          </view>
          <view v-if="pickableStudents.length === 0" class="hint">
            {{ "暂无在读学员，请先添加学员。" }}
          </view>
        </scroll-view>

        <view class="actions">
          <button class="ghost" :disabled="saving" @tap="saveTemplate">存为模板</button>
          <button class="ghost" :disabled="saving" @tap="save(false)">保存草稿</button>
          <button class="primary" :disabled="saving" @tap="save(true)">保存并发布</button>
        </view>
      </view>
    </view>

    <view v-if="showTemplates" class="mask" @tap.self="showTemplates = false">
      <view class="sheet" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">任务模板</text>
          <text class="close" @tap="showTemplates = false">关闭</text>
        </view>
        <view v-if="templates.length === 0" class="hint">还没有模板。新建任务时点“存为模板”。</view>
        <view v-for="t in templates" :key="t.id" class="template" @tap="applyTemplate(t)">
          <text class="title">{{ t.title }}</text>
          <text class="meta">{{ typeLabels[t.type] }} · 默认 {{ t.due_offset_hours }} 小时后截止</text>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss">
@import "@/styles/tokens.scss";
.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx calc(160rpx + env(safe-area-inset-bottom)); }
.toolbar { display: flex; gap: 16rpx; align-items: center; margin-bottom: 20rpx; }
.search { flex: 1; height: 72rpx; padding: 0 24rpx; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; font-size: 26rpx; }
.primary { background: $hm-primary-strong; color: #fff; border-radius: 10rpx; font-size: 26rpx; }
.ghost { background: transparent; color: $hm-primary-strong; border: 1rpx solid $hm-rule; border-radius: 10rpx; font-size: 26rpx; }
.filters { white-space: nowrap; margin-bottom: 20rpx; }
.filter-bar { display: flex; align-items: center; gap: 12rpx; margin-bottom: 16rpx; flex-wrap: wrap; }
.picker.small { display: inline-block; padding: 12rpx 18rpx; font-size: 23rpx; }
.chip { display: inline-block; padding: 10rpx 24rpx; margin-right: 12rpx; border-radius: 999rpx; background: transparent; color: $hm-muted; border: 1rpx solid $hm-rule; font-size: 24rpx; }
.chip.on { background: $hm-primary-strong; color: #fff; border-color: $hm-primary-strong; }
.card { position: relative; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 26rpx; margin-bottom: 20rpx; }
.card.selected { border-color: $hm-primary; background: #eef7f2; }
.check { position: absolute; top: 16rpx; right: 16rpx; width: 40rpx; height: 40rpx; line-height: 40rpx; text-align: center; border-radius: 50%; border: 1rpx solid $hm-rule; background: $hm-surface; font-size: 24rpx; color: #fff; }
.check.on { border-color: $hm-primary; background: $hm-primary; }
.batchbar { position: fixed; left: 0; right: 0; bottom: 0; display: flex; align-items: center; gap: 12rpx; padding: 20rpx 24rpx calc(20rpx + env(safe-area-inset-bottom)); background: $hm-surface; border-top: 1rpx solid $hm-border; z-index: 20; }
.batch-count { display: flex; align-items: baseline; gap: 6rpx; margin-right: auto; }
.batch-num { font-size: 40rpx; font-weight: 700; color: $hm-primary-strong; }
.batch-label { font-size: 24rpx; color: $hm-muted; }
.batch-cancel, .batch-close, .batch-del { height: 72rpx; padding: 0 22rpx; line-height: 72rpx; border-radius: 8rpx; font-size: 25rpx; }
.batch-cancel { background: $hm-bg; color: $hm-ink; }
.batch-close { background: transparent; color: $hm-primary-strong; border: 1rpx solid $hm-rule; }
.batch-del { background: #b91c1c; color: #fff; }
.row { display: flex; justify-content: space-between; gap: 16rpx; align-items: center; }
.title { font-size: 30rpx; font-weight: 700; color: $hm-text; flex: 1; }
.badge { font-size: 22rpx; padding: 4rpx 14rpx; border-radius: 999rpx; background: rgba(27, 42, 38, 0.07); color: $hm-muted; }
.badge.published { background: #d9ece4; color: #115e59; }
.badge.closed { background: rgba(27, 42, 38, 0.07); color: $hm-muted; }
.badge.draft { background: #fef3c7; color: #92400e; }
.meta { display: flex; gap: 20rpx; color: $hm-muted; font-size: 23rpx; margin-top: 10rpx; }
.template { padding: 22rpx 0; border-bottom: 1rpx solid $hm-border; }
.template .title { display: block; }
.template .meta { display: block; }
.stats { display: flex; gap: 30rpx; margin-top: 22rpx; }
.stat { display: flex; flex-direction: column; }
.num { font-size: 34rpx; font-weight: 700; color: $hm-text; }
.lbl { font-size: 21rpx; color: $hm-muted; }
.stat.danger .num { color: $hm-danger; }
.bar { height: 8rpx; background: #e2e8f0; border-radius: 999rpx; margin-top: 20rpx; overflow: hidden; }
.bar-in { height: 100%; background: $hm-primary; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; font-size: 26rpx; }
.hint.error { color: $hm-danger; }
.empty { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 60rpx 30rpx; text-align: center; }
.empty-title { display: block; font-size: 30rpx; color: $hm-text; font-weight: 600; }
.empty-sub { display: block; font-size: 24rpx; color: $hm-muted; margin-top: 10rpx; }
.mask { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45); display: flex; align-items: flex-end; z-index: 20; }
.sheet { width: 100%; max-height: 88vh; overflow-y: auto; -webkit-overflow-scrolling: touch; background: $hm-surface; border-radius: 28rpx 28rpx 0 0; padding: 30rpx 24rpx calc(30rpx + env(safe-area-inset-bottom)); box-sizing: border-box; }
.sheet-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 24rpx; }
.sheet-title { font-family: $hm-serif; font-size: 34rpx; font-weight: 700; color: $hm-ink; }
.close, .link { color: $hm-primary-strong; font-size: 25rpx; }
.field { display: block; width: 100%; height: 88rpx; padding: 0 24rpx; line-height: 88rpx; box-sizing: border-box; border: 1rpx solid $hm-rule; background: $hm-surface; border-radius: 10rpx; font-size: 28rpx; color: $hm-ink; margin-bottom: 18rpx; }
.area { height: 180rpx; padding: 20rpx 24rpx; line-height: 1.6; }
.field-row { display: flex; gap: 12rpx; margin-bottom: 22rpx; }
.field-row picker { flex: 1; }
.picker { display: block; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 22rpx 12rpx; text-align: center; font-size: 25rpx; color: $hm-ink; }
.filter-chips { display: flex; flex-wrap: wrap; margin-bottom: 12rpx; }
.fchip { margin: 0 12rpx 12rpx 0; padding: 10rpx 20rpx; border-radius: 999rpx; border: 1rpx solid $hm-rule; background: $hm-surface; font-size: 23rpx; color: $hm-muted; }
.fchip.on { background: $hm-primary-strong; border-color: $hm-primary-strong; color: #f8faf9; }
.select-head { display: flex; justify-content: space-between; font-size: 25rpx; color: $hm-ink; margin: 6rpx 0 14rpx; }
.student-list { max-height: 320rpx; }
.student { display: flex; justify-content: space-between; align-items: center; padding: 20rpx; border-radius: 10rpx; background: $hm-surface; border: 1rpx solid $hm-rule; margin-bottom: 10rpx; font-size: 26rpx; }
.student.on { background: #d9ece4; border-color: $hm-primary; color: #115e59; }
.grade { font-size: 22rpx; color: rgba(27, 42, 38, 0.55); }
.actions { display: flex; gap: 16rpx; margin-top: 24rpx; }
.actions button { flex: 1; }
.actions .primary { background: $hm-primary-strong; color: #f8faf9; }
.actions .ghost { background: transparent; color: $hm-primary-strong; border: 1rpx solid $hm-rule; }
.upload-box { margin-bottom: 18rpx; padding: 20rpx; border: 2rpx dashed rgba(15, 118, 110, 0.45); border-radius: 12rpx; background: rgba(15, 118, 110, 0.04); }
.upload-head { display: flex; align-items: center; gap: 16rpx; }
.upload-plus { width: 56rpx; height: 56rpx; line-height: 52rpx; text-align: center; border-radius: 50%; background: $hm-primary; color: #fff; font-size: 40rpx; flex-shrink: 0; }
.upload-copy { display: flex; flex-direction: column; }
.upload-title { font-size: 27rpx; font-weight: 600; color: $hm-primary-strong; }
.upload-sub { font-size: 22rpx; color: $hm-muted; margin-top: 4rpx; }
.task-images { display: flex; flex-wrap: wrap; gap: 12rpx; margin-top: 18rpx; }
.thumb-wrap { position: relative; }
.thumb { width: 150rpx; height: 150rpx; border-radius: 10rpx; }
.thumb-remove { position: absolute; top: -10rpx; right: -10rpx; width: 36rpx; height: 36rpx; line-height: 32rpx; text-align: center; border-radius: 50%; background: #b91c1c; color: #fff; font-size: 26rpx; }
</style>
