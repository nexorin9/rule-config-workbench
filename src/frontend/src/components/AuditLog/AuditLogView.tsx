import { useEffect, useState } from 'react';
import { getAuditLogs, exportAuditLogs } from '../../api/apiClient';

interface AuditLog {
  id: string;
  action: string;
  operator: string;
  timestamp: string;
  details: string;
  rule_id?: string;
  rule_name?: string;
}

type ActionType = '全部' | '创建' | '更新' | '删除' | '导出' | '导入' | '回滚';

export function AuditLogView() {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [actionFilter, setActionFilter] = useState<ActionType>('全部');
  const [operatorFilter, setOperatorFilter] = useState('');
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo] = useState('');
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const pageSize = 20;

  useEffect(() => {
    fetchLogs();
  }, [actionFilter, operatorFilter, dateFrom, dateTo, page]);

  async function fetchLogs() {
    setLoading(true);
    setError(null);
    try {
      const params: any = { page, page_size: pageSize };
      if (actionFilter !== '全部') params.action = actionFilter;
      if (operatorFilter) params.operator = operatorFilter;
      if (dateFrom) params.date_from = dateFrom;
      if (dateTo) params.date_to = dateTo;
      const data: any = await getAuditLogs(params);
      setLogs((data.items || data || []) as AuditLog[]);
      setTotalPages(data.total_pages || 1);
    } catch (e: any) {
      setError(e.message || '加载审计日志失败');
    } finally {
      setLoading(false);
    }
  }

  async function handleExport() {
    try {
      const params: any = {};
      if (actionFilter !== '全部') params.action = actionFilter;
      if (operatorFilter) params.operator = operatorFilter;
      if (dateFrom) params.date_from = dateFrom;
      if (dateTo) params.date_to = dateTo;
      const blob = await exportAuditLogs(params);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `audit_logs_${new Date().toISOString().slice(0, 10)}.csv`;
      a.click();
      URL.revokeObjectURL(url);
    } catch (e: any) {
      alert('导出失败：' + (e.message || '未知错误'));
    }
  }

  function formatDate(dateStr: string): string {
    if (!dateStr) return '-';
    return new Date(dateStr).toLocaleString('zh-CN', {
      year: 'numeric', month: '2-digit', day: '2-digit',
      hour: '2-digit', minute: '2-digit', second: '2-digit',
    });
  }

  function actionLabel(action: string): string {
    const map: Record<string, string> = {
      CREATE: '创建', UPDATE: '更新', DELETE: '删除',
      EXPORT: '导出', IMPORT: '导入', ROLLBACK: '回滚',
    };
    return map[action] || action;
  }

  function actionClass(action: string): string {
    const map: Record<string, string> = {
      CREATE: 'action-create', UPDATE: 'action-update', DELETE: 'action-delete',
      EXPORT: 'action-export', IMPORT: 'action-import', ROLLBACK: 'action-rollback',
    };
    return map[action] || '';
  }

  const actionOptions: ActionType[] = ['全部', '创建', '更新', '删除', '导出', '导入', '回滚'];
  const operators = [...new Set(logs.map(l => l.operator).filter(Boolean))];

  return (
    <div className="audit-log-view">
      <div className="al-header">
        <h2>审计日志</h2>
        <button className="btn-primary" onClick={handleExport}>
          导出 CSV
        </button>
      </div>

      <div className="al-filters">
        <div className="filter-group">
          <label>操作类型</label>
          <select value={actionFilter} onChange={e => { setActionFilter(e.target.value as ActionType); setPage(1); }}>
            {actionOptions.map(a => <option key={a} value={a}>{a}</option>)}
          </select>
        </div>
        <div className="filter-group">
          <label>操作者</label>
          <input
            type="text"
            placeholder="输入操作者姓名"
            value={operatorFilter}
            onChange={e => { setOperatorFilter(e.target.value); setPage(1); }}
            list="operator-list"
          />
          <datalist id="operator-list">
            {operators.map(op => <option key={op} value={op} />)}
          </datalist>
        </div>
        <div className="filter-group">
          <label>开始日期</label>
          <input type="date" value={dateFrom} onChange={e => { setDateFrom(e.target.value); setPage(1); }} />
        </div>
        <div className="filter-group">
          <label>结束日期</label>
          <input type="date" value={dateTo} onChange={e => { setDateTo(e.target.value); setPage(1); }} />
        </div>
        <button className="btn-secondary" onClick={fetchLogs}>刷新</button>
      </div>

      {loading && <div className="loading">加载中...</div>}
      {error && <div className="error-msg">{error}</div>}

      {!loading && !error && (
        <>
          <div className="al-table-wrapper">
            <table className="al-table">
              <thead>
                <tr>
                  <th>时间</th>
                  <th>操作类型</th>
                  <th>操作者</th>
                  <th>规则ID</th>
                  <th>规则名称</th>
                  <th>详情</th>
                </tr>
              </thead>
              <tbody>
                {logs.length === 0 && (
                  <tr><td colSpan={6} className="empty-row">暂无日志记录</td></tr>
                )}
                {logs.map(log => (
                  <tr key={log.id}>
                    <td>{formatDate(log.timestamp)}</td>
                    <td>
                      <span className={`action-badge ${actionClass(log.action)}`}>
                        {actionLabel(log.action)}
                      </span>
                    </td>
                    <td>{log.operator || '-'}</td>
                    <td>{log.rule_id || '-'}</td>
                    <td>{log.rule_name || '-'}</td>
                    <td className="details-cell" title={log.details}>{log.details || '-'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {totalPages > 1 && (
            <div className="pagination">
              <button disabled={page <= 1} onClick={() => setPage(p => p - 1)}>上一页</button>
              <span>第 {page} / {totalPages} 页</span>
              <button disabled={page >= totalPages} onClick={() => setPage(p => p + 1)}>下一页</button>
            </div>
          )}
        </>
      )}
    </div>
  );
}