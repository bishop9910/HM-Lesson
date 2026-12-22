<script setup lang="ts">
import { useSessionStore } from "@/stores/session";
import LessonHoursForm from "../../components/LessonHoursForm.vue";
import { formatHours, gradeName, type HoursAction } from "../../lesson-hours";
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
const action = ref<HoursAction | null>(null);
const ledgerLoading = ref(false);
const ledgerError = ref("");
let detailRequest = 0;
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
  const current = ++detailRequest;
  selected.value = account;
  action.value = null;
  ledger.value = [];
  ledgerLoading.value = true;
  ledgerError.value = "";
  try {
    const res = await request<{ account: LessonAccount; ledger: LedgerEntry[] }>(
      `/api/v1/lesson-accounts/${account.student_id}`,
      "GET",
    );
    if (current !== detailRequest) return;
    ledger.value = res.ledger ?? [];
    selected.value = res.account;
  } catch (e) {
    if (current === detailRequest) ledgerError.value = e instanceof ApiError ? e.message : "加载流水失败";
  } finally {
    if (current === detailRequest) ledgerLoading.value = false;
  }
}

function close(): void {
  if (saving.value) return;
  detailRequest++;
  selected.value = null;
  action.value = null;
  ledger.value = [];
}

const reversed = computed(() => ledger.value.filter(e => e.ref_type === "reversal").map(e => e.ref_id));

async function reverse(entry: LedgerEntry) {
  const account = selected.value;
  if (!account || saving.value || !session.isOwner) return;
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

async function saveHours(body: { hours: number; reason: string } | { delta_hours: number; reason: string }) {
  const account = selected.value;
  if (!account || !session.isOwner || saving.value || !action.value) return;
  const endpoint = "hours" in body ? "purchase" : "adjust";
  if (endpoint !== action.value) return;
  const label = endpoint === "purchase" ? "充值" : "调整";
  saving.value = true;
  try {
    await request(`/api/v1/lesson-accounts/${account.student_id}/${endpoint}`, "POST", body);
    uni.showToast({ title: "已" + label, icon: "success" });
    await open(account);
    await load();
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : label + "失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

function moreActions() {
  const target = selected.value;
  if (!target || saving.value || !session.isOwner) return;
  uni.showActionSheet({
    itemList: ["删除课时账户"],
    success: ({ tapIndex }) => {
      if (tapIndex === 0 && selected.value === target) void deleteAccount(target);
    },
  });
}

async function deleteAccount(target: LessonAccount): Promise<void> {
  if (saving.value || !session.isOwner) return;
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
  if (!confirmed || saving.value || selected.value !== target) return;
  saving.value = true;
  try {
    await request(`/api/v1/lesson-accounts/${target.student_id}`, "DELETE");
    uni.showToast({ title: "已删除", icon: "none" });
    selected.value = null;
    ledger.value = [];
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
    <view class="tabs">
      <view class="tab" :class="{ on: tab === 'hours' }" @tap="switchTab('hours')">课时账户</view>
      <view class="tab" :class="{ on: tab === 'recording' }" @tap="switchTab('recording')">录播服务</view>
    </view>

    <template v-if="tab === 'hours'">
      <view v-if="loading" class="hint">加载中…</view>
      <view v-else-if="error" class="hint error" @tap="load">{{ error }}，点此重试</view>
      <view v-else-if="!items.length" class="hint">暂无课时账户，请先在学员档案建档</view>
      <template v-else>
        <view class="account-meta">
          <text>共 {{ items.length }} 位学员</text>
          <text>剩余 ≤ {{ threshold }} 课时标红</text>
        </view>
        <view class="accounts">
          <view v-for="item in items" :key="item.student_id" class="account" hover-class="pressed" @tap="open(item)">
            <view class="identity">
              <view class="student">
                <text class="name">{{ item.student_name }}</text>
                <text class="grade">{{ gradeName(item.grade) }}</text>
              </view>
              <text class="meta">已购 {{ formatHours(item.purchased_hours) }} · 已用 {{ formatHours(item.used_hours) }}</text>
              <text v-if="item.valid_until" class="meta">有效期至 {{ item.valid_until }}</text>
            </view>
            <view class="remaining">
              <text class="number" :class="{ low: item.low_balance }">{{ formatHours(item.balance_hours) }}</text>
              <text class="meta">剩余课时</text>
            </view>
            <wd-icon name="arrow-right" size="16px" />
          </view>
        </view>
      </template>

      <view v-if="selected" class="mask" @tap="close">
        <view class="sheet account-sheet" @tap.stop>
          <view class="sheet-head">
            <view class="student">
              <text class="sheet-title">{{ selected.student_name }}</text>
              <text class="grade">{{ gradeName(selected.grade) }}</text>
            </view>
            <button v-if="session.isOwner && !action" class="tool" aria-label="更多操作" :disabled="saving || ledgerLoading" @tap="moreActions">
              <wd-icon name="ellipsis" size="22px" />
            </button>
            <button class="tool" aria-label="关闭" :disabled="saving" @tap="close"><wd-icon name="close" size="19px" /></button>
          </view>
          <LessonHoursForm v-if="action" :action="action" :balance="selected.balance_hours" :saving="saving"
            @confirm="saveHours" @cancel="action = null" />
          <template v-else>
            <view class="totals">
              <view class="metric">
                <text>剩余课时</text>
                <text class="number" :class="{ low: selected.low_balance }">{{ formatHours(selected.balance_hours) }}</text>
              </view>
              <view class="metric"><text>已购课时</text><text class="number">{{ formatHours(selected.purchased_hours) }}</text></view>
              <view class="metric"><text>已用课时</text><text class="number">{{ formatHours(selected.used_hours) }}</text></view>
            </view>
            <view class="history-title">最近流水</view>
            <view v-if="ledgerLoading" class="hint">正在加载流水…</view>
            <view v-else-if="ledgerError" class="hint error" @tap="open(selected)">{{ ledgerError }}，点此重试</view>
            <view v-else-if="!ledger.length" class="hint empty">
              <wd-icon name="time" size="24px" />
              <text>暂无课时流水</text>
            </view>
            <scroll-view v-else scroll-y class="history">
              <view v-for="entry in ledger" :key="entry.id" class="entry">
                <view class="row">
                  <text>{{ entry.ref_type === 'reversal' ? '冲正返还' : typeLabel[entry.type] || entry.type }}</text>
                  <text class="delta" :class="{ debit: entry.delta_hours < 0 }">{{ entry.delta_hours > 0 ? "+" : "" }}{{ formatHours(entry.delta_hours) }}</text>
                </view>
                <view class="row meta">
                  <text>{{ fmt(entry.occurred_at) }} · 余 {{ formatHours(entry.balance_after) }} 课时</text>
                  <template v-if="entry.type === 'consume' && session.isOwner">
                    <text v-if="reversed.includes(entry.id)">已冲正</text>
                    <text v-else class="undo" @tap="reverse(entry)">冲正</text>
                  </template>
                </view>
                <text v-if="entry.reason" class="meta">{{ entry.reason }}</text>
              </view>
            </scroll-view>
            <view v-if="session.isOwner" class="sheet-actions">
              <button class="adjust" :disabled="saving || ledgerLoading" @tap="action = 'adjust'">调整课时</button>
              <button class="purchase" :disabled="saving || ledgerLoading" @tap="action = 'purchase'">充值课时</button>
            </view>
          </template>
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

<style lang="scss" scoped>
@use "@/styles/tokens.scss" as *;

.page {
  min-height: 100vh;
  box-sizing: border-box;
  background: $hm-bg;
  padding: 0 $hm-inset calc(24px + env(safe-area-inset-bottom));
  font-size: $hm-body;
  color: $hm-ink;
  font-variant-numeric: tabular-nums;
}
.tabs {
  display: flex;
  margin: 0 (-$hm-inset) $hm-inset;
  background: $hm-surface;
  border-bottom: 1px solid $hm-rule;
}
.tab {
  flex: 1;
  text-align: center;
  position: relative;
  line-height: 46px;
  color: $hm-subtle;
}
.tab.on { color: $hm-primary-strong; font-weight: 600; }
.tab.on::after {
  content: "";
  position: absolute;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 36px;
  height: 3px;
  background: $hm-primary;
  border-radius: 2px;
}
.sub, .meta, .account-meta, .grade, .metric {
  font-size: $hm-caption;
  color: $hm-subtle;
  line-height: 1.5;
}
.account-meta, .row, .account, .sheet-head, .student, .sheet-actions, .totals {
  display: flex;
  align-items: center;
}
.account-meta, .row { justify-content: space-between; gap: 8px; }
.account-meta { margin: 0 2px 10px; }
.accounts { background: $hm-surface; border-radius: 8px; padding: 0 $hm-inset; }
.account { gap: 12px; padding: 14px 0; color: $hm-subtle; }
.account + .account, .entry + .entry { border-top: 1px solid $hm-rule; }
.pressed { background: $hm-bg; }
.identity, .student { min-width: 0; flex: 1; }
.student { gap: 8px; }
.name, .sheet-title { color: $hm-ink; font-weight: 600; overflow-wrap: anywhere; }
.grade {
  flex-shrink: 0;
  background: $hm-selected;
  color: $hm-primary-strong;
  padding: 1px 6px;
  border-radius: 4px;
}
.meta { margin-top: 4px; overflow-wrap: anywhere; }
text.meta { display: block; }
.remaining { text-align: right; }
.number { display: block; font-weight: 600; font-size: $hm-heading; line-height: 1.2; color: $hm-ink; }
.remaining .number, .metric:first-child .number { color: $hm-primary-strong; }
.remaining .low, .metric:first-child .low, .balance.low { color: $hm-danger; }
.balance { color: $hm-primary; flex-shrink: 0; }
.mask { position: fixed; inset: 0; background: rgba($hm-console, 0.4); z-index: 30; }
.sheet {
  position: absolute;
  bottom: 0;
  width: 100%;
  max-height: 90vh;
  overflow-y: auto;
  box-sizing: border-box;
  padding: $hm-inset $hm-inset calc($hm-inset + env(safe-area-inset-bottom));
  border-radius: $hm-inset $hm-inset 0 0;
  background: $hm-surface;
}
.account-sheet { padding: 6px 0 calc($hm-inset + env(safe-area-inset-bottom)); }
.sheet-head { justify-content: space-between; }
.account-sheet .sheet-head { padding: 4px 6px 10px $hm-inset; }
.sheet-title { font-size: $hm-heading; }
.tool {
  margin: 0;
  padding: 0;
  width: 44px;
  height: 44px;
  display: flex;
  justify-content: center;
  align-items: center;
  background: transparent;
  color: $hm-subtle;
}
.tool::after, .sheet-actions button::after { border: 0; }
.totals { padding: $hm-inset 0; background: $hm-bg; }
.metric { flex: 1; min-width: 0; text-align: center; overflow-wrap: anywhere; }
.metric + .metric { border-left: 1px solid $hm-rule; }
.metric .number { margin-top: 4px; }
.history-title { padding: $hm-inset $hm-inset 0; font-weight: 600; }
.history { max-height: 36vh; }
.entry { padding: 12px 0; margin: 0 $hm-inset; }
.delta { font-weight: 600; color: $hm-primary; }
.debit { color: $hm-ink; }
.undo { padding: 10px; margin: -10px; color: $hm-primary; }
.hint { color: $hm-subtle; text-align: center; padding: 32px 0; font-size: $hm-caption; }
.empty { display: flex; align-items: center; justify-content: center; flex-direction: column; gap: 8px; }
.error { color: $hm-danger; }
.sheet-actions { border-top: 1px solid $hm-rule; gap: 12px; padding: $hm-inset $hm-inset 0; }
.sheet-actions button { margin: 0; flex: 1; padding: 0; font-weight: 600; font-size: $hm-body; line-height: 46px; border-radius: 8px; }
.sheet-actions button[disabled] { opacity: 0.55; }
.purchase { background: $hm-primary-strong; color: $hm-surface; }
.adjust { background: $hm-selected; color: $hm-primary-strong; }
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
.btn { background: $hm-primary; color: $hm-surface; font-size: $hm-body; border-radius: 8px; }
.link { color: $hm-primary; font-size: 25rpx; }
.input { margin-top: 18rpx; height: 88rpx; line-height: 88rpx; background: $hm-paper-deep; border-radius: 12rpx; padding: 0 20rpx; font-size: 26rpx; box-sizing: border-box; }
</style>
