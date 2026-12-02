<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
  type StudentLike,
} from "@/utils/student-filter";

interface Assignment {
  id: string;
  task_id: string;
  task_title: string;
  task_type: string;
  student_id?: string;
  student_name: string;
  status: string;
  submitted_at?: string;
  due_at?: string;
  submission?: { text: string; file_ids: string[]; is_late: boolean };
}

const items = ref<Assignment[]>([]);
const students = ref<StudentLike[]>([]);
const filterGroup = ref("");
const filterGrade = ref("");
const loading = ref(true);
const error = ref("");

const studentIndex = computed(() => {
  const map = new Map<string, StudentLike>();
  for (const s of students.value) map.set(s.id, s);
  return map;
});

const filteredItems = computed(() =>
  items.value.filter((item) => {
    const student = item.student_id ? studentIndex.value.get(item.student_id) : undefined;
    if (!student) return !filterGroup.value && !filterGrade.value;
    return filterStudents([student], filterGroup.value, filterGrade.value).length > 0;
  }),
);


function fmt(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  return `${d.getMonth() + 1}月${d.getDate()}日 ${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [reviewRes, studentRes] = await Promise.all([
      request<{ items: Assignment[] }>("/api/v1/reviews", "GET"),
      request<{ items: StudentLike[] }>("/api/v1/students?page=1&page_size=200", "GET"),
    ]);
    items.value = reviewRes.items;
    students.value = studentRes.items;
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

function open(a: Assignment): void {
  uni.navigateTo({ url: `/pkg-teacher/pages/task/index?id=${a.task_id}` });
}

onShow(load);
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="title">待批阅</text>
      <text class="sub">{{ filteredItems.length }} / {{ items.length }} 份</text>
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
    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="error" class="hint error" @tap="load">{{ error }}，点此重试</view>
    <view v-else-if="filteredItems.length === 0" class="empty">
      <text class="empty-title">{{ items.length === 0 ? "没有待批阅的作业" : "当前筛选没有待批阅" }}</text>
      <text class="empty-sub">{{ items.length === 0 ? "家长提交后会出现在这里。" : "换个分组或年级试试。" }}</text>
    </view>
    <view v-for="a in filteredItems" :key="a.id" class="card" @tap="open(a)">
      <view class="row">
        <text class="name">{{ a.student_name }}</text>
        <text v-if="a.submission?.is_late" class="late">逾期</text>
      </view>
      <text class="task">{{ a.task_title }}</text>
      <text v-if="a.submission?.text" class="text">{{ a.submission.text }}</text>
      <view class="foot">
        <text>提交 {{ fmt(a.submitted_at) }}</text>
        <text class="go">去批阅 ›</text>
      </view>
    </view>
  </view>
</template>

<style lang="scss">
@import "@/styles/tokens.scss";
.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx 60rpx; }
.head { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 20rpx; }
.title { font-size: 34rpx; font-weight: 700; }
.sub { color: $hm-muted; font-size: 24rpx; }
.filters { display: flex; flex-wrap: wrap; gap: 12rpx; margin-bottom: 14rpx; }
.chip { padding: 10rpx 20rpx; border: 1rpx solid $hm-rule; border-radius: 999rpx; font-size: 23rpx; color: $hm-muted; background: rgba(255, 255, 255, 0.32); }
.chip.on { color: #fff; background: $hm-primary-strong; border-color: $hm-primary-strong; }
.card { background: rgba(255, 255, 255, 0.38); border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 24rpx; margin-bottom: 18rpx; }
.row { display: flex; justify-content: space-between; }
.name { font-size: 29rpx; font-weight: 600; }
.late { color: $hm-danger; font-size: 22rpx; }
.task { display: block; color: $hm-primary; font-size: 25rpx; margin-top: 6rpx; }
.text { display: block; color: #475569; font-size: 24rpx; margin-top: 12rpx; line-height: 1.6; max-height: 96rpx; overflow: hidden; }
.foot { display: flex; justify-content: space-between; color: $hm-muted; font-size: 22rpx; margin-top: 16rpx; }
.go { color: $hm-primary; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; }
.hint.error { color: $hm-danger; }
.empty { background: rgba(255, 255, 255, 0.38); border: 1rpx solid $hm-rule; border-radius: 10rpx; padding: 60rpx 30rpx; text-align: center; }
.empty-title { display: block; font-size: 29rpx; font-weight: 600; }
.empty-sub { display: block; color: $hm-muted; font-size: 24rpx; margin-top: 10rpx; }
</style>
