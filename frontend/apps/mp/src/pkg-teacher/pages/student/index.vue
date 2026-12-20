<script setup lang="ts">
import { computed, ref } from "vue";
import { dayKey, type Lesson } from "@/utils/agenda";
import { onLoad, onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { useSessionStore } from "@/stores/session";

interface Student {
  id: string;
  name: string;
  grade: string;
  school: string;
  group_code: string;
  status: string;
  tags: string[];
  course_tags: string[];
  next_follow_up_at?: string;
  note: string;
}
interface FollowUp {
  id: string;
  method: string;
  content: string;
  concern: string;
  next_action: string;
  created_at: string;
}

interface Observation {
  id: string;
  observed_at: string;
  category: string;
  content: string;
  visible_to_guardian: boolean;
  created_by_name: string;
}

interface HomeworkItem {
  assignment_id: string;
  task_id: string;
  title: string;
  type: string;
  status: string;
  is_late: boolean;
  due_at?: string;
  submitted_at?: string;
  reviewed_at?: string;
  score?: number;
}

interface HomeworkSummary {
  total: number;
  submitted: number;
  reviewed: number;
  pending: number;
  overdue: number;
  recent: HomeworkItem[];
}

interface RecordingService {
  id: string;
  name: string;
  start_at: string;
  end_at: string;
  status: string;
  remaining_days: number;
  note: string;
}

interface StudentGuardian {
  guardian_id: string;
  phone: string;
  name: string;
  status: string;
  is_primary: boolean;
  bound_at?: string;
}

const gradeLabels: Record<string, string> = {
  c1: "初一", c2: "初二", c3: "初三",
  g1: "高一", g2: "高二", g3: "高三", other: "其他",
};
const courseLabels: Record<string, string> = {
  class: "班课", one_on_one: "一对一", recording: "录播课",
};

const groupLabels: Record<string, string> = {
  class_active: "班课在读",
  one_on_one: "一对一在读",
  intent: "待转化意向",
  visitor: "咨询访客",
};
const statusOptions = [
  { value: "active", label: "在读" },
  { value: "graduated", label: "结课归档" },
  { value: "lost", label: "流失" },
];
const methods = [
  { value: "wechat", label: "微信" },
  { value: "phone", label: "电话" },
  { value: "offline", label: "面谈" },
  { value: "other", label: "其他" },
];

const session = useSessionStore();
const canFollow = computed(() => session.isOwner && !session.isSystem);
const attendance = ref<Lesson[]>([]);
const balance = ref<number>();
const overviewBusy = ref(false);
const overviewError = ref("");
const attendanceLabels: Record<string, string> = { present: "已到课", absent: "缺席", leave: "请假", pending: "未点名" };

async function loadOverview() {
  if (overviewBusy.value) return;
  overviewBusy.value = true;
  overviewError.value = "";
  const now = new Date();
  const id = encodeURIComponent(studentId.value);
  try {
    const [details, schedules] = await Promise.all([
      request<{ account: { balance_hours: number } }>("/api/v1/lesson-accounts/" + id, "GET"),
      request<{ items: Lesson[] }>(`/api/v1/schedules?student_id=${id}&from=${dayKey(now, -29)}&to=${dayKey(now)}`, "GET"),
    ]);
    balance.value = details.account.balance_hours;
    attendance.value = schedules.items.slice().reverse();
  } catch (err) {
    overviewError.value = err instanceof ApiError ? err.message : "课时或出勤加载失败";
  } finally {
    overviewBusy.value = false;
  }
}

const studentId = ref("");
const student = ref<Student | null>(null);
const follows = ref<FollowUp[]>([]);
const loading = ref(false);
const errorText = ref("");
const saving = ref(false);
const followOpen = ref(false);
const follow = ref({ method: "wechat", content: "", concern: "", next_action: "" });
const code = ref("");
const codeExpires = ref("");const editOpen = ref(false);
const deleting = ref(false);
const learnTab = ref<"observations" | "homework" | "recording">("observations");
const observations = ref<Observation[]>([]);
const homework = ref<HomeworkSummary | null>(null);
const recordingServices = ref<RecordingService[]>([]);
const guardians = ref<StudentGuardian[]>([]);
const guardiansLoading = ref(false);
const guardianBusyId = ref("");
const learningLoading = ref(false);
const obsOpen = ref(false);
const obsForm = ref({ observed_at: "", category: "classroom", content: "", visible: true });
const obsCategories = [
  { value: "classroom", label: "课堂表现" },
  { value: "homework", label: "作业分析" },
  { value: "study", label: "学习状态" },
  { value: "communication", label: "沟通记录" },
  { value: "other", label: "其他" },
];
const homeworkStatusLabel: Record<string, string> = {
  pending: "待提交",
  submitted: "待批",
  reviewed: "已批",
  returned: "已打回",
};
const obsCategoryLabel: Record<string, string> = {
  classroom: "课堂表现",
  study: "学习状态",
  homework: "作业分析",
  communication: "沟通记录",
  other: "其他",
};
const groupOptions = [
  { value: "class_active", label: "班课在读" },
  { value: "one_on_one", label: "一对一在读" },
  { value: "intent", label: "待转化意向" },
  { value: "visitor", label: "咨询访客" },
];
const gradeOptions = [
  { value: "c1", label: "初一" }, { value: "c2", label: "初二" }, { value: "c3", label: "初三" },
  { value: "g1", label: "高一" }, { value: "g2", label: "高二" }, { value: "g3", label: "高三" },
  { value: "other", label: "其他" },
];
const courseOptions = [
  { value: "class", label: "班课" },
  { value: "one_on_one", label: "一对一" },
  { value: "recording", label: "录播课" },
];
const editForm = ref({
  grade: "",
  school: "",
  group_code: "visitor",
  courses: [] as string[],
  tags: "",
  next_follow_up_at: "",
  note: "",
});

const statusLabel = computed(() => {
  if (!student.value) return "";
  return statusOptions.find((item) => item.value === student.value?.status)?.label ?? student.value.status;
});

async function load(): Promise<void> {
  if (!studentId.value) return;
  loading.value = true;
  errorText.value = "";
  try {
    const res = await request<{ student: Student; follow_ups: FollowUp[] }>(
      `/api/v1/students/${studentId.value}`,
      "GET",
    );
    student.value = res.student;
    follows.value = res.follow_ups;
    void loadGuardians();
    void loadOverview();
    void loadLearning(learnTab.value);
  } catch (err) {
    errorText.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

onLoad((options) => {
  studentId.value = options?.id ?? "";
});

onShow(() => {
  void load();
});

async function loadLearning(next: "observations" | "homework" | "recording"): Promise<void> {
  if (!studentId.value) return;
  learnTab.value = next;
  learningLoading.value = true;
  try {
    if (next === "observations") {
      const res = await request<{ items: Observation[] }>(`/api/v1/students/${studentId.value}/observations`, "GET");
      observations.value = res.items;
    } else if (next === "homework") {
      homework.value = await request<HomeworkSummary>(`/api/v1/students/${studentId.value}/homework-summary`, "GET");
    } else {
      const res = await request<{ items: RecordingService[] }>(`/api/v1/students/${studentId.value}/recording-services`, "GET");
      recordingServices.value = res.items;
    }
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "加载失败", icon: "none" });
  } finally {
    learningLoading.value = false;
  }
}

function switchLearn(next: "observations" | "homework" | "recording"): void {
  if (learnTab.value === next && learningLoading.value === false) {
    const loaded =
      (next === "observations" && observations.value.length > 0) ||
      (next === "homework" && homework.value !== null) ||
      (next === "recording" && recordingServices.value.length > 0);
    if (loaded) return;
  }
  void loadLearning(next);
}

function openObservation(): void {
  const now = new Date();
  const pad = (n: number) => `${n}`.padStart(2, "0");
  obsForm.value = {
    observed_at: `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}T${pad(now.getHours())}:${pad(now.getMinutes())}`,
    category: "classroom",
    content: "",
    visible: true,
  };
  obsOpen.value = true;
}

async function submitObservation(): Promise<void> {
  if (!student.value || !obsForm.value.content.trim()) {
    uni.showToast({ title: "请填写学情内容", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/students/${student.value.id}/observations`, "POST", {
      observed_at: new Date(`${obsForm.value.observed_at}:00+08:00`).toISOString(),
      category: obsForm.value.category,
      content: obsForm.value.content.trim(),
      visible_to_guardian: obsForm.value.visible,
    });
    obsOpen.value = false;
    await loadLearning("observations");
    uni.showToast({ title: "已记录", icon: "success" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "记录失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function fmtDay(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  return `${d.getFullYear()}-${`${d.getMonth() + 1}`.padStart(2, "0")}-${`${d.getDate()}`.padStart(2, "0")}`;
}

async function changeStatus(value: string): Promise<void> {
  if (!student.value || student.value.status === value) return;
  saving.value = true;
  try {
    const res = await request<{ student: Student }>(`/api/v1/students/${student.value.id}`, "PATCH", { status: value });
    student.value = res.student;
    uni.showToast({ title: "已更新", icon: "success" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "更新失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function openEdit(): void {
  if (!student.value) return;
  editForm.value = {
    grade: student.value.grade,
    school: student.value.school,
    group_code: student.value.group_code,
    courses: [...(student.value.course_tags ?? [])],
    tags: student.value.tags.join("，"),
    next_follow_up_at: student.value.next_follow_up_at?.slice(0, 10) ?? "",
    note: student.value.note,
  };
  editOpen.value = true;
}

function onGradeChange(e: { detail: { value: number } }): void {
  editForm.value.grade = gradeOptions[e.detail.value]?.value ?? "other";
}

function toggleEditCourse(value: string): void {
  const list = editForm.value.courses;
  const idx = list.indexOf(value);
  if (idx >= 0) list.splice(idx, 1);
  else list.push(value);
}

function onGroupChange(e: { detail: { value: number } }): void {
  editForm.value.group_code = groupOptions[e.detail.value]?.value ?? "visitor";
}

function onDateChange(e: { detail: { value: string } }): void {
  editForm.value.next_follow_up_at = e.detail.value;
}

async function saveProfile(): Promise<void> {
  if (!student.value) return;
  if (!editForm.value.grade) {
    uni.showToast({ title: "请选择年级", icon: "none" });
    return;
  }
  const tags = editForm.value.tags
    .split(/[,，、]/)
    .map((s) => s.trim())
    .filter(Boolean);
  const followUp = editForm.value.next_follow_up_at
    ? `${editForm.value.next_follow_up_at}T00:00:00+08:00`
    : "";
  saving.value = true;
  try {
    const res = await request<{ student: Student }>(`/api/v1/students/${student.value.id}`, "PATCH", {
      grade: editForm.value.grade,
      school: editForm.value.school.trim(),
      group_code: editForm.value.group_code,
      course_tags: editForm.value.courses,
      tags,
      next_follow_up_at: followUp,
      note: editForm.value.note.trim(),
    });
    student.value = res.student;
    editOpen.value = false;
    uni.showToast({ title: "已保存", icon: "success" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "保存失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function openFollow(): void {
  followOpen.value = true;
  follow.value = { method: "wechat", content: "", concern: "", next_action: "" };
}

function onMethodChange(e: { detail: { value: number } }): void {
  follow.value.method = methods[e.detail.value]?.value ?? "wechat";
}

async function submitFollow(): Promise<void> {
  if (!student.value || !follow.value.content.trim()) {
    uni.showToast({ title: "请填写沟通内容", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/students/${student.value.id}/follow-ups`, "POST", {
      method: follow.value.method,
      content: follow.value.content.trim(),
      concern: follow.value.concern.trim(),
      next_action: follow.value.next_action.trim(),
    });
    followOpen.value = false;
    await load();
    uni.showToast({ title: "已记录", icon: "success" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "记录失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function loadGuardians(): Promise<void> {
  if (!studentId.value) return;
  guardiansLoading.value = true;
  try {
    const res = await request<{ items: StudentGuardian[] }>(
      `/api/v1/students/${studentId.value}/guardians`,
      "GET",
    );
    guardians.value = res.items;
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "家长账号加载失败", icon: "none" });
  } finally {
    guardiansLoading.value = false;
  }
}

function guardianStatusLabel(status: string): string {
  return status === "active" ? "正常" : "已停用";
}

async function toggleGuardian(item: StudentGuardian): Promise<void> {
  const next = item.status === "active" ? "disabled" : "active";
  const action = next === "disabled" ? "停用" : "启用";
  const ok = await confirmModal(
    `${action}家长账号`,
    `确认${action}「${item.phone}」？${next === "disabled" ? "停用后该家长无法登录门户。" : "启用后家长可恢复登录。"}`,
    action,
  );
  if (!ok) return;
  guardianBusyId.value = item.guardian_id;
  try {
    await request(`/api/v1/students/${studentId.value}/guardians/${item.guardian_id}`, "PATCH", { status: next });
    await loadGuardians();
    uni.showToast({ title: `已${action}`, icon: "success" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : `${action}失败`, icon: "none" });
  } finally {
    guardianBusyId.value = "";
  }
}

async function unbindGuardian(item: StudentGuardian): Promise<void> {
  const ok = await confirmModal(
    "解除家长绑定",
    `解除后「${item.phone}」将看不到该学员；若家长没有其他在读学员，账号会自动停用。`,
    "解除绑定",
  );
  if (!ok) return;
  guardianBusyId.value = item.guardian_id;
  try {
    await request(`/api/v1/students/${studentId.value}/guardians/${item.guardian_id}`, "DELETE");
    await loadGuardians();
    uni.showToast({ title: "已解除", icon: "success" });
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "解除失败", icon: "none" });
  } finally {
    guardianBusyId.value = "";
  }
}

async function createCode(): Promise<void> {
  if (!student.value) return;
  try {
    const res = await request<{ code: string; expires_at: string }>(
      `/api/v1/students/${student.value.id}/binding-codes`,
      "POST",
    );
    code.value = res.code;
    codeExpires.value = res.expires_at.slice(0, 10);
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "生成失败", icon: "none" });
  }
}

function copyCode(): void {
  if (!code.value) return;
  uni.setClipboardData({ data: code.value });
}

function goBack(): void {
  uni.navigateBack();
}

function confirmModal(title: string, content: string, confirmText: string): Promise<boolean> {
  return new Promise((resolve) => {
    uni.showModal({
      title,
      content,
      confirmText,
      confirmColor: "#b91c1c",
      success: (res) => resolve(Boolean(res.confirm)),
      fail: () => resolve(false),
    });
  });
}

// 删除学员档案：两次弹窗确认；若存在课时流水，接口返回 409，再弹一次确认后带 force=1 重试。
async function deleteStudent(): Promise<void> {
  const target = student.value;
  if (!target) return;
  const first = await confirmModal(
    "删除学员档案",
    `确认删除「${target.name}」？档案、作业、预约和绑定关系都会一起删除。`,
    "继续",
  );
  if (!first) return;
  const second = await confirmModal(
    "再次确认",
    "删除后无法恢复，该学员的家长会变成未绑定状态。",
    "删除",
  );
  if (!second) return;
  deleting.value = true;
  try {
    await request(`/api/v1/students/${target.id}`, "DELETE");
    uni.showToast({ title: "已删除", icon: "success" });
    setTimeout(() => uni.navigateBack(), 500);
  } catch (err) {
    if (err instanceof ApiError && err.status === 409 && err.reason === "STUDENT_HAS_LESSON_LEDGER") {
      const forced = await confirmModal("该学员有课时流水", `${err.message}`, "一并删除");
      if (forced) {
        try {
          await request(`/api/v1/students/${target.id}?force=1`, "DELETE");
          uni.showToast({ title: "已删除", icon: "success" });
          setTimeout(() => uni.navigateBack(), 500);
        } catch (forceErr) {
          uni.showToast({ title: forceErr instanceof ApiError ? forceErr.message : "删除失败", icon: "none" });
        }
      }
    } else {
      uni.showToast({ title: err instanceof ApiError ? err.message : "删除失败", icon: "none" });
    }
  } finally {
    deleting.value = false;
  }
}
</script>

<template>
  <view class="page">
    <view v-if="errorText" class="error" @tap="load">{{ errorText }} · 重试</view>
    <view v-else-if="loading && !student" class="hint">正在加载…</view>

    <template v-if="student">
      <view class="hero">
        <view class="hero-top">
          <text class="name">{{ student.name }}</text>
          <text class="badge">{{ groupLabels[student.group_code] || student.group_code }}</text>
        </view>
        <text class="meta">{{ gradeLabels[student.grade] || student.grade }} · {{ student.school || "未填学校" }}</text>
        <text class="meta">状态：{{ statusLabel }}</text>
        <view v-if="student.course_tags?.length" class="hero-tags">
          <text v-for="c in student.course_tags" :key="c" class="hero-tag">{{ courseLabels[c] || c }}</text>
        </view>
        <text v-if="student.note" class="note">{{ student.note }}</text>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">近 30 天出勤</text>
          <text v-if="!overviewBusy && !overviewError">剩余 {{ balance }} 课时</text>
        </view>
        <view v-if="overviewBusy" class="hint">加载中…</view>
        <view v-else-if="overviewError" class="hm-retry" @tap="loadOverview">{{ overviewError }} · 重试</view>
        <view v-else-if="!attendance.length" class="hint">暂无排课记录</view>
        <scroll-view v-else scroll-y class="attendance">
          <view v-for="lesson in attendance" :key="lesson.id" class="archive-row">
            <text>{{ lesson.date.slice(5) }} {{ lesson.start_time }} · {{ lesson.course }}</text>
            <text>{{ attendanceLabels[lesson.attendance] || lesson.attendance }}</text>
          </view>
        </scroll-view>
      </view>
      <view v-if="session.isOwner" class="section">
        <text class="section-title">状态</text>
        <view class="status-row">
          <button
            v-for="item in statusOptions"
            :key="item.value"
            class="status-btn"
            :class="{ active: student.status === item.value }"
            :disabled="saving"
            @click="changeStatus(item.value)"
          >{{ item.label }}</button>
        </view>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">档案</text>
          <text v-if="session.isOwner" class="link" @click="openEdit">编辑</text>
        </view>
        <view class="archive-row">
          <text class="archive-label">标签</text>
          <text class="archive-value">{{ student.tags.length ? student.tags.join("、") : "未设置" }}</text>
        </view>
        <view v-if="canFollow" class="archive-row">
          <text class="archive-label">下次回访</text>
          <text class="archive-value">{{ student.next_follow_up_at?.slice(0, 10) || "未设置" }}</text>
        </view>
      </view>

      <view v-if="canFollow" class="section">
        <view class="section-head">
          <text class="section-title">跟进记录</text>
          <text v-if="session.isOwner" class="link" @click="openFollow">+ 新增</text>
        </view>
        <view v-if="!follows.length" class="hint">还没有跟进记录。</view>
        <view v-for="item in follows" :key="item.id" class="follow">
          <view class="follow-top">
            <text class="method">{{ methods.find((m) => m.value === item.method)?.label || item.method }}</text>
            <text class="time">{{ item.created_at.slice(0, 10) }}</text>
          </view>
          <text class="content">{{ item.content }}</text>
          <text v-if="item.next_action" class="next">下一步：{{ item.next_action }}</text>
        </view>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">学习档案</text>
          <text v-if="learnTab === 'observations' && session.isOwner" class="link" @click="openObservation">+ 新增学情</text>
        </view>
        <view class="tabs">
          <text class="tab" :class="{ on: learnTab === 'observations' }" @click="switchLearn('observations')">学情</text>
          <text class="tab" :class="{ on: learnTab === 'homework' }" @click="switchLearn('homework')">作业汇总</text>
          <text class="tab" :class="{ on: learnTab === 'recording' }" @click="switchLearn('recording')">录播服务</text>
        </view>

        <view v-if="learningLoading" class="hint">加载中…</view>

        <template v-else-if="learnTab === 'observations'">
          <view v-if="!observations.length" class="hint">还没有学情记录。</view>
          <view v-for="item in observations" :key="item.id" class="obs">
            <view class="follow-top">
              <text class="method">{{ obsCategoryLabel[item.category] || item.category }}</text>
              <text class="time">{{ fmtDay(item.observed_at) }}</text>
            </view>
            <text class="content">{{ item.content }}</text>
            <text class="meta">{{ item.created_by_name }} · {{ item.visible_to_guardian ? "家长可见" : "仅老师可见" }}</text>
          </view>
        </template>

        <template v-else-if="learnTab === 'homework'">
          <view v-if="!homework" class="hint">暂无作业数据。</view>
          <template v-else>
            <view class="stat-row">
              <view class="stat"><text class="stat-num">{{ homework.total }}</text><text class="stat-label">应交</text></view>
              <view class="stat"><text class="stat-num">{{ homework.submitted }}</text><text class="stat-label">待批</text></view>
              <view class="stat"><text class="stat-num">{{ homework.reviewed }}</text><text class="stat-label">已批</text></view>
              <view class="stat"><text class="stat-num" :class="{ warn: homework.overdue > 0 }">{{ homework.overdue }}</text><text class="stat-label">逾期</text></view>
            </view>
            <view v-if="!homework.recent.length" class="hint">没有最近作业。</view>
            <view v-for="it in homework.recent" :key="it.assignment_id" class="hw">
              <view class="follow-top">
                <text class="hw-title">{{ it.title }}</text>
                <text class="hw-status" :class="{ late: it.is_late }">{{ homeworkStatusLabel[it.status] || it.status }}</text>
              </view>
              <text class="meta">
                {{ it.due_at ? `截止 ${fmtDay(it.due_at)}` : "" }}
                {{ it.is_late ? " · 逾期提交" : "" }}
                {{ it.score !== undefined ? ` · ${it.score} 分` : "" }}
              </text>
            </view>
          </template>
        </template>

        <template v-else>
          <view v-if="!recordingServices.length" class="hint">还没有录播服务期，可在课时台账登记。</view>
          <view v-for="item in recordingServices" :key="item.id" class="hw">
            <view class="follow-top">
              <text class="hw-title">{{ item.name }}</text>
              <text class="hw-status" :class="{ late: item.status === 'active' && item.remaining_days <= 7 }">
                {{ item.status === "ended" ? "已结束" : `剩余 ${item.remaining_days} 天` }}
              </text>
            </view>
            <text class="meta">{{ fmtDay(item.start_at) }} 至 {{ fmtDay(item.end_at) }}</text>
          </view>
        </template>
      </view>

      <view class="section">
        <view class="section-head">
          <text class="section-title">家长账号</text>
          <text class="section-count">{{ guardians.length }} 位</text>
        </view>
        <view v-if="guardiansLoading" class="hint">加载中…</view>
        <view v-else-if="!guardians.length" class="hint">家长还没有绑定。生成绑定码交给家长，家长登录后可凭码加绑。</view>
        <view v-for="g in guardians" :key="g.guardian_id" class="guardian">
          <view class="guardian-main">
            <view class="guardian-top">
              <text class="guardian-phone">{{ g.phone }}</text>
              <text class="guardian-status" :class="{ off: g.status !== 'active' }">{{ guardianStatusLabel(g.status) }}</text>
            </view>
            <text class="guardian-meta">
              {{ g.name || "未填姓名" }}{{ g.bound_at ? ` · ${fmtDay(g.bound_at)} 绑定` : "" }}
            </text>
          </view>
          <view v-if="session.isOwner" class="guardian-actions">
            <text class="guardian-action" @click="toggleGuardian(g)">
              {{ guardianBusyId === g.guardian_id ? "处理中…" : g.status === "active" ? "停用" : "启用" }}
            </text>
            <text class="guardian-action danger-text" @click="unbindGuardian(g)">解除</text>
          </view>
        </view>
      </view>

      <view v-if="session.isOwner" class="section">
        <view class="section-head">
          <text class="section-title">家长绑定码</text>
          <text class="link" @click="createCode">生成</text>
        </view>
        <view v-if="code" class="code-box" @click="copyCode">
          <text class="code">{{ code }}</text>
          <text class="code-hint">有效期至 {{ codeExpires }}，点击复制。新家长用手机号 + 此码登录；已登录家长可在门户「添加学员」输入此码加绑。</text>
        </view>
        <view v-else class="hint">生成 6 位一次性绑定码，交给家长完成绑定或加绑第二个孩子。</view>
      </view>

      <view class="section danger">
        <text class="section-title">危险操作</text>
        <text class="hint">删除学员档案会同时解除家长绑定，家长随后可被删除或重新绑定新学员。</text>
        <button class="danger-btn" :loading="deleting" @click="deleteStudent">删除学员档案</button>
      </view>

      <button class="ghost" @click="goBack">返回</button>
    </template>

    <view v-if="followOpen" class="mask" @click.self="followOpen = false">
      <view class="sheet" @click.stop>
        <text class="sheet-title">新增跟进</text>
        <picker :range="methods" range-key="label" @change="onMethodChange">
          <view class="field-row">
            <text class="field-label">方式</text>
            <text class="picker">{{ methods.find((m) => m.value === follow.method)?.label }}</text>
          </view>
        </picker>
        <textarea v-model="follow.content" class="textarea" placeholder="沟通内容 / 学情反馈" />
        <input v-model="follow.concern" class="field" placeholder="顾虑（可选）" />
        <input v-model="follow.next_action" class="field" placeholder="下一步（可选）" />
        <button class="primary" :loading="saving" @click="submitFollow">保存</button>
        <button class="ghost" @click="followOpen = false">取消</button>
      </view>
    </view>

    <view v-if="editOpen" class="mask" @click.self="editOpen = false">
      <view class="sheet" @click.stop>
        <text class="sheet-title">编辑档案</text>
        <picker :range="gradeOptions" range-key="label" @change="onGradeChange">
          <view class="field-row">
            <text class="field-label">年级</text>
            <text class="picker">{{ gradeLabels[editForm.grade] || editForm.grade || "请选择" }}</text>
          </view>
        </picker>
        <input v-model="editForm.school" class="field" placeholder="学校" />
        <picker :range="groupOptions" range-key="label" @change="onGroupChange">
          <view class="field-row">
            <text class="field-label">分组</text>
            <text class="picker">
              {{ groupOptions.find((g) => g.value === editForm.group_code)?.label }}
            </text>
          </view>
        </picker>
        <view class="field-row">
          <text class="field-label">课程标签</text>
        </view>
        <view class="course-row">
          <view
            v-for="c in courseOptions"
            :key="c.value"
            class="course-chip"
            :class="{ on: editForm.courses.includes(c.value) }"
            @click="toggleEditCourse(c.value)"
          >
            {{ c.label }}
          </view>
        </view>
        <input v-model="editForm.tags" class="field" placeholder="标签，用逗号分隔（最多 8 个）" />
        <picker mode="date" :value="editForm.next_follow_up_at" @change="onDateChange">
          <view class="field-row">
            <text class="field-label">下次回访</text>
            <text class="picker">{{ editForm.next_follow_up_at || "未设置" }}</text>
          </view>
        </picker>
        <textarea v-model="editForm.note" class="textarea" placeholder="备注" />
        <button class="primary" :loading="saving" @click="saveProfile">保存</button>
        <button class="ghost" @click="editOpen = false">取消</button>
      </view>
    </view>
    <view v-if="obsOpen" class="mask" @click.self="obsOpen = false">
      <view class="sheet" @click.stop>
        <text class="sheet-title">新增学情</text>
        <picker :range="obsCategories" range-key="label" @change="obsForm.category = obsCategories[Number($event.detail.value)]?.value || 'study'">
          <view class="field-row">
            <text class="field-label">类型</text>
            <text class="picker">{{ obsCategoryLabel[obsForm.category] }}</text>
          </view>
        </picker>
        <input v-model="obsForm.observed_at" class="field" placeholder="时间，如 2026-11-29T19:30" />
        <textarea v-model="obsForm.content" class="textarea" placeholder="本次观察到的情况 / 问题 / 评价" />
        <view class="switch-row" @click="obsForm.visible = !obsForm.visible">
          <text class="field-label">家长可见</text>
          <text class="switch" :class="{ on: obsForm.visible }">{{ obsForm.visible ? "是" : "否" }}</text>
        </view>
        <button class="primary" :loading="saving" @click="submitObservation">保存</button>
        <button class="ghost" @click="obsOpen = false">取消</button>
      </view>
    </view>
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
  padding: 28rpx;
  border-radius: $hm-radius;
  background: $hm-surface;
  color: $hm-text;
}

.attendance { max-height: 176px; font-size: $hm-caption; }
.hero-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.name {
  font-size: 40rpx;
  font-weight: 700;
}

.badge {
  padding: 6rpx 16rpx;
  border-radius: 20rpx;
  font-size: 22rpx;
  background: $hm-selected;
}

.meta {
  display: block;
  margin-top: 10rpx;
  font-size: 24rpx;
  opacity: 0.85;
}

.note {
  display: block;
  margin-top: 14rpx;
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
  align-items: center;
  justify-content: space-between;
}

.section-title {
  font-size: 30rpx;
  font-weight: 600;
}

.link {
  font-size: 26rpx;
  color: $hm-primary;
}

.status-row {
  display: flex;
  gap: 12rpx;
  margin-top: 16rpx;
}

.status-btn {
  flex: 1;
  height: 72rpx;
  line-height: 72rpx;
  border-radius: 36rpx;
  font-size: 24rpx;
  background: $hm-bg;
  border: 1rpx solid $hm-border;
}

.status-btn.active {
  background: $hm-primary;
  border-color: $hm-primary;
  color: #fff;
}

.archive-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24rpx;
  margin-top: 14rpx;
  font-size: 26rpx;
}

.archive-label {
  flex: none;
  color: $hm-muted;
}

.archive-value {
  flex: 1;
  text-align: right;
  line-height: 1.5;
}

.hint {
  margin-top: 12rpx;
  font-size: 24rpx;
  color: $hm-muted;
}

.error {
  font-size: 26rpx;
  color: #b91c1c;
}

.follow {
  margin-top: 16rpx;
  padding-top: 16rpx;
  border-top: 1rpx dashed $hm-border;
}

.follow-top {
  display: flex;
  justify-content: space-between;
}

.method {
  font-size: 24rpx;
  color: $hm-primary-strong;
}

.time {
  font-size: 22rpx;
  color: $hm-muted;
}

.content {
  display: block;
  margin-top: 8rpx;
  font-size: 28rpx;
  line-height: 1.5;
}

.next {
  display: block;
  margin-top: 6rpx;
  font-size: 24rpx;
  color: $hm-muted;
}

.code-box {
  margin-top: 16rpx;
  padding: 24rpx;
  border-radius: $hm-radius;
  background: #f0fdfa;
  border: 1rpx dashed $hm-primary;
}

.code {
  display: block;
  font-size: 56rpx;
  font-weight: 700;
  letter-spacing: 12rpx;
  color: $hm-primary-strong;
}

.code-hint {
  display: block;
  margin-top: 8rpx;
  font-size: 22rpx;
  color: $hm-muted;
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

.mask {
  position: fixed;
  inset: 0;
  z-index: 10;
  display: flex;
  align-items: flex-end;
  background: rgba(15, 23, 42, 0.45);
}

.sheet {
  width: 100%;
  max-height: 88vh;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  padding: 30rpx $hm-space calc(30rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  border-radius: 28rpx 28rpx 0 0;
  background: $hm-surface;
}

.sheet-title {
  display: block;
  margin-bottom: 24rpx;
  font-family: $hm-serif;
  font-size: 34rpx;
  font-weight: 700;
  color: $hm-ink;
}

.field,
.textarea {
  display: block;
  width: 100%;
  margin-top: 20rpx;
  box-sizing: border-box;
  border-radius: 10rpx;
  border: 1rpx solid $hm-rule;
  background: $hm-surface;
  color: $hm-ink;
  font-size: 28rpx;
}

.field {
  height: 88rpx;
  padding: 0 24rpx;
  line-height: 88rpx;
}

.textarea {
  height: 180rpx;
  padding: 20rpx 24rpx;
  line-height: 1.6;
}

.field-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  min-height: 88rpx;
  margin-top: 20rpx;
  padding: 0 24rpx;
  box-sizing: border-box;
  border-radius: 10rpx;
  border: 1rpx solid $hm-rule;
  background: $hm-surface;
  font-size: 28rpx;
}

.field-label {
  color: rgba(27, 42, 38, 0.55);
}

.picker {
  color: $hm-primary-strong;
}

.course-row {
  display: flex;
  gap: 14rpx;
  margin-top: 10rpx;
}

.course-chip {
  padding: 12rpx 24rpx;
  border-radius: 999rpx;
  border: 1rpx solid $hm-rule;
  font-size: 24rpx;
  color: rgba(27, 42, 38, 0.7);
}

.course-chip.on {
  border-color: $hm-primary-strong;
  background: $hm-primary-strong;
  color: #f8faf9;
}

.primary {
  height: 88rpx;
  margin-top: 24rpx;
  line-height: 88rpx;
  border-radius: 10rpx;
  font-size: 28rpx;
  background: $hm-primary-strong;
  color: #f8faf9;
}

.danger {
  border: 1rpx solid rgba(185, 28, 28, 0.28);
  background: rgba(254, 242, 242, 0.6);
}

.danger-btn {
  height: 84rpx;
  margin-top: 20rpx;
  line-height: 84rpx;
  border-radius: 10rpx;
  font-size: 28rpx;
  border: 1rpx solid rgba(185, 28, 28, 0.5);
  background: transparent;
  color: #b91c1c;
}

.hero-tags { display: flex; gap: 10rpx; margin-top: 10rpx; }.hero-tag { padding: 4rpx 14rpx; border-radius: 999rpx; font-size: 21rpx; background: $hm-surface; color: #ccfbf1; }
.tabs { display: flex; gap: 8rpx; margin: 8rpx 0 18rpx; border-bottom: 1rpx solid $hm-rule; }
.tab { padding: 12rpx 24rpx; font-size: 25rpx; color: $hm-muted; border-bottom: 3rpx solid transparent; }
.tab.on { color: $hm-primary-strong; border-bottom-color: $hm-primary; font-weight: 600; }
.obs { padding: 20rpx 0; border-bottom: 1rpx solid $hm-rule; }
.stat-row { display: flex; gap: 12rpx; margin-bottom: 16rpx; }
.stat { flex: 1; text-align: center; padding: 18rpx 0; border-radius: 14rpx; background: $hm-paper-deep; }
.stat-num { display: block; font-size: 34rpx; font-weight: 600; color: $hm-ink; }
.stat-num.warn { color: #b91c1c; }
.stat-label { font-size: 21rpx; color: $hm-muted; }
.hw { padding: 18rpx 0; border-bottom: 1rpx solid $hm-rule; }
.hw-title { font-size: 27rpx; color: $hm-ink; flex: 1; }
.hw-status { font-size: 22rpx; color: $hm-primary; }
.hw-status.late { color: #b91c1c; }
.switch-row { display: flex; justify-content: space-between; align-items: center; padding: 20rpx 4rpx; }
.switch { font-size: 25rpx; color: $hm-muted; }
.switch.on { color: $hm-primary-strong; font-weight: 600; }

.section-count {
  font-size: 22rpx;
  color: $hm-muted;
}

.guardian {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  padding: 20rpx 0;
  border-bottom: 1rpx solid $hm-rule;
}

.guardian:last-child {
  border-bottom: 0;
}

.guardian-main {
  flex: 1;
  min-width: 0;
}

.guardian-top {
  display: flex;
  align-items: center;
  gap: 14rpx;
}

.guardian-phone {
  font-size: 29rpx;
  font-weight: 600;
  color: $hm-ink;
}

.guardian-status {
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  font-size: 20rpx;
  color: $hm-primary-strong;
  background: rgba(15, 118, 110, 0.1);
}

.guardian-status.off {
  color: #9a3412;
  background: rgba(154, 52, 18, 0.1);
}

.guardian-meta {
  display: block;
  margin-top: 6rpx;
  font-size: 22rpx;
  color: $hm-muted;
}

.guardian-actions {
  display: flex;
  gap: 8rpx;
  flex-shrink: 0;
}

.guardian-action {
  min-width: 44px;
  padding: 14rpx 16rpx;
  text-align: center;
  font-size: 23rpx;
  color: $hm-primary-strong;
}

.danger-text {
  color: #b91c1c;
}
</style>
