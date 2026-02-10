import axios from 'axios';

// Configuração base da API
const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Interceptor para requisições
api.interceptors.request.use(
  (config) => {
    // Adicionar token de autenticação se existir
    const token = localStorage.getItem('auth_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Interceptor para respostas
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Redirecionar para login se não autorizado
      localStorage.removeItem('auth_token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default api;

// ====================================================
// TIPOS
// ====================================================

export interface Tag {
  id: number;
  name: string;
  type: 'INCOME' | 'EXPENSE';
  color: string;
  created_at: string;
  updated_at: string;
}

export interface Expense {
  id: number;
  description: string;
  total_amount: number;
  expense_type: 'FIXED' | 'ONE_TIME' | 'INSTALLMENT';
  installments: number;
  installment_amount?: number;
  expense_date: string;
  end_date?: string;
  payment_method: 'CREDIT_CARD' | 'DEBIT_CARD' | 'CASH' | 'BANK_TRANSFER' | 'PIX' | 'OTHER';
  tag?: Tag;
  created_at: string;
  updated_at: string;
}

export interface Income {
  id: number;
  description: string;
  total_amount: number;
  income_type: 'RECURRING' | 'ONE_TIME' | 'INSTALLMENT';
  installments: number;
  installment_amount?: number;
  start_date: string;
  end_date?: string;
  tag?: Tag;
  created_at: string;
  updated_at: string;
}

export interface FinancialGoal {
  id: number;
  description: string;
  target_amount: number;
  current_amount: number;
  goal_type: 'MONTHLY' | 'ANNUAL' | 'CUSTOM';
  start_date: string;
  end_date: string;
  status: 'ACTIVE' | 'COMPLETED' | 'CANCELLED';
  created_at: string;
  updated_at: string;
}

export interface DashboardData {
  total_income: number;
  total_expense: number;
  balance: number;
  credit_card_total: number;
  expenses_by_tag: Array<{
    tag_name: string;
    color: string;
    total: number;
  }>;
  incomes_by_tag: Array<{
    tag_name: string;
    color: string;
    total: number;
  }>;
  monthly_evolution: Array<{
    month: string;
    total_income: number;
    total_expense: number;
    balance: number;
  }>;
  upcoming_installments: Array<{
    description: string;
    amount: number;
    date: string;
    type: string;
  }>;
}

export interface SimulationRequest {
  simulation_name: string;
  total_amount: number;
  installments: number;
  start_month: string;
}

export interface SimulationResponse {
  simulation_name: string;
  total_amount: number;
  installments: number;
  installment_amount: number;
  start_month: string;
  impact_analysis: {
    monthly_impact: Array<{
      month: string;
      expected_income: number;
      expected_expense: number;
      new_expense: number;
      total_expense: number;
      balance: number;
      savings_reduced: number;
    }>;
    total_impact: number;
    average_savings: number;
    worst_month_balance: number;
    risk_level: 'OK' | 'ATTENTION' | 'RISK';
    affected_months: number;
  };
}

// ====================================================
// SERVIÇOS DA API
// ====================================================

// Tags
export const tagService = {
  getAll: () => api.get<Tag[]>('/tags'),
  getByType: (type: 'INCOME' | 'EXPENSE') => api.get<Tag[]>(`/tags?type=${type}`),
  create: (data: Omit<Tag, 'id' | 'created_at' | 'updated_at'>) => api.post<Tag>('/tags', data),
  update: (id: number, data: Partial<Tag>) => api.put<Tag>(`/tags/${id}`, data),
  delete: (id: number) => api.delete(`/tags/${id}`),
};

// Expenses
export const expenseService = {
  getAll: () => api.get<Expense[]>('/expenses'),
  getById: (id: number) => api.get<Expense>(`/expenses/${id}`),
  getByPeriod: (startDate: string, endDate: string) =>
    api.get<Expense[]>(`/expenses/period?start_date=${startDate}&end_date=${endDate}`),
  create: (data: Omit<Expense, 'id' | 'created_at' | 'updated_at'>) =>
    api.post<Expense>('/expenses', data),
  update: (id: number, data: Partial<Expense>) =>
    api.put<Expense>(`/expenses/${id}`, data),
  delete: (id: number) => api.delete(`/expenses/${id}`),
};

// Incomes
export const incomeService = {
  getAll: () => api.get<Income[]>('/incomes'),
  getById: (id: number) => api.get<Income>(`/incomes/${id}`),
  getByPeriod: (startDate: string, endDate: string) =>
    api.get<Income[]>(`/incomes/period?start_date=${startDate}&end_date=${endDate}`),
  create: (data: Omit<Income, 'id' | 'created_at' | 'updated_at'>) =>
    api.post<Income>('/incomes', data),
  update: (id: number, data: Partial<Income>) =>
    api.put<Income>(`/incomes/${id}`, data),
  delete: (id: number) => api.delete(`/incomes/${id}`),
};

// Goals
export const goalService = {
  getAll: () => api.get<FinancialGoal[]>('/goals'),
  getById: (id: number) => api.get<FinancialGoal>(`/goals/${id}`),
  create: (data: Omit<FinancialGoal, 'id' | 'created_at' | 'updated_at'>) =>
    api.post<FinancialGoal>('/goals', data),
  update: (id: number, data: Partial<FinancialGoal>) =>
    api.put<FinancialGoal>(`/goals/${id}`, data),
  delete: (id: number) => api.delete(`/goals/${id}`),
};

// Dashboard
export const dashboardService = {
  getData: (startDate: string, endDate: string) =>
    api.get<DashboardData>(`/dashboard?start_date=${startDate}&end_date=${endDate}`),
};

// Simulations
export const simulationService = {
  simulate: (data: SimulationRequest) =>
    api.post<SimulationResponse>('/simulations', data),
};

// Export
export const exportService = {
  downloadStatement: (startDate: string, endDate: string) =>
    api.get(`/export/statement?start_date=${startDate}&end_date=${endDate}`, {
      responseType: 'blob',
    }),
};
