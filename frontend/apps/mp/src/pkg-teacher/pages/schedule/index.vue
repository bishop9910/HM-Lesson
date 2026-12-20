<script setup lang="ts">
import { classKey, markRoster } from "../../attendance";
import type { AttendanceStatus } from "../../composables/schedule";
import { computed, onMounted, ref, watch } from "vue";
import { ApiError, request } from "@/utils/request";
import {
  STUDENT_GRADE_FILTERS,
  STUDENT_GROUP_FILTERS,
  filterStudents,
} from "@/utils/student-filter";
import {
  COLORS,
  ROOMS,
  colorHex,
  gradeLabels,
  lessonMinutes,
  useSchedule,
  type CourseMode,
  type CourseType,
  type ScheduleLesson,
} from "../../composables/schedule";
import { useSessionStore } from "@/stores/session";

const WEEK_LABELS = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
const REPEAT_OPTIONS = [1, 2, 4, 8];
const statusLabels: Record<string, string> = {
  pending: "待点名",
  present: "已点名",
  leave: "请假",
  absent: "缺席",
};
const groupFilters = [
  { value: "", label: "全部学员" },
  { value: "class_active", label: "班课" },
  { value: "one_on_one", label: "一对一" },
  { value: "intent", label: "待转化" },
  { value: "visitor", label: "访客" },
];

interface StudentOption {
  id: string;
  name: string;
  grade: string;
  group_code?: string;
}

const session = useSessionStore();
const isOwner = computed(() => session.isOwner);
const {
  state,
  addLesson,
  updateLesson,
  createCourseType,
  deleteCourseType,
  fetchWeek,
  loadCourseTypes,
  loadTeachers,
} = useSchedule();
const weekOffset = ref(0);
const selectedDay = ref(todayWeekday());
const teacher = ref("全部老师");
const filterCourse = ref("");
const filterGroup = ref("");
const showAdd = ref(false);
const showManage = ref(false);
const saving = ref(false);
const newTypeName = ref("");
const newTypeMode = ref<CourseMode>("one_on_one");
const typeSaving = ref(false);
const students = ref<StudentOption[]>([]);
const pickGroup = ref("");
const pickGrade = ref("");
const filteredStudents = computed(() => filterStudents(students.value, pickGroup.value, pickGrade.value));
const courseTypeNames = computed(() => state.courseTypes.map((item) => item.name));
const formCourseMode = computed(
  () => state.courseTypes.find((item) => item.name === form.value.course)?.mode || "one_on_one",
);
const weekCourseFilters = computed(() => [
  { value: "", label: "全部课程" },
  ...state.courseTypes.map((item) => ({ value: item.name, label: item.name })),
]);

const form = ref({
  studentId: "",
  studentName: "",
  grade: "",
  course: "",
  teacherId: "",
  teacherName: "",
  weekday: todayWeekday(),
  start: "19:00",
  end: "20:30",
  room: ROOMS[0],
  repeatWeeks: 1,
});

function todayWeekday(): number {
  return ((new Date().getDay() + 6) % 7) + 1;
}

const monday = computed(() => {
  const d = new Date();
  d.setHours(0, 0, 0, 0);
  d.setDate(d.getDate() - (todayWeekday() - 1) + weekOffset.value * 7);
  return d;
});

const weekDays = computed(() =>
  WEEK_LABELS.map((label, index) => {
    const date = new Date(monday.value);
    date.setDate(date.getDate() + index);
    return {
      weekday: index + 1,
      label,
      date: `${date.getMonth() + 1}/${date.getDate()}`,
      full: `${date.getFullYear()}-${`${date.getMonth() + 1}`.padStart(2, "0")}-${`${date.getDate()}`.padStart(2, "0")}`,
      isToday: weekOffset.value === 0 && index + 1 === todayWeekday(),
    };
  }),
);

const rangeLabel = computed(() => {
  const start = weekDays.value[0];
  const end = weekDays.value[6];
  return `${start.date} — ${end.date}`;
});

const weekLessons = computed(() =>
  state.lessons.filter((lesson) => teacher.value === "全部老师" || lesson.teacher === teacher.value),
);

const dayLessons = computed(() =>
  weekLessons.value
    .filter((lesson) => lesson.weekday === selectedDay.value)
    .sort((a, b) => a.start.localeCompare(b.start)),
);

interface DayGroup {
  key: string;
  start: string;
  end: string;
  course: string;
  courseMode: string;
  lessons: ScheduleLesson[];
}

const dayGroups = computed<DayGroup[]>(() => {
  const map = new Map<string, DayGroup>();
  for (const lesson of dayLessons.value) {
    const key = classKey(lesson);
    const existing = map.get(key);
    if (existing) existing.lessons.push(lesson);
    else
      map.set(key, {
        key,
        start: lesson.start,
        end: lesson.end,
        course: lesson.course,
        courseMode: lesson.courseMode,
        lessons: [lesson],
      });
  }
  return Array.from(map.values()).sort((a, b) => a.start.localeCompare(b.start));
});

const expandedGroup = ref("");

const selected = ref<string[]>([]);
const marking = ref(false);
const outcomes = ref<Record<string, string>>({});
watch([selectedDay, weekOffset, teacher, filterCourse, filterGroup, expandedGroup], () => {
  selected.value = [];
});

function toggleMember(id: string) {
  if (marking.value) return;
  selected.value = selected.value.includes(id)
    ? selected.value.filter(current => current !== id) : [...selected.value, id];
}

async function mark(group: DayGroup, status: AttendanceStatus) {
  if (marking.value) return;
  const ids = group.lessons.filter(l => selected.value.includes(l.id) && l.attendance === "pending").map(l => l.id);
  if (!ids.length) return;
  marking.value = true;
  try {
    const result = await uni.showModal({
      title: group.course + " · " + statusLabels[status],
      content: `确定为选中的 ${ids.length} 位学员点名？` + (status === "present" ? "有效余额充足时每人扣 1 课时。" : "本次不扣课时。"),
      confirmText: "确认点名",
    });
    if (!result.confirm) return;
    const failures: string[] = [];
    await markRoster(ids, status, updateLesson, (id, message, failed) => {
      outcomes.value[id] = failed ? "失败 · " + message : message;
      if (failed) failures.push(id);
    });
    if (expandedGroup.value === group.key) selected.value = failures;
    uni.showToast({ title: failures.length ? `${failures.length} 人失败，请核对后重试` : "点名完成", icon: "none" });
  } finally {
    marking.value = false;
  }
}

function toggleGroup(key: string): void {
  expandedGroup.value = expandedGroup.value === key ? "" : key;
}

const totalMinutes = computed(() =>
  weekLessons.value.reduce((sum, lesson) => sum + lessonMinutes(lesson), 0),
);

const dayCounts = computed(() =>
  weekDays.value.map((day) => ({
    ...day,
    count: weekLessons.value.filter((lesson) => lesson.weekday === day.weekday).length,
  })),
);

const teacherCounts = computed(() => {
  const map: Record<string, number> = {};
  for (const lesson of state.lessons) map[lesson.teacher] = (map[lesson.teacher] || 0) + 1;
  return map;
});

function countOn(weekday: number): number {
  return weekLessons.value.filter((lesson) => lesson.weekday === weekday).length;
}

function shiftWeek(delta: number): void {
  weekOffset.value += delta;
  if (weekOffset.value === 0) selectedDay.value = todayWeekday();
}

async function loadWeek(): Promise<void> {
  const from = weekDays.value[0].full;
  const to = weekDays.value[6].full;
  try {
    await fetchWeek(from, to, { course: filterCourse.value, group: filterGroup.value });
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : "课表加载失败", icon: "none" });
  }
}

async function loadStudents(): Promise<void> {
  try {
    const res = await request<{ items: StudentOption[] }>("/api/v1/students?page=1&page_size=200", "GET");
    students.value = res.items;
  } catch {
    students.value = [];
  }
}

watch(weekOffset, () => {
  void loadWeek();
});

watch([filterCourse, filterGroup], () => {
  void loadWeek();
});

onMounted(async () => {
  await Promise.all([loadWeek(), loadTeachers(), loadCourseTypes(), loadStudents()]);
});

function isKnownCourse(name: string): boolean {
  return state.courseTypes.some((item) => item.name === name);
}

function openLesson(lesson: ScheduleLesson): void {
  uni.navigateTo({ url: `/pkg-teacher/pages/schedule/detail?id=${lesson.id}` });
}

function openAdd(): void {
  const first = students.value[0];
  const firstTeacher = state.teachers[0];
  form.value = {
    studentId: first?.id || "",
    studentName: first?.name || "",
    grade: first?.grade || "",
    course: state.courseTypes[0]?.name || "",
    teacherId: firstTeacher?.id || "",
    teacherName: firstTeacher?.name || "",
    weekday: selectedDay.value,
    start: "19:00",
    end: "20:30",
    room: ROOMS[0],
    repeatWeeks: 1,
  };
  showAdd.value = true;
}

function openManage(): void {
  newTypeName.value = "";
  newTypeMode.value = "one_on_one";
  showManage.value = true;
}

async function addCourseType(): Promise<void> {
  const name = newTypeName.value.trim();
  if (!name) {
    uni.showToast({ title: "请输入课程类型名称", icon: "none" });
    return;
  }
  typeSaving.value = true;
  try {
    const item = await createCourseType(name, newTypeMode.value);
    newTypeName.value = "";
    if (!form.value.course) form.value.course = item.name;
    uni.showToast({ title: item.mode === "class" ? "已添加班课类型" : "已添加一对一类型", icon: "none" });
  } catch (e) {
    uni.showToast({ title: e instanceof Error ? e.message : "添加失败", icon: "none" });
  } finally {
    typeSaving.value = false;
  }
}

async function removeCourseType(item: CourseType): Promise<void> {
  if (!isOwner.value) return;
  uni.showModal({
    title: "删除课程类型",
    content: `删除「${item.name}」后，已排课程会显示为「未知课程」，需要老师逐节重新选择课程类型。`,
    confirmText: "删除",
    confirmColor: "#b3261e",
    success: async (res) => {
      if (!res.confirm) return;
      try {
        await deleteCourseType(item.id);
        if (filterCourse.value === item.name) filterCourse.value = "";
        if (form.value.course === item.name) form.value.course = state.courseTypes[0]?.name || "";
        uni.showToast({ title: "已删除", icon: "success" });
      } catch (e) {
        uni.showToast({ title: e instanceof Error ? e.message : "删除失败", icon: "none" });
      }
    },
  });
}

function selectCourse(index: number): void {
  const name = courseTypeNames.value[index];
  if (name) form.value.course = name;
}

function selectPicker(field: "course" | "room", index: number, values: string[]): void {
  form.value[field] = values[index];
}

function selectStudent(index: number): void {
  const student = filteredStudents.value[index];
  if (!student) return;
  form.value.studentId = student.id;
  form.value.studentName = student.name;
  form.value.grade = student.grade;
}

function selectTeacher(index: number): void {
  const item = state.teachers[index];
  if (!item) return;
  form.value.teacherId = item.id;
  form.value.teacherName = item.name;
}

async function submit(): Promise<void> {
  if (!form.value.studentId) {
    uni.showToast({ title: "请选择学员", icon: "none" });
    return;
  }
  if (!form.value.course) {
    uni.showToast({ title: "请先添加并选择课程类型", icon: "none" });
    return;
  }
  if (form.value.end <= form.value.start) {
    uni.showToast({ title: "结束时间要晚于开始时间", icon: "none" });
    return;
  }
  const day = weekDays.value[form.value.weekday - 1];
  if (!day) return;
  saving.value = true;
  try {
    const created = await addLesson({
      studentId: form.value.studentId,
      course: form.value.course,
      teacherId: form.value.teacherId,
      date: day.full,
      start: form.value.start,
      end: form.value.end,
      room: form.value.room,
      color: COLORS[state.lessons.length % COLORS.length],
      repeatWeeks: form.value.repeatWeeks,
    });
    selectedDay.value = form.value.weekday;
    showAdd.value = false;
    uni.showToast({ title: `已加入 ${created.length} 节课`, icon: "success" });
  } catch (e) {
    uni.showToast({ title: e instanceof Error ? e.message : "排课失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <view class="page">
    <view class="masthead">
      <view class="masthead-copy">
        <text class="eyebrow">教学安排</text>
        <text class="title">排课表</text>
        <text class="subtitle">默认展示全部老师 · 本周 {{ weekLessons.length }} 节 · {{ Math.round(totalMinutes / 60) }} 小时</text>
      </view>
      <view class="add-btn" hover-class="press" @tap="openAdd">
        <text class="add-plus">＋</text>
        <text class="add-text">添加课程</text>
      </view>
    </view>

    <view class="week-card">
      <view class="week-nav">
        <text class="nav-arrow" @tap="shiftWeek(-1)">‹</text>
        <text class="week-range">{{ rangeLabel }}</text>
        <text class="nav-arrow" @tap="shiftWeek(1)">›</text>
      </view>
      <view class="week-days">
        <view
          v-for="day in weekDays"
          :key="day.weekday"
          class="day"
          :class="{ 'day--active': day.weekday === selectedDay, 'day--today': day.isToday }"
          @tap="selectedDay = day.weekday"
        >
          <text class="day-label">{{ day.label }}</text>
          <text class="day-date">{{ day.date }}</text>
          <view class="day-dot" :class="{ 'day-dot--on': countOn(day.weekday) > 0 }" />
        </view>
      </view>
    </view>

    <scroll-view scroll-x class="teacher-scroll" :show-scrollbar="false">
      <view class="teacher-row">
        <view
          class="teacher-chip"
          :class="{ 'teacher-chip--on': teacher === '全部老师' }"
          @tap="teacher = '全部老师'"
        >
          <text>全部老师</text>
          <text class="chip-count">{{ state.lessons.length }}</text>
        </view>
        <view
          v-for="item in state.teachers"
          :key="item.id"
          class="teacher-chip"
          :class="{ 'teacher-chip--on': teacher === item.name }"
          @tap="teacher = item.name"
        >
          <text>{{ item.name }}</text>
          <text class="chip-count">{{ teacherCounts[item.name] || 0 }}</text>
        </view>
      </view>
    </scroll-view>

    <view class="filter-bar">
      <view class="filter-line">
        <text class="filter-label">课程</text>
        <scroll-view scroll-x class="filter-scroll" :show-scrollbar="false">
          <view class="filter-row">
            <text
              v-for="item in weekCourseFilters"
              :key="`course-${item.value}`"
              class="filter-chip"
              :class="{ on: filterCourse === item.value }"
              @tap="filterCourse = item.value"
            >{{ item.label }}</text>
          </view>
        </scroll-view>
        <text v-if="isOwner" class="filter-manage" @tap="openManage">管理</text>
      </view>
      <view class="filter-line">
        <text class="filter-label">学生</text>
        <scroll-view scroll-x class="filter-scroll" :show-scrollbar="false">
          <view class="filter-row">
            <text
              v-for="item in groupFilters"
              :key="`group-${item.value}`"
              class="filter-chip"
              :class="{ on: filterGroup === item.value }"
              @tap="filterGroup = item.value"
            >{{ item.label }}</text>
          </view>
        </scroll-view>
      </view>
    </view>

    <view class="section-head">
      <text class="section-title">{{ WEEK_LABELS[selectedDay - 1] }}的课</text>
      <text class="section-hint">{{ dayLessons.length }} 节 · 点课程查看详情</text>
    </view>

    <view v-if="dayGroups.length === 0" class="empty">
      <text class="empty-mark">—</text>
      <text class="empty-title">这天还没有排课</text>
      <text class="empty-sub">点右上角「添加课程」安排一节课</text>
    </view>

    <view v-else class="lesson-list">
      <view v-for="group in dayGroups" :key="group.key" class="lesson-group">
        <view
          class="lesson"
          hover-class="lesson--pressed"
          @tap="group.lessons.length > 1 ? toggleGroup(group.key) : openLesson(group.lessons[0])"
        >
          <view class="lesson-time">
            <text class="time-start">{{ group.start }}</text>
            <text class="time-end">{{ group.end }}</text>
          </view>
          <view class="lesson-rule" :style="{ backgroundColor: colorHex[group.lessons[0].color] || colorHex.teal }" />
          <view class="lesson-body">
            <view class="lesson-top">
              <text class="student">
                {{ group.lessons.length > 1 ? `${group.lessons.length} 位学员` : group.lessons[0].studentName }}
              </text>
              <text class="course" :class="{ 'course--unknown': !isKnownCourse(group.course) }">
                {{ isKnownCourse(group.course) ? group.course : "未知课程" }}
              </text>
            </view>
            <view class="lesson-tags">
              <text v-if="group.courseMode === 'class'" class="mode-tag">班课</text>
              <text v-else class="mode-tag mode-tag--one">一对一</text>
            </view>
            <text class="lesson-meta">
              {{ group.lessons[0].teacher }} · {{ group.lessons[0].room }} ·
              {{ gradeLabels[group.lessons[0].grade] || group.lessons[0].grade }}
            </text>
            <text v-if="!isKnownCourse(group.course)" class="lesson-warn">课程类型已删除，点进详情重新选择</text>
            <view class="lesson-foot">
              <view v-if="group.lessons.length === 1" class="status" :class="`status--${group.lessons[0].attendance}`">
                <view class="status-dot" />
                <text>{{ statusLabels[group.lessons[0].attendance] }}</text>
              </view>
              <text v-else class="group-hint">
                {{ expandedGroup === group.key ? "收起名单" : "点开查看名单" }}
              </text>
              <text class="remain">{{ group.lessons.length > 1 ? "同班同时段" : `余 ${group.lessons[0].remainingHours} 课时` }}</text>
            </view>
          </view>
        </view>

        <view v-if="group.lessons.length > 1 && expandedGroup === group.key" class="group-list">
          <view class="hm-filters">
            <text class="hm-link" @tap="!marking && (selected = selected.length ? [] : group.lessons.filter(l => l.attendance === 'pending').map(l => l.id))">
              {{ selected.length ? '取消选择' : '全选未点名' }}
            </text>
            <text class="hm-meta">已选 {{ selected.length }} 人</text>
          </view>
          <view
            v-for="lesson in group.lessons"
            :key="lesson.id"
            class="group-row"
            hover-class="group-row--pressed"
            @tap.stop="openLesson(lesson)"
          >
            <view v-if="lesson.attendance === 'pending'" class="member-check" @tap.stop="toggleMember(lesson.id)">
              <checkbox :checked="selected.includes(lesson.id)" :disabled="marking" />
            </view>
            <view class="group-main">
              <text class="group-name">{{ lesson.studentName }}</text>
              <text v-if="outcomes[lesson.id]" class="hm-meta">{{ outcomes[lesson.id] }}</text>
              <text class="group-grade">{{ gradeLabels[lesson.grade] || lesson.grade }}</text>
            </view>
            <view class="status" :class="`status--${lesson.attendance}`">
              <view class="status-dot" />
              <text>{{ statusLabels[lesson.attendance] }}</text>
            </view>
          </view>
          <view v-if="selected.length" class="hm-actions">
            <button class="hm-secondary" :disabled="marking" @tap="mark(group, 'leave')">请假</button>
            <button class="hm-secondary" :disabled="marking" @tap="mark(group, 'absent')">缺席</button>
            <button class="hm-primary" :loading="marking" :disabled="marking" @tap="mark(group, 'present')">到课</button>
          </view>
        </view>
      </view>
    </view>

    <view class="week-overview">
      <text class="section-title">本周概览</text>
      <view class="overview-row">
        <view v-for="day in dayCounts" :key="day.weekday" class="overview-col">
          <view class="overview-bar-wrap">
            <view
              class="overview-bar"
              :class="{ 'overview-bar--active': day.weekday === selectedDay }"
              :style="{ height: day.count ? `${Math.min(88, day.count * 22 + 8)}rpx` : '0rpx' }"
            />
          </view>
          <text class="overview-count">{{ day.count }}</text>
          <text class="overview-label">{{ day.label.slice(1) }}</text>
        </view>
      </view>
    </view>

    <view v-if="showAdd" class="mask" @tap="showAdd = false">
      <view class="sheet" @tap.stop>
        <view class="sheet-head">
          <text class="sheet-title">添加课程</text>
          <text class="close" @tap="showAdd = false">关闭</text>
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
        <picker :range="filteredStudents" range-key="name" @change="selectStudent(Number($event.detail.value))">
          <view class="field picker">{{ form.studentName || "选择学员" }}</view>
        </picker>
        <view class="field-grid">
          <picker
            v-if="courseTypeNames.length"
            :range="courseTypeNames"
            @change="selectCourse(Number($event.detail.value))"
          >
            <view class="field picker">{{ form.course || "选择课程类型" }}</view>
          </picker>
          <view v-else class="field picker field--empty" @tap="isOwner ? openManage() : undefined">
            {{ isOwner ? "还没有课程类型，点此添加" : "负责人还没有配置课程类型" }}
          </view>
          <picker
            v-if="state.teachers.length"
            :range="state.teachers"
            range-key="name"
            @change="selectTeacher(Number($event.detail.value))"
          >
            <view class="field picker">{{ form.teacherName || "选择老师" }}</view>
          </picker>
        </view>
        <text v-if="formCourseMode === 'class'" class="class-hint">班课只能排同年级学员；该时段已有其他年级时会被拒绝。</text>
        <view class="field-grid">
          <picker :range="ROOMS" @change="selectPicker('room', Number($event.detail.value), ROOMS)">
            <view class="field picker">{{ form.room }}</view>
          </picker>
          <picker :range="WEEK_LABELS" @change="form.weekday = Number($event.detail.value) + 1">
            <view class="field picker">{{ WEEK_LABELS[form.weekday - 1] }}</view>
          </picker>
        </view>
        <view class="field-grid">
          <picker mode="time" :value="form.start" @change="form.start = $event.detail.value">
            <view class="field picker">开始 {{ form.start }}</view>
          </picker>
          <picker mode="time" :value="form.end" @change="form.end = $event.detail.value">
            <view class="field picker">结束 {{ form.end }}</view>
          </picker>
        </view>
        <view class="field-grid">
          <picker :range="REPEAT_OPTIONS" @change="form.repeatWeeks = REPEAT_OPTIONS[Number($event.detail.value)]">
            <view class="field picker">连续 {{ form.repeatWeeks }} 周</view>
          </picker>
        </view>
        <view class="sheet-actions">
          <button class="ghost" @tap="showAdd = false">取消</button>
          <button class="primary" :disabled="saving" @tap="submit">加入课表</button>
        </view>
      </view>
    </view>

    <view v-if="showManage" class="mask" @tap="showManage = false">
      <view class="sheet" @tap.stop>
        <view class="sheet-head">
          <text class="sheet-title">课程类型</text>
          <text class="close" @tap="showManage = false">关闭</text>
        </view>
        <text class="sheet-note">仅负责人可维护。删除后，已排课程会变成「未知课程」，需要老师逐节重新选择。</text>
        <view class="mode-pick">
          <text class="mode-label">授课形式</text>
          <view class="mode-chips">
            <view id="mode-one" class="mode-chip" :class="{ on: newTypeMode === 'one_on_one' }" @tap="newTypeMode = 'one_on_one'">一对一</view>
            <view id="mode-class" class="mode-chip" :class="{ on: newTypeMode === 'class' }" @tap="newTypeMode = 'class'">班课</view>
          </view>
        </view>
        <text class="mode-hint">
          {{ newTypeMode === "class" ? "班课：同一老师、同一课程名在同一时段可以排多名学员。" : "一对一：同一老师同一时段只能排一名学员。" }}
        </text>
        <view class="type-add">
          <input
            v-model="newTypeName"
            class="type-input"
            maxlength="32"
            placeholder="如：数学一对一"
            confirm-type="done"
            @confirm="addCourseType"
          />
          <button class="type-add-btn" :disabled="typeSaving" @tap="addCourseType">添加</button>
        </view>
        <view v-if="state.courseTypes.length === 0" class="type-empty">
          <text class="type-empty-title">还没有课程类型</text>
          <text class="type-empty-sub">先添加一个，老师排课时才能选择。</text>
        </view>
        <view v-else class="type-list">
          <view v-for="item in state.courseTypes" :key="item.id" class="type-item">
            <view class="type-copy">
              <text class="type-name">{{ item.name }}</text>
              <text class="type-sub">
                <text class="type-mode" :class="{ 'type-mode--class': item.mode === 'class' }">
                  {{ item.mode === "class" ? "班课" : "一对一" }}
                </text>
                排序 {{ item.sortOrder }}
              </text>
            </view>
            <text class="type-del" @tap="removeCourseType(item)">删除</text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.page {
  min-height: 100vh;
  padding: 36rpx $hm-space calc(56rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  background-color: $hm-paper;
  background-image: linear-gradient(to bottom, rgba(27, 42, 38, 0.03) 1rpx, transparent 1rpx);
  background-size: 100% 64rpx;
}

.masthead {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
}

.masthead-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.eyebrow {
  margin-bottom: 8rpx;
  font-size: 21rpx;
  letter-spacing: 7rpx;
  color: $hm-primary-strong;
}

.title {
  font-family: $hm-serif;
  font-size: 52rpx;
  font-weight: 700;
  line-height: 1.15;
  color: $hm-ink;
}

.subtitle {
  margin-top: 10rpx;
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.55);
}

.add-btn {
  display: flex;
  align-items: center;
  margin-top: 6rpx;
  padding: 12rpx 18rpx;
  border: 1rpx solid $hm-primary-strong;
  border-radius: 4rpx;
  color: $hm-primary-strong;
}

.press {
  opacity: 0.7;
}

.add-plus {
  margin-right: 4rpx;
  font-size: 26rpx;
}

.add-text {
  font-size: 22rpx;
  letter-spacing: 1rpx;
}

.week-card {
  margin-top: 30rpx;
  border-top: 1rpx solid $hm-rule;
  border-bottom: 1rpx solid $hm-rule;
}

.week-nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16rpx 4rpx 8rpx;
}

.nav-arrow {
  width: 56rpx;
  height: 44rpx;
  line-height: 40rpx;
  text-align: center;
  font-family: $hm-serif;
  font-size: 40rpx;
  color: $hm-muted;
}

.week-range {
  font-size: 23rpx;
  letter-spacing: 2rpx;
  color: rgba(27, 42, 38, 0.68);
}

.week-days {
  display: flex;
  padding-bottom: 14rpx;
}

.day {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  padding: 10rpx 0 6rpx;
  border-radius: 6rpx;
}

.day--active {
  background: $hm-primary-strong;
}

.day--active .day-label,
.day--active .day-date {
  color: #f8faf9;
}

.day--today .day-label {
  color: $hm-primary-strong;
}

.day--today.day--active .day-label {
  color: #f8faf9;
}

.day-label {
  font-size: 22rpx;
  color: $hm-muted;
}

.day-date {
  margin-top: 4rpx;
  font-family: $hm-serif;
  font-size: 24rpx;
  font-weight: 700;
  color: $hm-ink;
}

.day-dot {
  width: 6rpx;
  height: 6rpx;
  margin-top: 8rpx;
  border-radius: 50%;
  background: transparent;
}

.day-dot--on {
  background: $hm-accent;
}

.teacher-scroll {
  margin-top: 22rpx;
  white-space: nowrap;
}

.teacher-row {
  display: inline-flex;
  gap: 12rpx;
}

.teacher-chip {
  display: inline-flex;
  align-items: center;
  padding: 10rpx 18rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 999rpx;
  background: $hm-surface;
  color: rgba(27, 42, 38, 0.64);
  font-size: 22rpx;
}

.teacher-chip--on {
  border-color: $hm-primary-strong;
  background: rgba(15, 118, 110, 0.08);
  color: $hm-primary-strong;
}

.chip-count {
  margin-left: 8rpx;
  font-size: 19rpx;
  color: rgba(27, 42, 38, 0.42);
}

.teacher-chip--on .chip-count {
  color: $hm-primary-strong;
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin: 36rpx 2rpx 16rpx;
}

.section-title {
  font-family: $hm-serif;
  font-size: 30rpx;
  font-weight: 700;
  letter-spacing: 2rpx;
  color: $hm-ink;
}

.section-hint {
  font-size: 21rpx;
  color: rgba(27, 42, 38, 0.45);
}

.lesson-list {
  display: flex;
  flex-direction: column;
  gap: 14rpx;
}

.lesson {
  display: flex;
  align-items: stretch;
  padding: 20rpx 20rpx 20rpx 0;
  background: $hm-surface;
  border: 1rpx solid $hm-rule;
  border-radius: 8rpx;
}

.lesson--pressed {
  background: $hm-surface;
}

.lesson-time {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 122rpx;
  flex-shrink: 0;
}

.time-start {
  font-family: $hm-serif;
  font-size: 30rpx;
  font-weight: 700;
  color: $hm-ink;
}

.time-end {
  margin-top: 2rpx;
  font-size: 20rpx;
  color: rgba(27, 42, 38, 0.46);
}

.lesson-rule {
  width: 5rpx;
  margin: 4rpx 18rpx 4rpx 0;
  border-radius: 3rpx;
}

.lesson-body {
  flex: 1;
  min-width: 0;
}

.lesson-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12rpx;
}

.student {
  font-size: 29rpx;
  font-weight: 600;
  color: $hm-ink;
}

.course {
  flex-shrink: 0;
  padding: 4rpx 12rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 4rpx;
  font-size: 19rpx;
  color: rgba(27, 42, 38, 0.6);
}

.lesson-meta {
  display: block;
  margin-top: 8rpx;
  font-size: 21rpx;
  color: rgba(27, 42, 38, 0.5);
}

.lesson-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 12rpx;
}

.lesson-tags {
  display: flex;
  gap: 8rpx;
  margin-top: 8rpx;
}

.mode-tag {
  padding: 2rpx 10rpx;
  border: 1rpx solid rgba(15, 118, 110, 0.4);
  border-radius: 4rpx;
  font-size: 18rpx;
  letter-spacing: 1rpx;
  color: $hm-primary-strong;
}

.mode-tag--one {
  border-color: rgba(27, 42, 38, 0.18);
  color: rgba(27, 42, 38, 0.55);
}

.group-hint {
  font-size: 20rpx;
  color: $hm-primary-strong;
}

.lesson-group {
  margin-bottom: 18rpx;
}

.group-list {
  margin: 0 2rpx;
  border: 1rpx solid rgba(27, 42, 38, 0.1);
  border-top: 0;
  background: $hm-surface;
}

.group-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 72rpx;
  padding: 14rpx 22rpx;
  border-top: 1rpx solid rgba(27, 42, 38, 0.08);
}

.group-row--pressed {
  background: rgba(15, 118, 110, 0.05);
}

.member-check { padding: 10px 8px 10px 0; }
.group-main {
  display: flex;
  align-items: baseline;
  gap: 12rpx;
  min-width: 0;
}

.group-name {
  font-size: 26rpx;
  color: $hm-ink;
}

.group-grade {
  font-size: 20rpx;
  color: rgba(27, 42, 38, 0.45);
}

.mode-pick {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 18rpx;
}

.mode-label {
  font-size: 24rpx;
  color: $hm-ink;
}

.mode-chips {
  display: flex;
  gap: 12rpx;
}

.mode-chip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 64rpx;
  padding: 0 28rpx;
  border: 1rpx solid rgba(27, 42, 38, 0.18);
  border-radius: 999rpx;
  font-size: 22rpx;
  color: rgba(27, 42, 38, 0.6);
}

.mode-chip.on {
  border-color: $hm-primary-strong;
  background: $hm-primary-strong;
  color: #fff;
}

.mode-hint {
  display: block;
  margin-top: 10rpx;
  font-size: 20rpx;
  line-height: 1.5;
  color: rgba(27, 42, 38, 0.45);
}

.class-hint {
  display: block;
  margin-top: 12rpx;
  padding: 12rpx 16rpx;
  border-radius: 8rpx;
  background: rgba(180, 83, 9, 0.08);
  font-size: 20rpx;
  line-height: 1.5;
  color: #9a5b12;
}

.status {
  display: flex;
  align-items: center;
  font-size: 20rpx;
  color: rgba(27, 42, 38, 0.52);
}

.status-dot {
  width: 10rpx;
  height: 10rpx;
  margin-right: 8rpx;
  border-radius: 50%;
  background: $hm-accent;
}

.status--present .status-dot {
  background: #0f766e;
}

.status--leave .status-dot {
  background: #b45309;
}

.status--absent .status-dot {
  background: $hm-danger;
}

.remain {
  font-size: 20rpx;
  color: rgba(27, 42, 38, 0.46);
}

.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 56rpx 0 48rpx;
  border: 1rpx dashed $hm-rule;
  border-radius: 8rpx;
}

.empty-mark {
  font-family: $hm-serif;
  font-size: 40rpx;
  color: rgba(27, 42, 38, 0.3);
}

.empty-title {
  margin-top: 8rpx;
  font-size: 26rpx;
  color: $hm-ink;
}

.empty-sub {
  margin-top: 6rpx;
  font-size: 21rpx;
  color: rgba(27, 42, 38, 0.45);
}

.week-overview {
  margin-top: 38rpx;
  padding-top: 24rpx;
  border-top: 1rpx solid $hm-rule;
}

.overview-row {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  margin-top: 18rpx;
}

.overview-col {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
}

.overview-bar-wrap {
  display: flex;
  align-items: flex-end;
  height: 92rpx;
}

.overview-bar {
  width: 22rpx;
  border-radius: 3rpx 3rpx 0 0;
  background: rgba(15, 118, 110, 0.18);
}

.overview-bar--active {
  background: $hm-primary-strong;
}

.overview-count {
  margin-top: 6rpx;
  font-family: $hm-serif;
  font-size: 22rpx;
  font-weight: 700;
  color: $hm-ink;
}

.overview-label {
  font-size: 18rpx;
  color: rgba(27, 42, 38, 0.45);
}

.mask {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: flex;
  align-items: flex-end;
  background: rgba(15, 23, 42, 0.45);
}

.sheet {
  width: 100%;
  max-height: 90vh;
  overflow-y: auto;
  padding: 30rpx 24rpx calc(30rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  border-radius: 24rpx 24rpx 0 0;
  background: $hm-surface;
}

.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 22rpx;
}

.sheet-title {
  font-family: $hm-serif;
  font-size: 34rpx;
  font-weight: 700;
  color: $hm-ink;
}

.close {
  font-size: 23rpx;
  color: $hm-primary-strong;
}

.filter-chips {
  display: flex;
  flex-wrap: wrap;
  margin-bottom: 10rpx;
}

.fchip {
  margin: 0 10rpx 10rpx 0;
  padding: 8rpx 16rpx;
  border-radius: 999rpx;
  border: 1rpx solid $hm-rule;
  background: $hm-surface;
  font-size: 21rpx;
  color: $hm-muted;
}

.fchip.on {
  background: $hm-primary-strong;
  border-color: $hm-primary-strong;
  color: #fff;
}

.field {
  display: block;
  width: 100%;
  height: 84rpx;
  margin-bottom: 14rpx;
  padding: 0 20rpx;
  box-sizing: border-box;
  border: 1rpx solid $hm-rule;
  border-radius: 6rpx;
  background: $hm-surface;
  font-size: 26rpx;
  line-height: 84rpx;
  color: $hm-ink;
}

.picker {
  text-align: center;
}

.field-grid {
  display: flex;
  gap: 10rpx;
}

.field-grid picker {
  flex: 1;
}

.sheet-actions {
  display: flex;
  gap: 14rpx;
  margin-top: 10rpx;
}

.sheet-actions button {
  flex: 1;
  font-size: 25rpx;
}

.ghost {
  border: 1rpx solid $hm-rule;
  background: transparent;
  color: $hm-primary-strong;
}

.primary {
  background: $hm-primary-strong;
  color: #f8faf9;
}

.filter-bar {
  margin-top: 20rpx;
  padding: 14rpx 16rpx 10rpx;
  border: 1rpx solid $hm-rule;
  border-radius: 8rpx;
  background: $hm-surface;
}

.filter-line {
  display: flex;
  align-items: center;
}

.filter-line + .filter-line {
  margin-top: 10rpx;
}

.filter-label {
  width: 64rpx;
  flex-shrink: 0;
  font-size: 20rpx;
  letter-spacing: 2rpx;
  color: $hm-muted;
}

.filter-scroll {
  flex: 1;
  min-width: 0;
  white-space: nowrap;
}

.filter-row {
  display: inline-flex;
  gap: 8rpx;
}

.filter-chip {
  display: inline-flex;
  align-items: center;
  height: 52rpx;
  padding: 0 16rpx;
  border: 1rpx solid transparent;
  border-radius: 999rpx;
  font-size: 21rpx;
  color: rgba(27, 42, 38, 0.58);
}

.filter-chip.on {
  border-color: rgba(15, 118, 110, 0.28);
  background: rgba(15, 118, 110, 0.08);
  color: $hm-primary-strong;
  font-weight: 600;
}

.filter-manage {
  margin-left: 10rpx;
  padding: 8rpx 4rpx 8rpx 10rpx;
  font-size: 21rpx;
  color: $hm-primary-strong;
}

.course--unknown {
  border-color: rgba(179, 38, 30, 0.35);
  background: rgba(179, 38, 30, 0.06);
  color: $hm-danger;
}

.lesson-warn {
  display: block;
  margin-top: 6rpx;
  font-size: 19rpx;
  color: $hm-danger;
}

.field--empty {
  border-style: dashed;
  color: $hm-primary-strong;
  font-size: 22rpx;
}

.sheet-note {
  display: block;
  margin-bottom: 18rpx;
  font-size: 21rpx;
  line-height: 1.6;
  color: rgba(27, 42, 38, 0.55);
}

.type-add {
  display: flex;
  gap: 12rpx;
  margin-bottom: 18rpx;
}

.type-input {
  flex: 1;
  height: 80rpx;
  padding: 0 18rpx;
  box-sizing: border-box;
  border: 1rpx solid $hm-rule;
  border-radius: 6rpx;
  background: $hm-surface;
  font-size: 25rpx;
  color: $hm-ink;
}

.type-add-btn {
  width: 132rpx;
  height: 80rpx;
  line-height: 80rpx;
  padding: 0;
  border-radius: 6rpx;
  background: $hm-primary-strong;
  color: #f8faf9;
  font-size: 24rpx;
}

.type-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 34rpx 0;
  border: 1rpx dashed $hm-rule;
  border-radius: 8rpx;
}

.type-empty-title {
  font-size: 25rpx;
  color: $hm-ink;
}

.type-empty-sub {
  margin-top: 6rpx;
  font-size: 21rpx;
  color: rgba(27, 42, 38, 0.45);
}

.type-list {
  border-top: 1rpx solid $hm-rule;
}

.type-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20rpx 4rpx;
  border-bottom: 1rpx solid $hm-rule;
}

.type-copy {
  display: flex;
  flex-direction: column;
}

.type-name {
  font-size: 27rpx;
  color: $hm-ink;
}

.type-sub {
  margin-top: 4rpx;
  font-size: 19rpx;
  color: rgba(27, 42, 38, 0.4);
}

.type-mode {
  margin-right: 10rpx;
  padding: 1rpx 8rpx;
  border: 1rpx solid rgba(27, 42, 38, 0.16);
  border-radius: 4rpx;
  color: rgba(27, 42, 38, 0.55);
}

.type-mode--class {
  border-color: rgba(15, 118, 110, 0.35);
  color: $hm-primary-strong;
}

.type-del {
  padding: 10rpx 4rpx 10rpx 20rpx;
  font-size: 22rpx;
  color: $hm-danger;
}
</style>
