<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { onLoad } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { gradeLabel, groupLabel, writeSelectedStudentId } from "@/utils/portal-student";

interface Student {
  id: string;
  name: string;
  grade: string;
  school: string;
  group_code: string;
}

interface PreviewResponse {
  student: Student;
  already_bound: boolean;
}

const code = ref("");
const preview = ref<PreviewResponse | null>(null);
const loading = ref(false);
const confirming = ref(false);
const errorText = ref("");
const canSearch = computed(() => /^\d{6}$/.test(code.value));
const alreadyBound = computed(() => preview.value?.already_bound === true);

onLoad(() => {
  if (!uni.getStorageSync("hm_guardian_token")) {
    uni.reLaunch({ url: "/pages/guardian-login/index" });
  }
});

watch(code, (value) => {
  const clean = value.replace(/\D/g, "").slice(0, 6);
  if (clean !== value) code.value = clean;
  if (preview.value) preview.value = null;
  errorText.value = "";
});

async function search(): Promise<void> {
  if (!canSearch.value || loading.value) return;
  loading.value = true;
  errorText.value = "";
  try {
    preview.value = await request<PreviewResponse>(
      "/api/v1/portal/binding-codes/preview",
      "POST",
      { code: code.value },
      "guardian",
    );
  } catch (err) {
    preview.value = null;
    errorText.value = err instanceof ApiError ? err.message : "没有找到这个绑定码，请检查后重试。";
  } finally {
    loading.value = false;
  }
}

async function confirm(): Promise<void> {
  if (!preview.value || confirming.value) return;
  if (preview.value.already_bound) {
    writeSelectedStudentId(preview.value.student.id);
    uni.navigateBack();
    return;
  }
  confirming.value = true;
  try {
    const res = await request<PreviewResponse>(
      "/api/v1/portal/binding-codes/redeem",
      "POST",
      { code: code.value },
      "guardian",
    );
    writeSelectedStudentId(res.student.id);
    uni.showToast({
      title: res.already_bound ? "这个孩子已在你账号下" : `已添加 ${res.student.name}`,
      icon: "success",
    });
    setTimeout(() => uni.navigateBack(), 700);
  } catch (err) {
    errorText.value = err instanceof ApiError ? err.message : "添加失败，请稍后重试。";
  } finally {
    confirming.value = false;
  }
}

function reset(): void {
  preview.value = null;
  code.value = "";
  errorText.value = "";
}
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="eyebrow">绑定码</text>
      <text class="title">添加学员</text>
      <text class="lead">输入老师给你的 6 位绑定码，确认是这个孩子后再加入账号。</text>
    </view>

    <view class="code-card">
      <text class="label">6 位绑定码</text>
      <input
        v-model="code"
        class="code-input"
        type="number"
        maxlength="6"
        placeholder="000000"
        :disabled="loading || confirming"
      />
      <button class="primary" :disabled="!canSearch || loading" :loading="loading" @tap="search">
        {{ loading ? "正在查找…" : "查找学员" }}
      </button>
      <text v-if="errorText" class="error">{{ errorText }}</text>
    </view>

    <view v-if="preview" class="preview">
      <view class="student-card">
        <view class="student-top">
          <text class="student-name">{{ preview.student.name }}</text>
          <text class="badge">{{ groupLabel(preview.student.group_code) }}</text>
        </view>
        <text class="meta">
          {{ gradeLabel(preview.student.grade) || "年级未填" }} · {{ preview.student.school || "学校未填" }}
        </text>
        <text v-if="alreadyBound" class="bound-note">这个孩子已经绑定在你的账号下</text>
      </view>

      <button
        class="primary"
        :disabled="confirming"
        :loading="confirming"
        @tap="confirm"
      >
        {{ alreadyBound ? "返回门户" : confirming ? "正在添加…" : "确认添加" }}
      </button>
      <button class="ghost" @tap="reset">换一个绑定码</button>
    </view>

    <view class="foot">
      <text class="foot-title">关于绑定码</text>
      <text class="foot-line">一个码只对应一个孩子，有效期 7 天、只能用一次。</text>
      <text class="foot-line">双胞胎请分别向老师要两个码，添加后会出现在门户的孩子列表里。</text>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 40rpx $hm-space calc(56rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  background: $hm-bg;
}

.head {
  margin-bottom: 28rpx;
}

.eyebrow {
  display: block;
  font-size: 22rpx;
  letter-spacing: 4rpx;
  color: $hm-muted;
}

.title {
  display: block;
  margin-top: 8rpx;
  font-family: $hm-serif;
  font-size: 52rpx;
  font-weight: 600;
  color: $hm-ink;
}

.lead {
  display: block;
  margin-top: 14rpx;
  font-size: 26rpx;
  line-height: 1.7;
  color: $hm-muted;
}

.code-card {
  padding: 28rpx 24rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 20rpx;
  background: $hm-surface;
}

.label {
  display: block;
  font-size: 24rpx;
  color: $hm-muted;
}

.code-input {
  height: 112rpx;
  margin-top: 12rpx;
  padding: 0 16rpx;
  text-align: center;
  font-size: 56rpx;
  letter-spacing: 16rpx;
  color: $hm-ink;
  background: $hm-surface;
  border: 1rpx solid $hm-border;
  border-radius: 16rpx;
}

.primary {
  height: 92rpx;
  margin-top: 24rpx;
  line-height: 92rpx;
  border-radius: 46rpx;
  font-size: 30rpx;
  color: #ffffff;
  background: $hm-primary;
}

.primary[disabled] {
  opacity: 0.45;
}

.ghost {
  height: 88rpx;
  margin-top: 16rpx;
  line-height: 88rpx;
  border-radius: 44rpx;
  font-size: 27rpx;
  color: $hm-muted;
  background: transparent;
  border: 1rpx solid $hm-border;
}

.error {
  display: block;
  margin-top: 18rpx;
  font-size: 24rpx;
  line-height: 1.6;
  color: $hm-danger;
}

.preview {
  margin-top: 24rpx;
}

.student-card {
  padding: 28rpx 24rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 20rpx;
  background: $hm-surface;
}

.student-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
}

.student-name {
  font-family: $hm-serif;
  font-size: 40rpx;
  font-weight: 600;
  color: $hm-ink;
}

.badge {
  flex: none;
  padding: 4rpx 16rpx;
  border-radius: 999rpx;
  font-size: 22rpx;
  color: $hm-primary-strong;
  background: rgba(15, 118, 110, 0.1);
}

.meta {
  display: block;
  margin-top: 10rpx;
  font-size: 25rpx;
  color: $hm-muted;
}

.bound-note {
  display: block;
  margin-top: 16rpx;
  padding-top: 16rpx;
  border-top: 1rpx solid $hm-rule;
  font-size: 24rpx;
  color: $hm-primary-strong;
}

.foot {
  margin-top: 40rpx;
  padding-top: 24rpx;
  border-top: 1rpx solid $hm-rule;
}

.foot-title {
  display: block;
  font-size: 24rpx;
  color: $hm-ink;
}

.foot-line {
  display: block;
  margin-top: 8rpx;
  font-size: 23rpx;
  line-height: 1.7;
  color: $hm-muted;
}
</style>
