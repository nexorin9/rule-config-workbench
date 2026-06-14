import { useEffect, useState } from 'react';
import { useRuleStore } from '../../stores/ruleStore';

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

export function RuleList() {
  const {
    rules,
    selectedRule,
    loading,
    error,
    pagination,
    filters,
    fetchRulesAsync,
    deleteRuleAsync,
    selectRule,
    setPage,
    setFilters,
    resetError,
  } = useRuleStore();

  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);
  const [localSearch, setLocalSearch] = useState(filters.search);

  useEffect(() => {
    fetchRulesAsync();
  }, [pagination.page, filters]);

  const totalPages = Math.ceil(pagination.total / pagination.pageSize) || 1;

  const handleSearch = () => {
    setFilters({ search: localSearch });
    setPage(1);
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleSearch();
  };

  const handleFilterChange = (key: string, value: string) => {
    setFilters({ [key]: value });
    setPage(1);
  };

  const handleDelete = async (ruleId: string) => {
    if (deleteConfirmId !== ruleId) {
      setDeleteConfirmId(ruleId);
      return;
    }
    const ok = await deleteRuleAsync(ruleId);
    if (ok) setDeleteConfirmId(null);
  };

  const cancelDelete = () => setDeleteConfirmId(null);

  const goToPage = (page: number) => {
    if (page < 1 || page > totalPages) return;
    setPage(page);
  };

  return (
    <div className="rule-list">
      <div className="rule-list-toolbar">
        <div className="rule-list-search">
          <input
            type="text"
            placeholder="搜索规则名称..."
            value={localSearch}
            onChange={(e) => setLocalSearch(e.target.value)}
            onKeyDown={handleKeyDown}
            className="search-input"
          />
          <button className="btn-search" onClick={handleSearch}>
            搜索
          </button>
        </div>
        <div className="rule-list-filters">
          <select
            value={filters.type}
            onChange={(e) => handleFilterChange('type', e.target.value)}
            className="filter-select"
          >
            <option value="">全部类型</option>
            <option value="drug_condition">药品条件</option>
            <option value="diagnosis_condition">诊断条件</option>
            <option value="age_condition">年龄条件</option>
            <option value="gender_condition">性别条件</option>
            <option value="combination">组合条件</option>
          </select>
          <select
            value={filters.version}
            onChange={(e) => handleFilterChange('version', e.target.value)}
            className="filter-select"
          >
            <option value="">全部版本</option>
            <option value="v1">v1</option>
            <option value="v2">v2</option>
            <option value="v3">v3</option>
          </select>
          <select
            value={filters.conflictStatus}
            onChange={(e) => handleFilterChange('conflictStatus', e.target.value)}
            className="filter-select"
          >
            <option value="">全部冲突状态</option>
            <option value="none">无冲突</option>
            <option value="has_conflict">有冲突</option>
          </select>
        </div>
        <button
          className="btn-new-rule"
          onClick={() => {
            selectRule(null);
            window.location.hash = '#/dag-editor';
          }}
        >
          + 新建规则
        </button>
      </div>

      {error && (
        <div className="rule-list-error">
          <span>{error}</span>
          <button onClick={resetError}>关闭</button>
        </div>
      )}

      <div className="rule-list-table-wrapper">
        <table className="rule-list-table">
          <thead>
            <tr>
              <th>规则名称</th>
              <th>节点数</th>
              <th>边数</th>
              <th>版本</th>
              <th>最后修改时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {loading && rules.length === 0 ? (
              <tr>
                <td colSpan={6} className="td-loading">
                  加载中...
                </td>
              </tr>
            ) : rules.length === 0 ? (
              <tr>
                <td colSpan={6} className="td-empty">
                  暂无规则，请点击「新建规则」创建
                </td>
              </tr>
            ) : (
              rules.map((rule) => (
                <tr
                  key={rule.id}
                  className={`rule-row${selectedRule?.id === rule.id ? ' selected' : ''}${deleteConfirmId === rule.id ? ' delete-confirm' : ''}`}
                  onClick={() => selectRule(rule)}
                >
                  <td className="td-name">{rule.name}</td>
                  <td>{rule.node_count ?? (rule.nodes?.length ?? '-')}</td>
                  <td>{rule.edge_count ?? (rule.edges?.length ?? '-')}</td>
                  <td>{rule.version ?? '-'}</td>
                  <td className="td-time">{formatDate(rule.updated_at)}</td>
                  <td className="td-actions">
                    <button
                      className="btn-edit"
                      onClick={(e) => {
                        e.stopPropagation();
                        selectRule(rule);
                        window.location.hash = '#/dag-editor';
                      }}
                      title="编辑规则"
                    >
                      编辑
                    </button>
                    {deleteConfirmId === rule.id ? (
                      <>
                        <button
                          className="btn-delete-confirm"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDelete(rule.id);
                          }}
                        >
                          确认
                        </button>
                        <button
                          className="btn-cancel"
                          onClick={(e) => {
                            e.stopPropagation();
                            cancelDelete();
                          }}
                        >
                          取消
                        </button>
                      </>
                    ) : (
                      <button
                        className="btn-delete"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleDelete(rule.id);
                        }}
                        title="删除规则"
                      >
                        删除
                      </button>
                    )}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      <div className="rule-list-pagination">
        <span className="pagination-info">
          共 {pagination.total} 条，第 {pagination.page}/{totalPages} 页
        </span>
        <div className="pagination-controls">
          <button
            className="btn-page"
            onClick={() => goToPage(1)}
            disabled={pagination.page <= 1}
          >
            首页
          </button>
          <button
            className="btn-page"
            onClick={() => goToPage(pagination.page - 1)}
            disabled={pagination.page <= 1}
          >
            上一页
          </button>
          {Array.from({ length: Math.min(5, totalPages) }, (_, i) => {
            let pageNum: number;
            if (totalPages <= 5) {
              pageNum = i + 1;
            } else if (pagination.page <= 3) {
              pageNum = i + 1;
            } else if (pagination.page >= totalPages - 2) {
              pageNum = totalPages - 4 + i;
            } else {
              pageNum = pagination.page - 2 + i;
            }
            return (
              <button
                key={pageNum}
                className={`btn-page${pagination.page === pageNum ? ' active' : ''}`}
                onClick={() => goToPage(pageNum)}
              >
                {pageNum}
              </button>
            );
          })}
          <button
            className="btn-page"
            onClick={() => goToPage(pagination.page + 1)}
            disabled={pagination.page >= totalPages}
          >
            下一页
          </button>
          <button
            className="btn-page"
            onClick={() => goToPage(totalPages)}
            disabled={pagination.page >= totalPages}
          >
            末页
          </button>
          <input
            type="number"
            className="page-input"
            min={1}
            max={totalPages}
            placeholder={`1~${totalPages}`}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                const val = parseInt((e.target as HTMLInputElement).value);
                if (!isNaN(val)) goToPage(val);
              }
            }}
          />
          <button className="btn-page" onClick={() => fetchRulesAsync()}>
            刷新
          </button>
        </div>
      </div>
    </div>
  );
}
