import { useEffect, useState } from 'react';
import { getVersions, rollbackVersion, getRule } from '../../api/apiClient';

interface Version {
  id: string;
  rule_id: string;
  version_num: number;
  changelog: string;
  created_by: string;
  created_at: string;
}

interface VersionHistoryProps {
  ruleId: string;
  onBack?: () => void;
}

export function VersionHistory({ ruleId, onBack }: VersionHistoryProps) {
  const [versions, setVersions] = useState<Version[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [selectedVersions, setSelectedVersions] = useState<string[]>([]);
  const [showDiff, setShowDiff] = useState(false);
  const [diffResult, setDiffResult] = useState<string | null>(null);
  const [rollingBack, setRollingBack] = useState(false);

  useEffect(() => {
    fetchVersions();
  }, [ruleId]);

  async function fetchVersions() {
    setLoading(true);
    setError(null);
    try {
      const data: any = await getVersions(ruleId);
      setVersions((data || []) as Version[]);
    } catch (e: any) {
      setError(e.message || '加载版本历史失败');
    } finally {
      setLoading(false);
    }
  }

  async function handleRollback(version: Version) {
    if (!confirm(`确定要回滚到版本 ${version.version_num} 吗？`)) return;
    setRollingBack(true);
    try {
      await rollbackVersion(ruleId, version.id);
      alert('回滚成功');
      fetchVersions();
    } catch (e: any) {
      alert('回滚失败：' + (e.message || '未知错误'));
    } finally {
      setRollingBack(false);
    }
  }

  async function handleDiff() {
    if (selectedVersions.length !== 2) {
      alert('请选择两个版本进行对比');
      return;
    }
    const [v1, v2] = selectedVersions.map(id => versions.find(v => v.id === id)!);
    const rule1 = await getRule(ruleId, v1.version_num);
    const rule2 = await getRule(ruleId, v2.version_num);
    const diff = generateDiff(v1, v2, rule1, rule2);
    setDiffResult(diff);
    setShowDiff(true);
  }

  function generateDiff(v1: Version, v2: Version, r1: any, r2: any): string {
    const lines: string[] = [];
    lines.push(`版本对比：v${v1.version_num} vs v${v2.version_num}`);
    lines.push('=' .repeat(40));
    lines.push(`变更说明：${v2.changelog || '无'}`);
    lines.push('');
    const nodes1 = r1?.nodes || [];
    const nodes2 = r2?.nodes || [];
    const nodeIds1 = new Set(nodes1.map((n: any) => n.id));
    const nodeIds2 = new Set(nodes2.map((n: any) => n.id));
    const added = nodes2.filter((n: any) => !nodeIds1.has(n.id));
    const removed = nodes1.filter((n: any) => !nodeIds2.has(n.id));
    if (added.length) lines.push(`+ 新增节点：${added.map((n: any) => n.label || n.id).join(', ')}`);
    if (removed.length) lines.push(`- 删除节点：${removed.map((n: any) => n.label || n.id).join(', ')}`);
    const edges1 = r1?.edges || [];
    const edges2 = r2?.edges || [];
    const edgeIds1 = new Set(edges1.map((e: any) => `${e.source_id}->${e.target_id}`));
    const edgeIds2 = new Set(edges2.map((e: any) => `${e.source_id}->${e.target_id}`));
    const addedEdges = edges2.filter((e: any) => !edgeIds1.has(`${e.source_id}->${e.target_id}`));
    const removedEdges = edges1.filter((e: any) => !edgeIds2.has(`${e.source_id}->${e.target_id}`));
    if (addedEdges.length) lines.push(`+ 新增边：${addedEdges.length} 条`);
    if (removedEdges.length) lines.push(`- 删除边：${removedEdges.length} 条`);
    lines.push('');
    lines.push(`版本 ${v1.version_num} 由 ${v1.created_by} 创建于 ${new Date(v1.created_at).toLocaleString('zh-CN')}`);
    lines.push(`版本 ${v2.version_num} 由 ${v2.created_by} 创建于 ${new Date(v2.created_at).toLocaleString('zh-CN')}`);
    return lines.join('\n');
  }

  function formatDate(dateStr: string): string {
    if (!dateStr) return '-';
    return new Date(dateStr).toLocaleString('zh-CN', {
      year: 'numeric', month: '2-digit', day: '2-digit',
      hour: '2-digit', minute: '2-digit',
    });
  }

  function toggleSelect(id: string) {
    setSelectedVersions(prev => {
      if (prev.includes(id)) return prev.filter(v => v !== id);
      if (prev.length >= 2) return [...prev.slice(1), id];
      return [...prev, id];
    });
  }

  return (
    <div className="version-history">
      <div className="vh-header">
        <div className="vh-title-row">
          <h2>版本历史</h2>
          <button className="btn-secondary" onClick={onBack}>返回规则列表</button>
        </div>
        <div className="vh-actions">
          <button
            className="btn-primary"
            disabled={selectedVersions.length !== 2}
            onClick={handleDiff}
          >
            对比版本
          </button>
        </div>
      </div>

      {loading && <div className="loading">加载中...</div>}
      {error && <div className="error-msg">{error}</div>}

      {!loading && !error && (
        <div className="timeline">
          {versions.length === 0 && <p className="empty">暂无版本记录</p>}
          {versions.map((v, idx) => (
            <div key={v.id} className={`timeline-item ${selectedVersions.includes(v.id) ? 'selected' : ''}`}>
              <div className="timeline-marker">
                <div className="marker-dot" />
                {idx < versions.length - 1 && <div className="marker-line" />}
              </div>
              <div className="timeline-content">
                <div className="version-header">
                  <input
                    type="checkbox"
                    checked={selectedVersions.includes(v.id)}
                    onChange={() => toggleSelect(v.id)}
                    title="选择对比"
                  />
                  <span className="version-num">v{v.version_num}</span>
                  <span className="version-changelog">{v.changelog || '无变更说明'}</span>
                </div>
                <div className="version-meta">
                  <span>操作者：{v.created_by}</span>
                  <span>时间：{formatDate(v.created_at)}</span>
                </div>
                <div className="version-actions">
                  <button
                    className="btn-small"
                    onClick={() => handleRollback(v)}
                    disabled={rollingBack || idx === 0}
                    title={idx === 0 ? '当前版本无法回滚' : '回滚到此版本'}
                  >
                    {idx === 0 ? '当前版本' : rollingBack ? '回滚中...' : '回滚至此'}
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {showDiff && diffResult && (
        <div className="diff-modal">
          <div className="diff-header">
            <h3>版本对比</h3>
            <button className="btn-close" onClick={() => setShowDiff(false)}>关闭</button>
          </div>
          <pre className="diff-content">{diffResult}</pre>
        </div>
      )}
    </div>
  );
}