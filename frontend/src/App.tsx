import React, { useState } from 'react';
import { Sidebar } from './components/Layout/Sidebar';
import { Header } from './components/Layout/Header';
import { Dashboard } from './pages/Dashboard';
import { IncomesPage } from './pages/IncomesPage';
import { ExpensesPage } from './pages/ExpensesPage';
import { TagsPage } from './pages/TagsPage';
import { GoalsPage } from './pages/GoalsPage';
import { SimulationPage } from './pages/SimulationPage';
import { ReportsPage } from './pages/ReportsPage';

function App() {
  const [currentPage, setCurrentPage] = useState('dashboard');

  const getPageTitle = () => {
    const titles: Record<string, { title: string; subtitle: string }> = {
      dashboard: { title: 'Dashboard', subtitle: 'Visão geral das suas finanças' },
      incomes: { title: 'Entradas', subtitle: 'Gerencie suas receitas' },
      expenses: { title: 'Despesas', subtitle: 'Controle seus gastos' },
      tags: { title: 'Categorias', subtitle: 'Organize suas finanças' },
      goals: { title: 'Objetivos', subtitle: 'Acompanhe suas metas' },
      simulation: { title: 'Simulação', subtitle: 'Planeje seus gastos futuros' },
      reports: { title: 'Relatórios', subtitle: 'Extratos e exportação' },
    };
    return titles[currentPage] || titles.dashboard;
  };

  const renderPage = () => {
    switch (currentPage) {
      case 'dashboard':
        return <Dashboard />;
      case 'incomes':
        return <IncomesPage />;
      case 'expenses':
        return <ExpensesPage />;
      case 'tags':
        return <TagsPage />;
      case 'goals':
        return <GoalsPage />;
      case 'simulation':
        return <SimulationPage />;
      case 'reports':
        return <ReportsPage />;
      default:
        return <Dashboard />;
    }
  };

  const pageInfo = getPageTitle();

  return (
    <div className="flex min-h-screen bg-gray-50">
      {/* Sidebar */}
      <Sidebar currentPage={currentPage} onNavigate={setCurrentPage} />

      {/* Main Content */}
      <div className="flex-1 flex flex-col">
        {/* Header */}
        <Header title={pageInfo.title} subtitle={pageInfo.subtitle} />

        {/* Page Content */}
        <main className="flex-1 overflow-y-auto">
          {renderPage()}
        </main>
      </div>
    </div>
  );
}

export default App;
