<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { useSessionStore } from "@/stores/session";

interface StaffNotice {
  id: string;
  student_id?: string;
  kind: string;
  title: string;
  body: string;
  ref_type?: string;
  ref_id?: string;
  read: boolean;
  created_at: string;
}

const session = useSessionStore();
const items = ref<StaffNotice[]>([]);
const loading = ref(false);
const errorText = ref("");
const unread = ref(0);

const kindLabels: Record<string, string> = {
  assignment_submitted: "作业提交",
  booking_requested: "预约申请",
};

function label(kind: string): string {
  return kindLabels[kind] ?? "消息";
}

function timeText(raw: string): string {
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  const mm = String(d.getMonth() + 1).padStart(2, "0");
  const dd = String(d.getDate()).padStart(2, "0");
  const hh = String(d.getHours()).padStart(2, "0");
  const mi = String(d.getMinutes()).padStart(2, "0");
  return `${mm}-${dd} ${hh}:${mi}`;
}

async function load(): Promise<void> {
  if (!session.token) {
    uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
    return;
  }
  loading.value = true;
  errorText.value = "";
  try {
    const res = await request<{ items: StaffNotice[] }>(
      "/api/v1/staff/notifications?limit=30",
      "GET",
    );
    items.value = res.items ?? [];
    const c = await request<{ count: number }>(
      "/api/v1/staff/notifications/unread-count",
      "GET",
    );
    unread.value = c.count;
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      session.clear();
      uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
      return;
    }
    errorText.value = err instanceof ApiError ? err.message : "加载失败，请稍后重试";
  } finally {
    loading.value = false;
  }
}

async function markAll(): Promise<void> {
  if (unread.value === 0) return;
  try {
    await request("/api/v1/staff/notifications/read-all", "POST");
    items.value = items.value.map((n) => ({ ...n, read: true }));
    unread.value = 0;
  } catch (err) {
    uni.showToast({ title: err instanceof ApiError ? err.message : "操作失败", icon: "none" });
  }
}

async function open(item: StaffNotice): Promise<void> {
  if (!item.read) {
    try {
      await request(`/api/v1/staff/notifications/${item.id}/read`, "POST");
      item.read = true;
      unread.value = Math.max(0, unread.value - 1);
    } catch {
      /* 已读失败不影响跳转 */
    }
  }
  if (item.ref_type === "booking") {
    uni.navigateTo({ url: "/pkg-teacher/pages/bookings/index" });
    return;
  }
  if (item.ref_type === "assignment") {
    uni.navigateTo({ url: "/pkg-teacher/pages/reviews/index" });
  }
}

onShow(() => {
  void load();
});
</script>

<template>
  <view class="page">
    <view class="head">
      <view class="head-main">
        <text class="eyebrow">教师消息</text>
        <text class="title">消息中心</text>
        <text class="sub">学员提交、预约申请都在这里；点开后可去对应页面处理。</text>
      </view>
      <view v-if="unread > 0" class="all" @tap="markAll">全部已读（{{ unread }}）</view>
    </view>

    <view v-if="errorText" class="state error" @tap="load">
      {{ errorText }}（点击重试）
    </view>
    <view v-else-if="loading && items.length === 0" class="state">加载中…</view>
    <view v-else-if="items.length === 0" class="state">
      还没有新消息。学员提交作业或预约后，这里会出现提醒。
    </view>

    <view v-else class="list">
      <view
        v-for="item in items"
        :key="item.id"
        class="notice"
        :class="{ unread: !item.read }"
        @tap="open(item)"
      >
        <view class="row">
          <text class="kind">{{ label(item.kind) }}</text>
          <text class="time">{{ timeText(item.created_at) }}</text>
        </view>
        <text class="notice-title">{{ item.title }}</text>
        <text v-if="item.body" class="body">{{ item.body }}</text>
        <text v-if="!item.read" class="dot">未读</text>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 32rpx;
  background: $hm-bg;
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16rpx;
  margin-bottom: 24rpx;
}
.head-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}
.eyebrow {
  font-size: 22rpx;
  color: $hm-muted;
}
.title {
  font-family: $hm-serif;
  font-size: 44rpx;
  color: $hm-ink;
}
.sub {
  font-size: 23rpx;
  line-height: 1.5;
  color: $hm-muted;
}
.all {
  flex-shrink: 0;
  padding: 10rpx 16rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 999rpx;
  font-size: 22rpx;
  color: $hm-primary-strong;
}
.state {
  padding: 80rpx 24rpx;
  text-align: center;
  color: $hm-muted;
  font-size: 25rpx;
  line-height: 1.7;
  background: $hm-surface;
  border: 1rpx solid $hm-rule;
  border-radius: 20rpx;
}
.state.error {
  color: #b3261e;
}
.list {
  display: flex;
  flex-direction: column;
  gap: 14rpx;
}
.notice {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
  padding: 24rpx;
  background: $hm-surface;
  border: 1rpx solid $hm-rule;
  border-radius: 18rpx;
}
.notice.unread {
  border-color: $hm-primary;
}
.row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.kind {
  padding: 4rpx 12rpx;
  border-radius: 999rpx;
  background: rgba(15, 118, 110, 0.1);
  color: $hm-primary-strong;
  font-size: 20rpx;
}
.time {
  font-size: 21rpx;
  color: $hm-muted;
}
.notice-title {
  font-size: 29rpx;
  color: $hm-ink;
  font-weight: 600;
}
.body {
  font-size: 24rpx;
  line-height: 1.6;
  color: $hm-muted;
}
.dot {
  position: absolute;
  right: 24rpx;
  bottom: 20rpx;
  font-size: 20rpx;
  color: #b3261e;
}
</style>
