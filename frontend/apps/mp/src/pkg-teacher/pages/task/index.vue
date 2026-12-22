<script setup lang="ts">
import { computed, ref } from "vue";
import { useReviewQueue } from "../../review-queue";
import { onLoad } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { uploadImage } from "@/utils/cloud";
import { useImagePicker } from "@/utils/wechat-privacy";
import { diffLines, type DiffRow } from "@/utils/text-diff";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
  type StudentLike,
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
  student_id?: string;
  student_name: string;
  status: string;
  due_at?: string;
  submitted_at?: string;
  score?: number;
  comment: string;
  return_reason: string;
  review_file_ids?: string[];
  submission?: Submission;
  history?: Submission[];
}
interface Task {
  id: string;
  title: string;
  description: string;
  file_ids: string[];
  type: string;
  status: string;
  due_at?: string;
  assigned_count: number;
  submitted_count: number;
  pending_review: number;
  overdue_count: number;
  submit_rate: number;
}
interface Stats {
  assigned: number;
  submitted: number;
  reviewed: number;
  returned: number;
  pending: number;
  pending_review: number;
  overdue: number;
  rate: number;
}

const typeLabels: Record<string, string> = {
  homework: "常规作业",
  correction: "试卷订正",
  trial: "试听任务",
  checkin: "打卡",
};
const statusLabels: Record<string, string> = {
  pending: "待提交",
  submitted: "已提交",
  reviewed: "已批阅",
  returned: "已打回",
};

const id = ref("");
const queue = useReviewQueue();
const continuous = ref(false);
const current = computed(() => continuous.value ? queue.targets[0] : undefined);

async function nextReview() {
  const next = queue.advance();
  if (!next) {
    uni.navigateBack();
    return;
  }
  id.value = next.task_id;
  uni.pageScrollTo({ scrollTop: 0, duration: 0 });
  await load();
}

const task = ref<Task | null>(null);
const assignments = ref<Assignment[]>([]);
const stats = ref<Stats | null>(null);
const loading = ref(true);
const error = ref("");
const active = ref<Assignment | null>(null);
const score = ref("");
const comment = ref("");
const returnReason = ref("");
const reviewImages = ref<string[]>([]);
const uploading = ref(false);
const saving = ref(false);
const diffTarget = ref<Assignment | null>(null);
const students = ref<StudentLike[]>([]);
const filterGroup = ref("");
const filterGrade = ref("");

const studentIndex = computed(() => {
  const map = new Map<string, StudentLike>();
  for (const s of students.value) map.set(s.id, s);
  return map;
});

const filteredAssignments = computed(() =>
  assignments.value.filter((item) => {
    if (current.value) return item.id === current.value.id;
    const student = item.student_id ? studentIndex.value.get(item.student_id) : undefined;
    if (!student) return !filterGroup.value && !filterGrade.value;
    return filterStudents([student], filterGroup.value, filterGrade.value).length > 0;
  }),
);

const diffVersions = computed<Submission[]>(() => {
  const history = diffTarget.value?.history ?? [];
  return history.length >= 2 ? [history[history.length - 2], history[history.length - 1]] : [];
});
const diffRows = computed<DiffRow[]>(() =>
  diffVersions.value.length === 2 ? diffLines(diffVersions.value[0].text || "", diffVersions.value[1].text || "") : [],
);

function fmt(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${d.getMonth() + 1}月${d.getDate()}日 ${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [res, studentRes] = await Promise.all([
      request<{ task: Task; assignments: Assignment[]; stats: Stats }>(`/api/v1/tasks/${id.value}`, "GET"),
      continuous.value ? Promise.resolve({ items: [] }) : request<{ items: StudentLike[] }>("/api/v1/students?page=1&page_size=200", "GET"),
    ]);
    task.value = res.task;
    assignments.value = res.assignments;
    stats.value = res.stats;
    students.value = studentRes.items;
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

const { imageError, pickImages } = useImagePicker();

function openReview(a: Assignment): void {
  imageError.value = "";
  active.value = a;
  score.value = a.score === undefined ? "" : String(a.score);
  comment.value = a.comment || "";
  returnReason.value = "";
  reviewImages.value = [...(a.review_file_ids || [])];
}

function chooseReviewImages(): void {
  if (uploading.value) return;
  const left = 9 - reviewImages.value.length;
  if (left <= 0) {
    uni.showToast({ title: "最多 9 张", icon: "none" });
    return;
  }
  pickImages({
    count: left,
    success: async (res) => {
      uploading.value = true;
      try {
        for (const path of res.tempFilePaths) {
          reviewImages.value.push(await uploadImage(path));
        }
      } catch (e) {
        uni.showToast({ title: e instanceof Error ? e.message : "上传失败", icon: "none" });
      } finally {
        uploading.value = false;
      }
    },
  });
}

function removeReviewImage(index: number): void {
  reviewImages.value.splice(index, 1);
}

async function submitReview(): Promise<void> {
  if (saving.value || !active.value) return;
  if (uploading.value) {
    uni.showToast({ title: "图片还在上传", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    const payload: Record<string, unknown> = {
      comment: comment.value.trim(),
      return_reason: returnReason.value.trim(),
      review_file_ids: reviewImages.value,
    };
    if (score.value.trim() !== "") payload.score = Number(score.value);
    await request(`/api/v1/assignments/${active.value.id}/review`, "POST", payload);
    uni.showToast({ title: returnReason.value.trim() ? "已打回" : "已批阅", icon: "success" });
    active.value = null;
    if (continuous.value) await nextReview();
    else await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "操作失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function closeTask(): Promise<void> {
  const confirmed = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: "结束任务",
      content: "结束后家长仍可查看，但不再接收新提交。确定？",
      success: (r) => resolve(Boolean(r.confirm)),
      fail: () => resolve(false),
    });
  });
  if (!confirmed) return;
  try {
    await request(`/api/v1/tasks/${id.value}/close`, "POST");
    uni.showToast({ title: "已结束", icon: "success" });
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "操作失败", icon: "none" });
  }
}

async function deleteTask(): Promise<void> {
  const status = task.value?.status;
  const confirmed = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: "删除任务",
      content:
        status === "published"
          ? "该任务正在下发中，删除后学员的提交记录、评分、评语和相关通知会一并删除，且无法恢复。确定删除？"
          : "删除后提交记录、评分、评语和相关通知会一并删除，且无法恢复。确定删除？",
      confirmText: "删除",
      confirmColor: "#b91c1c",
      success: (r) => resolve(Boolean(r.confirm)),
      fail: () => resolve(false),
    });
  });
  if (!confirmed) return;
  try {
    await request(`/api/v1/tasks/${id.value}`, "DELETE");
    uni.showToast({ title: "已删除", icon: "success" });
    setTimeout(() => uni.navigateBack(), 300);
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "删除失败", icon: "none" });
  }
}

function preview(urls: string[], current: string): void {
  uni.previewImage({ urls, current });
}

async function deleteSubmissions(a: Assignment): Promise<void> {
  const confirmed = await uni.showModal({
    title: "删除提交",
    content: `删除 ${a.student_name} 的提交记录？文字、图片、评分和评语都会清空，学员会回到「待提交」，无法恢复。`,
    confirmText: "删除",
    confirmColor: "#b91c1c",
  });
  if (!confirmed.confirm) return;
  try {
    await request(`/api/v1/assignments/${a.id}/submissions`, "DELETE");
    uni.showToast({ title: "提交已删除", icon: "success" });
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "删除失败", icon: "none" });
  }
}

function goArchive(): void {
  uni.navigateTo({ url: `/pkg-teacher/pages/archive/index?task_id=${id.value}` });
}

onLoad((options) => {
  id.value = (options?.id as string) || "";
  continuous.value = options?.queue === "1" && queue.targets[0]?.task_id === id.value;
  if (!id.value) {
    error.value = "缺少任务 id";
    loading.value = false;
    return;
  }
  void load();
});
</script>

<template>
  <view class="page">
    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="error" class="hint error" @tap="load">{{ error }}，点此重试</view>
    <template v-else-if="task">
      <view class="card">
        <view class="row">
          <text class="title">{{ task.title }}</text>
          <text class="badge">{{ task.status === "closed" ? "已结束" : task.status === "draft" ? "草稿" : "进行中" }}</text>
        </view>
        <view class="meta">
          <text>{{ typeLabels[task.type] || task.type }}</text>
          <text>截止 {{ fmt(task.due_at) }}</text>
        </view>
        <text v-if="task.description" class="desc">{{ task.description }}</text>
        <view v-if="task.file_ids?.length" class="images">
          <image v-for="f in task.file_ids" :key="f" :src="f" mode="aspectFill" class="thumb" @tap="preview(task.file_ids, f)" />
        </view>
        <template v-if="!continuous">
        <view class="stats">
          <view class="stat"><text class="num">{{ stats?.assigned }}</text><text class="lbl">下发</text></view>
          <view class="stat"><text class="num">{{ stats?.submitted }}</text><text class="lbl">已交</text></view>
          <view class="stat"><text class="num">{{ stats?.pending_review }}</text><text class="lbl">待批</text></view>
          <view class="stat danger"><text class="num">{{ stats?.overdue }}</text><text class="lbl">逾期</text></view>
        </view>
        <view class="bar"><view class="bar-in" :style="{ width: `${Math.round((stats?.rate || 0) * 100)}%` }" /></view>
        <button v-if="task.status === 'published'" class="ghost close" @tap="closeTask">结束任务</button>
        <button class="danger-btn close" @tap="deleteTask">删除任务</button>
        </template>
      </view>

      <view v-if="continuous" class="section-head">
        <text>连续批阅 · 剩余 {{ queue.targets.length }} 份</text>
        <text class="hm-link" @tap="nextReview">跳过</text>
      </view>
      <template v-else>
      <view class="section-head">
        <text>学员提交（{{ filteredAssignments.length }} / {{ assignments.length }}）</text>
        <text class="sub" @tap="goArchive">作业档案 ›</text>
      </view>

      <view class="filters">
        <view
          v-for="g in STUDENT_GROUP_FILTERS"
          :key="g.value"
          class="chip"
          :class="{ on: filterGroup === g.value }"
          @tap="filterGroup = g.value"
        >
          {{ g.label }}
        </view>
      </view>
      <view class="filters">
        <view
          v-for="g in STUDENT_GRADE_FILTERS"
          :key="g.value"
          class="chip"
          :class="{ on: filterGrade === g.value }"
          @tap="filterGrade = g.value"
        >
          {{ g.label }}
        </view>
      </view>

      </template>
      <view v-if="continuous && !filteredAssignments.length" class="hm-state">这份作业已移除</view>
      <view v-for="a in filteredAssignments" :key="a.id" class="card assignment">
        <view class="row">
          <text class="name">{{ a.student_name }}</text>
          <text class="badge" :class="a.status">{{ statusLabels[a.status] }}</text>
        </view>
        <view class="meta">
          <text>提交 {{ fmt(a.submitted_at) }}</text>
          <text v-if="a.score !== undefined">评分 {{ a.score }}</text>
          <text v-if="a.submission?.is_late" class="late">逾期提交</text>
        </view>
        <view v-if="a.submission" class="submission">
          <text v-if="a.submission.text" class="text">{{ a.submission.text }}</text>
          <view v-if="a.submission.file_ids.length" class="images">
            <image v-for="f in a.submission.file_ids" :key="f" :src="f" mode="aspectFill" class="thumb" @tap="preview(a.submission!.file_ids, f)" />
          </view>
          <text class="version">第 {{ a.submission.version }} 次提交</text>
        </view>
        <text v-if="(a.history?.length ?? 0) >= 2" class="diff-link" @tap="diffTarget = a">对比最近两次提交</text>
        <view v-if="a.comment || a.return_reason" class="reviewed">
          <text v-if="a.comment">评语：{{ a.comment }}</text>
          <text v-if="a.return_reason" class="danger-text">打回理由：{{ a.return_reason }}</text>
        </view>
        <view v-if="a.review_file_ids?.length" class="images review-images">
          <image v-for="f in a.review_file_ids" :key="f" :src="f" mode="aspectFill" class="thumb" @tap="preview(a.review_file_ids!, f)" />
        </view>
        <button v-if="a.status === 'submitted'" class="primary review" @tap="openReview(a)">批阅</button>
        <button v-else-if="a.status === 'returned'" class="ghost review" disabled>已打回，等待重交</button>
        <text v-if="a.submission" class="delete-sub" @tap="deleteSubmissions(a)">删除提交</text>
      </view>

      <view v-if="assignments.length === 0" class="hint">还没有下发记录</view>
      <view v-else-if="filteredAssignments.length === 0" class="hint">当前筛选没有学员</view>
    </template>

    <view v-if="active" class="mask" @tap.self="!saving && !uploading && (active = null)">
      <view class="sheet" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">批阅 · {{ active.student_name }}</text>
          <text class="close" @tap="!saving && !uploading && (active = null)">关闭</text>
        </view>
        <view v-if="active.submission?.text" class="quote">{{ active.submission.text }}</view>
        <input v-model="score" class="field" type="digit" placeholder="评分 0–100（可空）" />
        <textarea v-model="comment" class="field area" placeholder="评语（家长可见）" maxlength="2000" />
        <textarea v-model="returnReason" class="field area danger" placeholder="打回理由（填写即打回，家长可重交）" maxlength="1000" />
        <view class="upload-row">
          <text class="upload-label">批改照片（最多 9 张）</text>
          <text class="upload-btn" @tap="chooseReviewImages">{{ uploading ? "上传中…" : "拍照/相册" }}</text>
        </view>
        <view v-if="imageError" class="hm-action-error">{{ imageError }}</view>
        <view v-if="reviewImages.length" class="images">
          <view v-for="(f, i) in reviewImages" :key="f" class="thumb-wrap">
            <image :src="f" mode="aspectFill" class="thumb" @tap="preview(reviewImages, f)" />
            <text class="thumb-remove" @tap="removeReviewImage(i)">×</text>
          </view>
        </view>
        <view class="hm-actions">
          <button class="hm-secondary" :disabled="saving || uploading" @tap="active = null">取消</button>
          <button class="hm-primary" :loading="saving" :disabled="saving || uploading" @tap="submitReview">
            {{ returnReason.trim() ? '打回' : '批阅' }}{{ continuous && queue.targets.length > 1 ? '并继续' : '并完成' }}
          </button>
        </view>
      </view>
    </view>
    <view v-if="diffTarget" class="mask" @tap.self="diffTarget = null">
      <view class="sheet" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">提交对比 · {{ diffTarget.student_name }}</text>
          <text class="close" @tap="diffTarget = null">关闭</text>
        </view>
        <template v-if="diffVersions.length === 2">
          <view class="diff-legend">
            <text class="diff-legend-item del">− 第 {{ diffVersions[0].version }} 次</text>
            <text class="diff-legend-item add">＋ 第 {{ diffVersions[1].version }} 次</text>
          </view>
          <view v-for="(row, i) in diffRows" :key="`${i}-${row.type}`" class="diff-row" :class="row.type">
            <text class="diff-sign">{{ row.type === "add" ? "+" : row.type === "del" ? "−" : " " }}</text>
            <text class="diff-text">{{ row.text || " " }}</text>
          </view>
          <text v-if="diffRows.every((row) => row.type === 'same')" class="diff-empty">文字内容没有变化，可能是图片或附件有更新。</text>
          <view class="diff-images">
            <view class="diff-image-col">
              <text class="diff-image-label">第 {{ diffVersions[0].version }} 次图片（{{ diffVersions[0].file_ids.length }}）</text>
              <view class="images">
                <image v-for="f in diffVersions[0].file_ids" :key="f" :src="f" mode="aspectFill" class="thumb" @tap="preview(diffVersions[0].file_ids, f)" />
              </view>
            </view>
            <view class="diff-image-col">
              <text class="diff-image-label">第 {{ diffVersions[1].version }} 次图片（{{ diffVersions[1].file_ids.length }}）</text>
              <view class="images">
                <image v-for="f in diffVersions[1].file_ids" :key="f" :src="f" mode="aspectFill" class="thumb" @tap="preview(diffVersions[1].file_ids, f)" />
              </view>
            </view>
          </view>
        </template>
        <text v-else class="hint">这两次提交没有可对比的记录</text>
      </view>
    </view>
  </view>
</template>

<style lang="scss">
@import "@/styles/tokens.scss";
.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx 60rpx; }
.card { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 26rpx; margin-bottom: 20rpx; }
.row { display: flex; justify-content: space-between; gap: 16rpx; align-items: center; }
.title { font-size: 32rpx; font-weight: 700; color: $hm-text; flex: 1; }
.badge { font-size: 22rpx; padding: 4rpx 14rpx; border-radius: 999rpx; background: rgba(27, 42, 38, 0.07); color: $hm-muted; }
.badge.submitted { background: #fef3c7; color: #92400e; }
.badge.reviewed { background: #d9ece4; color: #115e59; }
.badge.returned { background: #fee2e2; color: #991b1b; }
.meta { display: flex; gap: 18rpx; flex-wrap: wrap; color: $hm-muted; font-size: 23rpx; margin-top: 10rpx; }
.desc { display: block; color: #334155; font-size: 25rpx; line-height: 1.7; margin-top: 14rpx; white-space: pre-wrap; }
.stats { display: flex; gap: 34rpx; margin-top: 20rpx; }
.stat { display: flex; flex-direction: column; }
.num { font-size: 34rpx; font-weight: 700; }
.lbl { font-size: 21rpx; color: $hm-muted; }
.stat.danger .num { color: $hm-danger; }
.bar { height: 8rpx; background: #e2e8f0; border-radius: 999rpx; margin-top: 18rpx; overflow: hidden; }
.bar-in { height: 100%; background: $hm-primary; }
.ghost { background: transparent; color: $hm-primary-strong; border: 1rpx solid $hm-rule; border-radius: 10rpx; font-size: 25rpx; }
.primary { background: $hm-primary; color: #fff; border-radius: 16rpx; font-size: 25rpx; }
.close { margin-top: 18rpx; font-size: 24rpx; }
.danger-btn { background: #b91c1c; color: #fff; border: none; border-radius: 10rpx; font-size: 25rpx; }
.section-head { display: flex; justify-content: space-between; margin: 10rpx 0 16rpx; font-size: 27rpx; font-weight: 600; }
.filters { display: flex; flex-wrap: wrap; gap: 12rpx; margin-bottom: 12rpx; }
.chip { padding: 10rpx 20rpx; border: 1rpx solid $hm-rule; border-radius: 999rpx; font-size: 23rpx; color: $hm-muted; background: $hm-surface; }
.chip.on { color: #fff; background: $hm-primary-strong; border-color: $hm-primary-strong; }
.sub { color: $hm-muted; font-size: 23rpx; font-weight: 400; }
.name { font-size: 28rpx; font-weight: 600; }
.submission { margin-top: 14rpx; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 18rpx; }
.text { font-size: 25rpx; line-height: 1.7; color: #334155; white-space: pre-wrap; }
.images { display: flex; flex-wrap: wrap; gap: 10rpx; margin-top: 12rpx; }
.review-images { margin-top: 10rpx; }
.upload-row { display: flex; align-items: center; justify-content: space-between; margin-top: 6rpx; }
.upload-label { font-size: 23rpx; color: $hm-muted; }
.upload-btn { font-size: 23rpx; color: $hm-primary-strong; padding: 10rpx 18rpx; border: 1rpx dashed $hm-rule; border-radius: 8rpx; }
.thumb-wrap { position: relative; }
.thumb-remove { position: absolute; top: -10rpx; right: -10rpx; width: 34rpx; height: 34rpx; line-height: 30rpx; text-align: center; border-radius: 50%; background: #b91c1c; color: #fff; font-size: 24rpx; }
.thumb { width: 150rpx; height: 150rpx; border-radius: 10rpx; }
.version { display: block; font-size: 21rpx; color: $hm-muted; margin-top: 10rpx; }
.reviewed { margin-top: 12rpx; font-size: 24rpx; color: #334155; display: flex; flex-direction: column; gap: 6rpx; }
.danger-text, .late { color: $hm-danger; }
.review { margin-top: 16rpx; }
.delete-sub { display: block; margin-top: 14rpx; text-align: center; font-size: 23rpx; color: $hm-danger; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; }
.hint.error { color: $hm-danger; }
.mask { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45); display: flex; align-items: flex-end; z-index: 20; }
.sheet { width: 100%; max-height: 88vh; overflow-y: auto; -webkit-overflow-scrolling: touch; background: $hm-surface; border-radius: 28rpx 28rpx 0 0; padding: 30rpx 24rpx calc(30rpx + env(safe-area-inset-bottom)); box-sizing: border-box; }
.sheet-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 22rpx; }
.sheet-title { font-family: $hm-serif; font-size: 32rpx; font-weight: 700; color: $hm-ink; }
.close, .link { color: $hm-primary-strong; font-size: 25rpx; }
.quote { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 20rpx; color: $hm-ink; font-size: 25rpx; line-height: 1.7; margin-bottom: 18rpx; max-height: 200rpx; overflow: auto; }
.field { display: block; width: 100%; height: 88rpx; padding: 0 22rpx; line-height: 88rpx; box-sizing: border-box; background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: 10rpx; font-size: 27rpx; color: $hm-ink; margin-bottom: 16rpx; }
.area { height: 160rpx; padding: 20rpx 22rpx; line-height: 1.6; }
.field.danger { border-color: #e7b4a8; }
.actions { display: flex; gap: 16rpx; margin-top: 12rpx; }
.actions button { flex: 1; }
.actions .primary { background: $hm-primary-strong; color: #f8faf9; }
.actions .ghost { background: transparent; color: $hm-primary-strong; border: 1rpx solid $hm-rule; }
.diff-link { display: inline-block; margin-top: 12rpx; font-size: 23rpx; color: $hm-primary-strong; }
.diff-legend { display: flex; gap: 18rpx; margin-bottom: 12rpx; font-size: 21rpx; }
.diff-legend-item.del { color: #991b1b; }
.diff-legend-item.add { color: #115e59; }
.diff-row { display: flex; gap: 8rpx; padding: 3rpx 6rpx; border-radius: 4rpx; }
.diff-row.add { background: rgba(15, 118, 110, 0.09); }
.diff-row.del { background: rgba(220, 38, 38, 0.08); }
.diff-sign { width: 22rpx; flex-shrink: 0; text-align: center; font-size: 22rpx; color: $hm-muted; }
.diff-row.add .diff-sign { color: #115e59; }
.diff-row.del .diff-sign { color: #991b1b; }
.diff-text { flex: 1; font-size: 23rpx; line-height: 1.6; color: #334155; white-space: pre-wrap; word-break: break-all; }
.diff-empty { display: block; margin-top: 10rpx; font-size: 21rpx; color: $hm-muted; }
.diff-images { display: flex; gap: 16rpx; margin-top: 16rpx; }
.diff-image-col { flex: 1; min-width: 0; }
.diff-image-label { display: block; margin-bottom: 8rpx; font-size: 20rpx; color: $hm-muted; }
.diff-image-col .thumb { width: 120rpx; height: 120rpx; }
</style>
