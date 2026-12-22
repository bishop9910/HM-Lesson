<script setup lang="ts">
import { computed, ref } from "vue";
import { onLoad } from "@dcloudio/uni-app";
import { ApiError } from "@/utils/request";
import { uploadImage } from "@/utils/cloud";
import { useImagePicker } from "@/utils/wechat-privacy";
import {
  colorHex,
  lessonMinutes,
  useSchedule,
  type AttendanceStatus,
  type HomeworkStatus,
  type Rating,
  type ScheduleLesson,
} from "../../composables/schedule";

const WEEK_LABELS = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
const attendanceOptions: { value: AttendanceStatus; label: string; hint: string }[] = [
  { value: "pending", label: "课中", hint: "还没点名" },
  { value: "present", label: "已到", hint: "正常上课" },
  { value: "leave", label: "请假", hint: "提前请假" },
  { value: "absent", label: "缺席", hint: "未到课" },
];
const ratingOptions: { value: Rating; label: string }[] = [
  { value: "excellent", label: "优秀" },
  { value: "good", label: "良好" },
  { value: "improve", label: "待提升" },
];
const homeworkLabels: Record<HomeworkStatus, string> = {
  pending: "待完成",
  submitted: "已提交",
  reviewed: "已批改",
};

const { state, findLesson, fetchOne, updateLesson, removeLesson, loadCourseTypes } = useSchedule();
const id = ref("");
const lesson = ref<ScheduleLesson | null>(null);
const error = ref("");
const showExtra = ref(false);
const extraName = ref("");
const extraStatus = ref<AttendanceStatus>("present");
const uploading = ref(false);
const savedFlash = ref(false);
const courseKnown = computed(() =>
  !!lesson.value && state.courseTypes.some((item) => item.name === lesson.value?.course),
);

function toastError(e: unknown): void {
  uni.showToast({ title: e instanceof ApiError ? e.message : "操作失败", icon: "none" });
}

async function patch(body: Record<string, unknown>): Promise<void> {
  if (!lesson.value) return;
  try {
    lesson.value = await updateLesson(lesson.value.id, body);
  } catch (e) {
    toastError(e);
  }
}

function fmtDuration(): string {
  if (!lesson.value) return "";
  return `${lessonMinutes(lesson.value)} 分钟`;
}

function mark(status: AttendanceStatus): void {
  void markAsync(status);
}

async function markAsync(status: AttendanceStatus): Promise<void> {
  if (!lesson.value) return;
  try {
    const updated = await updateLesson(lesson.value.id, { attendance: status });
    lesson.value = updated;
    if (status === "present") {
      uni.showToast({
        title: updated.consumed ? "已点名，扣 1 课时" : updated.consumeNote || "已点名",
        icon: "none",
      });
    }
  } catch (e) {
    toastError(e);
  }
}

function setRating(value: Rating): void {
  void patch({ rating: value });
}

function cycleHomework(hid: string): void {
  if (!lesson.value) return;
  const list = lesson.value.homework.map((h) => ({ ...h }));
  const item = list.find((h) => h.id === hid);
  if (!item) return;
  item.status = item.status === "pending" ? "submitted" : item.status === "submitted" ? "reviewed" : "pending";
  void patch({ homework: list });
}

function addHomework(): void {
  if (!lesson.value) return;
  const list = [...lesson.value.homework, { id: `h${Date.now()}`, title: "新作业", status: "pending" }];
  void patch({ homework: list });
}

function addExtra(): void {
  const name = extraName.value.trim();
  if (!name || !lesson.value) return;
  const now = new Date();
  const list = [
    ...lesson.value.extraAttendance,
    {
      id: `e${Date.now()}`,
      name,
      status: extraStatus.value,
      at: `${`${now.getHours()}`.padStart(2, "0")}:${`${now.getMinutes()}`.padStart(2, "0")}`,
    },
  ];
  void patch({ extra_attendance: list });
  extraName.value = "";
  showExtra.value = false;
}

const { imageError, pickImages } = useImagePicker();

function choosePhotos(): void {
  if (!lesson.value || uploading.value) return;
  const left = 6 - lesson.value.photos.length;
  if (left <= 0) {
    uni.showToast({ title: "最多 6 张", icon: "none" });
    return;
  }
  pickImages({
    count: left,
    success: async (res) => {
      if (!lesson.value) return;
      uploading.value = true;
      uni.showLoading({ title: "上传中", mask: true });
      try {
        const ids: string[] = [];
        for (const path of res.tempFilePaths) {
          ids.push(await uploadImage(path));
        }
        await patch({ photos: [...lesson.value.photos, ...ids] });
      } catch (e) {
        toastError(e);
      } finally {
        uni.hideLoading();
        uploading.value = false;
      }
    },
  });
}

function removePhoto(index: number): void {
  if (!lesson.value) return;
  void patch({ photos: lesson.value.photos.filter((_, i) => i !== index) });
}

function previewPhotos(current: string): void {
  if (!lesson.value) return;
  uni.previewImage({ urls: lesson.value.photos, current });
}

function statusLabel(value?: AttendanceStatus): string {
  return attendanceOptions.find((item) => item.value === value)?.label || "";
}

function goBack(): void {
  uni.navigateBack();
}

async function save(): Promise<void> {
  if (!lesson.value) return;
  try {
    lesson.value = await updateLesson(lesson.value.id, {
      note: lesson.value.note,
      rating: lesson.value.rating,
      photos: lesson.value.photos,
      homework: lesson.value.homework,
      extra_attendance: lesson.value.extraAttendance,
    });
    savedFlash.value = true;
    uni.showToast({ title: "已保存", icon: "success" });
    setTimeout(() => (savedFlash.value = false), 1200);
  } catch (e) {
    toastError(e);
  }
}

async function remove(): Promise<void> {
  if (!lesson.value) return;
  const target = lesson.value;
  uni.showModal({
    title: "删除这节课",
    content: "删除后本周课表中不再显示。",
    confirmColor: "#b3261e",
    success: async (res) => {
      if (!res.confirm) return;
      try {
        await removeLesson(target.id);
        uni.navigateBack();
      } catch (e) {
        toastError(e);
      }
    },
  });
}

function changeCourse(): void {
  if (!lesson.value) return;
  if (state.courseTypes.length === 0) {
    uni.showToast({ title: "还没有课程类型，请负责人先添加", icon: "none" });
    return;
  }
  const names = state.courseTypes.map((item) => item.name);
  uni.showActionSheet({
    itemList: names,
    success: (res) => {
      const next = names[res.tapIndex];
      if (next) void patch({ course: next });
    },
  });
}

onLoad(async (options) => {
  id.value = (options?.id as string) || "";
  if (!id.value) {
    error.value = "没有找到这节课，可能已被删除。";
    return;
  }
  await loadCourseTypes();
  lesson.value = findLesson(id.value) || (await fetchOne(id.value)) || null;
  if (!lesson.value) error.value = "没有找到这节课，可能已被删除。";
});
</script>

<template>
  <view class="page">
    <view v-if="error" class="error" @tap="goBack">{{ error }} 点此返回</view>

    <template v-else-if="lesson">
      <view class="hero">
        <view class="hero-top">
          <view class="hero-course-wrap" @tap="changeCourse">
            <text class="hero-course" :class="{ 'hero-course--unknown': !courseKnown }">
              {{ courseKnown ? lesson.course : "未知课程" }}
            </text>
            <text class="hero-course-edit">更换</text>
          </view>
          <view class="hero-status" :class="`hero-status--${lesson.attendance}`">
            {{ statusLabel(lesson.attendance) }}
          </view>
        </view>
        <text class="hero-name">{{ lesson.studentName }}</text>
        <text class="hero-meta">{{ WEEK_LABELS[lesson.weekday - 1] }} {{ lesson.start }}–{{ lesson.end }} · {{ fmtDuration() }} · {{ lesson.room }}</text>
        <text v-if="!courseKnown" class="hero-warn">课程类型已被删除，点课程名重新选择</text>
        <view class="hero-foot">
          <text class="hero-teacher">{{ lesson.teacher }}</text>
          <text class="hero-remain">剩余 {{ lesson.remainingHours }} 课时</text>
        </view>
        <text v-if="lesson.consumed" class="hero-consume">已扣 1 课时</text>
        <text v-else-if="lesson.attendance === 'present'" class="hero-consume hero-consume--warn">
          {{ lesson.consumeNote || "未扣课时" }}
        </text>
        <view class="hero-rule" :style="{ backgroundColor: colorHex[lesson.color] || colorHex.teal }" />
      </view>

      <view class="card">
        <view class="card-head">
          <text class="card-title">点名</text>
          <text class="card-action" @tap="showExtra = true">＋ 补记</text>
        </view>
        <view class="attendance-grid">
          <view
            v-for="option in attendanceOptions"
            :key="option.value"
            class="attendance-option"
            :class="{ 'attendance-option--on': lesson.attendance === option.value }"
            @tap="mark(option.value)"
          >
            <text class="attendance-label">{{ option.label }}</text>
            <text class="attendance-hint">{{ option.hint }}</text>
          </view>
        </view>
        <view v-if="lesson.extraAttendance?.length" class="extra-list">
          <view v-for="extra in lesson.extraAttendance" :key="extra.id" class="extra-row">
            <text class="extra-name">{{ extra.name }}</text>
            <text class="extra-meta">{{ extra.at }} · {{ statusLabel(extra.status) }}</text>
          </view>
        </view>
      </view>

      <view class="card">
        <view class="card-head">
          <text class="card-title">作业</text>
          <text class="card-action" @tap="addHomework">＋ 添加</text>
        </view>
        <view v-if="lesson.homework.length === 0" class="card-empty">还没有作业，点右上角添加。</view>
        <view v-for="item in lesson.homework" :key="item.id" class="homework-row" @tap="cycleHomework(item.id)">
          <text class="homework-title">{{ item.title }}</text>
          <text class="homework-status" :class="`homework-status--${item.status}`">{{ homeworkLabels[item.status] }}</text>
        </view>
        <text class="card-note">点作业可切换：待完成 → 已提交 → 已批改</text>
      </view>

      <view class="card">
        <view class="card-head">
          <text class="card-title">课堂表现</text>
          <text class="card-sub">{{ lesson.rating ? '' : '未评价' }}</text>
        </view>
        <view class="rating-row">
          <view
            v-for="item in ratingOptions"
            :key="item.value"
            class="rating-chip"
            :class="{ 'rating-chip--on': lesson.rating === item.value }"
            @tap="setRating(item.value)"
          >
            {{ item.label }}
          </view>
        </view>
        <textarea
          v-model="lesson.note"
          class="note"
          placeholder="记录本节课表现、薄弱点与下节课安排…"
          maxlength="1000"
        />
      </view>

      <view class="card">
        <view class="card-head">
          <text class="card-title">课堂照片</text>
          <text class="card-sub">{{ lesson.photos.length }}/6</text>
        </view>
        <view class="photo-grid">
          <view v-for="(photo, index) in lesson.photos" :key="photo" class="photo-wrap">
            <image :src="photo" mode="aspectFill" class="photo" @tap="previewPhotos(photo)" />
            <text class="photo-remove" @tap="removePhoto(index)">×</text>
          </view>
          <view v-if="lesson.photos.length < 6" class="photo-add" @tap="choosePhotos">
            <text class="photo-plus">＋</text>
            <text class="photo-hint">拍照/相册</text>
          </view>
        </view>
        <view v-if="imageError" class="hm-action-error">{{ imageError }}</view>
      </view>

      <view class="teacher-note">
        <text class="teacher-note-label">授课老师</text>
        <text class="teacher-note-name">{{ lesson.teacher }}</text>
      </view>

      <view class="bottom-bar">
        <button class="remove-btn" @tap="remove">删除</button>
        <button class="save-btn" :class="{ 'save-btn--flash': savedFlash }" @tap="save">保存记录</button>
      </view>

      <view v-if="showExtra" class="mask" @tap="showExtra = false">
        <view class="sheet" @tap.stop>
          <view class="sheet-head">
            <text class="sheet-title">补记到课</text>
            <text class="card-action" @tap="showExtra = false">关闭</text>
          </view>
          <input v-model="extraName" class="field" placeholder="学员姓名（临时补记）" maxlength="20" />
          <view class="field-row">
            <view
              v-for="option in attendanceOptions.slice(1)"
              :key="option.value"
              class="small-chip"
              :class="{ 'small-chip--on': extraStatus === option.value }"
              @tap="extraStatus = option.value"
            >
              {{ option.label }}
            </view>
          </view>
          <button class="save-btn" @tap="addExtra">记入本节课</button>
        </view>
      </view>
    </template>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 28rpx $hm-space 180rpx;
  box-sizing: border-box;
  background-color: $hm-paper;
  background-image: linear-gradient(to bottom, rgba(27, 42, 38, 0.03) 1rpx, transparent 1rpx);
  background-size: 100% 64rpx;
}

.error {
  margin-top: 60rpx;
  text-align: center;
  font-size: 25rpx;
  color: $hm-danger;
}

.hero {
  position: relative;
  padding: 26rpx 26rpx 24rpx;
  background: $hm-surface;
  border: 1rpx solid $hm-rule;
  border-radius: 10rpx;
  overflow: hidden;
}

.hero-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.hero-course-wrap {
  display: inline-flex;
  align-items: center;
  min-height: 44rpx;
}

.hero-course {
  font-size: 22rpx;
  letter-spacing: 2rpx;
  color: rgba(27, 42, 38, 0.6);
}

.hero-course--unknown {
  color: $hm-danger;
  font-weight: 600;
}

.hero-course-edit {
  margin-left: 10rpx;
  padding: 2rpx 10rpx;
  border: 1rpx solid rgba(15, 118, 110, 0.3);
  border-radius: 999rpx;
  font-size: 18rpx;
  color: $hm-primary-strong;
}

.hero-warn {
  display: block;
  margin-top: 10rpx;
  font-size: 20rpx;
  color: $hm-danger;
}

.hero-status {
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  font-size: 20rpx;
  background: #fef3c7;
  color: #92400e;
}

.hero-status--present {
  background: #d9ece4;
  color: #115e59;
}

.hero-status--leave {
  background: #ffedd5;
  color: #9a3412;
}

.hero-status--absent {
  background: #fee2e2;
  color: #991b1b;
}

.hero-name {
  display: block;
  margin-top: 12rpx;
  font-family: $hm-serif;
  font-size: 46rpx;
  font-weight: 700;
  color: $hm-ink;
}

.hero-meta {
  display: block;
  margin-top: 8rpx;
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.56);
}

.hero-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 18rpx;
}

.hero-teacher {
  font-size: 23rpx;
  color: $hm-primary-strong;
}

.hero-remain {
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.5);
}

.hero-consume {
  margin-top: 8rpx;
  font-size: 22rpx;
  color: $hm-primary-strong;
}

.hero-consume--warn {
  color: #b45309;
}

.hero-rule {
  position: absolute;
  top: 0;
  left: 0;
  width: 6rpx;
  height: 100%;
}

.card {
  margin-top: 18rpx;
  padding: 24rpx;
  background: $hm-surface;
  border: 1rpx solid $hm-rule;
  border-radius: 10rpx;
}

.card-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}

.card-title {
  font-family: $hm-serif;
  font-size: 28rpx;
  font-weight: 700;
  color: $hm-ink;
}

.card-action {
  font-size: 22rpx;
  color: $hm-primary-strong;
}

.card-sub {
  font-size: 20rpx;
  color: rgba(27, 42, 38, 0.42);
}

.card-empty {
  margin-top: 16rpx;
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.45);
}

.card-note {
  display: block;
  margin-top: 14rpx;
  font-size: 19rpx;
  color: rgba(27, 42, 38, 0.4);
}

.attendance-grid {
  display: flex;
  gap: 10rpx;
  margin-top: 16rpx;
}

.attendance-option {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  padding: 14rpx 0;
  border: 1rpx solid $hm-rule;
  border-radius: 6rpx;
  background: $hm-surface;
}

.attendance-option--on {
  border-color: $hm-primary-strong;
  background: rgba(15, 118, 110, 0.09);
}

.attendance-label {
  font-size: 24rpx;
  color: $hm-ink;
}

.attendance-option--on .attendance-label {
  color: $hm-primary-strong;
  font-weight: 600;
}

.attendance-hint {
  margin-top: 3rpx;
  font-size: 17rpx;
  color: rgba(27, 42, 38, 0.42);
}

.extra-list {
  margin-top: 14rpx;
  border-top: 1rpx dashed $hm-rule;
  padding-top: 10rpx;
}

.extra-row {
  display: flex;
  justify-content: space-between;
  padding: 8rpx 0;
  font-size: 21rpx;
}

.extra-name {
  color: $hm-ink;
}

.extra-meta {
  color: rgba(27, 42, 38, 0.46);
}

.homework-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16rpx 0;
  border-bottom: 1rpx solid rgba(217, 202, 176, 0.6);
}

.homework-row:last-of-type {
  border-bottom: none;
}

.homework-title {
  font-size: 24rpx;
  color: $hm-ink;
}

.homework-status {
  padding: 3rpx 12rpx;
  border-radius: 999rpx;
  font-size: 19rpx;
  background: #fef3c7;
  color: #92400e;
}

.homework-status--submitted {
  background: #dbeafe;
  color: #1e40af;
}

.homework-status--reviewed {
  background: #d9ece4;
  color: #115e59;
}

.rating-row {
  display: flex;
  gap: 12rpx;
  margin-top: 16rpx;
}

.rating-chip {
  padding: 9rpx 22rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 999rpx;
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.6);
}

.rating-chip--on {
  border-color: $hm-accent;
  background: rgba(217, 119, 6, 0.1);
  color: #92400e;
}

.note {
  width: 100%;
  height: 150rpx;
  margin-top: 16rpx;
  padding: 16rpx 18rpx;
  box-sizing: border-box;
  border: 1rpx solid $hm-rule;
  border-radius: 6rpx;
  background: $hm-surface;
  font-size: 23rpx;
  line-height: 1.6;
  color: $hm-ink;
}

.photo-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  margin-top: 16rpx;
}

.photo-wrap {
  position: relative;
}

.photo {
  width: 150rpx;
  height: 150rpx;
  border-radius: 6rpx;
}

.photo-remove {
  position: absolute;
  top: -10rpx;
  right: -10rpx;
  width: 34rpx;
  height: 34rpx;
  line-height: 30rpx;
  border-radius: 50%;
  background: rgba(27, 42, 38, 0.75);
  color: #fff;
  font-size: 22rpx;
  text-align: center;
}

.photo-add {
  display: flex;
  width: 150rpx;
  height: 150rpx;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 1rpx dashed $hm-rule;
  border-radius: 6rpx;
  color: rgba(27, 42, 38, 0.45);
}

.photo-plus {
  font-size: 34rpx;
}

.photo-hint {
  margin-top: 4rpx;
  font-size: 18rpx;
}

.teacher-note {
  display: flex;
  justify-content: space-between;
  margin-top: 26rpx;
  padding: 0 4rpx;
}

.teacher-note-label {
  font-size: 21rpx;
  color: rgba(27, 42, 38, 0.44);
}

.teacher-note-name {
  font-size: 21rpx;
  color: $hm-primary-strong;
}

.bottom-bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  gap: 14rpx;
  padding: 18rpx 24rpx calc(18rpx + env(safe-area-inset-bottom));
  background: rgba(242, 245, 242, 0.96);
  border-top: 1rpx solid $hm-rule;
}

.bottom-bar button {
  flex: 1;
  font-size: 26rpx;
}

.remove-btn {
  flex: 0 0 150rpx !important;
  border: 1rpx solid $hm-rule;
  background: transparent;
  color: $hm-danger;
}

.save-btn {
  background: $hm-primary-strong;
  color: #f8faf9;
  border-radius: 6rpx;
}

.save-btn--flash {
  background: #0f766e;
}

.mask {
  position: fixed;
  inset: 0;
  z-index: 30;
  display: flex;
  align-items: flex-end;
  background: rgba(15, 23, 42, 0.45);
}

.sheet {
  width: 100%;
  padding: 28rpx 24rpx calc(28rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  border-radius: 22rpx 22rpx 0 0;
  background: $hm-surface;
}

.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20rpx;
}

.sheet-title {
  font-family: $hm-serif;
  font-size: 32rpx;
  font-weight: 700;
  color: $hm-ink;
}

.field {
  width: 100%;
  height: 84rpx;
  padding: 0 20rpx;
  box-sizing: border-box;
  border: 1rpx solid $hm-rule;
  border-radius: 6rpx;
  background: $hm-surface;
  font-size: 25rpx;
  line-height: 84rpx;
}

.field-row {
  display: flex;
  gap: 12rpx;
  margin: 16rpx 0;
}

.small-chip {
  padding: 10rpx 24rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 999rpx;
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.6);
}

.small-chip--on {
  border-color: $hm-primary-strong;
  background: rgba(15, 118, 110, 0.09);
  color: $hm-primary-strong;
}
</style>
