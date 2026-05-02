import React, { useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  Activity,
  AlertCircle,
  CheckCircle2,
  Clipboard,
  Code2,
  Copy,
  Database,
  Eraser,
  Globe2,
  History,
  KeyRound,
  Loader2,
  MonitorCog,
  Play,
  Radio,
  RotateCcw,
  Server
} from "lucide-react";
import "./styles.css";

type ResolveStatus = "resolved" | "live_ended" | "need_cookie" | "blocked" | "invalid" | string;

type ResolveResult = {
  original_input: string;
  extracted_url: string;
  canonical_url: string;
  web_room_id: string;
  room_id: string;
  status: ResolveStatus;
  source: string;
  raw_final_url: string;
  error_reason?: string;
  anchor_name?: string;
};

type HistoryItem = ResolveResult & {
  id: string;
  createdAt: string;
};

type Capabilities = {
  server_cookie_domains: string[];
  browser_fallback: boolean;
  browser_executable?: string;
  ai_diagnostics: boolean;
};

const sampleInput =
  "5- #在抖音，记录美好生活#【岁岁咹_Luv】正在直播，来和我一起支持Ta吧。复制下方链接，打开【抖音】，直接观看直播！ https://live.douyin.com/204367137625?room_id=7634552216392600361&enter_from_merge=web_share_link&enter_method=web_share_link&previous_page=app_code_link 5@7.com :9pm";

const statusLabels: Record<string, string> = {
  resolved: "已解析",
  live_ended: "直播结束",
  need_cookie: "需要 Cookie",
  blocked: "解析受阻",
  invalid: "无效输入"
};

const sourceLabels: Record<string, string> = {
  direct: "直接链接",
  http_redirect: "HTTP 跳转",
  html: "HTML 提取",
  browser: "浏览器兜底"
};

function App() {
  const [input, setInput] = useState(sampleInput);
  const [cookieDomain, setCookieDomain] = useState("live.douyin.com");
  const [cookieValue, setCookieValue] = useState("");
  const [result, setResult] = useState<ResolveResult | null>(null);
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [apiOnline, setApiOnline] = useState<boolean | null>(null);
  const [apiLatency, setApiLatency] = useState<number | null>(null);
  const [lastChecked, setLastChecked] = useState<string>("未检测");
  const [capabilities, setCapabilities] = useState<Capabilities | null>(null);
  const [copiedField, setCopiedField] = useState<string | null>(null);

  useEffect(() => {
    const saved = localStorage.getItem("dyresolve-history");
    if (saved) {
      try {
        setHistory(JSON.parse(saved));
      } catch {
        setHistory([]);
      }
    }
    setCookieDomain(localStorage.getItem("dyresolve-cookie-domain") || "live.douyin.com");
    setCookieValue(localStorage.getItem("dyresolve-cookie-value") || "");
  }, []);

  useEffect(() => {
    localStorage.setItem("dyresolve-history", JSON.stringify(history));
  }, [history]);

  useEffect(() => {
    localStorage.setItem("dyresolve-cookie-domain", cookieDomain);
  }, [cookieDomain]);

  useEffect(() => {
    localStorage.setItem("dyresolve-cookie-value", cookieValue);
  }, [cookieValue]);

  useEffect(() => {
    refreshHealth();
  }, []);

  const canResolve = input.trim().length > 0 && !loading;

  const resultRows = useMemo(
    () => [
      ["标准链接", result?.canonical_url],
      ["room_id", result?.room_id],
      ["web_room_id", result?.web_room_id],
      ["主播", result?.anchor_name],
      ["状态", result ? statusLabels[result.status] ?? result.status : ""],
      ["来源", result ? sourceLabels[result.source] ?? result.source : ""],
      ["提取链接", result?.extracted_url],
      ["最终链接", result?.raw_final_url]
    ],
    [result]
  );

  async function refreshHealth() {
    const startedAt = performance.now();
    try {
      const response = await fetch("/healthz");
      setApiOnline(response.ok);
      setApiLatency(Math.round(performance.now() - startedAt));
      if (response.ok) {
        await refreshCapabilities();
      }
    } catch {
      setApiOnline(false);
      setApiLatency(null);
      setCapabilities(null);
    } finally {
      setLastChecked(new Date().toLocaleTimeString("zh-CN", { hour12: false }));
    }
  }

  async function refreshCapabilities() {
    const response = await fetch("/capabilities");
    if (!response.ok) {
      setCapabilities(null);
      return;
    }
    setCapabilities((await response.json()) as Capabilities);
  }

  async function resolveInput() {
    if (!canResolve) return;
    setLoading(true);
    setCopiedField(null);
    try {
      const response = await fetch("/resolve", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          input,
          cookies: cookieValue.trim()
            ? {
                [cookieDomain.trim() || "live.douyin.com"]: cookieValue.trim()
              }
            : undefined
        })
      });
      const data = (await response.json()) as ResolveResult;
      setResult(data);
      setHistory((items) => [
        {
          ...data,
          id: crypto.randomUUID(),
          createdAt: new Date().toLocaleTimeString("zh-CN", { hour12: false })
        },
        ...items
      ].slice(0, 8));
      setApiOnline(response.ok);
      setApiLatency(null);
    } catch {
      setApiOnline(false);
      setResult({
        original_input: input,
        extracted_url: "",
        canonical_url: "",
        web_room_id: "",
        room_id: "",
        status: "blocked",
        source: "client",
        raw_final_url: "",
        error_reason: "无法连接解析服务，请确认 dyresolve -listen :8080 正在运行。"
      });
    } finally {
      setLoading(false);
    }
  }

  async function copyValue(label: string, value?: string) {
    if (!value) return;
    await navigator.clipboard.writeText(value);
    setCopiedField(label);
    window.setTimeout(() => setCopiedField(null), 1200);
  }

  function loadFromHistory(item: HistoryItem) {
    setInput(item.original_input);
    setResult(item);
  }

  return (
    <main className="app-shell">
      <header className="topbar">
        <div className="brand">
          <div className="brand-mark">
            <Radio size={20} strokeWidth={2.4} />
          </div>
          <div>
            <h1>抖音直播解析器</h1>
            <p>移动分享文案转标准 Web 直播间链接</p>
          </div>
        </div>
        <div className="top-actions">
          <div className={`server-state ${apiOnline ? "online" : apiOnline === false ? "offline" : ""}`}>
            <Activity size={16} />
            <span>{apiOnline ? "服务运行中" : apiOnline === false ? "服务离线" : "检测中"}</span>
          </div>
          <div className={`server-state ${apiOnline ? "online" : apiOnline === false ? "offline" : ""}`}>
            <span>{apiOnline ? "API: 200 OK" : apiOnline === false ? "API: ERROR" : "API: ..."}</span>
          </div>
          <div className="server-state">
            <span>延迟: {apiLatency === null ? "--" : `${apiLatency}ms`}</span>
          </div>
          <div className="server-state muted-state">
            <span>更新: {lastChecked}</span>
          </div>
          <button className="icon-button" type="button" onClick={refreshHealth} aria-label="刷新 API 状态">
            <RotateCcw size={15} />
          </button>
        </div>
      </header>

      <section className="workspace">
        <div className="primary-column">
          <section className="panel resolver-panel">
            <div className="panel-heading">
              <div>
                <h2>粘贴分享文案</h2>
                <p>支持完整手机分享文本、短链和 live.douyin.com 链接。</p>
              </div>
              <div className="button-row">
                <button className="secondary-button" type="button" onClick={() => setInput(sampleInput)}>
                  <Clipboard size={16} />
                  示例
                </button>
                <button className="secondary-button" type="button" onClick={() => setInput("")}>
                  <Eraser size={16} />
                  清空
                </button>
              </div>
            </div>
            <textarea
              value={input}
              onChange={(event) => setInput(event.target.value)}
              spellCheck={false}
              placeholder="粘贴抖音手机端复制的直播分享文案..."
            />
            <div className="action-strip">
              <div className="input-meta">
                <Globe2 size={16} />
                <span>{input.length} 字符</span>
              </div>
              <button className="primary-button" type="button" disabled={!canResolve} onClick={resolveInput}>
                {loading ? <Loader2 className="spin" size={17} /> : <Play size={17} />}
                解析链接
              </button>
            </div>
          </section>

          <section className="panel result-panel">
            <div className="panel-heading compact">
              <div>
                <h2>解析结果</h2>
                <p>结果字段可直接复制给监控或录制模块。</p>
              </div>
              {result && <StatusChip status={result.status} />}
            </div>

            {result ? (
              <div className="result-grid">
                <div className="json-preview">
                  <div className="json-gutter">1<br />2<br />3<br />4<br />5<br />6<br />7<br />8</div>
                  <pre>{JSON.stringify({
                    success: result.status === "resolved",
                    standard_url: result.canonical_url,
                    room_id: result.room_id,
                    web_room_id: result.web_room_id,
                    anchor: result.anchor_name,
                    status: statusLabels[result.status] ?? result.status,
                    source: sourceLabels[result.source] ?? result.source
                  }, null, 2)}</pre>
                  <button className="secondary-button copy-json" type="button" onClick={() => copyValue("JSON", JSON.stringify(result, null, 2))}>
                    {copiedField === "JSON" ? <CheckCircle2 size={16} /> : <Copy size={16} />}
                    JSON
                  </button>
                </div>
                {resultRows.map(([label, value]) => (
                  <div className="result-row" key={label}>
                    <span className="result-label">{label}</span>
                    <code className={value ? "" : "empty"}>{value || "未返回"}</code>
                    <button className="icon-button" type="button" onClick={() => copyValue(label, value)}>
                      {copiedField === label ? <CheckCircle2 size={16} /> : <Copy size={16} />}
                    </button>
                  </div>
                ))}
                {result.error_reason && (
                  <div className="notice">
                    <AlertCircle size={17} />
                    <span>{result.error_reason}</span>
                  </div>
                )}
              </div>
            ) : (
              <div className="empty-state">
                <Database size={28} />
                <p>等待解析。结果会显示标准链接、room_id、web_room_id、状态和来源。</p>
              </div>
            )}
          </section>
        </div>

        <aside className="side-column">
          <section className="panel side-card api-card">
            <div className="side-heading">
              <Server size={18} />
              <h3>HTTP API</h3>
            </div>
            <pre>{`POST /resolve
Content-Type: application/json

{
  "input":"<分享文案>",
  "cookies":{
    "live.douyin.com":"sessionid=..."
  }
}`}</pre>
          </section>

          <section className="panel side-card cookie-card">
            <div className="side-heading">
              <KeyRound size={18} />
              <h3>Cookie</h3>
            </div>
            <label className="field-label" htmlFor="cookie-domain">域名</label>
            <input
              id="cookie-domain"
              className="text-input"
              value={cookieDomain}
              onChange={(event) => setCookieDomain(event.target.value)}
              spellCheck={false}
            />
            <label className="field-label" htmlFor="cookie-value">Cookie 值</label>
            <textarea
              id="cookie-value"
              className="cookie-textarea"
              value={cookieValue}
              onChange={(event) => setCookieValue(event.target.value)}
              spellCheck={false}
              placeholder="sessionid=...; ttwid=...; passport_csrf_token=..."
            />
            <div className="cookie-actions">
              <span>{cookieValue.trim() ? "本次解析会携带 Cookie" : "未配置 Cookie"}</span>
              <button className="text-button" type="button" onClick={() => setCookieValue("")}>清空</button>
            </div>
            <div className={`request-cookie-state ${cookieValue.trim() ? "active" : ""}`}>
              {cookieValue.trim()
                ? `POST /resolve 会把 ${cookieDomain.trim() || "live.douyin.com"} 的 Cookie 注入无头浏览器`
                : "未填写 Cookie；无头浏览器将以无登录态访问"}
            </div>
          </section>

          <section className="panel side-card integration-card">
            <div className="side-heading">
              <MonitorCog size={18} />
              <h3>运行能力</h3>
            </div>
            <Capability
              icon={<MonitorCog size={16} />}
              label="无头浏览器"
              value={capabilities?.browser_fallback ? "已启用" : "未找到"}
            />
            <Capability
              icon={<KeyRound size={16} />}
              label="前端 Cookie"
              value={cookieValue.trim() ? "本次携带" : "未填写"}
            />
            <Capability
              icon={<KeyRound size={16} />}
              label="启动 Cookie"
              value={capabilities?.server_cookie_domains.length ? capabilities.server_cookie_domains.join(", ") : "未配置"}
            />
            <Capability
              icon={<Code2 size={16} />}
              label="AI 诊断"
              value={capabilities?.ai_diagnostics ? "已启用" : "未启用"}
            />
            <p className="capability-note">
              {capabilities?.browser_executable
                ? `浏览器路径：${capabilities.browser_executable}`
                : "没有检测到 Chrome/Edge 时会显示未找到。"}
            </p>
          </section>

          <section className="panel side-card history-card">
            <div className="side-heading split">
              <span>
                <History size={18} />
                <h3>最近解析</h3>
              </span>
              <button className="text-button" type="button" onClick={() => setHistory([])}>
                清空
              </button>
            </div>
            <div className="history-list">
              {history.length === 0 ? (
                <p className="history-empty">暂无历史记录</p>
              ) : (
                history.map((item) => (
                  <button className="history-item" type="button" key={item.id} onClick={() => loadFromHistory(item)}>
                    <span className="history-title">{item.anchor_name || item.web_room_id || item.room_id || "未命名直播间"}</span>
                    <span className="history-subtitle">
                      {statusLabels[item.status] ?? item.status} · {item.createdAt}
                    </span>
                  </button>
                ))
              )}
            </div>
          </section>
        </aside>
      </section>
    </main>
  );
}

function StatusChip({ status }: { status: ResolveStatus }) {
  const label = statusLabels[status] ?? status;
  const icon = status === "resolved" ? <CheckCircle2 size={15} /> : <AlertCircle size={15} />;
  return (
    <div className={`status-chip status-${status}`}>
      {icon}
      <span>{label}</span>
    </div>
  );
}

function Capability({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) {
  return (
    <div className="capability">
      <span className="capability-icon">{icon}</span>
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
