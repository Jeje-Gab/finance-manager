import React from 'react';

export const IncomesPage: React.FC = () => {
  return (
    <div className="p-8">
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold text-gray-800 mb-4">💰 Gerenciar Entradas</h2>
        <p className="text-gray-600 mb-6">
          Cadastre suas receitas, salários, freelances e outras fontes de renda.
        </p>

        <div className="bg-blue-50 border-l-4 border-blue-500 p-4 mb-6">
          <p className="text-blue-700 font-medium">
            📝 Funcionalidade em desenvolvimento
          </p>
          <p className="text-blue-600 text-sm mt-1">
            Em breve você poderá cadastrar entradas recorrentes, pontuais e parceladas.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="bg-gradient-to-br from-green-50 to-green-100 p-6 rounded-lg border border-green-200">
            <h3 className="font-semibold text-green-800 mb-2">Recorrentes</h3>
            <p className="text-green-600 text-sm">Salários, aluguéis recebidos</p>
          </div>
          <div className="bg-gradient-to-br from-blue-50 to-blue-100 p-6 rounded-lg border border-blue-200">
            <h3 className="font-semibold text-blue-800 mb-2">Pontuais</h3>
            <p className="text-blue-600 text-sm">Bônus, prêmios, vendas</p>
          </div>
          <div className="bg-gradient-to-br from-purple-50 to-purple-100 p-6 rounded-lg border border-purple-200">
            <h3 className="font-semibold text-purple-800 mb-2">Parceladas</h3>
            <p className="text-purple-600 text-sm">Pagamentos divididos</p>
          </div>
        </div>
      </div>
    </div>
  );
};
