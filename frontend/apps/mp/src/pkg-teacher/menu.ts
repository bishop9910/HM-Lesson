interface Entry {
  section: string;
  key: string;
  title: string;
  icon: string;
  access?: "owner" | "system";
}
const entries: Entry[] = [
  { section: "教学", key: "tasks", title: "任务与作业", icon: "edit" },
  { section: "教学", key: "reviews", title: "待批阅", icon: "list" },
  { section: "教学", key: "recording", title: "录播反馈", icon: "read" },
  { section: "教学", key: "archive", title: "作业档案", icon: "books" },
  { section: "教学", key: "materials", title: "资料库", icon: "folder" },
  { section: "教学", key: "notices", title: "通知与回执", icon: "notification" },
  { section: "课表", key: "schedule", title: "排课表与点名", icon: "calendar" },
  { section: "课表", key: "slots", title: "可预约时段", icon: "time" },
  { section: "课表", key: "bookings", title: "预约审核与消课", icon: "list" },
  { section: "课表", key: "classes", title: "班课", icon: "usergroup" },
  { section: "学员", key: "students", title: "学员档案", icon: "usergroup" },
  { section: "学员", key: "lessons", title: "课时台账", icon: "time" },
  { section: "学员", key: "guardians", title: "家长账号", icon: "user", access: "owner" },
  { section: "学员", key: "import", title: "导入学员", icon: "user-add", access: "owner" },
  { section: "我的", key: "board", title: "经营看板", icon: "chart-bar" },
  { section: "我的", key: "messages", title: "消息中心", icon: "notification" },
  { section: "我的", key: "staff", title: "成员管理", icon: "usergroup", access: "owner" },
  { section: "我的", key: "system", title: "系统维护", icon: "app", access: "system" },
  { section: "我的", key: "password", title: "修改密码", icon: "edit" },
];

export function teacherMenu(section: string, session: { isOwner: boolean; isSystem: boolean }) {
  return entries.filter(item => item.section === section &&
    (!item.access || (item.access === "owner" ? session.isOwner : session.isSystem)));
}
