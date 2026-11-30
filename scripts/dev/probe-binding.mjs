// 工作 0/1 线上冒烟：家长解归档联动、1054 门户详情、邀请码预览/加绑/幂等、家长账号列表/停用/解绑、发码记录。
// 用法：$env:HM_PROBE_PHONE="system"; $env:HM_PROBE_PASSWORD="..."; node scripts/dev/probe-binding.mjs
const BASE = process.env.HM_BASE || "https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com";
const OWNER_PHONE = process.env.HM_PROBE_PHONE || "";
const OWNER_PASSWORD = process.env.HM_PROBE_PASSWORD || "";
if (!OWNER_PHONE || !OWNER_PASSWORD) {
  console.error("缺少 HM_PROBE_PHONE / HM_PROBE_PASSWORD");
  process.exit(2);
}

let pass = 0;
let fail = 0;
const created = { students: [], guardian: "" };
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

async function createStudent(teacher, name, group) {
  const r = await call("POST", "/api/v1/students", {
    name, grade: "g1", school: "探针学校", group_code: group, status: "active",
  }, teacher);
  if (r.status !== 201) throw new Error(`创建学员失败 ${r.status} ${r.text.slice(0, 200)}`);
  created.students.push(r.json.student.id);
  return r.json.student;
}

async function main() {
  let r = await call("GET", "/healthz");
  check("healthz 200", r.status === 200, `version=${r.json?.version}`);

  r = await call("POST", "/api/v1/auth/login", { phone: OWNER_PHONE, password: OWNER_PASSWORD });
  check("owner 登录", r.status === 200 && !!r.json?.token, `status=${r.status}`);
  const teacher = r.json?.token;
  if (!teacher) throw new Error("owner 登录失败: " + r.text.slice(0, 200));

  const suffix = String(Date.now()).slice(-6);
  const a = await createStudent(teacher, `探针绑定A-${suffix}`, "one_on_one");
  const b = await createStudent(teacher, `探针绑定B-${suffix}`, "one_on_one");

  r = await call("POST", `/api/v1/students/${a.id}/binding-codes`, null, teacher);
  check("生成邀请码 A", r.status === 201 && /^\d{6}$/.test(r.json?.code || ""), `status=${r.status}`);
  const codeA = r.json?.code;

  const phone = `139${String(Date.now()).slice(-8)}`;
  r = await call("POST", "/api/v1/auth/guardian/login", {
    phone, code: codeA, password: "Probe1234",
  });
  check("家长凭码首次登录", r.status === 200 && !!r.json?.token, `status=${r.status}`);
  const guardian = r.json?.token;
  const gid = r.json?.guardian?.id;
  created.guardian = gid;
  if (!guardian || !gid) throw new Error("家长登录失败: " + r.text.slice(0, 200));

  r = await call("POST", `/api/v1/students/${b.id}/binding-codes`, null, teacher);
  const codeB = r.json?.code;
  check("生成邀请码 B", r.status === 201 && /^\d{6}$/.test(codeB || ""));

  r = await call("POST", "/api/v1/portal/binding-codes/preview", { code: codeB }, guardian);
  check("预览邀请码返回学员卡片", r.status === 200 && r.json?.student?.id === b.id && r.json?.already_bound === false,
    `status=${r.status} student=${r.json?.student?.name ?? "-"}`);

  r = await call("POST", "/api/v1/portal/binding-codes/redeem", { code: codeB }, guardian);
  check("加绑第二个学员", r.status === 200 && r.json?.already_bound === false, `status=${r.status}`);

  r = await call("POST", "/api/v1/portal/binding-codes/redeem", { code: codeB }, guardian);
  check("重复加绑幂等", r.status === 200 && r.json?.already_bound === true, `status=${r.status}`);

  r = await call("GET", `/api/v1/students/${b.id}/guardians`, null, teacher);
  const g = (r.json?.items || []).find((x) => x.guardian_id === gid);
  check("学员家长列表含新家长", r.status === 200 && !!g && g.phone === phone, `status=${r.status}`);

  r = await call("GET", `/api/v1/students/${a.id}/binding-codes`, null, teacher);
  const rec = (r.json?.items || []).find((x) => x.code === codeA);
  check("发码记录可追溯", r.status === 200 && !!rec && rec.used_by_phone === phone && !!rec.used_at,
    `status=${r.status} created_by=${rec?.created_by_name ?? "-"}`);

  r = await call("DELETE", `/api/v1/students/${b.id}/guardians/${gid}`, null, teacher);
  check("解除第二个学员绑定", r.status === 200, `status=${r.status}`);
  r = await call("GET", `/api/v1/students/${b.id}/guardians`, null, teacher);
  check("解除后列表为空", r.status === 200 && (r.json?.items || []).length === 0);

  // 只剩 A 一个在读学员时，归档应停用家长；解归档应恢复。
  r = await call("PATCH", `/api/v1/students/${a.id}`, { status: "graduated" }, teacher);
  check("学员结课归档", r.status === 200, `status=${r.status}`);
  r = await call("GET", `/api/v1/students/${a.id}/guardians`, null, teacher);
  const archived = (r.json?.items || []).find((x) => x.guardian_id === gid);
  check("归档唯一在读学员后家长停用", archived?.status === "disabled", `status=${archived?.status ?? "-"}`);

  r = await call("PATCH", `/api/v1/students/${a.id}`, { status: "active" }, teacher);
  check("解除归档", r.status === 200, `status=${r.status}`);
  r = await call("GET", `/api/v1/students/${a.id}/guardians`, null, teacher);
  const restored = (r.json?.items || []).find((x) => x.guardian_id === gid);
  check("解归档家长恢复 active", restored?.status === "active", `status=${restored?.status ?? "-"}`);

  r = await call("GET", `/api/v1/portal/students/${a.id}`, null, guardian);
  check("家长查看学员详情（1054 修复）", r.status === 200, `status=${r.status}`);

  r = await call("POST", "/api/v1/bookings/not-exist-id/approve", null, teacher);
  check("预约审核路由存在", r.status === 404 && r.json?.reason === "BOOKING_NOT_FOUND",
    `status=${r.status} reason=${r.json?.reason ?? "-"}`);

  r = await call("PATCH", `/api/v1/students/${a.id}/guardians/${gid}`, { status: "disabled" }, teacher);
  check("老师停用家长", r.status === 200, `status=${r.status}`);

  r = await call("DELETE", `/api/v1/students/${a.id}/guardians/${gid}`, null, teacher);
  check("解除第一个学员绑定", r.status === 200, `status=${r.status}`);

  r = await call("GET", "/api/v1/guardians?status=disabled", null, teacher);
  const disabled = (r.json?.items || []).find((x) => x.id === gid);
  check("无在读学员后家长停用", !!disabled, `found=${!!disabled}`);

  r = await call("POST", "/api/v1/students/" + a.id + "/binding-codes", null, teacher);
  const codeA2 = r.json?.code;
  r = await call("POST", "/api/v1/portal/binding-codes/redeem", { code: codeA2 }, guardian);
  check("停用家长可凭新码恢复", r.status === 200, `status=${r.status}`);
}

async function cleanup(teacher) {
  if (!teacher) return;
  for (const id of created.students) {
    const r = await call("DELETE", `/api/v1/students/${id}`, null, teacher);
    console.log(`CLEAN student ${id} -> ${r.status}`);
  }
  if (created.guardian) {
    const r = await call("DELETE", `/api/v1/guardians/${created.guardian}`, null, teacher);
    console.log(`CLEAN guardian ${created.guardian} -> ${r.status}`);
  }
}

let teacher = "";
try {
  await main();
} catch (err) {
  fail += 1;
  console.log(`FAIL 异常: ${err instanceof Error ? err.message : String(err)}`);
} finally {
  // main 内部的 teacher 不可见，这里重新登录一次做清理。
  const login = await call("POST", "/api/v1/auth/login", { phone: OWNER_PHONE, password: OWNER_PASSWORD });
  teacher = login.json?.token || "";
  await cleanup(teacher);
  console.log(`\n${pass} passed, ${fail} failed`);
  process.exit(fail ? 1 : 0);
}
