// 工作4线上冒烟：教师发布录播练习 → 学生任务可见。
// 用法：HM_BASE=... HM_PROBE_PHONE=... HM_PROBE_PASSWORD=... node scripts/dev/probe-work4.mjs
const base = (process.env.HM_BASE || "https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com").replace(/\/$/, "");
const phone = process.env.HM_PROBE_PHONE;
const password = process.env.HM_PROBE_PASSWORD;
if (!phone || !password) {
  console.error("missing HM_PROBE_PHONE / HM_PROBE_PASSWORD");
  process.exit(2);
}

let token = "";
let passed = 0;
let failed = 0;
function check(name, ok, detail = "") {
  if (ok) { passed++; console.log(`PASS ${name}`); }
  else { failed++; console.log(`FAIL ${name}${detail ? ` — ${detail}` : ""}`); }
}
async function call(method, path, body) {
  const res = await fetch(base + path, {
    method,
    headers: { "content-type": "application/json", ...(token ? { authorization: `Bearer ${token}` } : {}) },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await res.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  return { status: res.status, data };
}

const createdStudent = [];
const createdTask = [];

try {
  const health = await fetch(base + "/healthz");
  check("healthz", health.status === 200);

  const login = await call("POST", "/api/v1/auth/login", { phone, password });
  check("owner 登录", login.status === 200 && login.data?.token, `status=${login.status}`);
  token = login.data?.token || "";

  const list = await call("GET", "/api/v1/students?page=1&page_size=100&status=active");
  check("学员列表", list.status === 200);
  let student = (list.data?.items || []).find((s) => (s.course_tags || []).includes("recording"));
  if (!student) {
    const created = await call("POST", "/api/v1/students", {
      name: `录播冒烟-${Date.now() % 100000}`,
      grade: "g1",
      school: "",
      group_code: "class_active",
      course_tags: ["recording"],
    });
    check("临时录播学员创建", created.status === 201, `status=${created.status} ${JSON.stringify(created.data)}`);
    student = created.data?.student;
    if (student) createdStudent.push(student.id);
  }
  check("有录播课学员", Boolean(student?.id));

  const due = new Date(Date.now() + 86400000).toISOString();
  const task = await call("POST", "/api/v1/tasks", {
    title: `录播练习冒烟-${Date.now() % 100000}`,
    description: "线上冒烟，稍后删除",
    file_ids: [],
    type: "homework",
    course_type: "recording",
    due_at: due,
  });
  check("创建录播练习任务", task.status === 200 && task.data?.task?.course_type === "recording", `status=${task.status}`);
  const taskId = task.data?.task?.id;
  if (taskId) createdTask.push(taskId);

  if (taskId && student?.id) {
    const pub = await call("POST", `/api/v1/tasks/${taskId}/publish`, { student_ids: [student.id] });
    check("发布给录播学员", pub.status === 200, `status=${pub.status} ${JSON.stringify(pub.data)}`);

    const filter = await call("GET", "/api/v1/tasks?page=1&course_type=recording");
    const hit = (filter.data?.items || []).some((t) => t.id === taskId);
    check("教师列表按录播筛选可见", filter.status === 200 && hit);

    const detail = await call("GET", `/api/v1/tasks/${taskId}`);
    const assignment = (detail.data?.assignments || []).find((a) => a.student_id === student.id);
    check("任务已下发到学员", detail.status === 200 && Boolean(assignment), `status=${detail.status}`);
    check("assignment 带课型", assignment?.course_type === "recording", JSON.stringify(assignment || {}));

    const summary = await call("GET", `/api/v1/students/${student.id}/homework-summary`);
    check("学员作业汇总可查", summary.status === 200);
  }
} catch (err) {
  console.error("ERROR", err);
  failed++;
} finally {
  for (const id of createdTask) {
    let r = await call("DELETE", `/api/v1/tasks/${id}`);
    // 已发布任务必须先结束才能删除。
    if (r.status === 409) {
      await call("POST", `/api/v1/tasks/${id}/close`);
      r = await call("DELETE", `/api/v1/tasks/${id}`);
    }
    console.log(`cleanup task ${id}: ${r.status}`);
  }
  for (const id of createdStudent) {
    const r = await call("DELETE", `/api/v1/students/${id}?force=1`);
    console.log(`cleanup student ${id}: ${r.status}`);
  }
  console.log(`RESULT ${passed} passed, ${failed} failed`);
  process.exit(failed ? 1 : 0);
}
