use rusqlite::{params, Connection};
use serde::{Deserialize, Serialize};
use serde_json::{json, Map, Value};
use sha2::{Digest, Sha256};
use std::collections::HashSet;
use std::env;
use std::fs;
use std::path::Path;

#[derive(Deserialize)]
struct Step {
    name: String,
    op: String,
    #[serde(default)]
    approved: bool,
    #[serde(default)]
    by: String,
    #[serde(default)]
    lease_owner: String,
    #[serde(default)]
    reason: String,
    expect: String,
    impact: Option<Value>,
}

#[derive(Deserialize)]
struct ApprovalCorpus {
    gate_spec: Vec<Map<String, Value>>,
    action_class: String,
    steps: Vec<Step>,
}

#[derive(Debug, Serialize, Deserialize, PartialEq)]
struct Row {
    action_class: String,
    impact: Value,
    state: String,
    decided_by: String,
    reason: String,
}

#[derive(Serialize)]
struct ManifestSections {
    markdown: String,
    sarif: String,
    json: String,
}

#[derive(Serialize)]
struct ManifestFiles {
    #[serde(rename = "report.md")]
    report_md: String,
    #[serde(rename = "findings.json")]
    findings_json: String,
    #[serde(rename = "report.sarif")]
    report_sarif: String,
}

#[derive(Serialize)]
struct ManifestBody {
    version: u8,
    sections: ManifestSections,
    files: ManifestFiles,
    report_sha256: String,
}

#[derive(Serialize)]
struct Manifest {
    version: u8,
    sections: ManifestSections,
    files: ManifestFiles,
    report_sha256: String,
    manifest_sha256: String,
}

struct Record {
    action_class: String,
    impact: Value,
    state: String,
    decided_by: Option<String>,
    reason: String,
}

struct Gate {
    allowed: HashSet<String>,
    records: Vec<Record>,
}

impl Gate {
    fn new(spec: &[Map<String, Value>]) -> Gate {
        let mut allowed = HashSet::new();
        for item in spec {
            if let Some(name) = item.get("action_class").and_then(Value::as_str) {
                allowed.insert(name.to_string());
            }
        }
        Gate { allowed, records: Vec::new() }
    }

    fn require(&mut self, action: &str, impact: Value) -> Result<(), String> {
        if !self.allowed.contains(action) {
            return Err("NoApprovalGate".to_string());
        }
        if self.records.iter().any(|r| r.action_class == action && r.state == "APPROVED") {
            return Ok(());
        }
        self.records.push(Record {
            action_class: action.to_string(),
            impact,
            state: "PENDING".to_string(),
            decided_by: None,
            reason: String::new(),
        });
        Err("ApprovalRequired".to_string())
    }

    fn decide(&mut self, action: &str, approved: bool, by: &str, owner: &str, reason: &str) -> (String, Result<(), String>) {
        let Some(record) = self.records.iter_mut().rev().find(|r| r.action_class == action && r.state == "PENDING") else {
            return (String::new(), Err("no_pending_approval".to_string()));
        };
        record.decided_by = Some(by.to_string());
        if by == owner {
            record.state = "REJECTED".to_string();
            record.reason = if reason.is_empty() { "self_approval".to_string() } else { reason.to_string() };
            return (record.state.clone(), Err("PermissionError".to_string()));
        }
        record.state = if approved { "APPROVED" } else { "REJECTED" }.to_string();
        record.reason = reason.to_string();
        (record.state.clone(), Ok(()))
    }

    fn rows(&self) -> Vec<Row> {
        self.records.iter().map(|r| Row {
            action_class: r.action_class.clone(),
            impact: r.impact.clone(),
            state: r.state.clone(),
            decided_by: r.decided_by.clone().unwrap_or_default(),
            reason: r.reason.clone(),
        }).collect()
    }
}

fn read_file(path: &Path) -> Result<String, String> {
    fs::read_to_string(path).map_err(|e| format!("{}: {e}", path.display()))
}

fn parse_value(path: &Path) -> Result<Value, String> {
    let text = read_file(path)?;
    serde_json::from_str(&text).map_err(|e| format!("{}: {e}", path.display()))
}

fn sha256_hex(data: &[u8]) -> String {
    let mut hasher = Sha256::new();
    hasher.update(data);
    format!("{:x}", hasher.finalize())
}

fn canonical(value: &Value) -> Result<String, String> {
    serde_json::to_string(value).map_err(|e| format!("canonical json: {e}"))
}

fn check_approval(corpus: &Path) -> Result<(Map<String, Value>, Vec<Row>), String> {
    let doc: ApprovalCorpus = serde_json::from_value(parse_value(&corpus.join("approval-flow-v1.json"))?)
        .map_err(|e| format!("approval corpus: {e}"))?;
    let mut gate = Gate::new(&doc.gate_spec);
    let mut default_gate = Gate::new(&[]);
    let mut observed = Map::new();
    for step in &doc.steps {
        let impact = step.impact.clone().unwrap_or_else(|| json!({}));
        let got = match step.op.as_str() {
            "require_default" => default_gate.require(&doc.action_class, impact)
                .err().unwrap_or_else(|| "ALLOWED".to_string()),
            "require" => gate.require(&doc.action_class, impact)
                .err().unwrap_or_else(|| "ALLOWED".to_string()),
            "decide" => {
                let (state, outcome) = gate.decide(&doc.action_class, step.approved, &step.by, &step.lease_owner, &step.reason);
                outcome.err().unwrap_or(state)
            }
            other => return Err(format!("unknown step op {other}")),
        };
        if got != step.expect {
            return Err(format!("step {}: got {} want {}", step.name, got, step.expect));
        }
        observed.insert(step.name.clone(), Value::String(got));
    }
    let persisted = persist_rows(&gate.rows())?;
    Ok((observed, persisted))
}

fn persist_rows(rows: &[Row]) -> Result<Vec<Row>, String> {
    let path = std::env::temp_dir().join(format!("hos-ares-rust-{}.sqlite", std::process::id()));
    if path.exists() {
        let _ = fs::remove_file(&path);
    }
    let conn = Connection::open(&path).map_err(|e| format!("sqlite open: {e}"))?;
    conn.execute_batch(
        "CREATE TABLE approvals (
            id TEXT PRIMARY KEY, task_id TEXT NOT NULL, action_class TEXT NOT NULL,
            impact_json TEXT NOT NULL, state TEXT NOT NULL, requested_at INTEGER NOT NULL,
            decided_at INTEGER, decided_by TEXT, reason TEXT
        )",
    ).map_err(|e| format!("sqlite schema: {e}"))?;
    for (index, row) in rows.iter().enumerate() {
        let impact = serde_json::to_string(&row.impact).map_err(|e| format!("sqlite impact: {e}"))?;
        conn.execute(
            "INSERT INTO approvals (id, task_id, action_class, impact_json, state, requested_at, decided_at, decided_by, reason) VALUES (?1,?2,?3,?4,?5,?6,?7,?8,?9)",
            params![
                format!("id-{}", index + 1), "T-CORPUS", row.action_class, impact, row.state,
                index as i64, Option::<i64>::None, row.decided_by, row.reason
            ],
        ).map_err(|e| format!("sqlite insert: {e}"))?;
    }
    drop(conn);
    let read = Connection::open(&path).map_err(|e| format!("sqlite reopen: {e}"))?;
    let mut stmt = read.prepare(
        "SELECT action_class, impact_json, state, decided_by, reason FROM approvals ORDER BY rowid",
    ).map_err(|e| format!("sqlite select: {e}"))?;
    let mapped = stmt.query_map([], |row| {
        Ok((
            row.get::<_, String>(0)?,
            row.get::<_, String>(1)?,
            row.get::<_, String>(2)?,
            row.get::<_, String>(3)?,
            row.get::<_, String>(4)?,
        ))
    }).map_err(|e| format!("sqlite query: {e}"))?;
    let mut out = Vec::new();
    for item in mapped {
        let (action_class, impact_json, state, decided_by, reason) =
            item.map_err(|e| format!("sqlite row: {e}"))?;
        let impact: Value = serde_json::from_str(&impact_json).map_err(|e| format!("sqlite impact json: {e}"))?;
        out.push(Row { action_class, impact, state, decided_by, reason });
    }
    drop(stmt);
    drop(read);
    let _ = fs::remove_file(&path);
    Ok(out)
}

fn check_capsule_chain(corpus: &Path) -> Result<(Vec<Value>, bool), String> {
    let doc = parse_value(&corpus.join("capsule-chain-v1.json"))?;
    let bodies = doc["probe_bodies"].as_array().ok_or("probe_bodies missing")?;
    let expected = doc["expected_chain"].as_array().ok_or("expected_chain missing")?;
    let genesis = doc["genesis_prev_sha256"].as_str().ok_or("genesis missing")?.to_string();
    let mut prev = genesis.clone();
    let mut first: Option<Value> = None;
    let mut chain = Vec::new();
    for (index, body) in bodies.iter().enumerate() {
        let name = body.as_str().ok_or("probe body not string")?;
        let mut payload = parse_value(&corpus.join("fixtures").join(format!("capsule-{name}.payload.json")))?;
        payload["chain"]["prev_sha256"] = Value::String(prev.clone());
        if index == 0 {
            first = Some(payload.clone());
        }
        let raw = canonical(&payload)?;
        let self_hash = sha256_hex(raw.as_bytes());
        let want = &expected[index];
        if self_hash != want["self_sha256"].as_str().unwrap_or_default()
            || prev != want["prev_sha256"].as_str().unwrap_or_default()
        {
            return Err(format!("capsule chain mismatch at {index}: self={self_hash} prev={prev}"));
        }
        chain.push(json!({"self_sha256": self_hash, "prev_sha256": prev}));
        prev = self_hash;
    }
    if !doc["verify_ok"].as_bool().unwrap_or(false) {
        return Err("capsule verify_ok flag mismatch".to_string());
    }
    let mut tampered = first.ok_or("no capsule payload")?;
    tampered["confidence"] = json!(0.96);
    let detected = sha256_hex(canonical(&tampered)?.as_bytes()) != expected[0]["self_sha256"].as_str().unwrap_or_default();
    if detected != doc["tamper_detected"].as_bool().unwrap_or(false) {
        return Err("tamper detection flag mismatch".to_string());
    }
    Ok((chain, detected))
}

fn check_exec(corpus: &Path) -> Result<Map<String, Value>, String> {
    let doc = parse_value(&corpus.join("exec-isolation-v1.json"))?;
    let default = doc["default_isolation"].as_str().ok_or("default_isolation missing")?;
    let container = doc["container_tier"].as_str().ok_or("container_tier missing")?;
    let other = doc["non_container_tier"].as_str().ok_or("non_container_tier missing")?;
    if !default.is_empty() || container != "container" || other == "container" {
        return Err("exec isolation corpus invariant mismatch".to_string());
    }
    let mut out = Map::new();
    out.insert("default".to_string(), json!(default));
    out.insert("container".to_string(), json!(container));
    out.insert("non_container".to_string(), json!(other));
    Ok(out)
}

fn check_manifest(corpus: &Path) -> Result<Manifest, String> {
    let input = parse_value(&corpus.join("fixtures").join("report-manifest-input-v1.json"))?;
    let markdown = input["markdown"].as_str().ok_or("manifest markdown missing")?;
    let json_text = serde_json::to_string_pretty(&input["findings"]).map_err(|e| format!("manifest findings: {e}"))?;
    let sarif_text = serde_json::to_string_pretty(&input["sarif"]).map_err(|e| format!("manifest sarif: {e}"))?;
    let sections = ManifestSections {
        markdown: sha256_hex(markdown.as_bytes()),
        sarif: sha256_hex(sarif_text.as_bytes()),
        json: sha256_hex(json_text.as_bytes()),
    };
    let total_text = format!("{}{}{}", sections.json, sections.markdown, sections.sarif);
    let total = sha256_hex(total_text.as_bytes());
    let files = ManifestFiles {
        report_md: sections.markdown.clone(),
        findings_json: sections.json.clone(),
        report_sarif: sections.sarif.clone(),
    };
    let body = ManifestBody {
        version: 1,
        sections,
        files,
        report_sha256: total,
    };
    let body_text = serde_json::to_string_pretty(&body).map_err(|e| format!("manifest body: {e}"))?;
    let manifest_sha = sha256_hex(body_text.as_bytes());
    Ok(Manifest {
        version: body.version,
        sections: body.sections,
        files: body.files,
        report_sha256: body.report_sha256,
        manifest_sha256: manifest_sha,
    })
}

fn check_report(corpus: &Path) -> Result<Value, String> {
    let mut input = parse_value(&corpus.join("fixtures").join("report-input-v1.json"))?;
    let findings = input["findings"].as_array().ok_or("report input missing findings")?.clone();
    let mut by_outcome = Map::new();
    let mut by_severity = Map::new();
    let mut by_strength = Map::new();
    let inc = |map: &mut Map<String, Value>, key: &str| {
        let next = map.get(key).and_then(Value::as_i64).unwrap_or(0) + 1;
        map.insert(key.to_string(), json!(next));
    };
    for raw in &findings {
        let item = raw.as_object().ok_or("report finding is not an object")?;
        if let Some(value) = item.get("outcome").and_then(Value::as_str) {
            inc(&mut by_outcome, value);
        }
        if let Some(value) = item.get("severity").and_then(Value::as_str) {
            inc(&mut by_severity, value);
        }
        if let Some(value) = item.get("route").and_then(Value::as_object)
            .and_then(|route| route.get("strength"))
            .and_then(Value::as_str) {
            inc(&mut by_strength, value);
        }
    }
    input["schema"] = json!("hos-ares.report/v1");
    input["counts"] = json!({
        "total": findings.len(),
        "by_outcome": by_outcome,
        "by_severity": by_severity,
        "by_strength": by_strength
    });
    Ok(input)
}

fn run(corpus: &Path) -> Result<Value, String> {
    let (steps, rows) = check_approval(corpus)?;
    let (chain, tamper) = check_capsule_chain(corpus)?;
    let exec = check_exec(corpus)?;
    let report = check_report(corpus)?;
    let manifest = check_manifest(corpus)?;
    Ok(json!({
        "language": "rust",
        "approval_steps": steps,
        "approval_rows": rows,
        "chain": chain,
        "tamper_detected": tamper,
        "exec_isolation": exec,
        "report": report,
        "manifest": manifest,
        "sqlite": "pass"
    }))
}

fn main() {
    let mut args = env::args().skip(1);
    let mut corpus = Path::new("../../contracts/corpus").to_path_buf();
    while let Some(arg) = args.next() {
        if arg == "--corpus" {
            if let Some(value) = args.next() {
                corpus = Path::new(&value).to_path_buf();
            }
        }
    }
    match run(&corpus) {
        Ok(result) => println!("{}", serde_json::to_string_pretty(&result).unwrap_or_default()),
        Err(error) => {
            eprintln!("spike failed: {error}");
            std::process::exit(1);
        }
    }
}
