<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";

interface Slot {
  id: string;
  staff_name: string;
  start_at: string;
  end_at: string;
  status: string;
  note: string;
  booking_id: string;
  student_id?: string;
  student_name: string;
  grade?: string;
  guardian_name?: string;
  booking_status: string;
  attendance?: string;
  consumed_at?: string;
}

const slots = ref<Slot[]>([]);
const loading = ref(true);
const error = ref("");
const saving = ref(false);
const viewMode = ref<"list" | "week">("week");
const weekStart = ref(mondayOf(new Date()));
const selectedSlot = ref<Slot | null>(null);

const listSlots = computed(() => (viewMode.value === "list" ? slots.value : []));
const attendanceLabels: Record<string, string> = {
  present: "已到课",
  absent: "未到课",
  no_show: "未到课",
  late: "迟到",
};
const bookingStatusLabels: Record<string, string> = {
  pending: "待审核",
  approved: "已确认",
  rejected: "已驳回",
  cancelled: "已取消",
  completed: "已消课",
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

const today = new Date();
const startDate = ref(fmtDate(today));
const startTime = ref("19:00");
const endTime = ref("20:00");
const note = ref("");
const weekdays = ref<number[]>([]);
const weeks = ref(4);

const WEEKDAY_LABELS = ["一", "二", "三", "四", "五", "六", "日"];

const statusLabel = computed<Record<string, string>>(() => ({
  open: "可预约",
  locked: "已占用",
  completed: "已完成",
  cancelled: "已取消",
}));

function fmtDate(d: Date): string {
  const m = `${d.getMonth() + 1}`.padStart(2, "0");
  const day = `${d.getDate()}`.padStart(2, "0");
  return `${d.getFullYear()}-${m}-${day}`;
}

function mondayOf(d: Date): string {
  const copy = new Date(d.getFullYear(), d.getMonth(), d.getDate());
  const offset = (copy.getDay() + 6) % 7;
  copy.setDate(copy.getDate() - offset);
  return fmtDate(copy);
}

function addDays(date: string, days: number): Date {
  const d = new Date(`${date}T00:00:00+08:00`);
  d.setDate(d.getDate() + days);
  return d;
}

function shiftWeek(delta: number): void {
  weekStart.value = fmtDate(addDays(weekStart.value, delta * 7));
  void load();
}

interface WeekDay {
  date: string;
  label: string;
  slots: Slot[];
}

const weekDays = computed<WeekDay[]>(() => {
  const out: WeekDay[] = [];
  const labels = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
  for (let i = 0; i < 7; i += 1) {
    const d = addDays(weekStart.value, i);
    const date = fmtDate(d);
    out.push({
      date,
      label: `${labels[i]} ${d.getMonth() + 1}/${d.getDate()}`,
      slots: slots.value.filter((s) => fmtDate(new Date(s.start_at)) === date),
    });
  }
  return out;
});

function fmt(iso: string): string {
  const d = new Date(iso);
  return `${d.getMonth() + 1}月${d.getDate()}日 ${timeOf(iso)}`;
}

function timeOf(iso: string): string {
  const d = new Date(iso);
  return `${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
}

function isoOf(date: string, time: string): string {
  return new Date(`${date}T${time}:00+08:00`).toISOString();
}

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const params: string[] = [];
    if (viewMode.value === "week") {
      params.push(`from=${encodeURIComponent(`${weekStart.value}T00:00:00+08:00`)}`);
      params.push(`to=${encodeURIComponent(`${fmtDate(addDays(weekStart.value, 7))}T00:00:00+08:00`)}`);
    }
    const res = await request<{ items: Slot[] }>(`/api/v1/slots${params.length ? `?${params.join("&")}` : ""}`, "GET");
    slots.value = res.items;
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

function switchView(mode: "list" | "week"): void {
  viewMode.value = mode;
  void load();
}

function openSlot(slot: Slot): void {
  selectedSlot.value = slot;
}

function slotStateText(slot: Slot): string {
  if (slot.status === "completed") return "已消课";
  if (slot.booking_id) return bookingStatusLabels[slot.booking_status] || "已预约";
  return "未预约";
}

function slotStateClass(slot: Slot): string {
  if (slot.status === "completed") return "done";
  if (slot.booking_id) return "booked";
  return "open";
}

async function createSlot(): Promise<void> {
  saving.value = true;
  try {
    await request("/api/v1/slots", "POST", {
      start_at: isoOf(startDate.value, startTime.value),
      end_at: isoOf(startDate.value, endTime.value),
      note: note.value.trim(),
    });
    uni.showToast({ title: "已开放时段", icon: "success" });
    note.value = "";
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "创建失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function toggleWeekday(day: number): void {
  weekdays.value = weekdays.value.includes(day)
    ? weekdays.value.filter((item) => item !== day)
    : [...weekdays.value, day];
}

async function batchSlots(): Promise<void> {
  if (weekdays.value.length === 0) {
    uni.showToast({ title: "请先选择星期", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    const res = await request<{ created: number }>("/api/v1/slots/batch", "POST", {
      start_at: isoOf(startDate.value, startTime.value),
      end_at: isoOf(startDate.value, endTime.value),
      weekdays: weekdays.value,
      weeks: weeks.value,
    });
    uni.showToast({ title: `生成了 ${res.created} 个时段`, icon: "success" });
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "批量开放失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function cancelSlot(slot: Slot): Promise<void> {
  const res = await uni.showModal({ title: "取消时段", content: `取消 ${fmt(slot.start_at)} 的时段？`, confirmText: "取消时段" });
  if (!res.confirm) return;
  try {
    await request(`/api/v1/slots/${slot.id}`, "DELETE");
    uni.showToast({ title: "已取消", icon: "success" });
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "取消失败", icon: "none" });
  }
}

function onDate(e: { detail: { value: string } }): void {
  startDate.value = e.detail.value;
}
function onStartTime(e: { detail: { value: string } }): void {
  startTime.value = e.detail.value;
}
function onEndTime(e: { detail: { value: string } }): void {
  endTime.value = e.detail.value;
}

async function approveBooking(): Promise<void> {
  const slot = selectedSlot.value;
  if (!slot?.booking_id) return;
  saving.value = true;
  try {
    await request(`/api/v1/bookings/${slot.booking_id}/approve`, "POST", {});
    uni.showToast({ title: "已通过预约", icon: "success" });
    selectedSlot.value = null;
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "操作失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function rejectBooking(): Promise<void> {
  const slot = selectedSlot.value;
  if (!slot?.booking_id) return;
  const res = await uni.showModal({
    title: "驳回预约",
    editable: true,
    placeholderText: "填写驳回理由（家长可见）",
    confirmText: "驳回",
  });
  if (!res.confirm) return;
  const reason = (res.content ?? "").trim();
  if (!reason) {
    uni.showToast({ title: "请填写理由", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/bookings/${slot.booking_id}/reject`, "POST", { reason });
    uni.showToast({ title: "已驳回", icon: "success" });
    selectedSlot.value = null;
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "操作失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

onShow(load);
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="title">可预约时段</text>
      <view class="seg">
        <text :class="{ on: viewMode === 'week' }" @tap="switchView('week')">周视图</text>
        <text :class="{ on: viewMode === 'list' }" @tap="switchView('list')">列表</text>
      </view>
    </view>

    <view v-if="viewMode === 'week'" class="week-nav">
      <text class="link" @tap="shiftWeek(-1)">‹ 上周</text>
      <text class="week-range">{{ weekStart }} 起</text>
      <text class="link" @tap="shiftWeek(1)">下周 ›</text>
    </view>

    <view class="card">
      <text class="card-title">开放新时段</text>
      <view class="form-row">
        <text class="label">日期</text>
        <picker mode="date" :value="startDate" @change="onDate">
          <text class="value">{{ startDate }}</text>
        </picker>
      </view>
      <view class="form-row">
        <text class="label">开始</text>
        <picker mode="time" :value="startTime" @change="onStartTime">
          <text class="value">{{ startTime }}</text>
        </picker>
        <text class="label tight">结束</text>
        <picker mode="time" :value="endTime" @change="onEndTime">
          <text class="value">{{ endTime }}</text>
        </picker>
      </view>
      <input v-model="note" class="input" placeholder="备注（可选，如：冲刺电磁感应）" />
      <button class="btn" :loading="saving" @tap="createSlot">开放单个时段</button>

      <view class="divider" />
      <text class="card-title">按周批量开放</text>
      <view class="chips">
        <text
          v-for="(label, index) in WEEKDAY_LABELS"
          :key="label"
          class="chip"
          :class="{ active: weekdays.includes(index + 1) }"
          @tap="toggleWeekday(index + 1)"
        >
          周{{ label }}
        </text>
      </view>
      <view class="form-row">
        <text class="label">连续</text>
        <input v-model.number="weeks" class="input inline" type="number" />
        <text class="label tight">周</text>
      </view>
      <button class="btn ghost" :loading="saving" @tap="batchSlots">按周生成</button>
    </view>

    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="error" class="hint error" @tap="load">{{ error }}，点此重试</view>

    <view v-else-if="viewMode === 'week'" class="week">
      <view v-for="day in weekDays" :key="day.date" class="day">
        <text class="day-label">{{ day.label }}</text>
        <text v-if="!day.slots.length" class="day-empty">无时段</text>
        <view
          v-for="slot in day.slots"
          :key="slot.id"
          class="slot-mini"
          :class="slotStateClass(slot)"
          @tap="openSlot(slot)"
        >
          <view class="mini-top">
            <text class="mini-time">{{ timeOf(slot.start_at) }}–{{ timeOf(slot.end_at) }}</text>
            <text class="mini-state">{{ slotStateText(slot) }}</text>
          </view>
          <text v-if="slot.student_name" class="mini-stu">{{ slot.student_name }}</text>
          <text v-else class="mini-empty">暂无人预约</text>
        </view>
      </view>
    </view>

    <view v-else-if="slots.length === 0" class="hint">还没有开放时段，家长暂时无法预约。</view>
    <view v-for="slot in listSlots" :key="slot.id" class="slot" @tap="openSlot(slot)">
      <view class="row">
        <text class="when">{{ fmt(slot.start_at) }}</text>
        <text class="badge" :class="slot.status">{{ statusLabel[slot.status] ?? slot.status }}</text>
      </view>
      <text v-if="slot.note" class="note">{{ slot.note }}</text>
      <view class="row foot">
        <text class="who">{{ slot.student_name ? `${slot.student_name} 已预约` : "暂无人预约" }}</text>
        <text v-if="slot.status === 'open'" class="link danger" @tap.stop="cancelSlot(slot)">取消时段</text>
      </view>
    </view>

    <view v-if="selectedSlot" class="mask" @tap.self="selectedSlot = null">
      <view class="sheet" @tap.stop>
        <view class="sheet-head">
          <text class="sheet-title">{{ fmt(selectedSlot.start_at) }}</text>
          <text class="link" @tap="selectedSlot = null">关闭</text>
        </view>
        <view class="detail-row"><text class="label">状态</text><text>{{ statusLabel[selectedSlot.status] ?? selectedSlot.status }}</text></view>
        <view class="detail-row"><text class="label">预约</text><text>{{ slotStateText(selectedSlot) }}</text></view>
        <view v-if="selectedSlot.student_name" class="detail-row"><text class="label">学员</text><text>{{ selectedSlot.student_name }}</text></view>
        <view v-if="selectedSlot.grade" class="detail-row"><text class="label">年级</text><text>{{ gradeLabels[selectedSlot.grade] || selectedSlot.grade }}</text></view>
        <view v-if="selectedSlot.guardian_name" class="detail-row"><text class="label">家长</text><text>{{ selectedSlot.guardian_name }}</text></view>
        <view v-if="selectedSlot.attendance" class="detail-row"><text class="label">出勤</text><text>{{ attendanceLabels[selectedSlot.attendance] || selectedSlot.attendance }}</text></view>
        <view v-if="selectedSlot.consumed_at" class="detail-row"><text class="label">消课</text><text>{{ fmt(selectedSlot.consumed_at) }}</text></view>
        <view v-if="selectedSlot.note" class="detail-row"><text class="label">备注</text><text>{{ selectedSlot.note }}</text></view>
        <view v-if="selectedSlot.booking_status === 'pending'" class="detail-actions">
          <button class="btn" :loading="saving" @tap="approveBooking">通过预约</button>
          <button class="btn ghost danger" :loading="saving" @tap="rejectBooking">驳回</button>
        </view>
        <button
          v-if="selectedSlot.status === 'open'"
          class="btn ghost"
          @tap="cancelSlot(selectedSlot); selectedSlot = null"
        >取消该时段</button>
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
.card { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: $hm-radius; padding: 24rpx; margin-bottom: 20rpx; }
.card-title { font-size: 27rpx; font-weight: 600; }
.form-row { display: flex; align-items: center; margin-top: 18rpx; }
.label { color: $hm-muted; font-size: 25rpx; width: 96rpx; }
.label.tight { width: auto; margin: 0 12rpx; }
.value { font-size: 27rpx; padding: 12rpx 20rpx; background: $hm-paper-deep; border-radius: 12rpx; }
.input { margin-top: 18rpx; height: 88rpx; line-height: 88rpx; background: $hm-paper-deep; border-radius: 12rpx; padding: 0 20rpx; font-size: 26rpx; box-sizing: border-box; }
.input.inline { width: 120rpx; margin-top: 0; text-align: center; }
.btn { margin-top: 22rpx; background: $hm-primary; color: #fff; font-size: 27rpx; border-radius: 12rpx; }
.btn.ghost { background: transparent; color: $hm-primary; border: 1rpx solid $hm-primary; }
.divider { height: 1rpx; background: $hm-rule; margin: 28rpx 0 20rpx; }
.chips { display: flex; flex-wrap: wrap; margin-top: 14rpx; }
.chip { font-size: 24rpx; padding: 10rpx 22rpx; border-radius: 999rpx; border: 1rpx solid $hm-rule; margin: 0 12rpx 12rpx 0; color: $hm-muted; }
.chip.active { background: $hm-primary; border-color: $hm-primary; color: #fff; }
.slot { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: $hm-radius; padding: 22rpx; margin-bottom: 16rpx; }
.row { display: flex; justify-content: space-between; align-items: center; }
.when { font-size: 28rpx; font-weight: 600; }
.badge { font-size: 22rpx; color: $hm-muted; }
.badge.open { color: $hm-primary; }
.badge.locked { color: $hm-accent; }
.note { display: block; color: $hm-muted; font-size: 24rpx; margin-top: 8rpx; }
.foot { margin-top: 12rpx; }
.who { color: $hm-muted; font-size: 23rpx; }
.link { color: $hm-danger; font-size: 24rpx; }
.link.danger { color: $hm-danger; }
.seg { display: flex; border: 1rpx solid $hm-rule; border-radius: 999rpx; overflow: hidden; }
.seg text { font-size: 23rpx; padding: 8rpx 20rpx; color: $hm-muted; }
.seg text.on { background: $hm-primary; color: #fff; }
.week-nav { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16rpx; }
.week-range { font-size: 24rpx; color: $hm-muted; }
.day { margin-bottom: 22rpx; }
.day-label { display: block; font-size: 25rpx; font-weight: 600; color: $hm-ink; margin-bottom: 10rpx; }
.day-empty { display: block; font-size: 23rpx; color: $hm-muted; padding: 12rpx 0; }
.slot-mini { border: 1rpx solid $hm-rule; border-left: 6rpx solid $hm-primary; border-radius: 10rpx; padding: 14rpx 18rpx; margin-bottom: 10rpx; background: $hm-surface; }
.slot-mini.booked { border-left-color: #f59e0b; background: #fffbeb; }
.slot-mini.done { border-left-color: #94a3b8; background: #f8fafc; }
.mini-top { display: flex; justify-content: space-between; align-items: center; }
.mini-time { font-size: 26rpx; font-weight: 600; color: $hm-ink; }
.mini-state { font-size: 21rpx; color: $hm-muted; }
.mini-stu { display: block; font-size: 23rpx; color: $hm-primary-strong; margin-top: 6rpx; }
.mini-empty { display: block; font-size: 22rpx; color: $hm-muted; margin-top: 6rpx; }
.mask { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45); display: flex; align-items: flex-end; z-index: 30; }
.sheet { width: 100%; background: $hm-surface; border-radius: 28rpx 28rpx 0 0; padding: 30rpx 24rpx calc(30rpx + env(safe-area-inset-bottom)); box-sizing: border-box; }
.sheet-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20rpx; }
.sheet-title { font-family: $hm-serif; font-size: 30rpx; font-weight: 700; color: $hm-ink; }
.detail-row { display: flex; gap: 20rpx; padding: 12rpx 0; font-size: 26rpx; border-bottom: 1rpx solid $hm-rule; }
.detail-row .label { width: 96rpx; color: $hm-muted; }
.detail-actions { display: flex; gap: 16rpx; margin-top: 22rpx; }
.detail-actions .btn { flex: 1; margin-top: 0; }
.btn.ghost.danger { background: transparent; color: $hm-danger; border-color: $hm-danger; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; font-size: 25rpx; }
.hint.error { color: $hm-danger; }
</style>
