import { useState } from 'react';
import { explainApi } from '../../api/apiClient';

export interface ExplainResultProps {
  /** 初始请求参数（从医嘱拦截场景传入） */
  initialRequest?: {
    drug_code?: string;
    diagnosis_code?: string;
    patient_age?: number;
    patient_gender?: string;
    province_code?: string;
  };
  /** 是否显示卡片（用于嵌入式展示） */
  embedded?: boolean;
}

interface RulePathNode {
  node_id: string;
  node_label: string;
  node_type: string;
  conditions_met: boolean;
}

interface ExplainResponse {
  readable_text: string;
  matched_rule_id: string;
  matched_rule_name?: string;
  rule_path: RulePathNode[];
  confidence_score: number;
  blocked_reason: string;
  alternatives?: string[];
}

function CopyIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <rect x="9" y="9" width="13" height="13" rx="2" ry="2"/>
      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>
    </svg>
  );
}

function PrintIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <polyline points="6 9 6 2 18 2 18 9"/>
      <path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"/>
      <rect x="6" y="14" width="12" height="8"/>
    </svg>
  );
}

function MemoIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
      <polyline points="14 2 14 8 20 8"/>
      <line x1="16" y1="13" x2="8" y2="13"/>
      <line x1="16" y1="17" x2="8" y2="17"/>
      <polyline points="10 9 9 9 8 9"/>
    </svg>
  );
}

function AlertIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <circle cx="12" cy="12" r="10"/>
      <line x1="12" y1="8" x2="12" y2="12"/>
      <line x1="12" y1="16" x2="12.01" y2="16"/>
    </svg>
  );
}

function CheckCircleIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
      <polyline points="22 4 12 14.01 9 11.01"/>
    </svg>
  );
}

function generateMemoText(result: ExplainResponse): string {
  const lines = [
    '【医保规则申诉要点备忘录】',
    `匹配规则：${result.matched_rule_name || result.matched_rule_id}`,
    `药品限制说明：${result.blocked_reason}`,
    '---',
    '规则路径：',
    ...result.rule_path.map((n) => `  · ${n.node_label}（${n.node_type}）`),
    '---',
    `可读说明：${result.readable_text}`,
  ];
  if (result.alternatives && result.alternatives.length > 0) {
    lines.push('---');
    lines.push('替代方案建议：');
    result.alternatives.forEach((alt, i) => {
      lines.push(`  ${i + 1}. ${alt}`);
    });
  }
  return lines.join('\n');
}

export function ExplainResult({ initialRequest, embedded = false }: ExplainResultProps) {
  const [request, setRequest] = useState({
    drug_code: initialRequest?.drug_code ?? '',
    diagnosis_code: initialRequest?.diagnosis_code ?? '',
    patient_age: initialRequest?.patient_age ?? '',
    patient_gender: initialRequest?.patient_gender ?? '',
    province_code: initialRequest?.province_code ?? '',
  });
  const [result, setResult] = useState<ExplainResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [memoCopied, setMemoCopied] = useState(false);

  const handleExplain = async () => {
    if (!request.drug_code && !request.diagnosis_code) {
      setError('请输入药品编码或诊断编码');
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const payload = {
        drug_code: request.drug_code || undefined,
        diagnosis_code: request.diagnosis_code || undefined,
        patient_age: request.patient_age ? Number(request.patient_age) : undefined,
        patient_gender: request.patient_gender || undefined,
        province_code: request.province_code || undefined,
      };
      const data = await explainApi.explainRule(payload) as ExplainResponse;
      setResult(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : '解释生成失败，请稍后重试');
    } finally {
      setLoading(false);
    }
  };

  const handleCopy = async () => {
    if (!result) return;
    try {
      await navigator.clipboard.writeText(result.readable_text);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  const handleCopyMemo = async () => {
    if (!result) return;
    try {
      await navigator.clipboard.writeText(generateMemoText(result));
      setMemoCopied(true);
      setTimeout(() => setMemoCopied(false), 2000);
    } catch {
      setMemoCopied(false);
    }
  };

  const handlePrint = () => {
    window.print();
  };

  const getConfidenceLabel = (score: number) => {
    if (score >= 0.8) return { text: '高置信度', color: '#52c41a' };
    if (score >= 0.5) return { text: '中置信度', color: '#faad14' };
    return { text: '低置信度', color: '#ff4d4f' };
  };

  const getNodeTypeLabel = (type: string) => {
    const map: Record<string, string> = {
      drug_condition: '药品条件',
      diagnosis_condition: '诊断条件',
      age_condition: '年龄条件',
      gender_condition: '性别条件',
      combination: '组合条件',
    };
    return map[type] ?? type;
  };

  if (embedded && result) {
    return (
      <div className="explain-result-card">
        <div className="explain-card-header">
          <span className="drug-label">{result.matched_rule_name || '规则说明'}</span>
          <span
            className="confidence-badge"
            style={{ backgroundColor: getConfidenceLabel(result.confidence_score).color }}
          >
            {getConfidenceLabel(result.confidence_score).text}
          </span>
        </div>
        <div className="explain-card-body">
          <div className="explain-blocked-reason">
            <AlertIcon />
            <span>{result.blocked_reason}</span>
          </div>
          <p className="explain-readable-text">{result.readable_text}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="explain-result">
      <div className="explain-input-panel">
        <h3 className="panel-title">规则解释查询</h3>
        <div className="explain-form">
          <div className="form-row">
            <label htmlFor="drug_code">药品编码</label>
            <input
              id="drug_code"
              type="text"
              placeholder="例如：J01FA01"
              value={request.drug_code}
              onChange={(e) => setRequest((r) => ({ ...r, drug_code: e.target.value }))}
            />
          </div>
          <div className="form-row">
            <label htmlFor="diagnosis_code">诊断编码</label>
            <input
              id="diagnosis_code"
              type="text"
              placeholder="例如：E11.9"
              value={request.diagnosis_code}
              onChange={(e) => setRequest((r) => ({ ...r, diagnosis_code: e.target.value }))}
            />
          </div>
          <div className="form-row-group">
            <div className="form-row">
              <label htmlFor="patient_age">患者年龄</label>
              <input
                id="patient_age"
                type="number"
                placeholder="年龄"
                value={request.patient_age}
                onChange={(e) => setRequest((r) => ({ ...r, patient_age: e.target.value }))}
              />
            </div>
            <div className="form-row">
              <label htmlFor="patient_gender">性别</label>
              <select
                id="patient_gender"
                value={request.patient_gender}
                onChange={(e) => setRequest((r) => ({ ...r, patient_gender: e.target.value }))}
              >
                <option value="">请选择</option>
                <option value="M">男</option>
                <option value="F">女</option>
              </select>
            </div>
          </div>
          <div className="form-row">
            <label htmlFor="province_code">省份编码</label>
            <input
              id="province_code"
              type="text"
              placeholder="例如：31"
              value={request.province_code}
              onChange={(e) => setRequest((r) => ({ ...r, province_code: e.target.value }))}
            />
          </div>
          <button
            className="btn-explain"
            onClick={handleExplain}
            disabled={loading}
          >
            {loading ? '查询中...' : '生成解释'}
          </button>
          {error && (
            <div className="explain-error">
              <AlertIcon />
              <span>{error}</span>
            </div>
          )}
        </div>
      </div>

      {result && (
        <div className="explain-output-panel">
          <div className="explain-card">
            <div className="explain-card-header">
              <div className="header-left">
                <span className="drug-label">
                  {result.matched_rule_name || '匹配规则'}
                </span>
                <span
                  className="confidence-badge"
                  style={{ backgroundColor: getConfidenceLabel(result.confidence_score).color }}
                >
                  {getConfidenceLabel(result.confidence_score).text}（{result.confidence_score.toFixed(2)}）
                </span>
              </div>
              <div className="header-actions">
                <button
                  className="btn-icon"
                  onClick={handleCopy}
                  title="复制解释文本"
                >
                  <CopyIcon />
                  {copied ? '已复制' : '复制'}
                </button>
                <button
                  className="btn-icon"
                  onClick={handleCopyMemo}
                  title="复制申诉备忘录"
                >
                  <MemoIcon />
                  {memoCopied ? '已复制' : '备忘录'}
                </button>
                <button
                  className="btn-icon"
                  onClick={handlePrint}
                  title="打印"
                >
                  <PrintIcon />
                  打印
                </button>
              </div>
            </div>

            <div className="explain-card-body">
              {result.blocked_reason && (
                <div className="explain-blocked-reason">
                  <AlertIcon />
                  <span>{result.blocked_reason}</span>
                </div>
              )}

              <p className="explain-readable-text">{result.readable_text}</p>

              {result.rule_path && result.rule_path.length > 0 && (
                <div className="explain-rule-path">
                  <h4>规则路径</h4>
                  <div className="rule-path-nodes">
                    {result.rule_path.map((node, index) => (
                      <div key={node.node_id} className="rule-path-node">
                        <div
                          className={`path-node-badge ${node.conditions_met ? 'met' : 'not-met'}`}
                        >
                          {node.conditions_met ? <CheckCircleIcon /> : <AlertIcon />}
                          <span>{getNodeTypeLabel(node.node_type)}</span>
                        </div>
                        <div className="path-node-label">{node.node_label}</div>
                        {index < result.rule_path.length - 1 && (
                          <div className="path-arrow">→</div>
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {result.alternatives && result.alternatives.length > 0 && (
                <div className="explain-alternatives">
                  <h4>替代方案建议</h4>
                  <ul>
                    {result.alternatives.map((alt, i) => (
                      <li key={i}>{alt}</li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}