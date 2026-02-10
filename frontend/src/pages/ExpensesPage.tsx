import React from 'react';

export const ExpensesPage: React.FC = () => {
  return (
    <div className="p-8">
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold text-gray-800 mb-4">💸 Gerenciar Despesas</h2>
        <p className="text-gray-600 mb-6">
          Registre suas despesas fixas, variáveis e parceladas para melhor controle financeiro.
        </p>

        <div className="bg-red-50 border-l-4 border-red-500 p-4 mb-6">
          <p className="text-red-700 font-medium">
            📝 Funcionalidade em desenvolvimento
          </p>
          <p className="text-red-600 text-sm mt-1">
            Em breve você poderá cadastrar despesas fixas, pontuais e parceladas.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="bg-gradient-to-br from-red-50 to-red-100 p-6 rounded-lg border border-red-200">
            <h3 className="font-semibold text-red-800 mb-2">Fixas</h3>
            <p className="text-red-600 text-sm">Aluguel, internet, academia</p>
          </div>
          <div className="bg-gradient-to-br from-orange-50 to-orange-100 p-6 rounded-lg border border-orange-200">
            <h3 className="font-semibold text-orange-800 mb-2">Variáveis</h3>
            <p className="text-orange-600 text-sm">Mercado, gasolina, lazer</p>
          </div>
          <div className="bg-gradient-to-br from-yellow-50 to-yellow-100 p-6 rounded-lg border border-yellow-200">
            <h3 className="font-semibold text-yellow-800 mb-2">Parceladas</h3>
            <p className="text-yellow-600 text-sm">Compras no cartão</p>
          </div>
        </div>
      </div>
    </div>
  );
};
