// 录播提交删除链路线上冒烟：家长删 pending、已反馈拒绝、教师可删；并顺带验证 student_name 修复。
// 用法：$env:HM_PROBE_PASSWORD="..."; node scripts/dev/probe-m10-delete.mjs
const BASE = process.env.HM_BASE || "https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com";
const OWNER_PHONE = process.env.HM_PROBE_PHONE || "";
const OWNER_PASSWORD = process.env.HM_PROBE_PASSWORD || "";
const GUARDIAN_PHONE = process.env.HM_GUARDIAN_PHONE || "";
const GUARDIAN_PASSWORD = process.env.HM_GUARDIAN_PASSWORD || "";
const missingEnv = [
  ["HM_PROBE_PHONE", OWNER_PHONE],
  ["HM_PROBE_PASSWORD", OWNER_PASSWORD],
  ["HM_GUARDIAN_PHONE", GUARDIAN_PHONE],
  ["HM_GUARDIAN_PASSWORD", GUARDIAN_PASSWORD],
].filter(([, v]) => !v).map(([k]) => k);
if (missingEnv.length) {
  console.error(`缺少环境变量: ${missingEnv.join(", ")}`);
  process.exit(2);
}

let pass = 0;
let fail = 0;
function check(name, ok, detail = "") {
  if (ok) {
    pass += 1;
    console.log(`PASS ${name}${detail ? "  " + detail : ""}`);
  } else {
    fail += 1;
    console.log(`FAIL ${name}${detail ? "  " + detail : ""}`);
  }
}

async function call(method, path, body, token) {
  const res = await fetch(BASE + path, {
    method,
    headers: {
      "content-type": "application/json",
      ...(token ? { authorization: `Bearer ${token}` } : {}),
    },
    body: body === undefined || body === null ? undefined : JSON.stringify(body),
  });
  const text = await res.text();
  let json = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = null;
  }
  return { status: res.status, json, text };
}

async function main() {
  if (!OWNER_PASSWORD) {
    console.error("缺少 HM_PROBE_PASSWORD");
    process.exit(2);
  }

  let r = await call("GET", "/healthz");
  check("healthz 200", r.status === 200, `version=${r.json?.version}`);

  r = await call("POST", "/api/v1/auth/login", { phone: OWNER_PHONE, password: OWNER_PASSWORD });
  check("owner 登录", r.status === 200 && !!r.json?.token, `status=${r.status}`);
  const teacher = r.json?.token;
  if (!teacher) throw new Error("owner 登录失败: " + r.text.slice(0, 200));

  // 新路由是否存在：带鉴权访问不存在的 id，应返回业务 404 而不是框架 404。
  r = await call("DELETE", "/api/v1/recording-submissions/not-exist-id", null, teacher);
  check("教师删除路由存在", r.status === 404 && r.json?.reason === "RECORDING_SUBMISSION_NOT_FOUND",
    `status=${r.status} reason=${r.json?.reason ?? "-"}`);

  r = await call("GET", "/api/v1/recording-services", null, teacher);
  const services = r.json?.items ?? [];
  check("录播服务列表 200", r.status === 200, `count=${services.length}`);
  if (services.length > 0) {
    check("录播服务 student_name 非空", services.every((s) => !!s.student_name),
      services.slice(0, 3).map((s) => s.student_name || "(空)").join(","));
  }

  r = await call("POST", "/api/v1/auth/guardian/login", { phone: GUARDIAN_PHONE, password: GUARDIAN_PASSWORD });
  check("家长登录", r.status === 200 && !!r.json?.token, `status=${r.status}`);
  const guardian = r.json?.token;
  if (!guardian) throw new Error("家长登录失败: " + r.text.slice(0, 200));

  r = await call("GET", "/api/v1/portal/home", null, guardian);
  const studentId = r.json?.students?.[0]?.id;
  check("家长门户有学员", !!studentId, studentId || "");
  if (!studentId) throw new Error("家长未绑定学员，无法测试");

  const created = [];
  const title = `删除冒烟-${Date.now()}`;

  // 1) 家长删自己的 pending
  r = await call("POST", "/api/v1/portal/recording-submissions",
    { student_id: studentId, title, note: "pending 删除测试", file_ids: [] }, guardian);
  check("家长创建提交", r.status === 201 && !!r.json?.submission?.id, `status=${r.status}`);
  const pendingId = r.json?.submission?.id;
  if (pendingId) created.push(pendingId);

  r = await call("DELETE", `/api/v1/portal/recording-submissions/${pendingId}`, null, guardian);
  check("家长删除 pending", r.status === 200, `status=${r.status}`);

  r = await call("GET", `/api/v1/portal/recording-submissions?student_id=${studentId}&page=1&page_size=50`, null, guardian);
  check("删除后列表不含该条", !(r.json?.items ?? []).some((x) => x.id === pendingId));

  // 2) 已反馈：家长 409，教师可删
  r = await call("POST", "/api/v1/portal/recording-submissions",
    { student_id: studentId, title: title + "-已反馈", note: "反馈后删除测试", file_ids: [] }, guardian);
  const reviewedId = r.json?.submission?.id;
  check("家长创建第二条", r.status === 201 && !!reviewedId, `status=${r.status}`);
  if (reviewedId) created.push(reviewedId);

  r = await call("PATCH", `/api/v1/recording-submissions/${reviewedId}/review`,
    { status: "reviewed", feedback: "冒烟反馈", score: 90 }, teacher);
  check("教师反馈提交", r.status === 200, `status=${r.status}`);

  r = await call("DELETE", `/api/v1/portal/recording-submissions/${reviewedId}`, null, guardian);
  check("家长删已反馈被拒 409", r.status === 409 && r.json?.reason === "RECORDING_SUBMISSION_LOCKED",
    `status=${r.status} reason=${r.json?.reason ?? "-"}`);

  r = await call("DELETE", `/api/v1/recording-submissions/${reviewedId}`, null, teacher);
  check("教师删已反馈", r.status === 200, `status=${r.status}`);

  // 清理失败残留
  for (const id of created) {
    await call("DELETE", `/api/v1/recording-submissions/${id}`, null, teacher);
  }

  console.log(`\n${pass} passed, ${fail} failed`);
  process.exit(fail === 0 ? 0 : 1);
}

main().catch((err) => {
  console.error(err);
  process.exit(2);
});
