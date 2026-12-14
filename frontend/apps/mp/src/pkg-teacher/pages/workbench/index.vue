<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ApiError, request } from "@/utils/request";
import { useSessionStore } from "@/stores/session";

interface Summary {
  students_total: number;
  submissions_pending: number;
  bookings_pending: number;
  low_balance_students: number;
  staff_total: number;
}

interface GroupCount {
  code: string;
  name: string;
  count: number;
}

interface Board {
  groups: GroupCount[];
  delivery: {
    tasks: number;
    assignments: number;
    submissions: number;
    overdue: number;
    pending_review: number;
    submit_rate: number;
  };
  todo: {
    follow_ups_due: number;
    overdue_approved: number;
    unconfirmed: number;
    low_balance: number;
  };
  from: string;
  to: string;
  generated_at: string;
}

type ActionKey =
  | "tasks"
  | "reviews"
  | "slots"
  | "bookings"
  | "lessons"
  | "students"
  | "guardians"
  | "import"
  | "staff"
  | "materials"
  | "recording"
  | "archive"
  | "schedule"
  | "classes"
  | "notices"
  | "messages"
  | "board"
  | "password"
  | "system";

interface ActionItem {
  key: ActionKey;
  title: string;
  desc: string;
  icon: string;
  primary?: boolean;
  ownerOnly?: boolean;
  systemOnly?: boolean;
  badge?: number;
}

const session = useSessionStore();
const summary = ref<Summary | null>(null);
const board = ref<Board | null>(null);
const weekBars = ref<{ label: string; date: string; count: number }[]>([]);
const loading = ref(false);
const errorText = ref("");
const unread = ref(0);

const roleLabel = computed(() =>
  session.role === "owner" ? "负责人" : session.role === "assistant" ? "助教" : "老师",
);

const today = computed(() => {
  const d = new Date();
  const weeks = ["周日", "周一", "周二", "周三", "周四", "周五", "周六"];
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${weeks[d.getDay()]}`;
});

const greeting = computed(() => {
  const h = new Date().getHours();
  if (h < 6) return "夜深了";
  if (h < 12) return "上午好";
  if (h < 14) return "中午好";
  if (h < 18) return "下午好";
  return "晚上好";
});

const syncLabel = computed(() => {
  if (!board.value?.generated_at) return "—";
  const d = new Date(board.value.generated_at);
  if (Number.isNaN(d.getTime())) return "刚刚";
  return `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
});

interface Kpi {
  key: ActionKey;
  label: string;
  value: number | string;
  note: string;
  tone: "ink" | "gold" | "teal" | "red";
}

const kpis = computed<Kpi[]>(() => {
  const s = summary.value;
  const pending = s ? s.submissions_pending : 0;
  const bookings = s ? s.bookings_pending : 0;
  const low = s ? s.low_balance_students : 0;
  return [
    {
      key: "students",
      label: "在读学员",
      value: s ? s.students_total : "—",
      note: "全部在读",
      tone: "ink",
    },
    {
      key: "reviews",
      label: "待批阅",
      value: s ? pending : "—",
      note: pending > 0 ? "需尽快处理" : "已清空",
      tone: pending > 0 ? "gold" : "ink",
    },
    {
      key: "bookings",
      label: "待审核预约",
      value: s ? bookings : "—",
      note: bookings > 0 ? "等待确认" : "暂无待办",
      tone: bookings > 0 ? "teal" : "ink",
    },
    {
      key: "lessons",
      label: "课时预警",
      value: s ? low : "—",
      note: low > 0 ? "余额 ≤ 2" : "课时健康",
      tone: low > 0 ? "red" : "ink",
    },
  ];
});

function go(key: ActionKey): void {
  const routes: Record<ActionKey, string> = {
    tasks: "/pkg-teacher/pages/tasks/index",
    reviews: "/pkg-teacher/pages/reviews/index",
    slots: "/pkg-teacher/pages/slots/index",
    bookings: "/pkg-teacher/pages/bookings/index",
    lessons: "/pkg-teacher/pages/lessons/index",
    students: "/pkg-teacher/pages/students/index",
    guardians: "/pkg-teacher/pages/guardians/index",
    import: "/pkg-teacher/pages/import/index",
    staff: "/pkg-teacher/pages/staff/index",
    materials: "/pkg-teacher/pages/materials/index",
    recording: "/pkg-teacher/pages/recording/index",
    archive: "/pkg-teacher/pages/archive/index",
    schedule: "/pkg-teacher/pages/schedule/index",
    classes: "/pkg-teacher/pages/classes/index",
    notices: "/pkg-teacher/pages/notices/index",
    messages: "/pkg-teacher/pages/messages/index",
    board: "/pkg-teacher/pages/board/index",
    password: "/pkg-teacher/pages/password/index",
    system: "/pkg-teacher/pages/system/index",
  };
  uni.navigateTo({ url: routes[key] });
}

const actions = computed<ActionItem[]>(() => {
  const list: ActionItem[] = [
    {
      key: "tasks",
      title: "任务与作业",
      desc: "新建、发布、逐份批阅",
      icon: "作",
      primary: true,
      badge: summary.value?.submissions_pending,
    },
    { key: "reviews", title: "待批阅", desc: "按提交时间处理", icon: "批" },
    { key: "slots", title: "可预约时段", desc: "开放时间、按周批量", icon: "时" },
    { key: "bookings", title: "预约审核", desc: "通过、驳回、消课", icon: "约", badge: summary.value?.bookings_pending },
    {
      key: "lessons",
      title: "课时台账",
      desc: "余额、充值、流水",
      icon: "课",
      badge: summary.value?.low_balance_students,
    },
    { key: "students", title: "学员档案", desc: "分组、跟进、回访", icon: "学" },
    { key: "materials", title: "资料库", desc: "讲义、真题、分组可见", icon: "料" },
    { key: "recording", title: "录播反馈", desc: "学生练习/笔记逐次反馈", icon: "播" },
    { key: "archive", title: "作业档案", desc: "全班成绩、单生历史对比", icon: "档" },
    { key: "schedule", title: "排课表", desc: "周课表、点名、课堂记录", icon: "排" },
    { key: "classes", title: "班课", desc: "班级、成员、出勤", icon: "班" },
    { key: "notices", title: "通知", desc: "发布通知、回执、催办", icon: "知" },
    { key: "messages", title: "消息", desc: "学员提交、预约申请", icon: "信", badge: unread.value },
    { key: "board", title: "看板", desc: "客户结构、交付、待办", icon: "看" },
    { key: "guardians", title: "家长账号", desc: "审批、设密码、清理", icon: "家", ownerOnly: true },
    { key: "import", title: "导入学员", desc: "Excel 批量导入", icon: "导", ownerOnly: true },
    { key: "staff", title: "成员管理", desc: "老师账号与权限", icon: "员", ownerOnly: true },
    { key: "password", title: "修改密码", desc: "登录密码自助修改", icon: "密" },
    { key: "system", title: "系统维护", desc: "操作记录、权限、控制台", icon: "系", systemOnly: true },
  ];
  return list.filter(
    (item) => (!item.ownerOnly || session.isOwner) && (!item.systemOnly || session.isSystem),
  );
});

const GROUP_OF: Record<ActionKey, string> = {
  tasks: "教学与排课",
  reviews: "教学与排课",
  schedule: "教学与排课",
  recording: "教学与排课",
  archive: "教学与排课",
  classes: "教学与排课",
  slots: "教学与排课",
  bookings: "教学与排课",
  students: "学员与课时",
  guardians: "学员与课时",
  lessons: "学员与课时",
  materials: "资料与通知",
  notices: "资料与通知",
  messages: "资料与通知",
  board: "资料与通知",
  import: "账号与系统",
  staff: "账号与系统",
  password: "账号与系统",
  system: "账号与系统",
};
const GROUP_ORDER = ["教学与排课", "学员与课时", "资料与通知", "账号与系统"];

const actionGroups = computed(() =>
  GROUP_ORDER.map((title) => ({
    title,
    // 任务与作业已由顶部主操作承载，入口网格里不再重复
    items: actions.value.filter((item) => item.key !== "tasks" && GROUP_OF[item.key] === title),
  })).filter((group) => group.items.length > 0),
);

const totalStudents = computed(() =>
  board.value ? board.value.groups.reduce((sum, item) => sum + item.count, 0) : 0,
);

const maxGroup = computed(() => {
  if (!board.value) return 1;
  return Math.max(...board.value.groups.map((item) => item.count), 1);
});

function groupWidth(count: number): string {
  if (count <= 0) return "0%";
  return `${Math.max(4, Math.round((count / maxGroup.value) * 100))}%`;
}

const delivery = computed(() => {
  if (!board.value) return null;
  const d = board.value.delivery;
  const rate = Math.round(d.submit_rate * 1000) / 10;
  const missing = Math.max(d.assignments - d.submissions - d.overdue, 0);
  return {
    rate,
    tasks: d.tasks,
    assignments: d.assignments,
    filled: Math.min(100, Math.max(0, rate)),
    items: [
      { label: "已提交", value: d.submissions, tone: "done" },
      { label: "待批阅", value: d.pending_review, tone: "pending" },
      { label: "逾期", value: d.overdue, tone: "overdue" },
      { label: "未交", value: missing, tone: "missing" },
    ],
  };
});

const todos = computed(() => {
  if (!board.value) return [];
  const t = board.value.todo;
  return [
    { label: "待回访学员", value: t.follow_ups_due, key: "students" as ActionKey },
    { label: "已通过未完成预约", value: t.overdue_approved, key: "bookings" as ActionKey },
    { label: "通知未确认回执", value: t.unconfirmed, key: "notices" as ActionKey },
    { label: "课时余额 ≤ 2", value: t.low_balance, key: "lessons" as ActionKey },
  ];
});

const weekTotal = computed(() => weekBars.value.reduce((sum, item) => sum + item.count, 0));
const weekMax = computed(() => Math.max(...weekBars.value.map((item) => item.count), 1));

function weekHeight(count: number): string {
  if (count <= 0) return "0%";
  return `${Math.max(8, Math.round((count / weekMax.value) * 100))}%`;
}

function formatDay(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

async function loadWeek(): Promise<void> {
  const labels = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
  const now = new Date();
  const start = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  start.setDate(start.getDate() - ((start.getDay() + 6) % 7));
  const days = labels.map((label, index) => {
    const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + index);
    return { label, date: formatDay(d), count: 0 };
  });
  try {
    const from = days[0].date;
    const to = days[6].date;
    const res = await request<{ items: { date: string }[] }>(
      `/api/v1/schedules?from=${from}&to=${to}`,
      "GET",
    );
    for (const item of res.items) {
      const day = days.find((d) => d.date === item.date);
      if (day) day.count += 1;
    }
  } catch {
    // 排课图失败不影响主面板
  }
  weekBars.value = days;
}

async function load(): Promise<void> {
  if (!session.token) {
    uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
    return;
  }
  loading.value = true;
  errorText.value = "";
  try {
    // 先让服务端确认角色：本地 hm_role 可能缺失/过期，不能据此提前踢回登录。
    const ok = await session.refresh();
    if (ok && !session.isTeacher) {
      session.clear();
      uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
      return;
    }
    if (!session.token) {
      uni.reLaunch({ url: "/pkg-teacher/pages/login/index" });
      return;
    }
    const res = await request<{ summary: Summary }>("/api/v1/dashboard/summary", "GET");
    summary.value = res.summary;
    try {
      const b = await request<{ board: Board }>("/api/v1/dashboard/board", "GET");
      board.value = b.board;
    } catch {
      board.value = null;
    }
    await loadWeek();
    try {
      const n = await request<{ count: number }>("/api/v1/staff/notifications/unread-count", "GET");
      unread.value = n.count;
    } catch {
      unread.value = 0;
    }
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

onShow(() => {
  void load();
});

function logout(): void {
  session.clear();
  uni.reLaunch({ url: "/pages/home/index" });
}
</script>

<template>
  <view class="page">
    <view class="hero">
      <view class="hero-bar">
        <view class="brand">
          <text class="brand-mark">鹤</text>
          <text class="brand-text">鹤鸣 · 教师工作台</text>
        </view>
        <text class="role">{{ roleLabel }}</text>
      </view>

      <view class="hero-body">
        <text class="hero-kicker">{{ greeting }}</text>
        <text class="hero-name">{{ session.staffName || "老师" }}</text>
        <text class="hero-date">{{ today }}</text>
      </view>

      <view class="hero-foot">
        <text class="hero-foot-item">数据同步 {{ syncLabel }}</text>
        <text v-if="unread" class="hero-foot-item hero-foot-item--hot">消息 {{ unread }} 条未读</text>
        <text v-else class="hero-foot-item">消息已读</text>
      </view>
    </view>

    <view class="kpis">
      <view
        v-for="item in kpis"
        :key="item.key"
        class="kpi"
        hover-class="kpi--pressed"
        @tap="go(item.key)"
      >
        <text class="kpi-label">{{ item.label }}</text>
        <text class="kpi-value" :class="`kpi-value--${item.tone}`">{{ item.value }}</text>
        <text class="kpi-note">{{ item.note }}</text>
      </view>
    </view>

    <view v-if="errorText" class="notice notice--error" @tap="load">{{ errorText }}，点我重试</view>
    <view v-else-if="loading && !summary" class="notice">正在同步数据…</view>

    <template v-if="summary">
      <view class="cta" hover-class="cta--pressed" @tap="go('tasks')">
        <view class="cta-copy">
          <text class="cta-kicker">主操作</text>
          <text class="cta-title">任务与作业</text>
          <text class="cta-desc">新建、发布、逐份批阅，一人一条提交记录</text>
        </view>
        <view class="cta-side">
          <text v-if="summary.submissions_pending" class="cta-badge">{{ summary.submissions_pending }} 待批</text>
          <text class="cta-arrow">→</text>
        </view>
      </view>

      <view v-if="board" class="grid">
        <view class="panel">
          <view class="panel-head">
            <text class="panel-title">学员结构</text>
            <text class="panel-meta">共 {{ totalStudents }} 人</text>
          </view>
          <view v-for="(group, index) in board.groups" :key="group.code" class="bar-row">
            <text class="bar-label">{{ group.name }}</text>
            <view class="bar-track">
              <view
                class="bar-fill"
                :class="`bar-fill--${index % 4}`"
                :style="{ width: groupWidth(group.count) }"
              />
            </view>
            <text class="bar-value">{{ group.count }}</text>
          </view>
          <view v-if="!board.groups.length" class="panel-empty">暂无学员数据</view>
        </view>

        <view v-if="delivery" class="panel">
          <view class="panel-head">
            <text class="panel-title">交付健康度</text>
            <text class="panel-meta">任务 {{ delivery.tasks }} 个</text>
          </view>
          <template v-if="delivery.assignments">
            <view class="delivery-top">
              <text class="delivery-rate">{{ delivery.rate }}%</text>
              <text class="delivery-label">提交率</text>
            </view>
            <view class="stack">
              <view class="stack-filled" :style="{ width: `${delivery.filled}%` }" />
            </view>
            <view class="legend">
              <view v-for="item in delivery.items" :key="item.label" class="legend-item">
                <view class="legend-dot" :class="`legend-dot--${item.tone}`" />
                <text class="legend-label">{{ item.label }}</text>
                <text class="legend-value">{{ item.value }}</text>
              </view>
            </view>
          </template>
          <view v-else class="panel-empty">本期还没有下发记录，发布任务后这里会显示提交率。</view>
        </view>

        <view class="panel">
          <view class="panel-head">
            <text class="panel-title">本周排课</text>
            <text class="panel-meta">共 {{ weekTotal }} 节</text>
          </view>
          <view v-if="weekTotal" class="week-chart">
            <view v-for="bar in weekBars" :key="bar.date" class="week-col">
              <text class="week-count">{{ bar.count }}</text>
              <view class="week-track">
                <view class="week-bar" :style="{ height: weekHeight(bar.count) }" />
              </view>
              <text class="week-label">{{ bar.label }}</text>
            </view>
          </view>
          <view v-else class="panel-empty">本周还没有排课。去「排课表」添加课程后，这里会显示每天的课量。</view>
        </view>
      </view>

      <view v-if="board" class="panel panel--todo">
        <view class="panel-head">
          <text class="panel-title">待办清单</text>
          <text class="panel-meta">按优先级处理</text>
        </view>
        <view
          v-for="item in todos"
          :key="item.label"
          class="todo-row"
          hover-class="todo-row--pressed"
          @tap="go(item.key)"
        >
          <text class="todo-label">{{ item.label }}</text>
          <text class="todo-value" :class="{ 'todo-value--warn': item.value > 0 }">{{ item.value }}</text>
          <text class="todo-arrow">›</text>
        </view>
      </view>

      <view class="section-head">
        <text class="section-title">快捷入口</text>
        <text class="section-hint">按职责分组</text>
      </view>

      <view v-for="group in actionGroups" :key="group.title" class="launcher-group">
        <text class="launcher-title">{{ group.title }}</text>
        <view class="launcher">
          <view
            v-for="item in group.items"
            :key="item.key"
            class="launch"
            hover-class="launch--pressed"
            @tap="go(item.key)"
          >
            <text class="launch-icon">{{ item.icon }}</text>
            <text class="launch-title">{{ item.title }}</text>
            <text v-if="item.badge" class="launch-badge">{{ item.badge > 99 ? "99+" : item.badge }}</text>
          </view>
        </view>
      </view>

      <button class="logout" hover-class="logout--pressed" @tap="logout">退出登录</button>
    </template>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding-bottom: calc(56rpx + env(safe-area-inset-bottom));
  background: $hm-page;
  color: $hm-ink-2;
}

.hero {
  padding: 28rpx 32rpx 92rpx;
  background: $hm-console;
  background-image:
    linear-gradient(135deg, rgba(255, 255, 255, 0.06) 0%, transparent 42%),
    linear-gradient(to right, rgba(255, 255, 255, 0.045) 1rpx, transparent 1rpx);
  background-size: auto, 64rpx 100%;
}

.hero-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.brand {
  display: flex;
  align-items: center;
}

.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40rpx;
  height: 40rpx;
  margin-right: 12rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.5);
  border-radius: 4rpx;
  color: #f3f8f5;
  font-family: $hm-serif;
  font-size: 24rpx;
  font-weight: 700;
}

.brand-text {
  color: rgba(255, 255, 255, 0.82);
  font-size: 22rpx;
  letter-spacing: 2rpx;
}

.role {
  padding: 4rpx 14rpx;
  border: 1rpx solid $hm-console-line;
  border-radius: 4rpx;
  color: rgba(255, 255, 255, 0.72);
  font-size: 19rpx;
  letter-spacing: 2rpx;
}

.hero-body {
  display: flex;
  flex-direction: column;
  margin-top: 40rpx;
}

.hero-kicker {
  color: rgba(255, 255, 255, 0.55);
  font-size: 22rpx;
  letter-spacing: 4rpx;
}

.hero-name {
  margin-top: 4rpx;
  color: #f6faf7;
  font-family: $hm-serif;
  font-size: 58rpx;
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: 2rpx;
}

.hero-date {
  margin-top: 10rpx;
  color: rgba(255, 255, 255, 0.62);
  font-size: 23rpx;
  letter-spacing: 1rpx;
}

.hero-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 30rpx;
  padding-top: 18rpx;
  border-top: 1rpx solid $hm-console-line;
}

.hero-foot-item {
  color: rgba(255, 255, 255, 0.48);
  font-size: 19rpx;
}

.hero-foot-item--hot {
  color: #e9c27a;
}

.kpis {
  display: flex;
  margin: -64rpx 24rpx 0;
  background: $hm-card;
  border: 1rpx solid $hm-line;
  border-radius: 6rpx;
  box-shadow: 0 10rpx 28rpx rgba(11, 47, 43, 0.06);
}

.kpi {
  position: relative;
  flex: 1;
  min-width: 0;
  padding: 22rpx 10rpx 20rpx;
  text-align: left;
}

.kpi + .kpi::before {
  content: "";
  position: absolute;
  top: 22rpx;
  bottom: 20rpx;
  left: 0;
  width: 1rpx;
  background: $hm-line;
}

.kpi--pressed {
  background: #f7faf8;
}

.kpi-label {
  display: block;
  color: $hm-muted-2;
  font-size: 19rpx;
  white-space: nowrap;
}

.kpi-value {
  display: block;
  margin-top: 8rpx;
  font-family: $hm-serif;
  font-size: 44rpx;
  line-height: 1;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.kpi-value--ink { color: $hm-ink-2; }
.kpi-value--gold { color: $hm-gold; }
.kpi-value--teal { color: $hm-primary; }
.kpi-value--red { color: #b23b2e; }

.kpi-note {
  display: block;
  margin-top: 8rpx;
  overflow: hidden;
  color: #8a9892;
  font-size: 17rpx;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.notice {
  margin: 18rpx 24rpx 0;
  padding: 20rpx 22rpx;
  background: #fff8eb;
  border: 1rpx solid #ead9b8;
  border-radius: 6rpx;
  color: #8a6a2f;
  font-size: 22rpx;
}

.notice--error {
  color: #9b3327;
  background: #fdf0ee;
  border-color: #efd2cc;
}

.cta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 22rpx 24rpx 0;
  padding: 26rpx 26rpx;
  background: $hm-console-soft;
  border-radius: 6rpx;
}

.cta--pressed { opacity: 0.92; }

.cta-copy { display: flex; flex-direction: column; }

.cta-kicker {
  color: rgba(255, 255, 255, 0.5);
  font-size: 18rpx;
  letter-spacing: 3rpx;
}

.cta-title {
  margin-top: 4rpx;
  color: #f6faf7;
  font-family: $hm-serif;
  font-size: 36rpx;
  font-weight: 700;
}

.cta-desc {
  margin-top: 2rpx;
  color: rgba(255, 255, 255, 0.62);
  font-size: 20rpx;
}

.cta-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  flex-shrink: 0;
  margin-left: 18rpx;
}

.cta-badge {
  padding: 4rpx 10rpx;
  background: rgba(233, 194, 122, 0.16);
  border: 1rpx solid rgba(233, 194, 122, 0.45);
  border-radius: 4rpx;
  color: #e9c27a;
  font-size: 18rpx;
}

.cta-arrow {
  margin-top: 10rpx;
  color: rgba(255, 255, 255, 0.6);
  font-size: 30rpx;
}

.grid {
  margin: 18rpx 24rpx 0;
}

.panel {
  margin-top: 16rpx;
  padding: 24rpx 24rpx 22rpx;
  background: $hm-card;
  border: 1rpx solid $hm-line;
  border-radius: 6rpx;
}

.panel--todo { margin: 16rpx 24rpx 0; }

.panel-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 18rpx;
}

.panel-title {
  color: $hm-ink-2;
  font-size: 27rpx;
  font-weight: 600;
  letter-spacing: 1rpx;
}

.panel-meta {
  color: #8a9892;
  font-size: 19rpx;
}

.panel-empty {
  color: #8a9892;
  font-size: 22rpx;
}

.bar-row {
  display: flex;
  align-items: center;
  padding: 9rpx 0;
}

.bar-label {
  width: 112rpx;
  flex-shrink: 0;
  color: $hm-muted-2;
  font-size: 21rpx;
}

.bar-track {
  flex: 1;
  height: 16rpx;
  background: $hm-chart-track;
  border-radius: 2rpx;
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  border-radius: 2rpx;
}

.bar-fill--0 { background: $hm-primary; }
.bar-fill--1 { background: #3f8f86; }
.bar-fill--2 { background: $hm-gold; }
.bar-fill--3 { background: #a8b5ae; }

.bar-value {
  width: 54rpx;
  flex-shrink: 0;
  text-align: right;
  color: $hm-ink-2;
  font-family: $hm-serif;
  font-size: 24rpx;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.delivery-top {
  display: flex;
  align-items: baseline;
}

.delivery-rate {
  color: $hm-ink-2;
  font-family: $hm-serif;
  font-size: 62rpx;
  line-height: 1;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.delivery-label {
  margin-left: 10rpx;
  color: $hm-muted-2;
  font-size: 21rpx;
}

.stack {
  height: 18rpx;
  margin-top: 18rpx;
  background: $hm-chart-track;
  border-radius: 2rpx;
  overflow: hidden;
}

.stack-filled {
  height: 100%;
  background: linear-gradient(90deg, $hm-primary 0%, #4d9b91 100%);
  border-radius: 2rpx;
}

.week-chart {
  display: flex;
  align-items: flex-end;
  height: 206rpx;
  padding-top: 6rpx;
}

.week-col {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  height: 100%;
}

.week-count {
  margin-bottom: 8rpx;
  color: $hm-muted-2;
  font-size: 18rpx;
  font-variant-numeric: tabular-nums;
}

.week-track {
  display: flex;
  flex: 1;
  align-items: flex-end;
  width: 28rpx;
}

.week-bar {
  width: 100%;
  min-height: 2rpx;
  background: linear-gradient(180deg, #4d9b91 0%, $hm-primary 100%);
  border-radius: 2rpx 2rpx 0 0;
}

.week-label {
  margin-top: 8rpx;
  color: #8a9892;
  font-size: 18rpx;
}

.legend {
  display: flex;
  flex-wrap: wrap;
  margin-top: 16rpx;
}

.legend-item {
  display: flex;
  align-items: center;
  width: 50%;
  padding: 5rpx 0;
}

.legend-dot {
  width: 10rpx;
  height: 10rpx;
  margin-right: 8rpx;
  border-radius: 2rpx;
}

.legend-dot--done { background: $hm-primary; }
.legend-dot--pending { background: $hm-gold; }
.legend-dot--overdue { background: #b23b2e; }
.legend-dot--missing { background: #c9d2cd; }

.legend-label {
  flex: 1;
  color: $hm-muted-2;
  font-size: 19rpx;
}

.legend-value {
  color: $hm-ink-2;
  font-size: 21rpx;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.todo-row {
  display: flex;
  align-items: center;
  padding: 19rpx 0;
  border-top: 1rpx solid #eef2ef;
}

.todo-row--pressed { background: #f7faf8; }

.todo-label {
  flex: 1;
  color: $hm-muted-2;
  font-size: 22rpx;
}

.todo-value {
  color: $hm-ink-2;
  font-family: $hm-serif;
  font-size: 30rpx;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.todo-value--warn { color: $hm-gold; }

.todo-arrow {
  margin-left: 12rpx;
  color: #a4b0aa;
  font-size: 28rpx;
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin: 34rpx 28rpx 6rpx;
}

.section-title {
  color: $hm-ink-2;
  font-size: 28rpx;
  font-weight: 600;
  letter-spacing: 1rpx;
}

.section-hint {
  color: #8a9892;
  font-size: 19rpx;
}

.launcher-group {
  margin: 18rpx 24rpx 0;
}

.launcher-title {
  display: block;
  margin-bottom: 10rpx;
  color: #8a9892;
  font-size: 20rpx;
  letter-spacing: 2rpx;
}

.launcher {
  display: flex;
  flex-wrap: wrap;
  background: $hm-card;
  border: 1rpx solid $hm-line;
  border-radius: 6rpx;
  overflow: hidden;
}

.launch {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 25%;
  padding: 20rpx 14rpx 18rpx;
  box-sizing: border-box;
  border-right: 1rpx solid #eef2ef;
  border-bottom: 1rpx solid #eef2ef;
}

.launch:nth-child(4n) { border-right: 0; }

.launch--pressed { background: #f3f8f5; }

.launch-icon {
  color: $hm-primary;
  font-family: $hm-serif;
  font-size: 26rpx;
  font-weight: 700;
}

.launch-title {
  margin-top: 10rpx;
  color: $hm-ink-2;
  font-size: 20rpx;
  line-height: 1.3;
}

.launch-badge {
  position: absolute;
  top: 12rpx;
  right: 10rpx;
  min-width: 24rpx;
  height: 24rpx;
  padding: 0 6rpx;
  box-sizing: border-box;
  background: #b23b2e;
  border-radius: 12rpx;
  color: #fff;
  font-size: 16rpx;
  line-height: 24rpx;
  text-align: center;
}

.logout {
  margin: 40rpx 24rpx 0;
  height: 72rpx;
  line-height: 72rpx;
  background: transparent;
  border: 0;
  color: #8a9892;
  font-size: 22rpx;
}

.logout::after { border: 0; }

.logout--pressed { opacity: 0.65; }
</style>
