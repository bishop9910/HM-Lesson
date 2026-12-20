<script setup lang="ts">
import { useSessionStore } from "@/stores/session";
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
} from "@/utils/student-filter";

interface LessonAccount {
  student_id: string;
  student_name: string;
  grade: string;
  purchased_hours: number;
  used_hours: number;
  balance_hours: number;
  status: string;
  low_balance: boolean;
  valid_until?: string;
}

interface LedgerEntry {
  ref_id: string;
  ref_type: string;
  id: string;
  type: string;
  delta_hours: number;
  balance_after: number;
  reason: string;
  operator_name: string;
  occurred_at: string;
}

interface RecordingService {
  id: string;
  student_id: string;
  student_name: string;
  name: string;
  start_at: string;
  end_at: string;
  note: string;
  status: string;
  remaining_days: number;
}

interface StudentOption {
  id: string;
  name: string;
  grade: string;
  group_code?: string;
}

const tab = ref<"hours" | "recording">("hours");
const services = ref<RecordingService[]>([]);
const serviceLoading = ref(false);
const students = ref<StudentOption[]>([]);
const pickGroup = ref("");
const pickGrade = ref("");
const filteredStudents = computed(() => filterStudents(students.value, pickGroup.value, pickGrade.value));
const showCreate = ref(false);
const form = ref({ student_id: "", name: "录播课服务", start: "", end: "", note: "" });

const serviceStatusLabel: Record<string, string> = {
  upcoming: "未开始",
  active: "服务中",
  ended: "已结束",
};

const items = ref<LessonAccount[]>([]);
const loading = ref(true);
const error = ref("");
const threshold = ref(2);
const session = useSessionStore();
const selected = ref<LessonAccount | null>(null);
const ledger = ref<LedgerEntry[]>([]);
const hours = ref("");
const reason = ref("");
const saving = ref(false);

const typeLabel: Record<string, string> = {
  purchase: "充值",
  consume: "消课",
  adjust: "调整",
  refund: "退课",
};

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const res = await request<{ items: LessonAccount[]; threshold: number }>("/api/v1/lesson-accounts", "GET");
    items.value = res.items;
    threshold.value = res.threshold;
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "加载失败";
  } finally {
    loading.value = false;
  }
}

async function open(account: LessonAccount): Promise<void> {
  selected.value = account;
  hours.value = "";
  reason.value = "";
  ledger.value = [];
  try {
    const res = await request<{ account: LessonAccount; ledger: LedgerEntry[] }>(
      `/api/v1/lesson-accounts/${account.student_id}`,
      "GET",
    );
    ledger.value = res.ledger;
    selected.value = res.account;
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "加载流水失败", icon: "none" });
  }
}

function close(): void {
  selected.value = null;
  ledger.value = [];
}

const reversed = computed(() => ledger.value.filter(e => e.ref_type === "reversal").map(e => e.ref_id));

async function reverse(entry: LedgerEntry) {
  const account = selected.value;
  if (!account || saving.value || !session.isOwner || session.isSystem) return;
  saving.value = true;
  try {
    const result = await uni.showModal({
      title: "冲正本次消课",
      content: `${account.student_name} · 返还 ${-entry.delta_hours} 课时`,
      editable: true, placeholderText: "填写冲正原因", confirmText: "确认冲正",
    });
    if (!result.confirm) return;
    const reason = result.content?.trim();
    if (!reason) {
      uni.showToast({ title: "请填写冲正原因", icon: "none" });
      return;
    }
    await request(`/api/v1/lesson-accounts/${account.student_id}/entries/${entry.id}/reverse`, "POST", { reason });
    await open(account);
    await load();
    uni.showToast({ title: "已冲正" });
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "冲正失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function purchase(): Promise<void> {
  if (!selected.value) return;
  const value = Number(hours.value);
  if (!Number.isFinite(value) || value <= 0) {
    uni.showToast({ title: "请填写充值课时", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/lesson-accounts/${selected.value.student_id}/purchase`, "POST", {
      hours: value,
      reason: reason.value.trim(),
    });
    uni.showToast({ title: "已充值", icon: "success" });
    await load();
    if (selected.value) {
      const target = items.value.find((item) => item.student_id === selected.value?.student_id);
      if (target) await open(target);
    }
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "充值失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function adjust(): Promise<void> {
  if (!selected.value) return;
  const value = Number(hours.value);
  if (!Number.isFinite(value) || value === 0) {
    uni.showToast({ title: "调整课时不能为 0", icon: "none" });
    return;
  }
  if (!reason.value.trim()) {
    uni.showToast({ title: "调整必须填写原因", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/lesson-accounts/${selected.value.student_id}/adjust`, "POST", {
      delta_hours: value,
      reason: reason.value.trim(),
    });
    uni.showToast({ title: "已调整", icon: "success" });
    await load();
    if (selected.value) {
      const target = items.value.find((item) => item.student_id === selected.value?.student_id);
      if (target) await open(target);
    }
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "调整失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function deleteAccount(): Promise<void> {
  if (!selected.value) return;
  const target = selected.value;
  const confirmed = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: "删除课时账户",
      content: `删除 ${target.student_name} 的课时账户会同时清除全部充值/消课流水，且无法恢复。`,
      confirmText: "删除",
      confirmColor: "#b3261e",
      success: (res) => resolve(res.confirm),
      fail: () => resolve(false),
    });
  });
  if (!confirmed) return;
  saving.value = true;
  try {
    await request(`/api/v1/lesson-accounts/${target.student_id}`, "DELETE");
    uni.showToast({ title: "已删除", icon: "none" });
    close();
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "删除失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function fmt(iso: string): string {
  const d = new Date(iso);
  return `${d.getMonth() + 1}月${d.getDate()}日 ${`${d.getHours()}`.padStart(2, "0")}:${`${d.getMinutes()}`.padStart(2, "0")}`;
}

function dateOnly(iso: string): string {
  const d = new Date(iso);
  const m = `${d.getMonth() + 1}`.padStart(2, "0");
  const day = `${d.getDate()}`.padStart(2, "0");
  return `${d.getFullYear()}-${m}-${day}`;
}

async function loadServices(): Promise<void> {
  serviceLoading.value = true;
  try {
    const res = await request<{ items: RecordingService[] }>("/api/v1/recording-services", "GET");
    services.value = res.items;
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "加载录播服务失败", icon: "none" });
  } finally {
    serviceLoading.value = false;
  }
}

function switchTab(next: "hours" | "recording"): void {
  tab.value = next;
  if (next === "recording" && services.value.length === 0) void loadServices();
}

async function openCreate(): Promise<void> {
  if (students.value.length === 0) {
    try {
      const res = await request<{ items: StudentOption[] }>("/api/v1/students?page=1&page_size=200&status=active", "GET");
      students.value = res.items;
    } catch {
      students.value = [];
    }
  }
  showCreate.value = true;
}

function studentName(id: string): string {
  return students.value.find((s) => s.id === id)?.name ?? id;
}

async function createService(): Promise<void> {
  if (!form.value.student_id || !form.value.start || !form.value.end) {
    uni.showToast({ title: "请选择学员与起止日期", icon: "none" });
    return;
  }
  saving.value = true;
  try {
    await request(`/api/v1/students/${form.value.student_id}/recording-services`, "POST", {
      name: form.value.name.trim() || "录播课服务",
      start_at: new Date(`${form.value.start}T00:00:00+08:00`).toISOString(),
      end_at: new Date(`${form.value.end}T23:59:59+08:00`).toISOString(),
      note: form.value.note.trim(),
    });
    uni.showToast({ title: "已登记", icon: "success" });
    showCreate.value = false;
    form.value = { student_id: "", name: "录播课服务", start: "", end: "", note: "" };
    await loadServices();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "登记失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

async function removeService(item: RecordingService): Promise<void> {
  const res = await uni.showModal({ title: "删除服务期", content: `删除 ${item.student_name} 的「${item.name}」？`, confirmText: "删除" });
  if (!res.confirm) return;
  try {
    await request(`/api/v1/students/${item.student_id}/recording-services/${item.id}`, "DELETE");
    uni.showToast({ title: "已删除", icon: "success" });
    await loadServices();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "删除失败", icon: "none" });
  }
}

onShow(() => {
  if (tab.value === "hours") void load();
  else void loadServices();
});
</script>

<template>
  <view class="page">
    <view class="head">
      <text class="title">课时台账</text>
      <text class="sub">余额 ≤ {{ threshold }} 标红</text>
    </view>

    <view class="tabs">
      <text class="tab" :class="{ on: tab === 'hours' }" @tap="switchTab('hours')">按课时</text>
      <text class="tab" :class="{ on: tab === 'recording' }" @tap="switchTab('recording')">录播服务</text>
    </view>

    <template v-if="tab === 'hours'">
    <view v-if="loading" class="hint">加载中…</view>
    <view v-else-if="error" class="hint error" @tap="load">{{ error }}，点此重试</view>
    <view v-else-if="items.length === 0" class="hint">还没有学员，先在学员档案里建档。</view>

    <view v-for="item in items" :key="item.student_id" class="card" @tap="open(item)">
      <view class="row">
        <text class="name">{{ item.student_name }}</text>
        <text class="balance" :class="{ low: item.low_balance }">{{ item.balance_hours.toFixed(2) }} 课时</text>
      </view>
      <text class="meta">{{ item.grade || "未填年级" }} · 已购 {{ item.purchased_hours.toFixed(2) }} · 已用 {{ item.used_hours.toFixed(2) }}</text>
      <text v-if="item.valid_until" class="meta">有效期至 {{ item.valid_until }}</text>
    </view>

    <view v-if="selected" class="sheet">
      <view class="sheet-head">
        <text class="sheet-title">{{ selected.student_name }} · {{ selected.balance_hours.toFixed(2) }} 课时</text>
        <text class="link" @tap="close">关闭</text>
      </view>
      <template v-if="session.isOwner">
        <input v-model="hours" class="input" type="digit" placeholder="课时数（调整可填负数，如 -1）" />
        <input v-model="reason" class="input" placeholder="原因（充值与调整都建议填写）" />
        <view class="sheet-actions">
          <button class="btn" :loading="saving" @tap="purchase">充值</button>
          <button class="btn ghost" :loading="saving" @tap="adjust">调整</button>
        </view>
        <button class="btn danger" :loading="saving" @tap="deleteAccount">删除课时账户</button>
      </template>

      <text class="card-title">最近流水</text>
      <view v-if="ledger.length === 0" class="hint small">还没有流水</view>
      <view v-for="entry in ledger" :key="entry.id" class="ledger-row">
        <text class="ledger-type">{{ entry.ref_type === 'reversal' ? '冲正返还' : typeLabel[entry.type] ?? entry.type }}</text>
        <text class="ledger-delta" :class="{ minus: entry.delta_hours < 0 }">
          {{ entry.delta_hours > 0 ? "+" : "" }}{{ entry.delta_hours.toFixed(2) }}
        </text>
        <text class="ledger-meta">{{ fmt(entry.occurred_at) }} · 余 {{ entry.balance_after.toFixed(2) }}</text>
        <template v-if="entry.type === 'consume' && session.isOwner && !session.isSystem">
          <text v-if="reversed.includes(entry.id)" class="hm-meta">已冲正</text>
          <text v-else class="hm-link" @tap="reverse(entry)">冲正</text>
        </template>
        <text v-if="entry.reason" class="ledger-reason">{{ entry.reason }}</text>
      </view>
    </view>
    </template>

    <template v-else>
      <view class="head-row">
        <text class="sub">手工登记服务期；剩余天数按到期日计算</text>
        <button v-if="session.isOwner" class="btn small" @tap="openCreate">登记服务期</button>
      </view>
      <view v-if="serviceLoading" class="hint">加载中…</view>
      <view v-else-if="services.length === 0" class="hint">暂无录播服务期</view>
      <view v-for="item in services" :key="item.id" class="card">
        <view class="row">
          <text class="name">{{ item.student_name }}</text>
          <text class="balance" :class="{ low: item.status === 'active' && item.remaining_days <= 7 }">
            {{ item.status === "ended" ? "已结束" : `剩余 ${item.remaining_days} 天` }}
          </text>
        </view>
        <text class="meta">{{ item.name }} · {{ dateOnly(item.start_at) }} 至 {{ dateOnly(item.end_at) }}</text>
        <view class="row foot-row">
          <text class="badge" :class="item.status">{{ serviceStatusLabel[item.status] || item.status }}</text>
          <text v-if="session.isOwner" class="link danger" @tap="removeService(item)">删除</text>
        </view>
        <text v-if="item.note" class="meta">{{ item.note }}</text>
      </view>
    </template>

    <view v-if="showCreate" class="mask" @tap.self="showCreate = false">
      <view class="sheet" @tap.stop>
        <view class="sheet-head">
          <text class="sheet-title">登记录播服务期</text>
          <text class="link" @tap="showCreate = false">关闭</text>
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
        <picker :range="filteredStudents" range-key="name" @change="form.student_id = filteredStudents[Number($event.detail.value)]?.id || ''">
          <view class="picker">{{ form.student_id ? studentName(form.student_id) : "选择学员" }}</view>
        </picker>
        <input v-model="form.name" class="input" placeholder="服务名称，如：秋季录播课" />
        <view class="date-row">
          <picker mode="date" :value="form.start" @change="form.start = $event.detail.value">
            <view class="picker">{{ form.start || "开始日期" }}</view>
          </picker>
          <picker mode="date" :value="form.end" @change="form.end = $event.detail.value">
            <view class="picker">{{ form.end || "结束日期" }}</view>
          </picker>
        </view>
        <input v-model="form.note" class="input" placeholder="备注（可选）" />
        <button class="btn" :loading="saving" @tap="createService">保存</button>
      </view>
    </view>
  </view>
</template>

<style lang="scss">
@import "@/styles/tokens.scss";
.page { min-height: 100vh; background: $hm-bg; padding: 24rpx 24rpx 60rpx; }
.head { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 20rpx; }
.title { font-size: 34rpx; font-weight: 700; }
.sub { color: $hm-muted; font-size: 23rpx; }
.tabs { display: flex; gap: 8rpx; margin-bottom: 20rpx; border-bottom: 1rpx solid $hm-rule; }
.tab { padding: 14rpx 26rpx; font-size: 26rpx; color: $hm-muted; border-bottom: 3rpx solid transparent; }
.tab.on { color: $hm-primary-strong; border-bottom-color: $hm-primary; font-weight: 600; }
.head-row { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16rpx; }
.btn.small { margin: 0; padding: 0 20rpx; height: 60rpx; line-height: 60rpx; font-size: 23rpx; }
.picker { background: $hm-paper-deep; border-radius: 12rpx; padding: 22rpx 20rpx; font-size: 25rpx; text-align: center; margin-top: 16rpx; }
.filter-chips { display: flex; flex-wrap: wrap; margin-top: 16rpx; }
.fchip { margin: 0 10rpx 10rpx 0; padding: 8rpx 18rpx; border-radius: 999rpx; border: 1rpx solid $hm-rule; background: $hm-surface; font-size: 22rpx; color: $hm-muted; }
.fchip.on { background: $hm-primary-strong; border-color: $hm-primary-strong; color: #fff; }
.date-row { display: flex; gap: 16rpx; }
.date-row picker { flex: 1; }
.foot-row { margin-top: 12rpx; }
.badge { font-size: 21rpx; color: $hm-muted; }
.badge.active { color: $hm-primary; }
.badge.upcoming { color: #b45309; }
.link.danger { color: $hm-danger; }
.card { background: $hm-surface; border: 1rpx solid $hm-rule; border-radius: $hm-radius; padding: 24rpx; margin-bottom: 16rpx; }
.row { display: flex; justify-content: space-between; align-items: center; }
.name { font-size: 29rpx; font-weight: 600; }
.balance { font-size: 26rpx; color: $hm-primary; }
.balance.low { color: $hm-danger; }
.meta { display: block; color: $hm-muted; font-size: 23rpx; margin-top: 6rpx; }
.sheet { position: fixed; left: 0; right: 0; bottom: 0; background: $hm-surface; border-top: 1rpx solid $hm-rule; border-radius: $hm-radius $hm-radius 0 0; padding: 26rpx 26rpx 40rpx; max-height: 86vh; overflow-y: auto; z-index: 31; }
.mask { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45); z-index: 30; }
.mask .sheet { border-top: none; }
.sheet-head { display: flex; justify-content: space-between; align-items: center; }
.sheet-title { font-size: 28rpx; font-weight: 600; }
.link { color: $hm-primary; font-size: 25rpx; }
.input { margin-top: 18rpx; height: 88rpx; line-height: 88rpx; background: $hm-paper-deep; border-radius: 12rpx; padding: 0 20rpx; font-size: 26rpx; box-sizing: border-box; }
.sheet-actions { display: flex; margin-top: 22rpx; }
.btn { background: $hm-primary; color: #fff; font-size: 26rpx; border-radius: 12rpx; margin-right: 16rpx; padding: 0 32rpx; }
.btn.ghost { background: transparent; color: $hm-primary; border: 1rpx solid $hm-primary; }
.btn.danger { width: 100%; margin: 12rpx 0 0; background: rgba(179, 38, 30, 0.06); color: $hm-danger; border: 1rpx solid rgba(179, 38, 30, 0.35); }
.card-title { display: block; font-size: 26rpx; font-weight: 600; margin-top: 30rpx; }
.ledger-row { border-top: 1rpx solid $hm-rule; padding: 16rpx 0; display: flex; flex-wrap: wrap; align-items: baseline; }
.ledger-type { font-size: 24rpx; width: 90rpx; }
.ledger-delta { font-size: 26rpx; color: $hm-primary; width: 110rpx; }
.ledger-delta.minus { color: $hm-danger; }
.ledger-meta { color: $hm-muted; font-size: 22rpx; }
.ledger-reason { width: 100%; color: #475569; font-size: 23rpx; margin-top: 6rpx; }
.hint { color: $hm-muted; text-align: center; padding: 40rpx 0; font-size: 25rpx; }
.hint.small { padding: 16rpx 0; font-size: 23rpx; }
.hint.error { color: $hm-danger; }
</style>
