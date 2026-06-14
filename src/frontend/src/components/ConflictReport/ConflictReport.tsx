import { useEffect, useState, useCallback } from 'react';
import { useConflictStore } from '../../stores/conflictStore';
import { useDagStore } from '../../stores/dagStore';
import { rulesApi, ConflictDetail, ConflictReportData } from '../../api/apiClient';

function formatDate(dateStr: string): string {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function severityLabel(severity: string): string {
  switch (severity) {
    case 'high': return '高';
    case 'medium': return '中';
    case 'low': return '低';
    default: return severity;
  }
}

function severityClass(severity: string): string {
  switch (severity) {
    case 'high': return 'severity-high';
    case 'medium': return 'severity-medium';
    case 'low': return 'severity-low';
    default: return '';
  }
}

function conflictTypeLabel(type: string): string {
  switch (type) {
    case 'CycleConflict': return '环冲突';
    case 'InclusionConflict': return '包含关系冲突';
    case 'OverlapConflict': return '交叉冲突';
    case 'RedundancyConflict': return '冗余冲突';
    default: return type;
  }
}

function conflictTypeClass(type: string): string {
  switch (type) {
    case 'CycleConflict': return 'type-cycle';
    case 'InclusionConflict': return 'type-inclusion';
    case 'OverlapConflict': return 'type-overlap';
    case 'RedundancyConflict': return 'type-redundancy';
    default: return '';
  }
}

export function ConflictReport() {
  const { conflicts, filters, selectedConflict, setConflicts, setFilter, setSelectedConflict } = useConflictStore();
  useDagStore();

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reportData, setReportData] = useState<ConflictReportData | null>(null);
  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [exportMenuOpen, setExportMenuOpen] = useState(false);

  const fetchConflicts = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const resp = await rulesApi.getConflicts();
      const report = resp as ConflictReportData;
      setReportData(report);
      setConflicts(report.conflicts);
    } catch (err) {
      setError(err instanceof Error ? err.message : '获取冲突报告失败');
    } finally {
      setLoading(false);
    }
  }, [setConflicts]);

  useEffect(() => {
    fetchConflicts();
  }, [fetchConflicts]);

  const filteredConflicts = conflicts.filter((c) => {
    if (filters.type && c.type !== filters.type) return false;
    if (filters.severity && c.severity !== filters.severity) return false;
    return true;
  });

  const handleRowClick = (conflict: ConflictDetail) => {
    setSelectedConflict(conflict);
  };

  const handleExpand = (e: React.MouseEvent, conflictId: string) => {
    e.stopPropagation();
    setExpandedId(expandedId === conflictId ? null : conflictId);
  };

  const handleHighlightNodes = (conflict: ConflictDetail) => {
    // Highlight conflict nodes in DAG editor
    // Mark nodes that are part of the conflict for visualization
    const highlightedNodes = conflict.conflictNodes || [];
    if (highlightedNodes.length > 0) {
      window.location.hash = '#/dag-editor';
    }
  };

  const exportJSON = () => {
    if (!reportData) return;
    const blob = new Blob([JSON.stringify(reportData, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `conflict-report-${Date.now()}.json`;
    a.click();
    URL.revokeObjectURL(url);
    setExportMenuOpen(false);
  };

  const exportHTML = () => {
    if (!reportData) return;
    const html = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<title>冲突报告</title>
<style>
body { font-family: "Microsoft YaHei", sans-serif; padding: 20px; }
h1 { color: #333; }
table { border-collapse: collapse; width: 100%; margin-top: 16px; }
th, td { border: 1px solid #ddd; padding: 8px 12px; text-align: left; }
th { background: #f5f5f5; }
.severity-high { color: #d32f2f; font-weight: bold; }
.severity-medium { color: #f57c00; }
.severity-low { color: #388e3c; }
.type-cycle { color: #d32f2f; }
.type-inclusion { color: #f57c00; }
.type-overlap { color: #1976d2; }
.type-redundancy { color: #7b1fa2; }
</style>
</head>
<body>
<h1>医保规则冲突报告</h1>
<p>生成时间：${formatDate(new Date().toISOString())}</p>
<table>
<thead>
<tr>
<th>冲突类型</th>
<th>规则 A</th>
<th>规则 B</th>
<th>严重程度</th>
<th>描述</th>
<th>修改建议</th>
</tr>
</thead>
<tbody>
${reportData.conflicts.map((c) => `<tr>
<td class="${conflictTypeClass(c.type)}">${conflictTypeLabel(c.type)}</td>
<td>${c.ruleAName}</td>
<td>${c.ruleBName}</td>
<td class="${severityClass(c.severity)}">${severityLabel(c.severity)}</td>
<td>${c.description}</td>
<td>${c.suggestion}</td>
</tr>`).join('\n')}
</tbody>
</table>
</body>
</html>`;
    const blob = new Blob([html], { type: 'text/html' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `conflict-report-${Date.now()}.html`;
    a.click();
    URL.revokeObjectURL(url);
    setExportMenuOpen(false);
  };

  const exportCSV = () => {
    if (!reportData) return;
    const headers = ['冲突类型', '规则 A', '规则 B', '严重程度', '描述', '修改建议'];
    const rows = reportData.conflicts.map((c) => [
      conflictTypeLabel(c.type),
      c.ruleAName,
      c.ruleBName,
      severityLabel(c.severity),
      `"${c.description}"`,
      `"${c.suggestion}"`,
    ]);
    const csv = [headers.join(','), ...rows.map((r) => r.join(','))].join('\n');
    const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `conflict-report-${Date.now()}.csv`;
    a.click();
    URL.revokeObjectURL(url);
    setExportMenuOpen(false);
  };

  const summary = reportData?.summary;

  return (
    <div className="conflict-report">
      <div className="conflict-report-toolbar">
        <div className="conflict-report-title">
          <h2>冲突报告</h2>
          {summary && (
            <span className="conflict-summary-badge">
              共 {summary.total} 条冲突，影响 {summary.affectedRules.length} 条规则
            </span>
          )}
        </div>
        <div className="conflict-report-filters">
          <select
            value={filters.type || ''}
            onChange={(e) => setFilter('type', e.target.value || undefined)}
            className="filter-select"
          >
            <option value="">全部类型</option>
            <option value="CycleConflict">环冲突</option>
            <option value="InclusionConflict">包含关系冲突</option>
            <option value="OverlapConflict">交叉冲突</option>
            <option value="RedundancyConflict">冗余冲突</option>
          </select>
          <select
            value={filters.severity || ''}
            onChange={(e) => setFilter('severity', e.target.value || undefined)}
            className="filter-select"
          >
            <option value="">全部严重程度</option>
            <option value="high">高</option>
            <option value="medium">中</option>
            <option value="low">低</option>
          </select>
        </div>
        <div className="conflict-report-actions">
          <div className="export-dropdown">
            <button
              className="btn-export"
              onClick={() => setExportMenuOpen(!exportMenuOpen)}
              disabled={!reportData || reportData.conflicts.length === 0}
            >
              导出
            </button>
            {exportMenuOpen && (
              <div className="export-menu">
                <button onClick={exportJSON}>导出 JSON</button>
                <button onClick={exportHTML}>导出 HTML</button>
                <button onClick={exportCSV}>导出 CSV</button>
              </div>
            )}
          </div>
          <button className="btn-refresh" onClick={fetchConflicts} disabled={loading}>
            {loading ? '刷新中...' : '刷新'}
          </button>
        </div>
      </div>

      {error && (
        <div className="conflict-report-error">
          <span>{error}</span>
          <button onClick={() => setError(null)}>关闭</button>
        </div>
      )}

      {summary && (
        <div className="conflict-report-summary">
          <div className="summary-item">
            <span className="summary-label">环冲突</span>
            <span className="summary-value type-cycle">{summary.cycleCount}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">包含冲突</span>
            <span className="summary-value type-inclusion">{summary.inclusionCount}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">交叉冲突</span>
            <span className="summary-value type-overlap">{summary.overlapCount}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">冗余冲突</span>
            <span className="summary-value type-redundancy">{summary.redundancyCount}</span>
          </div>
        </div>
      )}

      <div className="conflict-report-table-wrapper">
        <table className="conflict-report-table">
          <thead>
            <tr>
              <th style={{ width: '40px' }}></th>
              <th>冲突类型</th>
              <th>规则 A</th>
              <th>规则 B</th>
              <th>严重程度</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {loading && conflicts.length === 0 ? (
              <tr>
                <td colSpan={6} className="td-loading">加载中...</td>
              </tr>
            ) : filteredConflicts.length === 0 ? (
              <tr>
                <td colSpan={6} className="td-empty">
                  {conflicts.length === 0 ? '暂无冲突报告，请点击「刷新」检测' : '无匹配筛选条件的冲突'}
                </td>
              </tr>
            ) : (
              filteredConflicts.map((conflict) => (
                <>
                  <tr
                    key={conflict.id}
                    className={`conflict-row${selectedConflict?.id === conflict.id ? ' selected' : ''}${expandedId === conflict.id ? ' expanded' : ''}`}
                    onClick={() => handleRowClick(conflict)}
                  >
                    <td className="td-expand">
                      <button
                        className="btn-expand"
                        onClick={(e) => handleExpand(e, conflict.id)}
                        title={expandedId === conflict.id ? '收起详情' : '展开详情'}
                      >
                        {expandedId === conflict.id ? '−' : '+'}
                      </button>
                    </td>
                    <td className={`td-type ${conflictTypeClass(conflict.type)}`}>
                      {conflictTypeLabel(conflict.type)}
                    </td>
                    <td className="td-rule-name">{conflict.ruleAName || conflict.ruleAId}</td>
                    <td className="td-rule-name">{conflict.ruleBName || conflict.ruleBId}</td>
                    <td className={`td-severity ${severityClass(conflict.severity)}`}>
                      {severityLabel(conflict.severity)}
                    </td>
                    <td className="td-actions">
                      <button
                        className="btn-highlight"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleHighlightNodes(conflict);
                        }}
                        title="在 DAG 编辑器中高亮冲突节点"
                      >
                        高亮
                      </button>
                    </td>
                  </tr>
                  {expandedId === conflict.id && (
                    <tr key={`${conflict.id}-detail`} className="conflict-detail-row">
                      <td colSpan={6}>
                        <div className="conflict-detail">
                          <div className="conflict-detail-section">
                            <h4>冲突描述</h4>
                            <p>{conflict.description}</p>
                          </div>
                          {conflict.conflictNodes && conflict.conflictNodes.length > 0 && (
                            <div className="conflict-detail-section">
                              <h4>涉及节点</h4>
                              <div className="conflict-nodes">
                                {conflict.conflictNodes.map((nodeId) => (
                                  <span key={nodeId} className="node-badge">{nodeId}</span>
                                ))}
                              </div>
                            </div>
                          )}
                          {conflict.suggestion && (
                            <div className="conflict-detail-section">
                              <h4>修改建议</h4>
                              <p className="suggestion-text">{conflict.suggestion}</p>
                            </div>
                          )}
                          {conflict.rulePath && conflict.rulePath.length > 0 && (
                            <div className="conflict-detail-section">
                              <h4>规则路径</h4>
                              <div className="rule-path">
                                {(conflict.rulePath ?? []).map((nodeId, idx) => (
                                  <span key={idx}>
                                    {nodeId}
                                    {idx < (conflict.rulePath?.length ?? 0) - 1 && ' → '}
                                  </span>
                                ))}
                              </div>
                            </div>
                          )}
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}