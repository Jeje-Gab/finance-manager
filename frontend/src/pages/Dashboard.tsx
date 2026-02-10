import React, { useEffect, useState } from 'react';
import { dashboardService, DashboardData } from '../services/api';
import { DashboardOverview } from '../components/Dashboard/DashboardOverview';
import { ExpensesPieChart } from '../components/Dashboard/ExpensesPieChart';
import { MonthlyEvolutionChart } from '../components/Dashboard/MonthlyEvolutionChart';

export const Dashboard: React.FC = () => {
  const [dashboardData, setDashboardData] = useState<DashboardData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedPeriod, setSelectedPeriod] = useState('current-month');

  useEffect(() => {
    loadDashboardData();
  }, [selectedPeriod]);

  const loadDashboardData = async () => {
    setLoading(true);
    setError(null);

    try {
      const { startDate, endDate } = getPeriodDates(selectedPeriod);
      const response = await dashboardService.getData(startDate, endDate);
      setDashboardData(response.data);
    } catch (err) {
      setError('Erro ao carregar dados do dashboard');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const getPeriodDates = (period: string) => {
    const now = new Date();
    let startDate: string;
    let endDate: string;

    switch (period) {
      case 'current-month':
        startDate = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().split('T')[0];
        endDate = new Date(now.getFullYear(), now.getMonth() + 1, 0).toISOString().split('T')[0];
        break;
      case 'last-3-months':
        startDate = new Date(now.getFullYear(), now.getMonth() - 2, 1).toISOString().split('T')[0];
        endDate = new Date(now.getFullYear(), now.getMonth() + 1, 0).toISOString().split('T')[0];
        break;
      case 'current-year':
        startDate = new Date(now.getFullYear(), 0, 1).toISOString().split('T')[0];
        endDate = new Date(now.getFullYear(), 11, 31).toISOString().split('T')[0];
        break;
      default:
        startDate = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().split('T')[0];
        endDate = new Date(now.getFullYear(), now.getMonth() + 1, 0).toISOString().split('T')[0];
    }

    return { startDate, endDate };
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <div className="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
          <p className="mt-4 text-gray-600">Carregando dashboard...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <p className="text-red-600">{error}</p>
          <button
            onClick={loadDashboardData}
            className="mt-4 px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
          >
            Tentar novamente
          </button>
        </div>
      </div>
    );
  }

  if (!dashboardData) return null;

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      {/* Header */}
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-gray-800 mb-2">Dashboard Financeiro</h1>
        <p className="text-gray-600">Visão geral das suas finanças pessoais</p>
      </div>

      {/* Period Selector */}
      <div className="mb-6 flex items-center space-x-4">
        <label className="text-sm font-medium text-gray-700">Período:</label>
        <select
          value={selectedPeriod}
          onChange={(e) => setSelectedPeriod(e.target.value)}
          className="px-4 py-2 border border-gray-300 rounded-md focus:ring-2 focus:ring-blue-500 focus:border-transparent"
        >
          <option value="current-month">Mês Atual</option>
          <option value="last-3-months">Últimos 3 Meses</option>
          <option value="current-year">Ano Atual</option>
        </select>
      </div>

      {/* Overview Cards */}
      <DashboardOverview data={dashboardData} />

      {/* Charts Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        <ExpensesPieChart data={dashboardData.expenses_by_tag} />
        <ExpensesPieChart data={dashboardData.incomes_by_tag} />
      </div>

      {/* Monthly Evolution */}
      <MonthlyEvolutionChart data={dashboardData.monthly_evolution} />

      {/* Upcoming Installments */}
      {dashboardData.upcoming_installments.length > 0 && (
        <div className="mt-6 bg-white rounded-lg shadow-md p-6">
          <h3 className="text-lg font-semibold text-gray-800 mb-4">
            Próximos Parcelamentos
          </h3>
          <div className="space-y-3">
            {dashboardData.upcoming_installments.map((installment, index) => (
              <div key={index} className="flex items-center justify-between p-3 bg-gray-50 rounded-md">
                <div>
                  <p className="font-medium text-gray-900">{installment.description}</p>
                  <p className="text-sm text-gray-600">{installment.date}</p>
                </div>
                <div className="text-right">
                  <p className={`font-semibold ${installment.type === 'INCOME' ? 'text-green-600' : 'text-red-600'}`}>
                    {new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(installment.amount)}
                  </p>
                  <p className="text-xs text-gray-500">{installment.type === 'INCOME' ? 'Entrada' : 'Despesa'}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};
