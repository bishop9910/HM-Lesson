<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { useSessionStore } from "@/stores/session";

import HmRow from "@/components/HmRow.vue";
import HmTabs from "@/components/HmTabs.vue";
import { dayKey, type Lesson } from "@/utils/agenda";
import { teacherMenu } from "../../menu";

const tabs = ["工作台", "教学", "课表", "学员", "我的"];
const tab = ref(tabs[0]);
const session = useSessionStore();
const menu = computed(() => teacherMenu(tab.value, session));
const lessons = ref<(Lesson & { student_name: string })[]>([]);
const counts = ref<Record<string, number>>({});
const today = ref("");
const loading = ref(false);
const verified = ref(false);
const error = ref("");
const pending = [
  { key: "reviews", title: "作业待批阅", icon: "edit" },
  { key: "bookings", title: "预约待审核", icon: "calendar" },
  { key: "recording", title: "录播待反馈", icon: "read" },
];

function go(key: string) {
  uni.navigateTo({ url: "/pkg-teacher/pages/" + key + "/index" });
}

function openLesson(id: string) {
  uni.navigateTo({ url: "/pkg-teacher/pages/schedule/detail?id=" + encodeURIComponent(id) });
}

async function load() {
  if (loading.value) return;
  loading.value = true;
  error.value = "";
  verified.value = false;
  try {
    const ok = await session.refresh();
    if (!session.token || (ok && !session.isTeacher)) {
      session.clear();
      uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
      return;
    }
    if (!ok) {
      error.value = "无法确认教师身份";
      return;
    }
    verified.value = true;
    const now = new Date();
    const date = dayKey(now);
    today.value = `${now.getMonth() + 1}月${now.getDate()}日 周${"日一二三四五六"[now.getDay()]}`;
    counts.value = {};
    lessons.value = [];
    const results = await Promise.allSettled([
      request<{ summary: { submissions_pending: number; bookings_pending: number } }>("/api/v1/dashboard/summary", "GET")
        .then(({ summary }) => {
          counts.value.reviews = summary.submissions_pending;
          counts.value.bookings = summary.bookings_pending;
        }),
      request<{ items: typeof lessons.value }>(`/api/v1/schedules?from=${date}&to=${date}`, "GET")
        .then(res => { lessons.value = res.items.sort((a, b) => a.start_time.localeCompare(b.start_time)); }),
      request<{ total: number }>("/api/v1/recording-submissions?status=pending&page=1&page_size=1", "GET")
        .then(res => { counts.value.recording = res.total; }),
      request<{ count: number }>("/api/v1/staff/notifications/unread-count", "GET")
        .then(res => { counts.value.messages = res.count; }),
    ]);
    for (const result of results) {
      if (result.status !== "rejected") continue;
      if (result.reason instanceof ApiError && result.reason.status === 401) {
        session.clear();
        uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
        return;
      }
      error.value = "部分数据加载失败";
    }
  } finally {
    loading.value = false;
  }
}

onShow(load);

function logout() {
  session.clear();
  uni.reLaunch({ url: "/pages/home/index" });
}
</script>

<template>
  <view class="hm-root">
    <view v-if="error" class="hm-state hm-retry" @tap="load">{{ error }} · 重试</view>
    <view v-if="loading && !verified" class="hm-state">正在同步工作台…</view>
    <template v-if="verified">
      <view class="hm-head">
        <view class="hm-title">
          {{ tab === '我的' ? session.staffName : today }}
          <text class="hm-meta">{{ session.isOwner ? '负责人' : '助教' }} · {{ tab === '我的' ? today : session.staffName }}</text>
        </view>
        <view class="hm-link" @tap="go('messages')"><wd-icon name="notification" /> 消息 {{ counts.messages || "" }}</view>
      </view>
      <template v-if="tab === '工作台'">
        <view class="hm-section">待处理</view>
        <HmRow v-for="item in pending" :key="item.key" :icon="item.icon" :title="item.title"
          :value="counts[item.key] ?? '…'" @open="go(item.key)" />
        <view class="hm-section">今日排课</view>
        <view v-if="loading && !lessons.length" class="hm-state">正在加载…</view>
        <view v-else-if="!lessons.length && !error" class="hm-state">今天没有排课</view>
        <HmRow v-for="lesson in lessons" :key="lesson.id" :title="lesson.start_time + '  ' + lesson.course"
          :note="lesson.student_name" @open="openLesson(lesson.id)" />
        <view class="hm-actions">
          <button class="hm-secondary" @tap="go('schedule')">排课表</button>
          <button class="hm-primary" @tap="go('tasks')">任务与作业</button>
        </view>
      </template>
      <template v-else>
        <view class="hm-section">{{ tab }}</view>
        <HmRow v-for="item in menu" :key="item.key" :title="item.title" :icon="item.icon"
          :value="counts[item.key]" @open="go(item.key)" />
        <button v-if="tab === '我的'" class="hm-exit" @tap="logout">退出登录</button>
      </template>
    </template>
    <HmTabs :active="tab" :items="tabs" @change="tab = $event" />
  </view>
</template>
