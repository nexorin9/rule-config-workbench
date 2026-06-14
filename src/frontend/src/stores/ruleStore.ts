import { create } from 'zustand';
import { rulesApi } from '../api/apiClient';

export interface Rule {
  id: string;
  name: string;
  version: string;
  nodes: unknown[];
  edges: unknown[];
  created_at: string;
  updated_at: string;
  created_by?: string;
  node_count?: number;
  edge_count?: number;
}

export interface RuleListState {
  rules: Rule[];
  selectedRule: Rule | null;
  loading: boolean;
  error: string | null;
  pagination: {
    page: number;
    pageSize: number;
    total: number;
  };
  filters: {
    search: string;
    type: string;
    version: string;
    conflictStatus: string;
  };
}

export interface RuleActions {
  fetchRulesAsync: () => Promise<void>;
  saveRuleAsync: (rule: Partial<Rule>) => Promise<Rule | null>;
  deleteRuleAsync: (ruleId: string) => Promise<boolean>;
  selectRule: (rule: Rule | null) => void;
  setPage: (page: number) => void;
  setFilters: (filters: Partial<RuleListState['filters']>) => void;
  resetError: () => void;
}

export type RuleStore = RuleListState & RuleActions;

export const useRuleStore = create<RuleStore>((set, get) => ({
  rules: [],
  selectedRule: null,
  loading: false,
  error: null,
  pagination: {
    page: 1,
    pageSize: 20,
    total: 0,
  },
  filters: {
    search: '',
    type: '',
    version: '',
    conflictStatus: '',
  },

  selectRule: (rule) => set({ selectedRule: rule }),

  setPage: (page) =>
    set((state) => ({
      pagination: { ...state.pagination, page },
    })),

  setFilters: (filters) =>
    set((state) => ({
      filters: { ...state.filters, ...filters },
    })),

  resetError: () => set({ error: null }),

  fetchRulesAsync: async () => {
    set({ loading: true, error: null });
    const { pagination, filters } = get();
    try {
      const data = await rulesApi.getRules({
        page: pagination.page,
        pageSize: pagination.pageSize,
        search: filters.search,
        type: filters.type,
        version: filters.version,
        conflictStatus: filters.conflictStatus,
      });
      set({
        rules: data.rules ?? [],
        pagination: {
          ...pagination,
          total: data.total ?? 0,
        },
        loading: false,
      });
    } catch (err) {
      set({
        error: err instanceof Error ? err.message : 'Failed to fetch rules',
        loading: false,
      });
    }
  },

  saveRuleAsync: async (rule) => {
    set({ loading: true, error: null });
    try {
      let saved: Rule;
      if (rule.id) {
        saved = await rulesApi.updateRule(rule.id, rule) as unknown as Rule;
      } else {
        saved = await rulesApi.createRule(rule) as unknown as Rule;
      }
      const { rules } = get();
      if (rule.id) {
        set({
          rules: rules.map((r) => (r.id === saved.id ? saved : r)),
          loading: false,
        });
      } else {
        set({
          rules: [saved, ...rules],
          loading: false,
        });
      }
      return saved;
    } catch (err) {
      set({
        error: err instanceof Error ? err.message : 'Failed to save rule',
        loading: false,
      });
      return null;
    }
  },

  deleteRuleAsync: async (ruleId) => {
    set({ loading: true, error: null });
    try {
      await rulesApi.deleteRule(ruleId);
      const { rules, selectedRule } = get();
      set({
        rules: rules.filter((r) => r.id !== ruleId),
        selectedRule: selectedRule?.id === ruleId ? null : selectedRule,
        loading: false,
      });
      return true;
    } catch (err) {
      set({
        error: err instanceof Error ? err.message : 'Failed to delete rule',
        loading: false,
      });
      return false;
    }
  },
}));
