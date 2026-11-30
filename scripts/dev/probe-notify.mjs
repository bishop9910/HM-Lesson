// 教师站内通知冒烟：学员提交作业后，任务创建人应收到一条 assignment_submitted。
// 用法：node scripts/dev/probe-notify.mjs
const BASE = process.env.HM_BASE ?? "https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com";
const OWNER_PHONE = process.env.HM_PROBE_PHONE ?? "18852390970";
const OWNER_PASSWORD = process.env.HM_PROBE_PASSWORD ?? "hm123456";

let passed = 0;
let failed = 0;
const cleanup = [];

function check(name, ok, detail) {
  if (ok) {
    passed += 1;
    console.log(`  ok   ${name}`);
  } else {
    failed += 1;
    console.log(`  FAIL ${name}${detail ? ` :: ${JSON.stringify(detail)}` : ""}`);
  }
}

async function call(method, path, body, token) {
  const res = await fetch(BASE + path, {
    method,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  let json = null;
  try {
    json = await res.json();
  } catch {
    /* empty body */
  }
  return { status: res.status, body: json };
}

const stamp = Date.now().toString().slice(-6);
let owner;
let student;
let guardian;
let task;

try {
  let r = await call("GET", "/healthz");
  check("healthz", r.status === 200 && r.body?.status === "ok", r);

  r = await call("POST", "/api/v1/auth/login", { phone: OWNER_PHONE, password: OWNER_PASSWORD });
  check("owner 登录", r.status === 200 && !!r.body?.token, r.status);
  owner = r.body?.token;

  r = await call("POST", "/api/v1/staff/notifications/read-all", null, owner);
  check("清空未读", r.status === 200, r.status);

  r = await call("POST", "/api/v1/students", {
    name: `通知冒烟-${stamp}`,
    grade: "g1",
    group_code: "one_on_one",
    course_tags: ["one_on_one"],
  }, owner);
  check("建临时学员", r.status === 201, r);
  student = r.body?.student;
  if (student?.id) cleanup.push(["DELETE", `/api/v1/students/${student.id}?force=1`, undefined, owner]);

  r = await call("POST", `/api/v1/students/${student.id}/binding-codes`, null, owner);
  check("生成绑定码", (r.status === 200 || r.status === 201) && !!r.body?.code, r);
  const code = r.body?.code;

  r = await call("POST", `/api/v1/lesson-accounts/${student.id}/purchase`, {
    hours: 2,
    reason: "通知冒烟",
  }, owner);
  check("充值课时", r.status === 200, r.status);

  const phone = `139${String(Date.now()).slice(-8)}`;
  r = await call("POST", "/api/v1/auth/guardian/login", {
    phone,
    code,
    password: "Probe1234",
  });
  check("家长凭码首次登录", r.status === 200 && !!r.body?.token, r.status);
  guardian = r.body?.token;
  const guardianId = r.body?.guardian?.id ?? r.body?.guardian_id;
  if (guardianId) cleanup.push(["DELETE", `/api/v1/guardians/${guardianId}`, undefined, owner]);

  const due = new Date(Date.now() + 86400000).toISOString();
  r = await call("POST", "/api/v1/tasks", {
    title: `通知冒烟作业-${stamp}`,
    description: "验证教师站内提醒",
    type: "homework",
    course_type: "one_on_one",
    grades: ["g1"],
    due_at: due,
  }, owner);
  check("建任务", r.status === 200, r);
  task = r.body?.task;
  if (task?.id) cleanup.unshift(["DELETE", `/api/v1/tasks/${task.id}`, undefined, owner]);

  r = await call("POST", `/api/v1/tasks/${task.id}/publish`, { student_ids: [student.id] }, owner);
  check("发布给学员", r.status === 200, r);

  r = await call("GET", `/api/v1/portal/tasks?student_id=${student.id}`, undefined, guardian);
  check("家长看到任务", r.status === 200 && Array.isArray(r.body?.items) && r.body.items.length > 0, r.status);
  const assignmentId = r.body?.items?.[0]?.id;

  r = await call("POST", `/api/v1/portal/tasks/${assignmentId}/submit`, {
    text: "通知冒烟提交",
    file_ids: [],
  }, guardian);
  check("家长提交作业", r.status === 200, r);

  await new Promise((resolve) => setTimeout(resolve, 1200));
  r = await call("GET", "/api/v1/staff/notifications?limit=10", undefined, owner);
  const items = r.body?.items ?? [];
  const hit = items.find((n) => n.kind === "assignment_submitted" && n.ref_id);
  check("教师收到 assignment_submitted", r.status === 200 && !!hit, r.body);
  if (hit) check("消息带任务/学员信息", !!hit.title && !!hit.student_id, hit);

  r = await call("GET", "/api/v1/staff/notifications/unread-count", undefined, owner);
  check("未读计数 > 0", r.status === 200 && r.body?.unread > 0, r.body);

  if (hit) {
    r = await call("POST", `/api/v1/staff/notifications/${hit.id}/read`, null, owner);
    check("标记已读", r.status === 200, r.status);
  }

  // 预约申请也应给时段老师写一条站内提醒。
  const tomorrow = new Date(Date.now() + 86400000);
  const ymd = tomorrow.toISOString().slice(0, 10);
  r = await call("POST", "/api/v1/slots", {
    start_at: `${ymd}T10:00:00+08:00`,
    end_at: `${ymd}T11:00:00+08:00`,
    note: "通知冒烟时段",
  }, owner);
  check("开临时时段", r.status === 201, r);
  const slot = r.body?.slot;
  if (slot?.id) cleanup.unshift(["DELETE", `/api/v1/slots/${slot.id}`, undefined, owner]);

  r = await call("POST", "/api/v1/portal/bookings", {
    slot_id: slot.id,
    student_id: student.id,
    note: "通知冒烟预约",
  }, guardian);
  check("家长提交预约", r.status === 201, r);
  const bookingId = r.body?.booking?.id;
  if (bookingId) {
    cleanup.unshift(["POST", `/api/v1/portal/bookings/${bookingId}/cancel`, null, guardian]);
  }

  await new Promise((resolve) => setTimeout(resolve, 800));
  r = await call("GET", "/api/v1/staff/notifications?limit=10", undefined, owner);
  const bookingHit = (r.body?.items ?? []).find((n) => n.kind === "booking_requested" && n.ref_id === bookingId);
  check("教师收到 booking_requested", r.status === 200 && !!bookingHit, r.body);
} catch (err) {
  failed += 1;
  console.error("unexpected", err);
} finally {
  for (const [method, path, body, token] of cleanup) {
    try {
      const r = await call(method, path, body, token);
      console.log(`  clean ${method} ${path} -> ${r.status}`);
    } catch (err) {
      console.log(`  clean failed ${path}: ${err}`);
    }
  }
  console.log(`\n${passed} passed, ${failed} failed`);
  process.exit(failed === 0 ? 0 : 1);
}
