<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";

interface Assignment {
  id: string;
  task_id: string;
  task_title: string;
  student_name?: string;
  course_type?: string;
  due_at?: string;
  submitted_at?: string;
}

const items = ref<Assignment[]>([]);
const loading = ref(false);
const errorText = ref("");

async function load(): Promise<void> {
  loading.value = true;
  errorText.value = "";
  try {
    const res = await request<{ items: Assignment[] }>("/api/v1/reviews", "GET");
    items.value = (res.items || []).filter((a) => a.course_type === "recording");
  } catch (err) {
    errorText.value = err instanceof ApiError ? err.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

function open(a: Assignment): void {
  uni.navigateTo({ url: `/pkg-teacher/pages/task/index?id=${a.task_id}` });
}

function fmt(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  const p = (n: number) => `${n}`.padStart(2, "0");
  return `${d.getMonth() + 1}/${d.getDate()} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

function waitText(iso?: string): string {
  if (!iso) return "待批";
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return "待批";
  const m = Math.max(0, Math.round((Date.now() - t) / 60000));
  if (m < 60) return `等待 ${m} 分钟`;
  const h = Math.floor(m / 60);
  if (h < 24) return `等待 ${h} 小时`;
  return `等待 ${Math.floor(h / 24)} 天`;
}

onShow(() => {
  void load();
});
</script>

<template>
  <view class="page">
    <view class="head">
      <view>
        <text class="title">录播练习</text>
        <text class="sub">老师下发的录播练习，提交后在这里批阅</text>
      </view>
      <text class="count">{{ items.length }} 份待批</text>
    </view>

    <view v-if="loading" class="state">加载中…</view>
    <view v-else-if="errorText" class="state error" @tap="load">{{ errorText }}（点击重试）</view>
    <view v-else-if="items.length === 0" class="state">
      暂无待批阅的录播练习
      <text class="state-sub">在「任务与作业」里把课程类型选为「录播练习」发布</text>
    </view>

    <view v-else class="list">
      <view v-for="a in items" :key="a.id" class="card" @tap="open(a)">
        <view class="row">
          <text class="name">{{ a.student_name || "学员" }}</text>
          <text class="wait">{{ waitText(a.submitted_at) }}</text>
        </view>
        <text class="task">{{ a.task_title }}</text>
        <view class="meta">
          <text>提交 {{ fmt(a.submitted_at) }}</text>
          <text>截止 {{ fmt(a.due_at) }}</text>
        </view>
        <view class="foot">
          <text class="badge">录播练习</text>
          <text class="go">去批阅 ›</text>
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
  margin-bottom: 20rpx;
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
.count {
  margin-top: 8rpx;
  padding: 6rpx 16rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 999rpx;
  font-size: 22rpx;
  color: $hm-primary-strong;
}
.state {
  margin-top: 80rpx;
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
  align-items: center;
}
.name {
  font-size: 30rpx;
  font-weight: 600;
}
.wait {
  font-size: 22rpx;
  color: $hm-muted;
}
.task {
  display: block;
  margin-top: 10rpx;
  font-size: 27rpx;
}
.meta {
  display: flex;
  gap: 24rpx;
  margin-top: 10rpx;
  font-size: 22rpx;
  color: $hm-muted;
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
