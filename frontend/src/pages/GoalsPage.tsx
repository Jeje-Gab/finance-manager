import React from 'react';

export const GoalsPage: React.FC = () => {
  return (
    <div className="p-8">
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold text-gray-800 mb-4">🎯 Objetivos Financeiros</h2>
        <p className="text-gray-600 mb-6">
          Defina e acompanhe suas metas de economia e investimento.
        </p>

        <div className="bg-green-50 border-l-4 border-green-500 p-4 mb-6">
          <p className="text-green-700 font-medium">
            📝 Funcionalidade em desenvolvimento
          </p>
          <p className="text-green-600 text-sm mt-1">
            Em breve você poderá criar objetivos mensais, anuais e customizados.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="bg-gradient-to-br from-green-50 to-emerald-100 p-6 rounded-lg border border-green-200">
            <h3 className="font-semibold text-green-800 mb-2">📅 Mensais</h3>
            <p className="text-green-600 text-sm mb-3">Economize mês a mês</p>
            <div className="bg-white rounded p-3">
              <p className="text-xs text-gray-500">Exemplo: Economizar R$ 1.000/mês</p>
            </div>
          </div>
          <div className="bg-gradient-to-br from-blue-50 to-cyan-100 p-6 rounded-lg border border-blue-200">
            <h3 className="font-semibold text-blue-800 mb-2">📆 Anuais</h3>
            <p className="text-blue-600 text-sm mb-3">Metas de longo prazo</p>
            <div className="bg-white rounded p-3">
              <p className="text-xs text-gray-500">Exemplo: Juntar R$ 20.000 em 2024</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
