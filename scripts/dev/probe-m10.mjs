// M10 线上冒烟：健康检查、owner/家长登录、标签筛选、任务筛选、周时段、录播服务、学情/作业汇总、资料 audience。
// 用法：$env:HM_PROBE_PASSWORD="..."; node scripts/dev/probe-m10.mjs
// 写操作仅包含「新建一条录播服务期并删除」，不创建学员/任务/预约。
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
  const token = r.json?.token;
  if (!token) throw new Error("owner 登录失败: " + r.text.slice(0, 200));

  r = await call("GET", "/api/v1/students?page=1&page_size=5", null, token);
  check("学员列表 200", r.status === 200, `total=${r.json?.total ?? "?"}`);
  const student = r.json?.items?.[0];
  const studentId = student?.id;
  check("存在可测试学员", !!studentId, student ? `${student.name}/${student.grade}` : "");
  check("学员返回 course_tags", Array.isArray(student?.course_tags));

  r = await call("GET", "/api/v1/students?page=1&page_size=5&groups=one_on_one&grades=g1,g2&courses=class", null, token);
  check("学员组合筛选 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);
  const filtered = r.json?.items ?? [];
  check("筛选结果符合 one_on_one", filtered.every((s) => s.group_code === "one_on_one"), `count=${filtered.length}`);

  r = await call("GET", "/api/v1/tasks?page=1&course_type=class&grade=g1&from=2026-01-01T00:00:00Z&to=2027-12-31T00:00:00Z", null, token);
  check("任务时间/课程/年级筛选 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);

  r = await call("GET", "/api/v1/slots?from=2026-11-23T00:00:00Z&to=2026-12-07T00:00:00Z", null, token);
  check("周时段范围查询 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);
  const slots = r.json?.items ?? [];
  const booked = slots.find((s) => s.booking_id);
  if (booked) {
    check("已预约 slot 含学员详情", !!booked.student_id && "grade" in booked && "guardian_name" in booked,
      `student=${booked.student_name} attendance=${booked.attendance || "-"}`);
  } else {
    check("slot 基础字段完整", slots.every((s) => "start_at" in s && "status" in s), `未找到已预约时段（跳过详情校验）`);
  }

  r = await call("GET", "/api/v1/recording-services", null, token);
  check("录播服务总览 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);

  if (studentId) {
    r = await call("GET", `/api/v1/students/${studentId}/observations`, null, token);
    check("学情时间线 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);
    r = await call("GET", `/api/v1/students/${studentId}/homework-summary`, null, token);
    check("作业汇总 200", r.status === 200, `total=${r.json?.total ?? "?"} overdue=${r.json?.overdue ?? "?"}`);
    r = await call("GET", `/api/v1/students/${studentId}/recording-services`, null, token);
    check("学员录播服务 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);

    // 写路径：新建一条临时服务期，确认列表可见后删除。
    const name = `冒烟临时-${Date.now()}`;
    r = await call("POST", `/api/v1/students/${studentId}/recording-services`, {
      name,
      start_at: "2027-01-01T00:00:00+08:00",
      end_at: "2027-04-01T00:00:00+08:00",
      note: "probe-m10 自动清理",
    }, token);
    check("录播服务新建 201", r.status === 201, `status=${r.status}`);
    const serviceId = r.json?.service?.id || r.json?.id;
    if (serviceId) {
      r = await call("GET", `/api/v1/students/${studentId}/recording-services`, null, token);
      check("新建后列表可见", (r.json?.items ?? []).some((s) => s.id === serviceId), `count=${r.json?.items?.length ?? "?"}`);
      const created = (r.json?.items ?? []).find((s) => s.id === serviceId);
      check("录播服务返回学员姓名", !!created?.student_name, `student_name=${created?.student_name || ""}`);
      r = await call("DELETE", `/api/v1/students/${studentId}/recording-services/${serviceId}`, null, token);
      check("录播服务删除 200", r.status === 200, `status=${r.status}`);
    }
  }

  r = await call("GET", "/api/v1/materials?page=1&page_size=5", null, token);
  check("资料列表 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);
  const materialId = r.json?.items?.[0]?.id;
  if (materialId) {
    r = await call("GET", `/api/v1/materials/${materialId}/audiences`, null, token);
    check("资料 audience 读取 200", r.status === 200, `key=${Object.keys(r.json || {}).join(",")}`);
  }

  r = await call("POST", "/api/v1/auth/guardian/login", { phone: GUARDIAN_PHONE, password: GUARDIAN_PASSWORD });
  check("家长登录", r.status === 200 && !!r.json?.token, `status=${r.status}`);
  const gt = r.json?.token;
  if (gt) {
    r = await call("GET", "/api/v1/portal/home", null, gt);
    check("门户首页 200", r.status === 200, `students=${r.json?.students?.length ?? "?"}`);
    const sid = r.json?.students?.[0]?.id;
    if (sid) {
      r = await call("GET", `/api/v1/portal/recording-submissions?student_id=${sid}&page=1&page_size=10`, null, gt);
      check("家长录播提交列表 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);
      r = await call("GET", `/api/v1/portal/recording-services?student_id=${sid}`, null, gt);
      check("家长录播服务 200", r.status === 200, `count=${r.json?.items?.length ?? "?"}`);
    }
  }

  console.log(`\nRESULT total=${pass + fail} pass=${pass} fail=${fail}`);
  if (fail > 0) process.exit(1);
}

main().catch((e) => {
  console.error("SMOKE ERROR", e.message);
  process.exit(1);
});
