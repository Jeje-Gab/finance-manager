import React from 'react';

interface SidebarProps {
  currentPage: string;
  onNavigate: (page: string) => void;
}

export const Sidebar: React.FC<SidebarProps> = ({ currentPage, onNavigate }) => {
  const menuItems = [
    { id: 'dashboard', label: 'Dashboard', icon: '📊' },
    { id: 'incomes', label: 'Entradas', icon: '💰' },
    { id: 'expenses', label: 'Despesas', icon: '💸' },
    { id: 'tags', label: 'Categorias', icon: '🏷️' },
    { id: 'goals', label: 'Objetivos', icon: '🎯' },
    { id: 'simulation', label: 'Simulação', icon: '🔮' },
    { id: 'reports', label: 'Relatórios', icon: '📑' },
  ];

  return (
    <div className="w-64 bg-gradient-to-b from-blue-800 to-blue-900 min-h-screen text-white p-6">
      {/* Logo */}
      <div className="mb-8">
        <h1 className="text-2xl font-bold mb-1">💰 Finance Manager</h1>
        <p className="text-blue-300 text-sm">Gerenciamento Financeiro</p>
      </div>

      {/* Menu */}
      <nav>
        <ul className="space-y-2">
          {menuItems.map((item) => (
            <li key={item.id}>
              <button
                onClick={() => onNavigate(item.id)}
                className={`w-full text-left px-4 py-3 rounded-lg transition-all duration-200 flex items-center space-x-3 ${
                  currentPage === item.id
                    ? 'bg-blue-600 shadow-lg transform scale-105'
                    : 'hover:bg-blue-700 hover:transform hover:scale-105'
                }`}
              >
                <span className="text-2xl">{item.icon}</span>
                <span className="font-medium">{item.label}</span>
              </button>
            </li>
          ))}
        </ul>
      </nav>

      {/* Footer */}
      <div className="absolute bottom-6 left-6 right-6">
        <div className="bg-blue-700 rounded-lg p-4">
          <p className="text-xs text-blue-200 mb-1">Versão 1.0.0</p>
          <p className="text-xs text-blue-300">© 2024 Finance Manager</p>
        </div>
      </div>
    </div>
  );
};
